package game

import (
	"fmt"
	"testing"
	"upgrade-lan/internal/game/rules"
)

// helper: 创建一个 lobby 状态的 GameState（4人已坐+ready）
func newTestLobbyState() GameState {
	st := GameState{
		Phase:      PhaseLobby,
		WinnerTeam: -1,
	}
	for i := 0; i < 4; i++ {
		st.Seats[i] = SeatState{
			UID:    fmt.Sprintf("p%d", i),
			Ready:  true,
			Online: true,
			Team:   TeamOfSeat(i),
		}
	}
	st.Teams[0].LevelRank = rules.R2
	st.Teams[1].LevelRank = rules.R2
	return st
}

func TestLobbySitAndReady(t *testing.T) {
	st := GameState{
		Phase:      PhaseLobby,
		WinnerTeam: -1,
	}
	for i := 0; i < 4; i++ {
		st.Seats[i].Team = TeamOfSeat(i)
	}
	st.Teams[0].LevelRank = rules.R2
	st.Teams[1].LevelRank = rules.R2

	// 玩家0坐0号位
	res, err := Reduce(st, "p0", EvSit, SitPayload{Seat: 0})
	if err != nil {
		t.Fatalf("EvSit failed: %v", err)
	}
	if !res.Changed {
		t.Error("EvSit should change state")
	}
	if res.State.Seats[0].UID != "p0" {
		t.Error("seat 0 should be p0")
	}

	// 重复坐
	res2, err := Reduce(res.State, "p0", EvSit, SitPayload{Seat: 0})
	if err != nil {
		t.Fatalf("re-sit same seat should not error: %v", err)
	}
	if res2.State.Seats[0].UID != "p0" {
		t.Error("seat 0 should still be p0")
	}

	// 座位已被占
	_, err = Reduce(res.State, "p1", EvSit, SitPayload{Seat: 0})
	if err == nil {
		t.Error("should error when seat is taken")
	}
}

func TestLobbyAutoStart(t *testing.T) {
	st := newTestLobbyState()

	// 4人已ready，手动 start 应该进入 dealing -> call_trump
	res, err := Reduce(st, "p0", EvStart, nil)
	if err != nil {
		t.Fatalf("EvStart failed: %v", err)
	}
	if res.State.Phase != PhaseCallTrump {
		t.Errorf("after start, phase = %s, want call_trump", res.State.Phase)
	}
}

func TestLobbyNotAllReady(t *testing.T) {
	st := newTestLobbyState()
	st.Seats[2].Ready = false

	_, err := Reduce(st, "p0", EvStart, nil)
	if err == nil {
		t.Error("should error when not all ready")
	}
}

func TestGameOverDetection(t *testing.T) {
	// 构造一个处于 round_settle 之前的状态，使得某队升级到 RA
	st := GameState{
		Phase:      PhasePlayTrick,
		CallerSeat: 0,
		RoundIndex: 10,
		WinnerTeam: -1,
		CallMode:   CallModeOrdered,
	}
	for i := 0; i < 4; i++ {
		st.Seats[i] = SeatState{
			UID:    fmt.Sprintf("p%d", i),
			Online: true,
			Team:   TeamOfSeat(i),
		}
	}
	// team 0 已经是 RQ，光头坐家+3，RQ+3 = RA
	st.Teams[0].LevelRank = rules.RQ
	st.Teams[1].LevelRank = rules.R2
	st.Trump = TrumpState{
		Trump: rules.Trump{
			HasTrumpSuit: false,
			LevelRank:    rules.RQ,
		},
		CallerSeat: -1,
	}
	// 模拟光头（打家 0 分，坐家 +3）
	st.Points = 0

	// 直接调用 settleRoundEnd
	notice := settleRoundEnd(&st)
	if st.Phase != PhaseGameOver {
		t.Errorf("after settleRoundEnd with 光头 (RQ+3=RA), phase = %s, want game_over", st.Phase)
	}
	if st.WinnerTeam != 0 {
		t.Errorf("winnerTeam = %d, want 0", st.WinnerTeam)
	}
	if notice == "" {
		t.Error("notice should not be empty")
	}
}

