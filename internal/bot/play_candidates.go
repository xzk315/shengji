package bot

import (
	"sort"
	"strconv"
	"upgrade-lan/internal/game"
	"upgrade-lan/internal/game/rules"
)

var suitClassOrder = []rules.SuitClass{
	rules.SCH,
	rules.SCS,
	rules.SCC,
	rules.SCD,
	rules.SCTrump,
}

func leadCandidatesK128(st game.GameState, seat int) []playCandidate {
	hand := st.Seats[seat].Hand
	t := st.Trump.Trump

	buckets := make(map[rules.SuitClass][]rules.Card, 5)
	for _, c := range hand {
		if c.SuitClass == rules.SCUnknown || c.SuitClass == rules.SCMix {
			continue
		}
		buckets[c.SuitClass] = append(buckets[c.SuitClass], c)
	}
	for sc := range buckets {
		sortByPowerDesc(buckets[sc], t)
	}

	out := make([]playCandidate, 0, 160)
	out = append(out, genLeadSingles(buckets, t, 48)...)
	out = append(out, genLeadPairs(hand, t, 40)...)
	out = append(out, genLeadTractors(hand, t, 40)...)
	return out
}

func genLeadSingles(buckets map[rules.SuitClass][]rules.Card, t rules.Trump, want int) []playCandidate {
	out := make([]playCandidate, 0, want)
	for _, sc := range suitClassOrder {
		cards := buckets[sc]
		if len(cards) == 0 {
			continue
		}
		weakN, strongN, midN := 4, 3, 3
		if sc == rules.SCTrump {
			weakN, strongN, midN = 6, 2, 2
		}
		picks := make([]rules.Card, 0, weakN+strongN+midN)

		for i := 0; i < strongN && i < len(cards); i++ {
			picks = append(picks, cards[i])
		}
		for i := 0; i < weakN && i < len(cards); i++ {
			picks = append(picks, cards[len(cards)-1-i])
		}
		if midN > 0 && len(cards) > 6 {
			step := len(cards) / (midN + 1)
			for k := 1; k <= midN; k++ {
				idx := k * step
				if idx >= 0 && idx < len(cards) {
					picks = append(picks, cards[idx])
				}
			}
		}

		seen := map[int]struct{}{}
		for _, c := range picks {
			if _, ok := seen[c.ID]; ok {
				continue
			}
			seen[c.ID] = struct{}{}
			out = append(out, playCandidate{
				cardIDs: []int{c.ID},
				score:   float64(cardPower(c, t)),
				kind:    "lead_single",
			})
			if len(out) >= want {
				return out
			}
		}
	}
	return out
}

func genLeadPairs(hand []rules.Card, t rules.Trump, want int) []playCandidate {
	out := make([]playCandidate, 0, want)
	for _, sc := range suitClassOrder {
		blocks, err := rules.FindBlocksInHand(hand, t, sc, rules.BlockPair, 0)
		if err != nil || len(blocks) == 0 {
			continue
		}
		picks := pickBlocksTopBottomMid(blocks, 4, 4, 3)
		for _, b := range picks {
			out = append(out, playCandidate{
				cardIDs: blockIDs(b),
				score:   structuralBlockScore(b),
				kind:    "lead_pair",
			})
			if len(out) >= want {
				return out
			}
		}
	}
	return out
}

func genLeadTractors(hand []rules.Card, t rules.Trump, want int) []playCandidate {
	out := make([]playCandidate, 0, want)
	for _, sc := range suitClassOrder {
		for l := 2; l <= 6; l++ {
			blocks, err := rules.FindBlocksInHand(hand, t, sc, rules.BlockTractor, l)
			if err != nil || len(blocks) == 0 {
				continue
			}
			picks := pickBlocksTopBottomMid(blocks, 3, 3, 2)
			for _, b := range picks {
				out = append(out, playCandidate{
					cardIDs: blockIDs(b),
					score:   structuralBlockScore(b),
					kind:    "lead_tractor",
				})
				if len(out) >= want {
					return out
				}
			}
		}
	}
	return out
}

func structuralBlockScore(b rules.Block) float64 {
	score := 0.0
	if b.SuitClass == rules.SCTrump {
		score += 1_000_000
	}
	switch b.Type {
	case rules.BlockTractor:
		score += 200_000 + float64(50_000*b.TractorLen)
	case rules.BlockPair:
		score += 120_000
	case rules.BlockSingle:
		score += 60_000
	}
	score += float64(b.RankValue) * 1_000
	return score
}

func blockIDs(b rules.Block) []int {
	ids := make([]int, 0, len(b.Cards))
	for _, c := range b.Cards {
		ids = append(ids, c.ID)
	}
	sort.Ints(ids)
	return ids
}

func pickBlocksTopBottomMid(blocks []rules.Block, topN, bottomN, midN int) []rules.Block {
	if len(blocks) == 0 {
		return nil
	}
	out := make([]rules.Block, 0, topN+bottomN+midN)
	n := len(blocks)
	for i := 0; i < topN && i < n; i++ {
		out = append(out, blocks[i])
	}
	for i := 0; i < bottomN && i < n; i++ {
		out = append(out, blocks[n-1-i])
	}
	if midN > 0 && n > topN+bottomN+midN {
		step := n / (midN + 1)
		for k := 1; k <= midN; k++ {
			idx := k * step
			if idx >= 0 && idx < n {
				out = append(out, blocks[idx])
			}
		}
	}
	seen := map[string]struct{}{}
	uniq := make([]rules.Block, 0, len(out))
	for _, b := range out {
		key := idsKey(blockIDs(b))
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		uniq = append(uniq, b)
	}
	return uniq
}

func idsKey(ids []int) string {
	if len(ids) == 0 {
		return ""
	}
	buf := make([]byte, 0, len(ids)*4)
	for i, id := range ids {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = strconv.AppendInt(buf, int64(id), 10)
	}
	return string(buf)
}
