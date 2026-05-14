package bot

import (
	"encoding/json"
	"math/rand"
	"sort"
	"time"
	"upgrade-lan/internal/game"
	"upgrade-lan/internal/game/rules"
)

type Decider struct {
	rnd *rand.Rand
}

func NewDecider(seed int64) *Decider {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	return &Decider{rnd: rand.New(rand.NewSource(seed))}
}

func (d *Decider) Decide(st game.GameState, seat int) (typ string, raw json.RawMessage, ok bool) {
	if seat < 0 || seat > 3 {
		return "", nil, false
	}
	if st.Seats[seat].UID == "" {
		return "", nil, false
	}
	switch st.Phase {
	case game.PhaseCallTrump:
		return d.decideCallTrump(st, seat)
	case game.PhaseBottom:
		if seat != st.BottomOwnerSeat {
			return "", nil, false
		}
		return d.decidePutBottom(st, seat)
	case game.PhaseTrumpFight:
		if seat == st.BottomOwnerSeat {
			return "", nil, false
		}
		return d.decideTrumpFight(st, seat)
	case game.PhasePlayTrick:
		if st.Trick.TurnSeat != seat {
			return "", nil, false
		}
		return d.decidePlayCards(st, seat)
	case game.PhaseGameOver:
		// Bot 自动同意开始新局
		return string(game.EvNewGame), json.RawMessage(`{}`), true
	default:
		return "", nil, false
	}
}

func (d *Decider) decideCallTrump(st game.GameState, seat int) (string, json.RawMessage, bool) {
	if st.CallMode == game.CallModeOrdered && seat != st.CallTurnSeat {
		return "", nil, false
	}
	hand := st.Seats[seat].Hand
	teamLevel := st.Teams[st.Seats[seat].Team].LevelRank

	var bigJoker *rules.Card
	var smallJoker *rules.Card
	levelsBySuit := map[rules.Suit][]rules.Card{
		rules.Heart:   {},
		rules.Diamond: {},
		rules.Spade:   {},
		rules.Club:    {},
	}
	suitCounts := map[rules.Suit]int{
		rules.Heart:   0,
		rules.Diamond: 0,
		rules.Spade:   0,
		rules.Club:    0,
	}

	for i := range hand {
		c := hand[i]
		switch c.Suit {
		case rules.BigJoker:
			if bigJoker == nil {
				bigJoker = &hand[i]
			}
		case rules.SmallJoker:
			if smallJoker == nil {
				smallJoker = &hand[i]
			}
		default:
			if c.Rank == teamLevel {
				levelsBySuit[c.Suit] = append(levelsBySuit[c.Suit], c)
			}
			suitCounts[c.Suit]++
		}
	}

	used := make(map[int]bool, len(st.UsedForTrumpIDs))
	for _, id := range st.UsedForTrumpIDs { used[id] = true }
	if bigJoker != nil && used[bigJoker.ID] { bigJoker = nil }
	if smallJoker != nil && used[smallJoker.ID] { smallJoker = nil }
	for s, lv := range levelsBySuit {
		filtered := lv[:0]
		for _, c := range lv {
			if !used[c.ID] { filtered = append(filtered, c) }
		}
		levelsBySuit[s] = filtered
	}

	type cand struct {
		suit     rules.Suit
		jokerID  int
		levelIDs []int
		score    int
	}
	cands := make([]cand, 0, 4)

	if bigJoker != nil {
		for _, s := range []rules.Suit{rules.Heart, rules.Diamond} {
			lv := levelsBySuit[s]
			if len(lv) == 0 {
				continue
			}
			sort.Slice(lv, func(i, j int) bool { return lv[i].ID > lv[j].ID })
			levelIDs := []int{lv[0].ID}
			score := 40 + suitCounts[s]
			if len(lv) >= 2 {
				levelIDs = []int{lv[0].ID, lv[1].ID}
				score += 30
			}
			cands = append(cands, cand{suit: s, jokerID: bigJoker.ID, levelIDs: levelIDs, score: score})
		}
	}
	if smallJoker != nil {
		for _, s := range []rules.Suit{rules.Spade, rules.Club} {
			lv := levelsBySuit[s]
			if len(lv) == 0 {
				continue
			}
			sort.Slice(lv, func(i, j int) bool { return lv[i].ID > lv[j].ID })
			levelIDs := []int{lv[0].ID}
			score := 40 + suitCounts[s]
			if len(lv) >= 2 {
				levelIDs = []int{lv[0].ID, lv[1].ID}
				score += 30
			}
			cands = append(cands, cand{suit: s, jokerID: smallJoker.ID, levelIDs: levelIDs, score: score})
		}
	}

	if len(cands) == 0 {
		return string(game.EvCallPass), json.RawMessage(`{}`), true
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].score > cands[j].score })

	best := cands[0]
	if best.score < 45 && st.CallMode == game.CallModeOrdered {
		return string(game.EvCallPass), json.RawMessage(`{}`), true
	}

	p := game.CallTrumpPayload{JokerID: best.jokerID, LevelIDs: best.levelIDs}
	b, _ := json.Marshal(p)
	return string(game.EvCallTrump), b, true
}

