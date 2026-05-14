package bot

import (
	"sort"

	"upgrade-lan/internal/game"
	"upgrade-lan/internal/game/rules"
)

const MaxBottomCandidates = 64

// BottomFeatDim 扣底候选特征维度
const BottomFeatDim = 10

type scored struct {
	id    int
	score int
}

// BottomCandidates 生成 Top-K 扣底候选方案
func BottomCandidates(st game.GameState, seat int) []BottomCandidate {
	hand := st.Seats[seat].Hand
	if len(hand) != 33 {
		return nil
	}
	trump := st.Trump.Trump

	ss := make([]scored, len(hand))
	for i, c := range hand {
		ss[i] = scored{id: c.ID, score: keepScore(c, trump)}
	}
	sort.SliceStable(ss, func(i, j int) bool { return ss[i].score < ss[j].score })

	cands := make([]BottomCandidate, 0, MaxBottomCandidates)
	cands = append(cands, bottomFromScored(ss[:8]))

	for k := 0; k < 32 && k+1 < len(ss); k++ {
		base := make([]int, 8)
		copy(base, idsFromScored(ss[:8]))
		base[k%8] = ss[8+k].id
		sort.Ints(base)
		cands = append(cands, BottomCandidate{DiscardIDs: base})
	}

	dedup := map[string]bool{}
	uniq := make([]BottomCandidate, 0, len(cands))
	for _, c := range cands {
		key := idsKey(c.DiscardIDs)
		if dedup[key] {
			continue
		}
		dedup[key] = true
		c.Score = float64(evalBottom(hand, c.DiscardIDs, trump))
		c.Features = bottomFeatures(hand, c.DiscardIDs, trump)
		uniq = append(uniq, c)
	}
	sort.SliceStable(uniq, func(i, j int) bool { return uniq[i].Score < uniq[j].Score })
	if len(uniq) > MaxBottomCandidates {
		uniq = uniq[:MaxBottomCandidates]
	}
	return uniq
}

func bottomFromScored(ss []scored) BottomCandidate {
	ids := idsFromScored(ss)
	sort.Ints(ids)
	return BottomCandidate{DiscardIDs: ids}
}

func idsFromScored(ss []scored) []int {
	ids := make([]int, len(ss))
	for i, s := range ss {
		ids[i] = s.id
	}
	return ids
}

func evalBottom(hand []rules.Card, discard []int, trump rules.Trump) int {
	dm := make(map[int]bool, len(discard))
	for _, id := range discard {
		dm[id] = true
	}
	score := 0
	for _, c := range hand {
		if dm[c.ID] {
			continue
		}
		score += keepScore(c, trump)
	}
	return score
}

func bottomFeatures(hand []rules.Card, discard []int, trump rules.Trump) []float32 {
	dm := make(map[int]bool, len(discard))
	for _, id := range discard {
		dm[id] = true
	}
	f := make([]float32, BottomFeatDim)
	nTrump := 0
	nPoint := 0
	suitCounts := make(map[rules.SuitClass]int)
	for _, c := range hand {
		if dm[c.ID] {
			continue
		}
		if c.SuitClass == rules.SCTrump {
			nTrump++
		}
		if c.Rank == rules.R5 || c.Rank == rules.R10 || c.Rank == rules.RK {
			nPoint++
		}
		suitCounts[c.SuitClass]++
	}
	f[0] = float32(nTrump) / 8.0
	f[1] = float32(nPoint) / 8.0
	suits := []rules.SuitClass{rules.SCTrump, rules.SCH, rules.SCS, rules.SCC, rules.SCD}
	for i, sc := range suits {
		f[2+i] = float32(suitCounts[sc]) / 8.0
	}
	dp := 0
	for _, c := range hand {
		if !dm[c.ID] {
			continue
		}
		switch c.Rank {
		case rules.R5:
			dp += 5
		case rules.R10, rules.RK:
			dp += 10
		}
	}
	f[7] = float32(dp) / 40.0
	f[8] = float32(len(discard)) / 8.0
	f[9] = 1.0
	return f
}
