package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"upgrade-lan/internal/bot"
	"upgrade-lan/internal/game"
)

type inferReq struct {
	Obs      []float32      `json:"obs"`
	Mask     [128]uint8     `json:"mask"`
	CandFeat [128][]float32 `json:"cand_feat"`
}

type inferResp struct {
	Logits     []float64 `json:"logits"`
	ValueLogit float64   `json:"value_logit"`
	Error      string    `json:"error"`
}

// --- HTTP inference client ---

type httpInfer struct {
	url    string
	model  string
	client *http.Client
}

func newHTTPInfer(url, model string) *httpInfer {
	return &httpInfer{url: url, model: model, client: &http.Client{Timeout: 10 * time.Second}}
}

func (h *httpInfer) Predict(obs []float32, mask []float32, candFeat [][]float32) ([]float64, float64, error) {
	req := map[string]interface{}{
		"obs": obs, "mask": mask, "cand_feat": candFeat, "phase": "play_trick",
	}
	if h.model != "" {
		req["model"] = h.model
	}
	b, _ := json.Marshal(req)
	resp, err := h.client.Post(h.url+"/predict", "application/json", bytes.NewReader(b))
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	var out struct {
		Logits     []float64 `json:"logits"`
		ValueLogit float64   `json:"value_logit"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, 0, err
	}
	return out.Logits, out.ValueLogit, nil
}

// --- Subprocess inference client (backward compatible) ---

type inferClient struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
	br    *bufio.Reader
}

func startInfer(python, script, model string, hidden int) (*inferClient, error) {
	argv := []string{python}
	if python == "py" {
		argv = append(argv, "-3")
	}
	argv = append(argv, script, "--model", model, "--hidden", fmt.Sprint(hidden), "--cand_dim", fmt.Sprint(bot.CandidateFeatDim))
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = projectRoot()
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	br := bufio.NewReaderSize(stdout, 1<<20)
	line, err := br.ReadString('\n')
	if err != nil {
		_ = cmd.Process.Kill()
		return nil, err
	}
	if !strings.Contains(line, `"ready":`) {
		_ = cmd.Process.Kill()
		return nil, fmt.Errorf("infer not ready: %s", strings.TrimSpace(line))
	}
	return &inferClient{cmd: cmd, stdin: stdin, br: br}, nil
}

func (c *inferClient) Close() {
	if c == nil {
		return
	}
	_ = c.stdin.Close()
	if c.cmd != nil && c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
	}
	_, _ = c.cmd.ProcessState, c.cmd.Wait()
}

func (c *inferClient) Predict(obs []float32, mask [128]uint8, candFeat [128][]float32) (inferResp, error) {
	var out inferResp
	req := inferReq{Obs: obs, Mask: mask, CandFeat: candFeat}
	b, _ := json.Marshal(req)
	_, err := c.stdin.Write(append(b, '\n'))
	if err != nil {
		return out, err
	}
	line, err := c.br.ReadString('\n')
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal([]byte(line), &out); err != nil {
		return out, err
	}
	if out.Error != "" {
		return out, fmt.Errorf("%s", out.Error)
	}
	return out, nil
}

// --- Main ---

func main() {
	var games int
	var seed int64
	var model string
	var hidden int
	var python string
	var inferURL string
	var redModel string
	var blueModel string
	flag.IntVar(&games, "games", 200, "")
	flag.Int64Var(&seed, "seed", 0, "")
	flag.StringVar(&model, "model", "models/policy_value.pt", "")
	flag.IntVar(&hidden, "hidden", 256, "")
	flag.StringVar(&python, "python", "", "")
	flag.StringVar(&inferURL, "infer", "", "HTTP inference server URL (overrides subprocess)")
	flag.StringVar(&redModel, "red", "", "red team model path/name (optional)")
	flag.StringVar(&blueModel, "blue", "", "blue team model path/name (optional)")
	flag.Parse()

	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	rng := rand.New(rand.NewSource(seed))

	// HTTP mode
	if inferURL != "" {
		evalWithHTTP(games, rng, inferURL, redModel, blueModel)
		return
	}

	// Subprocess mode (existing logic)
	py := python
	if py == "" {
		py = "python"
		if _, err := exec.LookPath(py); err != nil {
			py = "py"
		}
	}
	inf, err := startInfer(py, filepath.Join("train", "infer.py"), model, hidden)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}
	defer inf.Close()

	baseline := bot.NewDecider(rng.Int63())

	winA := evalMatchup(games, rng, baseline, inf, []int{0, 2})
	winB := evalMatchup(games, rng, baseline, inf, []int{1, 3})
	fmt.Printf("winrate model(seat0&2) vs baseline = %.3f (%d/%d)\n", winA.rate, winA.wins, winA.games)
	fmt.Printf("winrate model(seat1&3) vs baseline = %.3f (%d/%d)\n", winB.rate, winB.wins, winB.games)
	fmt.Printf("avg winrate = %.3f\n", (winA.rate+winB.rate)/2.0)
}

// --- HTTP evaluation ---

func evalWithHTTP(games int, rng *rand.Rand, inferURL, redModel, blueModel string) {
	// Model-vs-model mode
	if redModel != "" && blueModel != "" {
		fmt.Printf("Model-vs-model: red=%s blue=%s games=%d infer=%s\n", redModel, blueModel, games, inferURL)
		redInfer := newHTTPInfer(inferURL, redModel)
		blueInfer := newHTTPInfer(inferURL, blueModel)

		// Red at seats 0,2 (team 0), Blue at seats 1,3 (team 1)
		statA := evalHTTPMatchup(games, rng, redInfer, blueInfer, []int{0, 2}, []int{1, 3})
		// Blue at seats 0,2 (team 0), Red at seats 1,3 (team 1)
		statB := evalHTTPMatchup(games, rng, blueInfer, redInfer, []int{0, 2}, []int{1, 3})

		redWins := statA.wins + (statB.games - statB.wins)
		blueWins := (statA.games - statA.wins) + statB.wins
		total := statA.games + statB.games
		fmt.Printf("winrate red=%s  vs blue=%s = %.3f (%d/%d)\n", redModel, blueModel, float64(redWins)/float64(total), redWins, total)
		fmt.Printf("winrate blue=%s vs red=%s  = %.3f (%d/%d)\n", blueModel, redModel, float64(blueWins)/float64(total), blueWins, total)
		return
	}

	// Single-model mode (model vs bot)
	fmt.Printf("Model-vs-bot: model=%s games=%d infer=%s\n", redModel+blueModel, games, inferURL)
	modelName := redModel
	if modelName == "" {
		modelName = blueModel
	}
	mInfer := newHTTPInfer(inferURL, modelName)
	winA := evalHTTPMatchup(games, rng, mInfer, nil, []int{0, 2}, nil)
	fmt.Printf("winrate model(seat0&2) vs baseline = %.3f (%d/%d)\n", winA.rate, winA.wins, winA.games)
	winB := evalHTTPMatchup(games, rng, mInfer, nil, []int{1, 3}, nil)
	fmt.Printf("winrate model(seat1&3) vs baseline = %.3f (%d/%d)\n", winB.rate, winB.wins, winB.games)
	fmt.Printf("avg winrate = %.3f\n", (winA.rate+winB.rate)/2.0)
}

// evalHTTPMatchup runs games with model at modelSeats and optional opposing model at oppSeats.
// If oppInfer is nil, a bot decider is used for opposing seats.
func evalHTTPMatchup(games int, rng *rand.Rand, modelInfer *httpInfer, oppInfer *httpInfer, modelSeats, oppSeats []int) winStat {
	isModel := func(seat int) bool {
		for _, s := range modelSeats {
			if s == seat {
				return true
			}
		}
		return false
	}
	isOpp := func(seat int) bool {
		for _, s := range oppSeats {
			if s == seat {
				return true
			}
		}
		return false
	}

	uids := []string{"p0", "p1", "p2", "p3"}
	baseline := bot.NewDecider(rng.Int63())
	wins := 0
	for g := 0; g < games; g++ {
		st := bot.NewSimState(fmt.Sprintf("eval-%d-%d", time.Now().UnixNano(), g))
		for i := 0; i < 4; i++ {
			st = bot.MustReduce(st, uids[i], game.EvSit, game.SitPayload{Seat: i})
		}
		for i := 0; i < 4; i++ {
			st = bot.MustReduce(st, uids[i], game.EvReady, struct{}{})
		}

		for safety := 0; safety < 6000; safety++ {
			if st.Phase == game.PhaseRoundSettle {
				break
			}
			seat := bot.CurrentActor(st)

			switch st.Phase {
			case game.PhasePlayTrick:
				if isModel(seat) {
					// Model team plays via model inference
					pol, ok := baseline.BuildPlayTrickPolicy(st, seat)
					if !ok {
						safety = 6000
						break
					}
					obs := bot.EncodeObs(st, seat)
					mask32 := maskToFloat32(pol.Mask)
					var cf [][]float32
					for i := 0; i < 128; i++ {
						if pol.Mask[i] == 0 || pol.Cands[i] == nil {
							continue
						}
						feat := bot.BuildCandidateFeatures(st, seat, pol.Cands[i])
						for len(cf) <= i {
							cf = append(cf, nil)
						}
						cf[i] = feat
					}
					// Pad cf to length of mask32
					for len(cf) < len(mask32) {
						cf = append(cf, nil)
					}
					logits, _, err := modelInfer.Predict(obs, mask32, cf)
					if err != nil || len(logits) == 0 {
						safety = 6000
						break
					}
					idx := sampleFromLogitsMasked(logits, pol.Mask, rng)
					if idx < 0 || pol.Mask[idx] == 0 || pol.Cands[idx] == nil {
						safety = 6000
						break
					}
					st = bot.MustReduce(st, uids[seat], game.EvPlayCards, game.PlayCardsPayload{CardIDs: pol.Cands[idx]})
					continue
				}
				if oppInfer != nil && isOpp(seat) {
					// Opposing model team plays via model inference
					pol, ok := baseline.BuildPlayTrickPolicy(st, seat)
					if !ok {
						safety = 6000
						break
					}
					obs := bot.EncodeObs(st, seat)
					mask32 := maskToFloat32(pol.Mask)
					var cf [][]float32
					for i := 0; i < 128; i++ {
						if pol.Mask[i] == 0 || pol.Cands[i] == nil {
							continue
						}
						feat := bot.BuildCandidateFeatures(st, seat, pol.Cands[i])
						for len(cf) <= i {
							cf = append(cf, nil)
						}
						cf[i] = feat
					}
					for len(cf) < len(mask32) {
						cf = append(cf, nil)
					}
					logits, _, err := oppInfer.Predict(obs, mask32, cf)
					if err != nil || len(logits) == 0 {
						safety = 6000
						break
					}
					idx := sampleFromLogitsMasked(logits, pol.Mask, rng)
					if idx < 0 || pol.Mask[idx] == 0 || pol.Cands[idx] == nil {
						safety = 6000
						break
					}
					st = bot.MustReduce(st, uids[seat], game.EvPlayCards, game.PlayCardsPayload{CardIDs: pol.Cands[idx]})
					continue
				}
				// Bot plays for non-model seats during play_trick
				fallthrough
			default:
				// All other phases: bot decider for all seats
				typ, raw, ok := baseline.Decide(st, seat)
				if !ok {
					safety = 6000
					break
				}
				ev, payload, perr := bot.ParseAction(typ, raw)
				if perr != nil {
					safety = 6000
					break
				}
				st = bot.MustReduce(st, uids[seat], ev, payload)
			}
		}

		if bot.WinningTeam(st) == st.Seats[modelSeats[0]].Team {
			wins++
		}
		if (g+1)%50 == 0 {
			fmt.Printf("match model-seats=%v games=%d/%d\n", modelSeats, g+1, games)
		}
	}

	return winStat{games: games, wins: wins, rate: float64(wins) / float64(games)}
}

// --- Subprocess evaluation (existing, updated with switch st.Phase) ---

type winStat struct {
	games int
	wins  int
	rate  float64
}

func evalMatchup(games int, rng *rand.Rand, baseline *bot.Decider, inf *inferClient, modelSeats []int) winStat {
	isModel := func(seat int) bool {
		for _, s := range modelSeats {
			if s == seat {
				return true
			}
		}
		return false
	}

	uids := []string{"p0", "p1", "p2", "p3"}
	wins := 0
	for g := 0; g < games; g++ {
		st := bot.NewSimState(fmt.Sprintf("eval-%d-%d", time.Now().UnixNano(), g))
		for i := 0; i < 4; i++ {
			st = bot.MustReduce(st, uids[i], game.EvSit, game.SitPayload{Seat: i})
		}
		for i := 0; i < 4; i++ {
			st = bot.MustReduce(st, uids[i], game.EvReady, struct{}{})
		}

		for safety := 0; safety < 6000; safety++ {
			if st.Phase == game.PhaseRoundSettle {
				break
			}
			seat := bot.CurrentActor(st)

			switch st.Phase {
			case game.PhasePlayTrick:
				if isModel(seat) {
					pol, ok := baseline.BuildPlayTrickPolicy(st, seat)
					if !ok {
						safety = 6000
						break
					}
					obs := bot.EncodeObs(st, seat)
					var cf [128][]float32
					for i := 0; i < 128; i++ {
						if pol.Mask[i] == 0 || pol.Cands[i] == nil {
							continue
						}
						cf[i] = bot.BuildCandidateFeatures(st, seat, pol.Cands[i])
					}
					resp, err := inf.Predict(obs, pol.Mask, cf)
					if err != nil || len(resp.Logits) != 128 {
						safety = 6000
						break
					}
					idx := sampleFromLogitsMasked(resp.Logits, pol.Mask, rng)
					if idx < 0 || pol.Mask[idx] == 0 || pol.Cands[idx] == nil {
						safety = 6000
						break
					}
					st = bot.MustReduce(st, uids[seat], game.EvPlayCards, game.PlayCardsPayload{CardIDs: pol.Cands[idx]})
					continue
				}
				fallthrough
			default:
				typ, raw, ok := baseline.Decide(st, seat)
				if !ok {
					safety = 6000
					break
				}
				ev, payload, perr := bot.ParseAction(typ, raw)
				if perr != nil {
					safety = 6000
					break
				}
				st = bot.MustReduce(st, uids[seat], ev, payload)
			}
		}

		if bot.WinningTeam(st) == st.Seats[modelSeats[0]].Team {
			wins++
		}
		if (g+1)%50 == 0 {
			fmt.Printf("match seats=%v games=%d/%d\n", modelSeats, g+1, games)
		}
	}

	return winStat{games: games, wins: wins, rate: float64(wins) / float64(games)}
}

// --- Shared helpers ---

func sampleFromLogitsMasked(logits []float64, mask [128]uint8, rng *rand.Rand) int {
	if rng == nil {
		rng = rand.New(rand.NewSource(1))
	}
	maxv := -math.MaxFloat64
	for i := 0; i < 128 && i < len(logits); i++ {
		if mask[i] == 0 {
			continue
		}
		if logits[i] > maxv {
			maxv = logits[i]
		}
	}
	if maxv == -math.MaxFloat64 {
		return -1
	}
	sum := 0.0
	tmp := make([]float64, 128)
	for i := 0; i < 128 && i < len(logits); i++ {
		if mask[i] == 0 {
			continue
		}
		v := math.Exp(logits[i] - maxv)
		tmp[i] = v
		sum += v
	}
	if sum <= 0 {
		return -1
	}
	r := rng.Float64() * sum
	acc := 0.0
	last := -1
	for i := 0; i < 128; i++ {
		if mask[i] == 0 {
			continue
		}
		last = i
		acc += tmp[i]
		if r <= acc {
			return i
		}
	}
	return last
}

func maskToFloat32(mask [128]uint8) []float32 {
	out := make([]float32, 128)
	for i, v := range mask {
		out[i] = float32(v)
	}
	return out
}

func projectRoot() string {
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return "."
}

func init() {
	_ = runtime.GOMAXPROCS(runtime.NumCPU())
}