func (d *Decider) decideTrumpFight(st game.GameState, seat int) (string, json.RawMessage, bool) {
	used := make(map[int]bool, len(st.UsedForTrumpIDs))
	for _, id := range st.UsedForTrumpIDs { used[id] = true }
	hand := st.Seats[seat].Hand
	level := st.Trump.LevelRank

	var bigJokerIDs []int
	var smallJokerIDs []int
	levelBySuit := map[rules.Suit][]int{
		rules.Heart:   {},
		rules.Diamond: {},
		rules.Spade:   {},
		rules.Club:    {},
	}
	for _, c := range hand {
		if rules.IsBigJoker(c) {
			bigJokerIDs = append(bigJokerIDs, c.ID)
			continue
		}
		if rules.IsSmallJoker(c) {
			smallJokerIDs = append(smallJokerIDs, c.ID)
			continue
		}
		if c.Rank == level {
			levelBySuit[c.Suit] = append(levelBySuit[c.Suit], c.ID)
		}
	}
	for s := range levelBySuit {
		sort.Slice(levelBySuit[s], func(i, j int) bool { return levelBySuit[s][i] > levelBySuit[s][j] })
	}
	sort.Slice(bigJokerIDs, func(i, j int) bool { return bigJokerIDs[i] > bigJokerIDs[j] })
	sort.Slice(smallJokerIDs, func(i, j int) bool { return smallJokerIDs[i] > smallJokerIDs[j] })

	bf := func(ids []int) []int { out := ids[:0]; for _, id := range ids { if !used[id] { out = append(out, id) } }; return out }
	bigJokerIDs = bf(bigJokerIDs)
	smallJokerIDs = bf(smallJokerIDs)
	for s, ids := range levelBySuit { levelBySuit[s] = bf(ids) }

	if st.Trump.Locked {
		return string(game.EvCallPass), json.RawMessage(`{}`), true
	}

	if len(bigJokerIDs) > 0 {
		for _, s := range []rules.Suit{rules.Heart, rules.Diamond} {
			if len(levelBySuit[s]) >= 2 {
				p := game.ChangeTrumpPayload{JokerID: bigJokerIDs[0], LevelIDs: []int{levelBySuit[s][0], levelBySuit[s][1]}}
				b, _ := json.Marshal(p)
				return string(game.EvChangeTrump), b, true
			}
		}
	}
	if len(smallJokerIDs) > 0 {
		for _, s := range []rules.Suit{rules.Spade, rules.Club} {
			if len(levelBySuit[s]) >= 2 {
				p := game.ChangeTrumpPayload{JokerID: smallJokerIDs[0], LevelIDs: []int{levelBySuit[s][0], levelBySuit[s][1]}}
				b, _ := json.Marshal(p)
				return string(game.EvChangeTrump), b, true
			}
		}
	}

	if len(bigJokerIDs) >= 2 {
		p := game.AttackTrumpPayload{JokerIDs: []int{bigJokerIDs[0], bigJokerIDs[1]}}
		b, _ := json.Marshal(p)
		return string(game.EvAttackTrump), b, true
	}
	if len(smallJokerIDs) >= 2 {
		p := game.AttackTrumpPayload{JokerIDs: []int{smallJokerIDs[0], smallJokerIDs[1]}}
		b, _ := json.Marshal(p)
		return string(game.EvAttackTrump), b, true
	}
	return string(game.EvCallPass), json.RawMessage(`{}`), true
}

func (d *Decider) decidePutBottom(st game.GameState, seat int) (string, json.RawMessage, bool) {
	hand := st.Seats[seat].Hand
	if len(hand) != 33 {
		return "", nil, false
	}
	type scored struct {
		id    int
		score int
	}
	ss := make([]scored, 0, len(hand))
	for _, c := range hand {
		s := keepScore(c, st.Trump.Trump)
		ss = append(ss, scored{id: c.ID, score: s})
	}
	sort.SliceStable(ss, func(i, j int) bool {
		if ss[i].score != ss[j].score {
			return ss[i].score < ss[j].score
		}
		return ss[i].id < ss[j].id
	})
	ids := make([]int, 0, 8)
	for i := 0; i < 8 && i < len(ss); i++ {
		ids = append(ids, ss[i].id)
	}
	p := game.PutBottomPayload{DiscardIDs: ids}
	b, _ := json.Marshal(p)
	return string(game.EvPutBottom), b, true
}

