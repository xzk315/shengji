package bot

import (
	"math/rand"
	"sort"
	"upgrade-lan/internal/game"
	"upgrade-lan/internal/game/rules"
)

type leadReq struct {
	bt         rules.BlockType
	tractorLen int
	needCards  int
}

func followCandidatesK128(st game.GameState, seat int, rng *rand.Rand) []playCandidate {
	leadSeat := st.Trick.LeaderSeat
	leadMove := st.Trick.Plays[leadSeat]
	if leadMove == nil {
		return nil
	}
	leadBlocks := leadMove.Blocks
	n := countLeadCards(leadBlocks)
	if n <= 0 {
		return nil
	}
	leadSC := leadMove.SuitClass

	hand := st.Seats[seat].Hand
	handLead, handRest := splitBySuitClass(hand, leadSC)

	minC := make([]playCandidate, 0, 64)
	maxC := make([]playCandidate, 0, 64)
	divC := make([]playCandidate, 0, 64)

	if len(handLead) <= n {
		base := append([]rules.Card(nil), handLead...)
		minC = append(minC, buildPaddingFollowVariants(st, seat, base, handRest, leadBlocks, n, false, rng)...)
		maxC = append(maxC, buildPaddingFollowVariants(st, seat, base, handRest, leadBlocks, n, true, rng)...)
		divC = append(divC, buildPaddingFollowDiverse(st, seat, base, handRest, leadBlocks, n, rng)...)
	} else {
		reqs := extractLeadReqs(leadBlocks)
		minC = append(minC, buildPureFollowVariants(st, seat, handLead, reqs, leadBlocks, n, false, rng)...)
		maxC = append(maxC, buildPureFollowVariants(st, seat, handLead, reqs, leadBlocks, n, true, rng)...)
		divC = append(divC, buildPureFollowDiverse(st, seat, handLead, reqs, leadBlocks, n, rng)...)
	}

	out := make([]playCandidate, 0, 160)
	out = append(out, takeBest(minC, 48)...)
	out = append(out, takeBest(maxC, 48)...)
	out = append(out, takeBest(divC, 32)...)
	return out
}

func splitBySuitClass(hand []rules.Card, sc rules.SuitClass) (lead []rules.Card, rest []rules.Card) {
	lead = make([]rules.Card, 0, len(hand))
	rest = make([]rules.Card, 0, len(hand))
	for _, c := range hand {
		if c.SuitClass == sc {
			lead = append(lead, c)
		} else {
			rest = append(rest, c)
		}
	}
	return lead, rest
}

func extractLeadReqs(groups [][]rules.Block) []leadReq {
	out := make([]leadReq, 0, 16)
	for _, g := range groups {
		for _, b := range g {
			need := len(b.Cards)
			if need <= 0 {
				switch b.Type {
				case rules.BlockSingle:
					need = 1
				case rules.BlockPair:
					need = 2
				case rules.BlockTractor:
					need = 2 * b.TractorLen
				}
			}
			out = append(out, leadReq{bt: b.Type, tractorLen: b.TractorLen, needCards: need})
		}
	}
	return out
}

func countLeadCards(groups [][]rules.Block) int {
	total := 0
	for _, g := range groups {
		for _, b := range g {
			total += len(b.Cards)
		}
	}
	return total
}

func buildPaddingFollowVariants(st game.GameState, seat int, base []rules.Card, rest []rules.Card, leadBlocks [][]rules.Block, need int, preferHigh bool, rng *rand.Rand) []playCandidate {
	if len(base) > need {
		base = base[:need]
	}
	fillNeed := need - len(base)
	if fillNeed < 0 {
		return nil
	}
	sortByPowerDesc(rest, st.Trump.Trump)

	out := make([]playCandidate, 0, 48)
	kind := "follow_min"
	if preferHigh {
		kind = "follow_max"
	}
	for k := 0; k < 48; k++ {
		fill := pickFillCards(rest, fillNeed, preferHigh, rng)
		played := append(append([]rules.Card(nil), base...), fill...)
		if err := rules.ValidateHideCheck(st.Seats[seat].Hand, played, leadBlocks, st.Trump.Trump); err != nil {
			continue
		}
		ids := getIDs(played)
		if hasDupSorted(ids) {
			continue
		}
		out = append(out, playCandidate{cardIDs: ids, score: followMinMaxScore(st, seat, played, preferHigh), kind: kind})
	}
	return out
}

