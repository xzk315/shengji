package bot

import (
	"math/rand"
	"sort"
	"upgrade-lan/internal/game"
)

type PlayTrickPolicy struct {
	Cands [128][]int   `json:"cands"`
	Mask  [128]uint8   `json:"mask"`
	Pi    [128]float32 `json:"pi"`
	Pick  int          `json:"pick"`
}

func (d *Decider) BuildPlayTrickPolicy(st game.GameState, seat int) (PlayTrickPolicy, bool) {
	var out PlayTrickPolicy
	if st.Phase != game.PhasePlayTrick {
		return out, false
	}
	if seat < 0 || seat > 3 {
		return out, false
	}
	if st.Trick.TurnSeat != seat {
		return out, false
	}
	if st.Trick.Plays[seat] != nil {
		return out, false
	}

	var cands []playCandidate
	if seat == st.Trick.LeaderSeat {
		cands = leadCandidatesK128(st, seat)
	} else {
		rng := d.rnd
		if rng == nil {
			rng = rand.New(rand.NewSource(1))
		}
		cands = followCandidatesK128(st, seat, rng)
	}
	if len(cands) == 0 {
		return out, false
	}

	dedup := map[string]playCandidate{}
	for _, c := range cands {
		k := c.key()
		if prev, ok := dedup[k]; ok {
			if c.score > prev.score {
				dedup[k] = c
			}
			continue
		}
		dedup[k] = c
	}
	uniq := make([]playCandidate, 0, len(dedup))
	for _, c := range dedup {
		uniq = append(uniq, c)
	}
	sort.SliceStable(uniq, func(i, j int) bool { return uniq[i].score > uniq[j].score })
	if len(uniq) > 128 {
		uniq = uniq[:128]
	}

	logits := make([]float64, 128)
	for i := 0; i < len(uniq); i++ {
		out.Cands[i] = uniq[i].cardIDs
		out.Mask[i] = 1
		logits[i] = uniq[i].score
	}

	if seat == st.Trick.LeaderSeat {
		topN := 32
		if len(uniq) < topN {
			topN = len(uniq)
		}
		samples := d.buildMCSamples(st, seat, 16)
		if len(samples) > 0 {
			alpha := 20_000.0
			beta := 500.0
			for i := 0; i < topN; i++ {
				pwin, epts := d.evalLeadCandidateOnSamples(st, seat, uniq[i].cardIDs, samples)
				logits[i] = logits[i] + alpha*pwin + beta*epts
			}
		}
	}

	logits = rescaleLogitsForPolicy(logits, out.Mask, 32)
	pi := SoftmaxMasked(logits, 128, func(i int) bool { return out.Mask[i] != 0 })
	// Convert to [128]float32 for out.Pi
	for i := 0; i < 128 && i < len(pi); i++ { out.Pi[i] = pi[i] }

	pick := SampleFromPi(out.Pi[:], 128, func(i int) bool { return out.Mask[i] != 0 }, d.rnd)
	if pick < 0 {
		return out, false
	}
	out.Pick = pick
	return out, true
}

func rescaleLogitsForPolicy(logits []float64, mask [128]uint8, top int) []float64 {
	valid := 0
	for i := 0; i < 128 && i < len(logits); i++ {
		if mask[i] != 0 {
			valid++
		}
	}
	if valid == 0 {
		return logits
	}
	if top <= 0 {
		top = 1
	}
	if valid < top {
		top = valid
	}
	maxv := logits[0]
	minv := logits[top-1]
	rngv := maxv - minv
	if rngv < 1e-9 {
		for i := 0; i < 128 && i < len(logits); i++ {
			if mask[i] == 0 {
				continue
			}
			logits[i] = 0
		}
		return logits
	}
	for i := 0; i < 128 && i < len(logits); i++ {
		if mask[i] == 0 {
			continue
		}
		if i < top {
			logits[i] = (logits[i] - maxv) / rngv * 2.0
		} else {
			logits[i] = -10.0
		}
	}
	return logits
}