func (d *Decider) decidePlayCards(st game.GameState, seat int) (string, json.RawMessage, bool) {
	hand := st.Seats[seat].Hand
	if len(hand) == 0 {
		return "", nil, false
	}
	if st.Trick.Plays[seat] != nil {
		return "", nil, false
	}
	if seat == st.Trick.LeaderSeat {
		ids, ok := d.pickLeadByK128WithMC(st, seat)
		if !ok || len(ids) == 0 {
			c := chooseLeadSingle(hand)
			ids = []int{c.ID}
		}
		p := game.PlayCardsPayload{CardIDs: ids}
		b, _ := json.Marshal(p)
		return string(game.EvPlayCards), b, true
	}

	leadSeat := st.Trick.LeaderSeat
	leadMove := st.Trick.Plays[leadSeat]
	if leadMove == nil {
		return "", nil, false
	}
	n := len(leadMove.Cards)
	if n <= 0 {
		return "", nil, false
	}

	wantWin := shouldTryWin(st, seat, n)
	cands := followCandidatesK128(st, seat, d.rnd)
	var ids []int
	if len(cands) > 0 {
		if d.rnd.Intn(10) == 0 {
			div := make([]playCandidate, 0, 32)
			for _, c := range cands {
				if c.kind == "follow_div" {
					div = append(div, c)
				}
			}
			if len(div) > 0 {
				ids = div[d.rnd.Intn(len(div))].cardIDs
			}
		}
		if len(ids) == 0 {
			wantKind := "follow_min"
			if wantWin {
				wantKind = "follow_max"
			}
			bestScore := -1e18
			for _, c := range cands {
				if c.kind != wantKind {
					continue
				}
				if c.score > bestScore {
					bestScore = c.score
					ids = c.cardIDs
				}
			}
		}
	}
	if len(ids) == 0 {
		selected := chooseFollow(st, seat, leadMove.SuitClass, n, leadMove.Blocks, wantWin)
		if len(selected) != n {
			selected = chooseFollow(st, seat, leadMove.SuitClass, n, leadMove.Blocks, false)
		}
		if len(selected) != n {
			return "", nil, false
		}
		ids = getIDs(selected)
	}
	p := game.PlayCardsPayload{CardIDs: ids}
	b, _ := json.Marshal(p)
	return string(game.EvPlayCards), b, true
}

func keepScore(c rules.Card, t rules.Trump) int {
	if rules.IsBigJoker(c) || rules.IsSmallJoker(c) {
		return 1000
	}
	s := 0
	if c.SuitClass == rules.SCTrump {
		s += 200
	}
	if c.Rank == t.LevelRank {
		s += 160
	}
	switch c.Rank {
	case rules.R5:
		s += 60
	case rules.R10, rules.RK:
		s += 80
	}
	s += c.Rank.BaseValue()
	return s
}

func chooseLeadSingle(hand []rules.Card) rules.Card {
	groups := map[rules.SuitClass][]rules.Card{}
	for _, c := range hand {
		if c.SuitClass == rules.SCUnknown || c.SuitClass == rules.SCMix {
			continue
		}
		groups[c.SuitClass] = append(groups[c.SuitClass], c)
	}
	type pick struct {
		c    rules.Card
		size int
	}
	best := pick{c: hand[len(hand)-1], size: 1000}
	for sc, g := range groups {
		if sc == rules.SCTrump {
			continue
		}
		if len(g) == 0 {
			continue
		}
		c := g[len(g)-1]
		if len(g) < best.size {
			best = pick{c: c, size: len(g)}
			continue
		}
		if len(g) == best.size && keepScore(c, rules.Trump{}) < keepScore(best.c, rules.Trump{}) {
			best = pick{c: c, size: len(g)}
		}
	}
	return best.c
}

func shouldTryWin(st game.GameState, seat int, need int) bool {
	callerTeam := st.Seats[st.CallerSeat].Team
	myTeam := st.Seats[seat].Team
	defTeam := 1 - callerTeam

	pts := 0
	for i := 0; i < 4; i++ {
		if mv := st.Trick.Plays[i]; mv != nil {
			pts += rules.TrickPoints(mv.Cards)
		}
	}
	big := st.Trick.BiggerSeat
	if big < 0 {
		big = st.Trick.LeaderSeat
	}
	defendersWinning := big >= 0 && st.Seats[big].Team == defTeam

	last := st.Seats[seat].HandCount == need
	if last {
		return myTeam == defTeam || !defendersWinning
	}
	if myTeam == defTeam {
		return pts >= 10 && !defendersWinning
	}
	return pts >= 10 && defendersWinning
}

