package bot

import (
	"encoding/json"
	"fmt"
	"testing"

	"upgrade-lan/internal/game"
	"upgrade-lan/internal/game/rules"
)

func makeTestHand() []rules.Card {
	suits := []rules.Suit{rules.Heart, rules.Spade, rules.Diamond, rules.Club}
	ranks := []rules.Rank{rules.RA, rules.RK, rules.RQ, rules.RJ, rules.R10, rules.R9, rules.R8,
		rules.R7, rules.R6, rules.R5, rules.R4, rules.R3, rules.R2}
	id := 0
	cards := make([]rules.Card, 0, 25)
	for _, s := range suits {
		for _, r := range ranks {
			cards = append(cards, rules.Card{
				ID: id, Suit: s, Rank: r,
				SuitClass: rules.SuitClass(string(s)),
			})
			id++
			if len(cards) >= 25 {
				return cards
			}
		}
	}
	return cards
}

func newTestState() game.GameState {
	st := game.GameState{RoomID: "test", Phase: game.PhaseCallTrump, WinnerTeam: -1}
	for i := 0; i < 4; i++ {
		st.Seats[i] = game.SeatState{
			UID:  fmt.Sprintf("p%d", i),
			Team: game.TeamOfSeat(i),
		}
	}
	st.Teams[0].LevelRank = rules.R2
	st.Teams[1].LevelRank = rules.R2
	return st
}

func setHand(st *game.GameState, seat int, cards []rules.Card) {
	for i := range cards {
		cards[i].SuitClass = rules.ComputeSuitClass(cards[i], st.Trump.Trump)
	}
	st.Seats[seat].Hand = cards
	st.Seats[seat].HandCount = len(cards)
}

// ===== decideCallTrump =====

func TestDecideCallTrump_HasLevelCard(t *testing.T) {
	d := NewDecider(42)
	st := newTestState()
	st.Teams[0].LevelRank = rules.R5
	// seat 0, team 0, level = R5
	hand := []rules.Card{
		{ID: 100, Suit: rules.Heart, Rank: rules.R5, SuitClass: rules.SCH},
		{ID: 101, Suit: rules.Spade, Rank: rules.R3, SuitClass: rules.SCS},
	}
	setHand(&st, 0, hand)

	typ, raw, ok := d.decideCallTrump(st, 0)
	if !ok {
		t.Fatal("expected ok")
	}
	if typ != string(game.EvCallTrump) {
		t.Fatalf("expected EvCallTrump, got %s", typ)
	}
	var p game.CallTrumpPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	if p.CardID != 100 {
		t.Errorf("expected cardID 100, got %d", p.CardID)
	}
}

func TestDecideCallTrump_NoLevelCard(t *testing.T) {
	d := NewDecider(42)
	st := newTestState()
	st.Teams[0].LevelRank = rules.RA
	hand := []rules.Card{
		{ID: 100, Suit: rules.Heart, Rank: rules.R5, SuitClass: rules.SCH},
		{ID: 101, Suit: rules.Spade, Rank: rules.R3, SuitClass: rules.SCS},
	}
	setHand(&st, 0, hand)

	typ, _, ok := d.decideCallTrump(st, 0)
	if !ok {
		t.Fatal("expected ok")
	}
	if typ != string(game.EvCallPass) {
		t.Fatalf("expected EvCallPass, got %s", typ)
	}
}

// ===== decideTrumpFight =====

func TestDecideTrumpFight_SelfProtect(t *testing.T) {
	d := NewDecider(42)
	st := newTestState()
	st.Phase = game.PhaseTrumpFight
	st.Trump.HasTrumpSuit = true
	st.Trump.Suit = rules.Heart
	st.Trump.LevelRank = rules.R2
	st.Trump.DealerSeat = 0
	st.Teams[0].LevelRank = rules.R2

	// 庄家 seat 0，有同花色级牌可自保
	hand := []rules.Card{
		{ID: 10, Suit: rules.Heart, Rank: rules.R2},
		{ID: 11, Suit: rules.Heart, Rank: rules.RA},
	}
	setHand(&st, 0, hand)

	typ, raw, ok := d.decideTrumpFight(st, 0)
	if !ok {
		t.Fatal("expected ok")
	}
	if typ != string(game.EvSelfProtect) {
		t.Fatalf("expected EvSelfProtect, got %s", typ)
	}
	var p game.SelfProtectPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	if p.CardID != 10 {
		t.Errorf("expected cardID 10, got %d", p.CardID)
	}
}

