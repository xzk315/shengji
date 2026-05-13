package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"time"
	"upgrade-lan/internal/bot"
	"upgrade-lan/internal/game"
)

type record struct {
	GameID int64 `json:"gameId"`
	Step   int   `json:"step"`
	Seat   int   `json:"seat"`

	Phase string `json:"phase"`

	Obs      []float32    `json:"obs"`
	Mask     [128]uint8   `json:"mask"`
	Cand     [128][]int   `json:"cand"`
	CandFeat [128][]float32 `json:"cand_feat"`
	Pi       [128]float32 `json:"pi"`

	A int `json:"a"`
	Z int `json:"z"`
}

func main() {
	var outPath string
	var games int
	var seed int64
	flag.StringVar(&outPath, "out", "", "")
	flag.IntVar(&games, "games", 50, "")
	flag.Int64Var(&seed, "seed", 0, "")
	flag.Parse()

	if outPath == "" {
		outPath = filepath.Join("data", fmt.Sprintf("selfplay-%d.jsonl", time.Now().Unix()))
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}
	f, err := os.Create(outPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}
	defer f.Close()
	w := bufio.NewWriterSize(f, 1<<20)
	defer w.Flush()

	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	rng := rand.New(rand.NewSource(seed))
	d := bot.NewDecider(rng.Int63())

	for g := 0; g < games; g++ {
		gameID := time.Now().UnixNano() + int64(g)
		st := bot.NewSimState(fmt.Sprintf("selfplay-%d", gameID))
		uids := []string{"p0", "p1", "p2", "p3"}
		for i := 0; i < 4; i++ {
			st = bot.MustReduce(st, uids[i], game.EvSit, game.SitPayload{Seat: i})
		}
		for i := 0; i < 4; i++ {
			st = bot.MustReduce(st, uids[i], game.EvReady, struct{}{})
		}

		recs := make([]record, 0, 200)
		step := 0

		for safety := 0; safety < 5000; safety++ {
			if st.Phase == game.PhaseRoundSettle {
				break
			}
			switch st.Phase {
			case game.PhasePlayTrick:
				seat := st.Trick.TurnSeat
				if seat < 0 || seat > 3 {
					safety = 5000
					break
				}
				pol, ok := d.BuildPlayTrickPolicy(st, seat)
				if !ok {
					safety = 5000
					break
				}
				typ, raw, ok2 := d.Decide(st, seat)
				if !ok2 || typ != string(game.EvPlayCards) {
					safety = 5000
					break
				}
				var p game.PlayCardsPayload
				_ = json.Unmarshal(raw, &p)
				ids := append([]int(nil), p.CardIDs...)
				sort.Ints(ids)
				pick := -1
				for i := 0; i < 128; i++ {
					if pol.Mask[i] == 0 || pol.Cands[i] == nil {
						continue
					}
					if len(pol.Cands[i]) != len(ids) {
						continue
					}
					match := true
					for j := range ids {
						if pol.Cands[i][j] != ids[j] {
							match = false
							break
						}
					}
					if match {
						pick = i
						break
					}
				}
				if pick < 0 {
					safety = 5000
					break
				}
				obs := bot.EncodeObs(st, seat)
				var pi [128]float32
				pi[pick] = 1
				var cf [128][]float32
				for i := 0; i < 128; i++ {
					if pol.Mask[i] == 0 || pol.Cands[i] == nil {
						continue
					}
					cf[i] = bot.BuildCandidateFeatures(st, seat, pol.Cands[i])
				}
				recs = append(recs, record{
					GameID: gameID,
					Step:   step,
					Seat:   seat,
					Phase:  string(st.Phase),
					Obs:    obs,
					Mask:   pol.Mask,
					Cand:   pol.Cands,
					CandFeat: cf,
					Pi:     pi,
					A:      pick,
					Z:      -1,
				})
				step++
				st = bot.MustReduce(st, uids[seat], game.EvPlayCards, game.PlayCardsPayload{CardIDs: ids})

			default:
				seat := bot.CurrentActor(st)
				typ, raw, ok := d.Decide(st, seat)
				if !ok {
					safety = 5000
					break
				}
				ev, payload, perr := bot.ParseAction(typ, raw)
				if perr != nil {
					safety = 5000
					break
				}
				st = bot.MustReduce(st, uids[seat], ev, payload)
			}
		}

		zByTeam := bot.WinningTeam(st)
		for i := range recs {
			if st.Seats[recs[i].Seat].Team == zByTeam {
				recs[i].Z = 1
			} else {
				recs[i].Z = 0
			}
			b, _ := json.Marshal(recs[i])
			_, _ = w.Write(b)
			_, _ = w.WriteString("\n")
		}
		if (g+1)%10 == 0 {
			_ = w.Flush()
			fmt.Printf("games=%d/%d file=%s\n", g+1, games, outPath)
		}
	}
	_ = w.Flush()
	fmt.Printf("done file=%s\n", outPath)
}
