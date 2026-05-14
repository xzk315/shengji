package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"upgrade-lan/internal/bot"
	"upgrade-lan/internal/game"
)

type httpInfer struct {
	url    string
	client *http.Client
}

type predictReq struct {
	Obs      []float32   `json:"obs"`
	Mask     []float32   `json:"mask"`
	CandFeat [][]float32 `json:"cand_feat"`
	Phase    string      `json:"phase"`
}

type predictResp struct {
	Logits     []float64 `json:"logits"`
	ValueLogit float64   `json:"value_logit"`
}

func (h *httpInfer) Predict(obs []float32, mask []float32, candFeat [][]float32, phase string) ([]float64, float64, error) {
	req := predictReq{Obs: obs, Mask: mask, CandFeat: candFeat, Phase: phase}
	b, _ := json.Marshal(req)
	resp, err := h.client.Post(h.url+"/predict", "application/json", bytes.NewReader(b))
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	var out predictResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, 0, err
	}
	return out.Logits, out.ValueLogit, nil
}

func idsEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func runGame(g int, infer *httpInfer, rng *rand.Rand) []byte {
	gameID := time.Now().UnixNano() + int64(g)
	st := bot.NewSimState(fmt.Sprintf("ppo-%d", gameID))
	uids := []string{"p0", "p1", "p2", "p3"}
	for i := 0; i < 4; i++ {
		st = bot.MustReduce(st, uids[i], game.EvSit, game.SitPayload{Seat: i})
	}
	for i := 0; i < 4; i++ {
		st = bot.MustReduce(st, uids[i], game.EvReady, struct{}{})
	}

	d := bot.NewDecider(rng.Int63())
	trajectory := bot.NewStepRecords(gameID)
	step := 0
	values := make([]float64, 0, 256)

	for safety := 0; safety < 5000; safety++ {
		if st.Phase == game.PhaseRoundSettle || st.Phase == game.PhaseGameOver {
			break
		}
		seat := bot.CurrentActor(st)
		if seat < 0 || seat > 3 {
			break
		}
		obs := bot.EncodeState(st, seat)
		var action int
		var logProb float64
		var value float64
		var pi []float32
		var mask []float32
		var candFeat [][]float32

		switch st.Phase {
		case game.PhaseCallTrump:
			cands := bot.CallTrumpCandidates(st, seat)
			mask = make([]float32, len(cands))
			for i := range mask {
				mask[i] = 1
			}
			candFeat = make([][]float32, len(cands))
			for i := range candFeat {
				candFeat[i] = make([]float32, bot.CandidateFeatDim)
			}
			typ, _, ok := d.Decide(st, seat)
			if !ok {
				break
			}
			pi = make([]float32, len(cands))
			action = len(cands) - 1 // default pass
			if typ == string(game.EvCallTrump) {
				for i, c := range cands {
					if c.Kind == "call_trump" {
						action = i
						break
					}
				}
			}
			pi[action] = 1
			logProb = 0
			value = 0
			c := cands[action]
			if c.Kind == "call_trump" {
				st = bot.MustReduce(st, uids[seat], game.EvCallTrump,
					game.CallTrumpPayload{CardID: c.CardID})
			} else {
				st = bot.MustReduce(st, uids[seat], game.EvCallPass, struct{}{})
			}

		case game.PhaseBottom:
			cands := bot.BottomCandidates(st, seat)
			mask = make([]float32, len(cands))
			for i := range mask {
				mask[i] = 1
			}
			candFeat = make([][]float32, len(cands))
			for i := range candFeat {
				candFeat[i] = make([]float32, bot.BottomFeatDim)
			}
			_, raw, ok := d.Decide(st, seat)
			if !ok {
				break
			}
			pi = make([]float32, len(cands))
			action = 0
			var bp game.PutBottomPayload
			json.Unmarshal(raw, &bp)
			for i, c := range cands {
				if idsEqual(c.DiscardIDs, bp.DiscardIDs) {
					action = i
					break
				}
			}
			pi[action] = 1
			logProb = 0
			value = 0
			st = bot.MustReduce(st, uids[seat], game.EvPutBottom,
				game.PutBottomPayload{DiscardIDs: cands[action].DiscardIDs})

		case game.PhaseTrumpFight:
			cands := bot.TrumpFightCandidates(st, seat)
			mask = make([]float32, len(cands))
			for i := range mask {
				mask[i] = 1
			}
			candFeat = make([][]float32, len(cands))
			for i := range candFeat {
				candFeat[i] = make([]float32, bot.CandidateFeatDim)
			}
			typ, _, ok := d.Decide(st, seat)
			if !ok {
				break
			}
			pi = make([]float32, len(cands))
			action = len(cands) - 1
			if typ == string(game.EvFightTrump) {
				for i, c := range cands {
					if c.Kind == "fight_trump" {
						action = i
						break
					}
				}
			} else if typ == string(game.EvSelfProtect) {
				for i, c := range cands {
					if c.Kind == "self_protect" {
						action = i
						break
					}
				}
			}
			pi[action] = 1
			logProb = 0
			value = 0
			c := cands[action]
			if c.Kind == "fight_trump" {
				ids := c.JokerIDs
				if len(ids) == 0 {
					ids = c.LevelIDs
				}
				st = bot.MustReduce(st, uids[seat], game.EvFightTrump,
					game.FightTrumpPayload{CardIDs: ids})
			} else if c.Kind == "self_protect" {
				st = bot.MustReduce(st, uids[seat], game.EvSelfProtect,
					game.SelfProtectPayload{CardID: c.CardID})
			} else {
				st = bot.MustReduce(st, uids[seat], game.EvFightPass, struct{}{})
			}

		case game.PhasePlayTrick:
			pol, ok := bot.NewDecider(rng.Int63()).BuildPlayTrickPolicy(st, seat)
			if !ok {
				break
			}
			var cf [128][]float32
			for i := 0; i < 128; i++ {
				if pol.Mask[i] == 0 || pol.Cands[i] == nil {
					cf[i] = make([]float32, bot.CandidateFeatDim) // zero vec for masked positions
					continue
				}
				cf[i] = bot.BuildCandidateFeatures(st, seat, pol.Cands[i])
			}
			mask32 := make([]float32, 128)
			for i := 0; i < 128; i++ {
				if pol.Mask[i] != 0 {
					mask32[i] = 1
				}
			}
			logits, v, err := infer.Predict(obs, mask32, cf[:], "play_trick")
			if err != nil {
				action = pol.Pick
				logProb = 0
				value = 0
			} else {
				value = v
				pi = bot.SoftmaxMasked(logits, 128, func(i int) bool { return mask32[i] != 0 })
				action = bot.SampleFromPi(pi, 128, func(i int) bool { return mask32[i] != 0 }, rng)
				logProb = bot.GetLogProb(logits, action, 128, func(i int) bool { return mask32[i] != 0 })
			}
			mask = mask32
			candFeat = cf[:]
			st = bot.MustReduce(st, uids[seat], game.EvPlayCards,
				game.PlayCardsPayload{CardIDs: pol.Cands[action]})

		default:
			typ, raw, ok := d.Decide(st, seat)
			if !ok {
				break
			}
			ev, payload, perr := bot.ParseAction(typ, raw)
			if perr != nil {
				break
			}
			st = bot.MustReduce(st, uids[seat], ev, payload)
			continue
		}

		trajectory.Add(step, seat, st.Phase, obs, mask, candFeat, pi, logProb, action)
		values = append(values, value)
		step++
	}

	// Compute GAE
	nSteps := len(trajectory.Steps)
	if nSteps == 0 {
		return nil
	}
	trajectory.SetValues(values)

	rewards := make([]float64, nSteps)
	winningTeam := bot.WinningTeam(st)
	for i := range trajectory.Steps {
		if st.Seats[trajectory.Steps[i].Seat].Team != winningTeam {
			rewards[i] = 0
		}
	}
	rewards[nSteps-1] = 1.0
	if st.WinnerTeam >= 0 && st.Seats[trajectory.Steps[nSteps-1].Seat].Team == st.WinnerTeam {
		rewards[nSteps-1] += 2.0
	}
	trajectory.SetRewards(rewards)
	trajectory.ComputeGAE(0.99, 0.95)

	// Serialize to JSON
	var buf bytes.Buffer
	for _, b := range trajectory.ToJSON() {
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return buf.Bytes()
}

func main() {
	var (
		inferURL string
		outDir   string
		workers  int
		games    int
		seed     int64
	)
	flag.StringVar(&inferURL, "infer", "http://localhost:9000", "")
	flag.StringVar(&outDir, "out", "data/ppo_experience", "")
	flag.IntVar(&workers, "workers", 4, "")
	flag.IntVar(&games, "games", 100, "")
	flag.Int64Var(&seed, "seed", 0, "")
	flag.Parse()

	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	os.MkdirAll(outDir, 0o755)

	rng := rand.New(rand.NewSource(seed))
	infer := &httpInfer{url: inferURL, client: &http.Client{Timeout: 10 * time.Second}}

	var mu sync.Mutex
	var totalRecords int

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(wi int) {
			defer wg.Done()
			localRng := rand.New(rand.NewSource(rng.Int63()))
			for g := wi; g < games; g += workers {
				data := runGame(g, infer, localRng)
				if data == nil {
					continue
				}
				mu.Lock()
				outFile := filepath.Join(outDir, fmt.Sprintf("exp-%d.jsonl", time.Now().UnixNano()))
				if f, err := os.Create(outFile); err == nil {
					f.Write(data)
					f.Close()
					totalRecords++
				}
				mu.Unlock()
				if (g+1)%10 == 0 {
					fmt.Printf("worker=%d progress=%d/%d\n", wi, g+1, games)
				}
			}
		}(w)
	}
	wg.Wait()
	fmt.Printf("done total_files=%d dir=%s\n", totalRecords, outDir)
}