func TestDecideTrumpFight_AlreadySelfProtected(t *testing.T) {
	d := NewDecider(42)
	st := newTestState()
	st.Phase = game.PhaseTrumpFight
	st.Trump.HasTrumpSuit = true
	st.Trump.Suit = rules.Heart
	st.Trump.LevelRank = rules.R2
	st.Trump.DealerSeat = 0
	st.Trump.SelfProtected = true
	st.Teams[0].LevelRank = rules.R2

	// 庄家已自保 → 不应再自保，应 pass
	hand := []rules.Card{
		{ID: 10, Suit: rules.Heart, Rank: rules.R2},
		{ID: 11, Suit: rules.Heart, Rank: rules.RA},
	}
	setHand(&st, 0, hand)

	typ, _, ok := d.decideTrumpFight(st, 0)
	if !ok {
		t.Fatal("expected ok")
	}
	if typ != string(game.EvFightPass) {
		t.Errorf("expected EvFightPass after self-protect, got %s", typ)
	}
}

func TestDecideTrumpFight_LevelPair(t *testing.T) {
	d := NewDecider(42)
	st := newTestState()
	st.Phase = game.PhaseTrumpFight
	st.Trump.HasTrumpSuit = true
	st.Trump.Suit = rules.Heart
	st.Trump.LevelRank = rules.R3
	st.Trump.DealerSeat = 0
	st.Seats[0].Team = 0
	st.Seats[3].Team = 1 // 不同队
	st.Teams[1].LevelRank = rules.R2

	// 对手 seat 3，有同花色一对级牌 + 3张同花色副牌
	hand := []rules.Card{
		{ID: 20, Suit: rules.Spade, Rank: rules.R2},
		{ID: 21, Suit: rules.Spade, Rank: rules.R2},
		{ID: 22, Suit: rules.Spade, Rank: rules.R4},
		{ID: 23, Suit: rules.Spade, Rank: rules.R5},
		{ID: 24, Suit: rules.Spade, Rank: rules.R6},
	}
	setHand(&st, 3, hand)

	typ, raw, ok := d.decideTrumpFight(st, 3)
	if !ok {
		t.Fatal("expected ok")
	}
	if typ != string(game.EvFightTrump) {
		t.Fatalf("expected EvFightTrump, got %s", typ)
	}
	var p game.FightTrumpPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	if len(p.CardIDs) != 2 {
		t.Fatalf("expected 2 cards, got %d", len(p.CardIDs))
	}
}

func TestDecideTrumpFight_NotWorthFighting(t *testing.T) {
	d := NewDecider(42)
	st := newTestState()
	st.Phase = game.PhaseTrumpFight
	st.Trump.HasTrumpSuit = true
	st.Trump.Suit = rules.Heart
	st.Trump.LevelRank = rules.R3
	st.Trump.DealerSeat = 0
	st.Seats[0].Team = 0
	st.Seats[3].Team = 1
	st.Teams[1].LevelRank = rules.R2

	// 只有一对级牌，没有同花色副牌 → 不值得反
	hand := []rules.Card{
		{ID: 20, Suit: rules.Spade, Rank: rules.R2},
		{ID: 21, Suit: rules.Spade, Rank: rules.R2},
	}
	setHand(&st, 3, hand)

	typ, _, ok := d.decideTrumpFight(st, 3)
	if !ok {
		t.Fatal("expected ok")
	}
	if typ != string(game.EvFightPass) {
		t.Errorf("not worth fighting, expected EvFightPass, got %s", typ)
	}
}