func TestGameOverNotTriggered(t *testing.T) {
	// team 0 是 R2，升级1到 R3，不应触发 game_over
	st := GameState{
		Phase:      PhasePlayTrick,
		CallerSeat: 0,
		WinnerTeam: -1,
		CallMode:   CallModeOrdered,
	}
	for i := 0; i < 4; i++ {
		st.Seats[i] = SeatState{
			UID:    fmt.Sprintf("p%d", i),
			Online: true,
			Team:   TeamOfSeat(i),
		}
	}
	st.Teams[0].LevelRank = rules.R2
	st.Teams[1].LevelRank = rules.R2
	st.Trump = TrumpState{
		Trump: rules.Trump{
			HasTrumpSuit: false,
			LevelRank:    rules.R2,
		},
		CallerSeat: -1,
	}
	st.Points = 40 // 过小关，坐家 +1

	settleRoundEnd(&st)
	if st.Phase == PhaseGameOver {
		t.Error("should NOT be game_over when team rank is R3")
	}
	if st.WinnerTeam != -1 {
		t.Errorf("winnerTeam = %d, want -1", st.WinnerTeam)
	}
}

func TestUsedForTrumpIDs(t *testing.T) {
	// 验证 UsedForTrumpIDs 去重逻辑
	st := GameState{
		UsedForTrumpIDs: []int{10, 20},
	}

	if !isUsedForTrump(&st, 10) {
		t.Error("card 10 should be marked as used")
	}
	if !isUsedForTrump(&st, 20) {
		t.Error("card 20 should be marked as used")
	}
	if isUsedForTrump(&st, 30) {
		t.Error("card 30 should NOT be marked as used")
	}
}

// ============================
// 集成测试：从发牌到出牌到结算的完整流程
// ============================

// newTestPlayTrickState 创建一个处于出牌阶段的状态
// trump=♠, level=2, 4人各有一些手牌
func newTestPlayTrickState() GameState {
	trump := rules.Trump{HasTrumpSuit: true, Suit: rules.Spade, LevelRank: rules.R2}
	st := GameState{
		Phase:       PhasePlayTrick,
		CallerSeat:  0,
		RoundIndex:  0,
		WinnerTeam:  -1,
		CallMode:    CallModeOrdered,
		Trump:       TrumpState{Trump: trump, SelfProtected: true, CallerSeat: 0},
		BottomOwnerSeat: 0,
	}
	for i := 0; i < 4; i++ {
		st.Seats[i] = SeatState{
			UID:    fmt.Sprintf("p%d", i),
			Online: true,
			Team:   TeamOfSeat(i),
		}
	}
	st.Teams[0].LevelRank = rules.R2
	st.Teams[1].LevelRank = rules.R2
	st.Trick = TrickState{
		LeaderSeat: 0,
		TurnSeat:   0,
		BiggerSeat: -1,
	}

	// 构造手牌：简化为每家3张红桃+主牌
	// seat0: 红桃AKQ + ♠A (主牌)
	st.Seats[0].Hand = []rules.Card{
		{ID: 0, Suit: rules.Heart, Rank: rules.RA, SuitClass: rules.SCH},
		{ID: 1, Suit: rules.Heart, Rank: rules.RK, SuitClass: rules.SCH},
		{ID: 2, Suit: rules.Heart, Rank: rules.RQ, SuitClass: rules.SCH},
		{ID: 13, Suit: rules.Spade, Rank: rules.RA, SuitClass: rules.SCTrump},
	}
	st.Seats[0].HandCount = 4

	// seat1: 红桃JJJ + 小王 (主牌)
	st.Seats[1].Hand = []rules.Card{
		{ID: 3, Suit: rules.Heart, Rank: rules.RJ, SuitClass: rules.SCH},
		{ID: 57, Suit: rules.Heart, Rank: rules.RJ, SuitClass: rules.SCH},
		{ID: 4, Suit: rules.Heart, Rank: rules.R10, SuitClass: rules.SCH},
		{ID: 102, Suit: rules.SmallJoker, Rank: rules.RSJ, SuitClass: rules.SCTrump},
	}
	st.Seats[1].HandCount = 4

	// seat2: 红桃998 + ♠K (主牌)
	st.Seats[2].Hand = []rules.Card{
		{ID: 5, Suit: rules.Heart, Rank: rules.R9, SuitClass: rules.SCH},
		{ID: 59, Suit: rules.Heart, Rank: rules.R9, SuitClass: rules.SCH},
		{ID: 6, Suit: rules.Heart, Rank: rules.R8, SuitClass: rules.SCH},
		{ID: 14, Suit: rules.Spade, Rank: rules.RK, SuitClass: rules.SCTrump},
	}
	st.Seats[2].HandCount = 4

	// seat3: 红桃777 + ♠Q (主牌)
	st.Seats[3].Hand = []rules.Card{
		{ID: 7, Suit: rules.Heart, Rank: rules.R7, SuitClass: rules.SCH},
		{ID: 61, Suit: rules.Heart, Rank: rules.R7, SuitClass: rules.SCH},
		{ID: 8, Suit: rules.Heart, Rank: rules.R6, SuitClass: rules.SCH},
		{ID: 15, Suit: rules.Spade, Rank: rules.RQ, SuitClass: rules.SCTrump},
	}
	st.Seats[3].HandCount = 4

	// 底牌
	st.Bottom = []rules.Card{
		{ID: 100, Suit: rules.Heart, Rank: rules.R5, SuitClass: rules.SCH},
	}
	st.BottomCount = 1
	st.BottomOwnerSeat = 0

	return st
}