func buildPaddingFollowDiverse(st game.GameState, seat int, base []rules.Card, rest []rules.Card, leadBlocks [][]rules.Block, need int, rng *rand.Rand) []playCandidate {
	if len(base) > need {
		base = base[:need]
	}
	fillNeed := need - len(base)
	if fillNeed < 0 {
		return nil
	}
	sortByPowerDesc(rest, st.Trump.Trump)

	out := make([]playCandidate, 0, 32)
	for tries := 0; tries < 256 && len(out) < 32; tries++ {
		fill := pickFillCards(rest, fillNeed, rng.Intn(2) == 0, rng)
		if len(fill) != fillNeed {
			continue
		}
		if len(fill) > 0 && len(rest) > len(fill) && rng.Intn(3) == 0 {
			i := rng.Intn(len(fill))
			j := rng.Intn(len(rest))
			fill[i] = rest[j]
		}
		played := append(append([]rules.Card(nil), base...), fill...)
		if err := rules.ValidateHideCheck(st.Seats[seat].Hand, played, leadBlocks, st.Trump.Trump); err != nil {
			continue
		}
		ids := getIDs(played)
		if hasDupSorted(ids) {
			continue
		}
		out = append(out, playCandidate{cardIDs: ids, score: followMinMaxScore(st, seat, played, false), kind: "follow_div"})
	}
	return out
}

func buildPureFollowVariants(st game.GameState, seat int, handLead []rules.Card, reqs []leadReq, leadBlocks [][]rules.Block, need int, preferHigh bool, rng *rand.Rand) []playCandidate {
	out := make([]playCandidate, 0, 48)
	sortByPowerDesc(handLead, st.Trump.Trump)
	kind := "follow_min"
	if preferHigh {
		kind = "follow_max"
	}
	for k := 0; k < 64 && len(out) < 48; k++ {
		played := buildStrictFollowFromReqs(handLead, st.Trump.Trump, leadBlocks[0][0].SuitClass, reqs, preferHigh, rng)
		if len(played) != need {
			continue
		}
		if err := rules.ValidateHideCheck(st.Seats[seat].Hand, played, leadBlocks, st.Trump.Trump); err != nil {
			continue
		}
		ids := getIDs(played)
		if hasDupSorted(ids) {
			continue
		}
		out = append(out, playCandidate{cardIDs: ids, score: followMinMaxScore(st, seat, played, preferHigh), kind: kind})
	}
	return out
}

func buildPureFollowDiverse(st game.GameState, seat int, handLead []rules.Card, reqs []leadReq, leadBlocks [][]rules.Block, need int, rng *rand.Rand) []playCandidate {
	out := make([]playCandidate, 0, 32)
	sortByPowerDesc(handLead, st.Trump.Trump)
	for tries := 0; tries < 512 && len(out) < 32; tries++ {
		preferHigh := rng.Intn(2) == 0
		played := buildStrictFollowFromReqs(handLead, st.Trump.Trump, leadBlocks[0][0].SuitClass, reqs, preferHigh, rng)
		if len(played) != need {
			continue
		}
		if len(played) > 0 && rng.Intn(2) == 0 {
			swapOneFromPool(played, handLead, rng)
		}
		if err := rules.ValidateHideCheck(st.Seats[seat].Hand, played, leadBlocks, st.Trump.Trump); err != nil {
			continue
		}
		ids := getIDs(played)
		if hasDupSorted(ids) {
			continue
		}
		out = append(out, playCandidate{cardIDs: ids, score: followMinMaxScore(st, seat, played, false), kind: "follow_div"})
	}
	return out
}

func swapOneFromPool(played []rules.Card, pool []rules.Card, rng *rand.Rand) {
	if len(played) == 0 || len(pool) == 0 {
		return
	}
	used := map[int]struct{}{}
	for _, c := range played {
		used[c.ID] = struct{}{}
	}
	cands := make([]rules.Card, 0, len(pool))
	for _, c := range pool {
		if _, ok := used[c.ID]; ok {
			continue
		}
		cands = append(cands, c)
	}
	if len(cands) == 0 {
		return
	}
	i := rng.Intn(len(played))
	played[i] = cands[rng.Intn(len(cands))]
}

func pickFillCards(rest []rules.Card, need int, preferHigh bool, rng *rand.Rand) []rules.Card {
	if need <= 0 {
		return nil
	}
	if len(rest) < need {
		return nil
	}
	out := make([]rules.Card, 0, need)
	if preferHigh {
		out = append(out, rest[:need]...)
		return out
	}
	out = append(out, rest[len(rest)-need:]...)
	if rng != nil && len(rest) > need && rng.Intn(3) == 0 {
		i := rng.Intn(len(out))
		j := rng.Intn(len(rest))
		out[i] = rest[j]
	}
	return out
}

