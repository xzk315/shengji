package bot

import (
	"math/rand"
	"sort"
	"upgrade-lan/internal/game"
	"upgrade-lan/internal/game/rules"
)

type mcSample struct {
	st game.GameState
}

func (d *Decider) pickLeadByK128WithMC(st game.GameState, seat int) ([]int, bool) {
	cands := leadCandidatesK128(st, seat)
	if len(cands) == 0 {
		return nil, false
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

	topN := 32
	if len(uniq) < topN {
		topN = len(uniq)
	}

	samples := d.buildMCSamples(st, seat, 16)
	if len(samples) == 0 {
		return uniq[0].cardIDs, true
	}

	alpha := 20_000.0
	beta := 500.0

	for i := 0; i < topN; i++ {
		pwin, epts := d.evalLeadCandidateOnSamples(st, seat, uniq[i].cardIDs, samples)
		uniq[i].score = uniq[i].score + alpha*pwin + beta*epts
	}

	sort.SliceStable(uniq, func(i, j int) bool { return uniq[i].score > uniq[j].score })
	return uniq[0].cardIDs, true
}

func (d *Decider) buildMCSamples(st game.GameState, seat int, m int) []mcSample {
	if m <= 0 {
		return nil
	}
	out := make([]mcSample, 0, m)
	for tries := 0; tries < m*8 && len(out) < m; tries++ {
		s, ok := sampleDeterminization(st, seat, d.rnd)
		if !ok {
			continue
		}
		out = append(out, mcSample{st: s})
	}
	return out
}

func sampleDeterminization(st game.GameState, me int, rng *rand.Rand) (game.GameState, bool) {
	full := rules.NewDoubleDeck()
	used := map[int]struct{}{}

	for _, id := range st.PlayedIDs {
		used[id] = struct{}{}
	}
	for i := 0; i < 4; i++ {
		if mv := st.Trick.Plays[i]; mv != nil {
			for _, c := range mv.Cards {
				used[c.ID] = struct{}{}
			}
		}
	}
	for _, c := range st.Seats[me].Hand {
		used[c.ID] = struct{}{}
	}
	if st.BottomRevealed {
		for _, c := range st.BottomReveal {
			used[c.ID] = struct{}{}
		}
	}

	pool := make([]rules.Card, 0, 108)
	for _, c := range full {
		if _, ok := used[c.ID]; ok {
			continue
		}
		c.SuitClass = rules.ComputeSuitClass(c, st.Trump.Trump)
		pool = append(pool, c)
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(1))
	}
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })

	s := cloneStateShallow(st)
	for i := 0; i < 4; i++ {
		if i == me {
			s.Seats[i].Hand = append([]rules.Card(nil), st.Seats[i].Hand...)
			continue
		}
		s.Seats[i].Hand = nil
	}
	s.Bottom = nil

	off := 0
	for i := 0; i < 4; i++ {
		if i == me {
			continue
		}
		n := s.Seats[i].HandCount
		if n < 0 {
			return game.GameState{}, false
		}
		if off+n > len(pool) {
			return game.GameState{}, false
		}
		s.Seats[i].Hand = append([]rules.Card(nil), pool[off:off+n]...)
		off += n
	}
	if off < len(pool) {
		s.Bottom = append([]rules.Card(nil), pool[off:]...)
		s.BottomCount = len(s.Bottom)
	}
	return s, true
}

func cloneStateShallow(st game.GameState) game.GameState {
	cp := st
	cp.PlayedIDs = append([]int(nil), st.PlayedIDs...)
	cp.Bottom = append([]rules.Card(nil), st.Bottom...)
	if st.BottomReveal != nil {
		cp.BottomReveal = append([]rules.Card(nil), st.BottomReveal...)
	}
	cp.Trick = cloneTrick(st.Trick)
	for i := 0; i < 4; i++ {
		cp.Seats[i].Hand = append([]rules.Card(nil), st.Seats[i].Hand...)
	}
	return cp
}