func chooseFollow(st game.GameState, seat int, leadSC rules.SuitClass, need int, leadBlocks [][]rules.Block, preferHigh bool) []rules.Card {
	hand := st.Seats[seat].Hand
	lead := make([]rules.Card, 0, need)
	rest := make([]rules.Card, 0, len(hand))
	for _, c := range hand {
		if c.SuitClass == leadSC {
			lead = append(lead, c)
		} else {
			rest = append(rest, c)
		}
	}

	if len(lead) <= need {
		out := append([]rules.Card(nil), lead...)
		ex := make(map[int]struct{}, len(out))
		for _, c := range out {
			ex[c.ID] = struct{}{}
		}
		fill := chooseFill(rest, ex, need-len(out), preferHigh)
		out = append(out, fill...)
		return out
	}

	out := buildStrictFollow(lead, st.Trump.Trump, leadSC, leadBlocks, preferHigh)
	if len(out) != need {
		return nil
	}
	return out
}

func chooseFill(cards []rules.Card, exclude map[int]struct{}, need int, preferHigh bool) []rules.Card {
	if need <= 0 {
		return nil
	}
	out := make([]rules.Card, 0, need)
	if preferHigh {
		for i := 0; i < len(cards) && len(out) < need; i++ {
			c := cards[i]
			if _, ok := exclude[c.ID]; ok {
				continue
			}
			out = append(out, c)
			exclude[c.ID] = struct{}{}
		}
		return out
	}
	for i := len(cards) - 1; i >= 0 && len(out) < need; i-- {
		c := cards[i]
		if _, ok := exclude[c.ID]; ok {
			continue
		}
		out = append(out, c)
		exclude[c.ID] = struct{}{}
	}
	return out
}

func buildStrictFollow(leadHand []rules.Card, trump rules.Trump, leadSC rules.SuitClass, leadBlocks [][]rules.Block, preferHigh bool) []rules.Card {
	need := 0
	for _, g := range leadBlocks {
		for _, b := range g {
			if len(b.Cards) > 0 {
				need += len(b.Cards)
				continue
			}
			switch b.Type {
			case rules.BlockSingle:
				need += 1
			case rules.BlockPair:
				need += 2
			case rules.BlockTractor:
				need += 2 * b.TractorLen
			}
		}
	}
	if need <= 0 {
		return nil
	}

	remain := append([]rules.Card(nil), leadHand...)
	out := make([]rules.Card, 0, need)
	rm := func(ids []int) {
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

	add := func(cards []rules.Card) {
		for _, c := range cards {
			out = append(out, c)
		}
		ids := make([]int, 0, len(cards))
		for _, c := range cards {
			ids = append(ids, c.ID)
		}
		rm(ids)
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
		b := blocks[0]
		if !preferHigh {
			b = blocks[len(blocks)-1]
		}
		return b.Cards
	}

	pickTractor := func(l int) []rules.Card {
		blocks, err := rules.FindBlocksInHand(remain, trump, leadSC, rules.BlockTractor, l)
		if err != nil || len(blocks) == 0 {
			return nil
		}
		b := blocks[0]
		if !preferHigh {
			b = blocks[len(blocks)-1]
		}
		return b.Cards
	}

	for _, g := range leadBlocks {
		for _, b := range g {
			switch b.Type {
			case rules.BlockSingle:
				cs := pickSingles(1)
				if cs == nil {
					return nil
				}
				add(cs)
			case rules.BlockPair:
				cs := pickPair()
				if cs == nil {
					cs = pickSingles(2)
				}
				if cs == nil || len(cs) != 2 {
					return nil
				}
				add(cs)
			case rules.BlockTractor:
				l := b.TractorLen
				cs := pickTractor(l)
				if cs == nil {
					want := 2 * l
					acc := make([]rules.Card, 0, want)
					for len(acc)+2 <= want {
						p := pickPair()
						if p == nil {
							break
						}
						acc = append(acc, p...)
						rm([]int{p[0].ID, p[1].ID})
					}
					if len(acc) < want {
						fill := pickSingles(want - len(acc))
						if fill == nil {
							return nil
						}
						acc = append(acc, fill...)
					}
					add(acc)
					continue
				}
				if len(cs) != 2*l {
					return nil
				}
				add(cs)
			default:
				return nil
			}
		}
	}
	if len(out) != need {
		return nil
	}
	return out
}