// TestIntegration_SingleTrick 一墩出牌完整流程
func TestIntegration_SingleTrick(t *testing.T) {
	st := newTestPlayTrickState()

	// 1) seat0 先手出红桃A（单张）
	res, err := Reduce(st, "p0", EvPlayCards, PlayCardsPayload{CardIDs: []int{0}})
	if err != nil {
		t.Fatalf("seat0 lead play failed: %v", err)
	}
	st = res.State
	if st.Trick.Plays[0] == nil {
		t.Error("seat0 should have played")
	}
	if st.Trick.TurnSeat != 1 {
		t.Errorf("turn should be seat1, got %d", st.Trick.TurnSeat)
	}

	// 2) seat1 跟红桃J
	res, err = Reduce(st, "p1", EvPlayCards, PlayCardsPayload{CardIDs: []int{3}})
	if err != nil {
		t.Fatalf("seat1 follow play failed: %v", err)
	}
	st = res.State
	if st.Trick.TurnSeat != 2 {
		t.Errorf("turn should be seat2, got %d", st.Trick.TurnSeat)
	}

	// 3) seat2 跟红桃9
	res, err = Reduce(st, "p2", EvPlayCards, PlayCardsPayload{CardIDs: []int{5}})
	if err != nil {
		t.Fatalf("seat2 follow play failed: %v", err)
	}
	st = res.State
	if st.Trick.TurnSeat != 3 {
		t.Errorf("turn should be seat3, got %d", st.Trick.TurnSeat)
	}

	// 4) seat3 跟红桃7
	res, err = Reduce(st, "p3", EvPlayCards, PlayCardsPayload{CardIDs: []int{7}})
	if err != nil {
		t.Fatalf("seat3 follow play failed: %v", err)
	}
	st = res.State

	// 本墩结束，seat0的红桃A最大，seat0赢
	if !st.Trick.Resolved {
		t.Error("trick should be resolved after all 4 players play")
	}
	if st.Trick.WinnerSeat != 0 {
		t.Errorf("winner should be seat0 (A最大), got seat%d", st.Trick.WinnerSeat)
	}
}