func buildStrictFollowFromReqs(handLead []rules.Card, trump rules.Trump, leadSC rules.SuitClass, reqs []leadReq, preferHigh bool, rng *rand.Rand) []rules.Card {
	remain := append([]rules.Card(nil), handLead...)
	out := make([]rules.Card, 0, 16)

	rmIDs := func(ids []int) {
		m := make(map[int]struct{}, len(ids))
		for _, id := range ids {
			m[id] = struct{}{}
		}
		keep := remain[:0]
		for _, c := range remain {
			if _, ok := m[c.ID]; ok {
				continue
			}
			keep = append(keep, c)
		}
		remain = keep
	}

	pickSingles := func(n int) []rules.Card {
		if n <= 0 || len(remain) < n {
			return nil
		}
		if preferHigh {
			return append([]rules.Card(nil), remain[:n]...)
		}
		return append([]rules.Card(nil), remain[len(remain)-n:]...)
	}

	pickPair := func() []rules.Card {
		blocks, err := rules.FindBlocksInHand(remain, trump, leadSC, rules.BlockPair, 0)
		if err != nil || len(blocks) == 0 {
			return nil
		}
		var b rules.Block
		if rng != nil && rng.Intn(6) == 0 {
			b = blocks[rng.Intn(len(blocks))]
		} else if preferHigh {
			b = blocks[0]
		} else {
			b = blocks[len(blocks)-1]
		}
		return b.Cards
	}

	pickTractor := func(l int) []rules.Card {
		blocks, err := rules.FindBlocksInHand(remain, trump, leadSC, rules.BlockTractor, l)
		if err != nil || len(blocks) == 0 {
			return nil
		}
		var b rules.Block
		if rng != nil && rng.Intn(6) == 0 {
			b = blocks[rng.Intn(len(blocks))]
		} else if preferHigh {
			b = blocks[0]
		} else {
			b = blocks[len(blocks)-1]
		}
		return b.Cards
	}

	for _, r := range reqs {
		switch r.bt {
		case rules.BlockSingle:
			cs := pickSingles(1)
			if cs == nil {
				return nil
			}
			out = append(out, cs...)
			rmIDs(getIDs(cs))
		case rules.BlockPair:
			cs := pickPair()
			if cs == nil {
				cs = pickSingles(2)
			}
			if cs == nil || len(cs) != 2 {
				return nil
			}
			out = append(out, cs...)
			rmIDs(getIDs(cs))
		case rules.BlockTractor:
			l := r.tractorLen
			cs := pickTractor(l)
			if cs != nil && len(cs) == 2*l {
				out = append(out, cs...)
				rmIDs(getIDs(cs))
				continue
			}
			want := 2 * l
			acc := make([]rules.Card, 0, want)
			for len(acc)+2 <= want {
				p := pickPair()
				if p == nil {
					break
				}
				acc = append(acc, p...)
				rmIDs(getIDs(p))
			}
			if len(acc) < want {
				s := pickSingles(want - len(acc))
				if s == nil {
					return nil
				}
				acc = append(acc, s...)
				rmIDs(getIDs(s))
			}
			out = append(out, acc...)
		default:
			return nil
		}
	}
	return out
}

func followMinMaxScore(st game.GameState, seat int, played []rules.Card, preferHigh bool) float64 {
	score := 0.0
	for _, c := range played {
		score += float64(cardPower(c, st.Trump.Trump))
	}
	if preferHigh {
		return score
	}
	return -score
}

func takeBest(cands []playCandidate, n int) []playCandidate {
	if len(cands) == 0 {
		return nil
	}
	seen := map[string]struct{}{}
	uniq := make([]playCandidate, 0, len(cands))
	for _, c := range cands {
		k := c.key()
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		uniq = append(uniq, c)
	}
	sort.SliceStable(uniq, func(i, j int) bool { return uniq[i].score > uniq[j].score })
	if len(uniq) > n {
		uniq = uniq[:n]
	}
	return uniq
}

func getIDs(cards []rules.Card) []int {
	ids := make([]int, 0, len(cards))
	for _, c := range cards {
		ids = append(ids, c.ID)
	}
	sort.Ints(ids)
	return ids
}