func TestDecideTrumpFight_TeammateCannotFight(t *testing.T) {
	d := NewDecider(42)
	st := newTestState()
	st.Phase = game.PhaseTrumpFight
	st.Trump.HasTrumpSuit = true
	st.Trump.Suit = rules.Heart
	st.Trump.LevelRank = rules.R2
	st.Trump.DealerSeat = 0
	st.Seats[0].Team = 0
	st.Seats[2].Team = 0 // 队友
	st.Teams[0].LevelRank = rules.R2

	// 队友 seat 2，有级牌但不应反
	hand := []rules.Card{
		{ID: 20, Suit: rules.Spade, Rank: rules.R2},
		{ID: 21, Suit: rules.Spade, Rank: rules.R2},
	}
	setHand(&st, 2, hand)

	typ, _, ok := d.decideTrumpFight(st, 2)
	if !ok {
		t.Fatal("expected ok")
	}
	if typ != string(game.EvFightPass) {
		t.Errorf("teammate should pass, got %s", typ)
	}
}

func TestDecideTrumpFight_PassWhenNoCards(t *testing.T) {
	d := NewDecider(42)
	st := newTestState()
	st.Phase = game.PhaseTrumpFight
	st.Trump.HasTrumpSuit = true
	st.Trump.Suit = rules.Heart
	st.Trump.LevelRank = rules.R2
	st.Trump.DealerSeat = 0
	st.Seats[0].Team = 0
	st.Seats[3].Team = 1
	st.Teams[1].LevelRank = rules.R5

	// 对手没有任何可反的牌
	hand := []rules.Card{
		{ID: 30, Suit: rules.Heart, Rank: rules.RA},
		{ID: 31, Suit: rules.Spade, Rank: rules.R4},
	}
	setHand(&st, 3, hand)

	typ, _, ok := d.decideTrumpFight(st, 3)
	if !ok {
		t.Fatal("expected ok")
	}
	if typ != string(game.EvFightPass) {
		t.Errorf("expected EvFightPass, got %s", typ)
	}
}

// ===== keepScore =====

func TestKeepScore_JokersHigh(t *testing.T) {
	trump := rules.Trump{}
	bj := rules.Card{ID: 1, Suit: rules.BigJoker, Rank: rules.RBJ, SuitClass: rules.SCTrump}
	sj := rules.Card{ID: 2, Suit: rules.SmallJoker, Rank: rules.RSJ, SuitClass: rules.SCTrump}
	if keepScore(bj, trump) != 1000 {
		t.Errorf("big joker should score 1000")
	}
	if keepScore(sj, trump) != 1000 {
		t.Errorf("small joker should score 1000")
	}
}

func TestKeepScore_ScoreCardsRank(t *testing.T) {
	trump := rules.Trump{}
	r5 := rules.Card{ID: 3, Suit: rules.Heart, Rank: rules.R5, SuitClass: rules.SCH}
	r10 := rules.Card{ID: 4, Suit: rules.Spade, Rank: rules.R10, SuitClass: rules.SCS}
	rk := rules.Card{ID: 5, Suit: rules.Club, Rank: rules.RK, SuitClass: rules.SCC}

	// R5 scores 60 (score) + 5 (base value) = 65
	// R10 scores 80 (score) + 10 (base value) = 90
	// RK scores 80 (score) + 13 (base value) = 93
	// So RK > R10 > R5 for bottom selection
	if keepScore(r5, trump) >= keepScore(r10, trump) {
		t.Error("R10 should score higher than R5")
	}
	if keepScore(r10, trump) >= keepScore(rk, trump) {
		t.Error("RK should score higher than R10")
	}
}

func TestKeepScore_TrumpBonus(t *testing.T) {
	trump := rules.Trump{HasTrumpSuit: true, Suit: rules.Heart, LevelRank: rules.R2}
	trumpCard := rules.Card{ID: 6, Suit: rules.Heart, Rank: rules.R4, SuitClass: rules.SCTrump}
	sideCard := rules.Card{ID: 7, Suit: rules.Spade, Rank: rules.R4, SuitClass: rules.SCS}

	if keepScore(trumpCard, trump) <= keepScore(sideCard, trump) {
		t.Error("trump card should score higher than side suit card")
	}
}