// TestIntegration_TrumpBeatsSide 主牌压副牌
func TestIntegration_TrumpBeatsSide(t *testing.T) {
	trump := rules.Trump{HasTrumpSuit: true, Suit: rules.Spade, LevelRank: rules.R2}
	st := GameState{
		Phase:       PhasePlayTrick,
		CallerSeat:  0,
		WinnerTeam:  -1,
		Trump:       TrumpState{Trump: trump, SelfProtected: true, CallerSeat: 0},
		BottomOwnerSeat: 0,
	}
	for i := 0; i < 4; i++ {
		st.Seats[i] = SeatState{
			UID:    fmt.Sprintf("p%d", i),
			Online: true,
			Team:   TeamOfSeat(i),
		}
	}
	st.Teams[0].LevelRank = rules.R2
	st.Teams[1].LevelRank = rules.R2
	st.Trick = TrickState{LeaderSeat: 0, TurnSeat: 0, BiggerSeat: -1}

	// seat0 有红桃A
	st.Seats[0].Hand = []rules.Card{
		{ID: 0, Suit: rules.Heart, Rank: rules.RA, SuitClass: rules.SCH},
		{ID: 100, Suit: rules.Spade, Rank: rules.RK, SuitClass: rules.SCTrump},
	}
	st.Seats[0].HandCount = 2

	// seat1 没有红桃，只有主牌小王
	st.Seats[1].Hand = []rules.Card{
		{ID: 102, Suit: rules.SmallJoker, Rank: rules.RSJ, SuitClass: rules.SCTrump},
		{ID: 200, Suit: rules.Spade, Rank: rules.RA, SuitClass: rules.SCTrump},
	}
	st.Seats[1].HandCount = 2

	// seat2 有红桃9
	st.Seats[2].Hand = []rules.Card{
		{ID: 5, Suit: rules.Heart, Rank: rules.R9, SuitClass: rules.SCH},
		{ID: 300, Suit: rules.Spade, Rank: rules.RA, SuitClass: rules.SCTrump},
	}
	st.Seats[2].HandCount = 2

	// seat3 有红桃7
	st.Seats[3].Hand = []rules.Card{
		{ID: 7, Suit: rules.Heart, Rank: rules.R7, SuitClass: rules.SCH},
		{ID: 400, Suit: rules.Spade, Rank: rules.RA, SuitClass: rules.SCTrump},
	}
	st.Seats[3].HandCount = 2

	st.Bottom = []rules.Card{{ID: 999, Suit: rules.Heart, Rank: rules.R5, SuitClass: rules.SCH}}
	st.BottomCount = 1
	st.BottomOwnerSeat = 0

	// seat0 先手出红桃A
	res, _ := Reduce(st, "p0", EvPlayCards, PlayCardsPayload{CardIDs: []int{0}})
	st = res.State

	// seat1 没有红桃，出小王杀牌
	res, err := Reduce(st, "p1", EvPlayCards, PlayCardsPayload{CardIDs: []int{102}})
	if err != nil {
		t.Fatalf("seat1 play small joker failed: %v", err)
	}
	st = res.State

	// seat2 跟红桃9
	res, _ = Reduce(st, "p2", EvPlayCards, PlayCardsPayload{CardIDs: []int{5}})
	st = res.State

	// seat3 跟红桃7
	res, _ = Reduce(st, "p3", EvPlayCards, PlayCardsPayload{CardIDs: []int{7}})
	st = res.State

	// 小王（主牌）最大，seat1赢
	if st.Trick.WinnerSeat != 1 {
		t.Errorf("winner should be seat1 (小王主牌最大), got seat%d", st.Trick.WinnerSeat)
	}
}

// TestIntegration_HideCheck 藏牌校验
func TestIntegration_HideCheck(t *testing.T) {
	st := newTestPlayTrickState()

	// seat0 先手出红桃A
	res, _ := Reduce(st, "p0", EvPlayCards, PlayCardsPayload{CardIDs: []int{0}})
	st = res.State

	// seat1 手中有红桃J和红桃10，但试图出小王（藏牌红桃）→ 应该失败
	// seat1有4张手牌：红桃J(3), 红桃J(57), 红桃10(4), 小王(102)
	// 先手出1张红桃，seat1有3张红桃，>1，必须出红桃
	_, err := Reduce(st, "p1", EvPlayCards, PlayCardsPayload{CardIDs: []int{102}})
	if err == nil {
		t.Error("should fail: seat1 hiding Heart cards by playing trump")
	}
}