func cloneTrick(tr game.TrickState) game.TrickState {
	cp := tr
	for i := 0; i < 4; i++ {
		if tr.Plays[i] != nil {
			pm := *tr.Plays[i]
			pm.CardIDs = append([]int(nil), tr.Plays[i].CardIDs...)
			pm.Cards = append([]rules.Card(nil), tr.Plays[i].Cards...)
			if tr.Plays[i].Blocks != nil {
				pm.Blocks = make([][]rules.Block, len(tr.Plays[i].Blocks))
				for g := range tr.Plays[i].Blocks {
					pm.Blocks[g] = append([]rules.Block(nil), tr.Plays[i].Blocks[g]...)
				}
			}
			cp.Plays[i] = &pm
		}
		if tr.LastPlays[i] != nil {
			lm := *tr.LastPlays[i]
			lm.CardIDs = append([]int(nil), tr.LastPlays[i].CardIDs...)
			lm.Cards = append([]rules.Card(nil), tr.LastPlays[i].Cards...)
			if tr.LastPlays[i].Blocks != nil {
				lm.Blocks = make([][]rules.Block, len(tr.LastPlays[i].Blocks))
				for g := range tr.LastPlays[i].Blocks {
					lm.Blocks[g] = append([]rules.Block(nil), tr.LastPlays[i].Blocks[g]...)
				}
			}
			cp.LastPlays[i] = &lm
		}
	}
	if tr.Throw != nil {
		th := *tr.Throw
		th.IntentMove.CardIDs = append([]int(nil), tr.Throw.IntentMove.CardIDs...)
		th.IntentMove.Cards = append([]rules.Card(nil), tr.Throw.IntentMove.Cards...)
		if tr.Throw.IntentMove.Blocks != nil {
			th.IntentMove.Blocks = make([][]rules.Block, len(tr.Throw.IntentMove.Blocks))
			for g := range tr.Throw.IntentMove.Blocks {
				th.IntentMove.Blocks[g] = append([]rules.Block(nil), tr.Throw.IntentMove.Blocks[g]...)
			}
		}
		cp.Throw = &th
	}
	return cp
}

func (d *Decider) evalLeadCandidateOnSamples(base game.GameState, seat int, ids []int, samples []mcSample) (pwin float64, epts float64) {
	winSum := 0.0
	ptsSum := 0.0
	for _, sm := range samples {
		s := cloneStateShallow(sm.st)
		if !applyPlay(&s, seat, ids) {
			continue
		}
		for off := 1; off <= 3; off++ {
			ps := (seat + off) % 4
			if s.Trick.TurnSeat != ps {
				break
			}
			leadSeat := s.Trick.LeaderSeat
			leadMove := s.Trick.Plays[leadSeat]
			if leadMove == nil {
				break
			}
			preferHigh := d.rnd.Intn(10) < 2
			followIDs := pickOneFollowMove(s, ps, leadMove.Blocks, leadMove.SuitClass, preferHigh, d.rnd)
			if len(followIDs) == 0 {
				break
			}
			if !applyPlay(&s, ps, followIDs) {
				break
			}
		}
		winner := s.Trick.WinnerSeat
		if winner < 0 {
			continue
		}
		if winner%2 == seat%2 {
			winSum += 1
		}
		pts := trickPointsFromLast(&s.Trick)
		ptsSum += pointsUtility(base, seat, winner, pts)
	}
	if len(samples) == 0 {
		return 0, 0
	}
	return winSum / float64(len(samples)), ptsSum / float64(len(samples))
}

func applyPlay(st *game.GameState, seat int, ids []int) bool {
	uid := st.Seats[seat].UID
	if uid == "" {
		uid = "bot-sim"
	}
	res, err := game.Reduce(*st, uid, game.EvPlayCards, game.PlayCardsPayload{CardIDs: ids})
	if err != nil {
		return false
	}
	*st = res.State
	return true
}

func pickOneFollowMove(st game.GameState, seat int, leadBlocks [][]rules.Block, leadSC rules.SuitClass, preferHigh bool, rng *rand.Rand) []int {
	need := countLeadCards(leadBlocks)
	if need <= 0 {
		return nil
	}
	hand := st.Seats[seat].Hand
	handLead, handRest := splitBySuitClass(hand, leadSC)
	if len(handLead) <= need {
		fillNeed := need - len(handLead)
		sortByPowerDesc(handRest, st.Trump.Trump)
		fill := pickFillCards(handRest, fillNeed, preferHigh, rng)
		if len(fill) != fillNeed {
			return nil
		}
		played := append(append([]rules.Card(nil), handLead...), fill...)
		if err := rules.ValidateHideCheck(hand, played, leadBlocks, st.Trump.Trump); err != nil {
			return nil
		}
		return getIDs(played)
	}
	reqs := extractLeadReqs(leadBlocks)
	played := buildStrictFollowFromReqs(handLead, st.Trump.Trump, leadSC, reqs, preferHigh, rng)
	if len(played) != need {
		return nil
	}
	if err := rules.ValidateHideCheck(hand, played, leadBlocks, st.Trump.Trump); err != nil {
		return nil
	}
	return getIDs(played)
}

func trickPointsFromLast(tr *game.TrickState) int {
	sum := 0
	for i := 0; i < 4; i++ {
		if mv := tr.LastPlays[i]; mv != nil {
			sum += rules.TrickPoints(mv.Cards)
		}
	}
	return sum
}

func pointsUtility(st game.GameState, seat int, winner int, pts int) float64 {
	if pts <= 0 {
		return 0
	}
	callerTeam := st.Seats[st.Trump.DealerSeat].Team
	defTeam := 1 - callerTeam
	myTeam := st.Seats[seat].Team
	winTeam := st.Seats[winner].Team
	if winTeam != defTeam {
		return 0
	}
	if myTeam == defTeam {
		return float64(pts)
	}
	return -float64(pts)
}