// ===== RoundSettle =====

func TestDecideRoundSettle_NextStarter(t *testing.T) {
	d := NewDecider(42)
	st := newTestState()
	st.Phase = game.PhaseRoundSettle
	st.NextStarterSeat = 0

	typ, _, ok := d.Decide(st, 0)
	if !ok {
		t.Fatal("expected ok")
	}
	if typ != string(game.EvStartNextRound) {
		t.Errorf("expected EvStartNextRound, got %s", typ)
	}
}

func TestDecideRoundSettle_NotNextStarter(t *testing.T) {
	d := NewDecider(42)
	st := newTestState()
	st.Phase = game.PhaseRoundSettle
	st.NextStarterSeat = 0

	_, _, ok := d.Decide(st, 1)
	if ok {
		t.Error("seat 1 is not next starter, should not decide")
	}
}

// ===== Race mode call trump =====

func TestDecideCallTrump_RaceMode(t *testing.T) {
	d := NewDecider(42)
	st := newTestState()
	st.Phase = game.PhaseCallTrump
	st.CallMode = game.CallModeRace
	st.Teams[0].LevelRank = rules.R2
	hand := []rules.Card{
		{ID: 10, Suit: rules.Spade, Rank: rules.R2},
	}
	setHand(&st, 2, hand)

	// seat 2 has level card, should call in race mode
	typ, raw, ok := d.Decide(st, 2)
	if !ok {
		t.Fatal("expected ok in race mode")
	}
	if typ != string(game.EvCallTrump) {
		t.Fatalf("expected EvCallTrump, got %s", typ)
	}
	var p game.CallTrumpPayload
	json.Unmarshal(raw, &p)
	if p.CardID != 10 {
		t.Errorf("expected cardID 10, got %d", p.CardID)
	}
}

// ===== chooseLeadSingle =====

func TestChooseLeadSingle_PrefersSideSuit(t *testing.T) {
	// 手牌按 suitClass 分组后已排序
	cards := []rules.Card{
		{ID: 1, Suit: rules.Heart, Rank: rules.R3, SuitClass: rules.SCTrump},
		{ID: 2, Suit: rules.Heart, Rank: rules.R4, SuitClass: rules.SCTrump},
		{ID: 3, Suit: rules.Spade, Rank: rules.RA, SuitClass: rules.SCS},
		{ID: 4, Suit: rules.Spade, Rank: rules.RK, SuitClass: rules.SCS},
		{ID: 5, Suit: rules.Club, Rank: rules.R2, SuitClass: rules.SCC},
	}
	c := chooseLeadSingle(cards)
	if c.SuitClass == rules.SCTrump {
		t.Error("should prefer side suit over trump for lead single")
	}
	// 应选最少张数的副牌花色中分值最低的，Club 只有1张，应选它
	if c.ID != 5 {
		t.Errorf("expected ID 5 (single club), got %d", c.ID)
	}
}

// ===== shouldTryWin =====

func TestShouldTryWin_DefenderLastTrick(t *testing.T) {
	st := newTestState()
	st.Phase = game.PhasePlayTrick
	st.Trump.DealerSeat = 0
	st.Seats[0].Team = 0
	st.Seats[1].Team = 1 // defender team
	st.Trick.LeaderSeat = 0
	st.Trick.BiggerSeat = 0 // caller is winning

	// defender's last card → should try to win
	st.Seats[1].HandCount = 1
	if !shouldTryWin(st, 1, 1) {
		t.Error("defender should try to win last trick")
	}
}

func TestShouldTryWin_CallerDefending(t *testing.T) {
	st := newTestState()
	st.Phase = game.PhasePlayTrick
	st.Trump.DealerSeat = 0
	st.Seats[0].Team = 0 // caller team
	st.Trick.LeaderSeat = 1
	st.Trick.BiggerSeat = 1 // defender is winning
	st.Seats[0].HandCount = 3

	// trick already has 10+ points and defender is winning → caller should try harder
	// but caller can only follow, not change winning
	if shouldTryWin(st, 0, 1) {
		t.Error("caller should not try to win when no points are in play yet")
	}
}