// TestIntegration_PairPlay 对子出牌和比较
func TestIntegration_PairPlay(t *testing.T) {
	st := newTestPlayTrickState()

	// seat0 先手出红桃KK（ID 1不是对子，需要用跨副牌配对）
	// seat0手牌: HeartA(0), HeartK(1), HeartQ(2), SpadeA(13)
	// 没有对子，所以出单张Q
	res, err := Reduce(st, "p0", EvPlayCards, PlayCardsPayload{CardIDs: []int{2}})
	if err != nil {
		t.Fatalf("seat0 play Q failed: %v", err)
	}
	st = res.State

	// seat2 有红桃99对子，但先手出的是单张，只需出1张
	res, err = Reduce(st, "p1", EvPlayCards, PlayCardsPayload{CardIDs: []int{3}})
	if err != nil {
		t.Fatalf("seat1 follow failed: %v", err)
	}
	st = res.State

	res, err = Reduce(st, "p2", EvPlayCards, PlayCardsPayload{CardIDs: []int{5}})
	if err != nil {
		t.Fatalf("seat2 follow failed: %v", err)
	}
	st = res.State

	res, err = Reduce(st, "p3", EvPlayCards, PlayCardsPayload{CardIDs: []int{7}})
	if err != nil {
		t.Fatalf("seat3 follow failed: %v", err)
	}
	st = res.State

	// Q > J > 9 > 7，seat0赢
	if st.Trick.WinnerSeat != 0 {
		t.Errorf("winner should be seat0, got seat%d", st.Trick.WinnerSeat)
	}
}

// TestIntegration_SettleRound 小局结算
func TestIntegration_SettleRound(t *testing.T) {
	st := GameState{
		Phase:       PhasePlayTrick,
		CallerSeat:  0,
		WinnerTeam:  -1,
		CallMode:    CallModeOrdered,
		BottomOwnerSeat: 0,
	}
	for i := 0; i < 4; i++ {
		st.Seats[i] = SeatState{
			UID:    fmt.Sprintf("p%d", i),
			Online: true,
			Team:   TeamOfSeat(i),
		}
	}
	st.Teams[0].LevelRank = rules.R2
	st.Teams[1].LevelRank = rules.R2
	st.Trump = TrumpState{
		Trump:      rules.Trump{HasTrumpSuit: true, Suit: rules.Spade, LevelRank: rules.R2},
		CallerSeat: 0,
	}

	// 测试各得分段
	tests := []struct {
		name           string
		points         int
		wantLabel      string
		wantCallerDelta int
		wantDefDelta    int
	}{
		{"光头", 0, "光头", 3, 0},
		{"不过小关", 30, "不过小关", 2, 0},
		{"过小关", 50, "过小关", 1, 0},
		{"换坐", 90, "换坐", 0, 0},
		{"过大关", 130, "过大关", 0, 1},
		{"大胜", 170, "大胜", 0, 2},
		{"满分", 200, "满分", 0, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testSt := st
			testSt.Points = tt.points
			outcome := computeRoundOutcome(&testSt)
			if outcome.Label != tt.wantLabel {
				t.Errorf("label = %s, want %s", outcome.Label, tt.wantLabel)
			}
			if outcome.CallerDelta != tt.wantCallerDelta {
				t.Errorf("callerDelta = %d, want %d", outcome.CallerDelta, tt.wantCallerDelta)
			}
			if outcome.DefenderDelta != tt.wantDefDelta {
				t.Errorf("defenderDelta = %d, want %d", outcome.DefenderDelta, tt.wantDefDelta)
			}
		})
	}
}

// ============================
// 甩牌判定测试
// ============================

// newTestThrowState 创建一个用于甩牌判定的测试状态
func newTestThrowState() GameState {
	trump := rules.Trump{HasTrumpSuit: true, Suit: rules.Spade, LevelRank: rules.R2}
	st := GameState{
		Phase:       PhasePlayTrick,
		CallerSeat:  0,
		WinnerTeam:  -1,
		Trump:       TrumpState{Trump: trump, SelfProtected: true, CallerSeat: 0},
		BottomOwnerSeat: 0,
	}
	for i := 0; i < 4; i++ {
		st.Seats[i] = SeatState{
			UID:    fmt.Sprintf("p%d", i),
			Online: true,
			Team:   TeamOfSeat(i),
		}
	}
	st.Teams[0].LevelRank = rules.R2
	st.Teams[1].LevelRank = rules.R2
	st.Trick = TrickState{
		LeaderSeat: 0,
		TurnSeat:   0,
		BiggerSeat: -1,
	}
	return st
}

// TestThrow_Success 甩牌成功：无人能压
func TestThrow_Success(t *testing.T) {
	st := newTestThrowState()

	// seat0 有红桃AKQ，对手都没有红桃
	st.Seats[0].Hand = []rules.Card{
		{ID: 0, Suit: rules.Heart, Rank: rules.RA, SuitClass: rules.SCH},
		{ID: 1, Suit: rules.Heart, Rank: rules.RK, SuitClass: rules.SCH},
		{ID: 2, Suit: rules.Heart, Rank: rules.RQ, SuitClass: rules.SCH},
	}
	st.Seats[0].HandCount = 3

	// 其他玩家没有红桃
	for i := 1; i <= 3; i++ {
		st.Seats[i].Hand = []rules.Card{
			{ID: 100 + i, Suit: rules.Spade, Rank: rules.RA, SuitClass: rules.SCTrump},
			{ID: 200 + i, Suit: rules.Spade, Rank: rules.RK, SuitClass: rules.SCTrump},
			{ID: 300 + i, Suit: rules.Spade, Rank: rules.RQ, SuitClass: rules.SCTrump},
		}
		st.Seats[i].HandCount = 3
	}

	// seat0 甩红桃AKQ
	res, err := Reduce(st, "p0", EvPlayCards, PlayCardsPayload{CardIDs: []int{0, 1, 2}})
	if err != nil {
		t.Fatalf("throw play failed: %v", err)
	}
	// 甩牌应该成功
	if res.State.Trick.Throw != nil && !res.State.Trick.Throw.ThrowOK {
		t.Error("throw should succeed (no opponent has Heart)")
	}
}

// TestThrow_PartialFail 甩牌部分失败：对手能压住部分子结构
// 按规则：甩♣AAQ → 他人有♣K → 只能出♣Q
func TestThrow_PartialFail(t *testing.T) {
	st := newTestThrowState()

	// seat0 有梅花AKQ
	st.Seats[0].Hand = []rules.Card{
		{ID: 0, Suit: rules.Club, Rank: rules.RA, SuitClass: rules.SCC},
		{ID: 54, Suit: rules.Club, Rank: rules.RA, SuitClass: rules.SCC}, // 对A
		{ID: 2, Suit: rules.Club, Rank: rules.RQ, SuitClass: rules.SCC},
	}
	st.Seats[0].HandCount = 3

	// seat1 有梅花K（能压Q但不能压A）
	st.Seats[1].Hand = []rules.Card{
		{ID: 100, Suit: rules.Club, Rank: rules.RK, SuitClass: rules.SCC},
		{ID: 200, Suit: rules.Spade, Rank: rules.RA, SuitClass: rules.SCTrump},
	}
	st.Seats[1].HandCount = 2

	// seat2/3 没有梅花
	st.Seats[2].Hand = []rules.Card{{ID: 201, Suit: rules.Spade, Rank: rules.RA, SuitClass: rules.SCTrump}}
	st.Seats[2].HandCount = 1
	st.Seats[3].Hand = []rules.Card{{ID: 301, Suit: rules.Spade, Rank: rules.RA, SuitClass: rules.SCTrump}}
	st.Seats[3].HandCount = 1

	// seat0 甩♣AAQ
	res, err := Reduce(st, "p0", EvPlayCards, PlayCardsPayload{CardIDs: []int{0, 54, 2}})
	if err != nil {
		t.Fatalf("throw play failed: %v", err)
	}

	// 甩牌应该失败（对手有♣K能压♣Q）
	if res.State.Trick.Throw == nil {
		t.Fatal("throw move should be recorded")
	}
	if res.State.Trick.Throw.ThrowOK {
		t.Error("throw should fail (opponent has ♣K that beats ♣Q)")
	}
	// 裁剪后应该只保留♣AA（对A不被♣K压住），♣Q被裁掉
	// 或者如果对A也被视为可比但A>K所以保留，只有Q被裁
	if len(res.State.Trick.Plays[0].Cards) >= 3 {
		t.Error("throw should be trimmed, not keep all 3 cards")
	}
}

// TestThrow_TractorFail 甩牌含拖拉机，对手有对子能压
// 按规则：甩♣AAQQ4433 → 他人有♣KK → 只能出♣QQ
func TestThrow_TractorFail(t *testing.T) {
	st := newTestThrowState()

	// seat0 有 ♣AA + QQ + 44 + 33 (简化为 AKKQ → 甩单A+对KK+单Q)
	// 先构造一个更简单的场景：甩♣AAQ
	st.Seats[0].Hand = []rules.Card{
		{ID: 0, Suit: rules.Club, Rank: rules.RA, SuitClass: rules.SCC},
		{ID: 1, Suit: rules.Club, Rank: rules.RK, SuitClass: rules.SCC},
		{ID: 55, Suit: rules.Club, Rank: rules.RK, SuitClass: rules.SCC},
		{ID: 3, Suit: rules.Club, Rank: rules.RQ, SuitClass: rules.SCC},
	}
	st.Seats[0].HandCount = 4

	// seat1 有♣A（能压K）
	st.Seats[1].Hand = []rules.Card{
		{ID: 54, Suit: rules.Club, Rank: rules.RA, SuitClass: rules.SCC},
		{ID: 200, Suit: rules.Spade, Rank: rules.RA, SuitClass: rules.SCTrump},
	}
	st.Seats[1].HandCount = 2

	st.Seats[2].Hand = []rules.Card{{ID: 201, Suit: rules.Spade, Rank: rules.RA, SuitClass: rules.SCTrump}}
	st.Seats[2].HandCount = 1
	st.Seats[3].Hand = []rules.Card{{ID: 301, Suit: rules.Spade, Rank: rules.RA, SuitClass: rules.SCTrump}}
	st.Seats[3].HandCount = 1

	// seat0 甩♣AKKQ → 分解为单A+对KK+单Q
	res, err := Reduce(st, "p0", EvPlayCards, PlayCardsPayload{CardIDs: []int{0, 1, 55, 3}})
	if err != nil {
		t.Fatalf("throw play failed: %v", err)
	}

	if res.State.Trick.Throw == nil {
		t.Fatal("throw move should be recorded")
	}
	if res.State.Trick.Throw.ThrowOK {
		t.Error("throw should fail (opponent has ♣A that beats ♣K pair)")
	}
}

// TestFindSmallestBlock 测试辅助函数
func TestFindSmallestBlock(t *testing.T) {
	groups := [][]rules.Block{
		{
			{Type: rules.BlockSingle, RankValue: 14, Cards: []rules.Card{{ID: 1}}},
			{Type: rules.BlockSingle, RankValue: 12, Cards: []rules.Card{{ID: 2}}},
		},
		{
			{Type: rules.BlockPair, RankValue: 13, Cards: []rules.Card{{ID: 3}, {ID: 4}}},
		},
	}

	smallest := findSmallestBlock(groups)
	if smallest.RankValue != 12 {
		t.Errorf("smallest RankValue = %d, want 12", smallest.RankValue)
	}
}
