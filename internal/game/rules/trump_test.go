package rules

import (
	"testing"
)

// ============================
// ValidateCallTrump 定主校验
// ============================

func TestValidateCallTrump_RedMaster_Success(t *testing.T) {
	// 红大王 + ♥ 级牌，定主成功
	joker := Card{ID: 104, Suit: BigJoker, Rank: RBJ}
	levelCards := []Card{
		{ID: 0, Suit: Heart, Rank: R5},
		{ID: 54, Suit: Heart, Rank: R5},
	}
	suit, locked, err := ValidateCallTrump(R5, joker, levelCards)
	if err != nil {
		t.Fatalf("ValidateCallTrump() error = %v, want nil", err)
	}
	if suit != Heart {
		t.Errorf("suit = %v, want Heart", suit)
	}
	if !locked {
		t.Errorf("locked = false, want true (一对级牌应锁主)")
	}
}

func TestValidateCallTrump_BlackMaster_Success(t *testing.T) {
	// 黑小王 + ♠ 级牌，定主成功
	joker := Card{ID: 102, Suit: SmallJoker, Rank: RSJ}
	levelCards := []Card{
		{ID: 13, Suit: Spade, Rank: R6},
		{ID: 67, Suit: Spade, Rank: R6},
	}
	suit, locked, err := ValidateCallTrump(R6, joker, levelCards)
	if err != nil {
		t.Fatalf("ValidateCallTrump() error = %v, want nil", err)
	}
	if suit != Spade {
		t.Errorf("suit = %v, want Spade", suit)
	}
	if !locked {
		t.Errorf("locked = false, want true")
	}
}

func TestValidateCallTrump_SingleLevel_Success(t *testing.T) {
	// 单张级牌，不锁主
	joker := Card{ID: 104, Suit: BigJoker, Rank: RBJ}
	levelCards := []Card{
		{ID: 1, Suit: Diamond, Rank: R7},
	}
	suit, locked, err := ValidateCallTrump(R7, joker, levelCards)
	if err != nil {
		t.Fatalf("ValidateCallTrump() error = %v, want nil", err)
	}
	if suit != Diamond {
		t.Errorf("suit = %v, want Diamond", suit)
	}
	if locked {
		t.Errorf("locked = true, want false (单张级牌不应锁主)")
	}
}

func TestValidateCallTrump_LevelMismatch(t *testing.T) {
	// 级牌不匹配本队级数
	joker := Card{ID: 104, Suit: BigJoker, Rank: RBJ}
	levelCards := []Card{
		{ID: 0, Suit: Heart, Rank: R9}, // 本队级数为 5，这里却是 9
	}
	_, _, err := ValidateCallTrump(R5, joker, levelCards)
	if err == nil {
		t.Error("ValidateCallTrump() error = nil, want error (级牌不匹配)")
	}
}

func TestValidateCallTrump_DifferentSuits(t *testing.T) {
	// 两张级牌花色不一致
	joker := Card{ID: 104, Suit: BigJoker, Rank: RBJ}
	levelCards := []Card{
		{ID: 0, Suit: Heart, Rank: R5},
		{ID: 13, Suit: Spade, Rank: R5}, // 花色不同
	}
	_, _, err := ValidateCallTrump(R5, joker, levelCards)
	if err == nil {
		t.Error("ValidateCallTrump() error = nil, want error (级牌花色不一致)")
	}
}

func TestValidateCallTrump_ColorMismatch_BigJokerWithBlack(t *testing.T) {
	// 红大王 + 黑级牌，颜色不匹配
	joker := Card{ID: 104, Suit: BigJoker, Rank: RBJ}
	levelCards := []Card{
		{ID: 13, Suit: Spade, Rank: R5},
		{ID: 67, Suit: Spade, Rank: R5},
	}
	_, _, err := ValidateCallTrump(R5, joker, levelCards)
	if err == nil {
		t.Error("ValidateCallTrump() error = nil, want error (红大王不能配黑级牌)")
	}
}

func TestValidateCallTrump_ColorMismatch_SmallJokerWithRed(t *testing.T) {
	// 黑小王 + 红级牌，颜色不匹配
	joker := Card{ID: 102, Suit: SmallJoker, Rank: RSJ}
	levelCards := []Card{
		{ID: 0, Suit: Heart, Rank: R6},
		{ID: 54, Suit: Heart, Rank: R6},
	}
	_, _, err := ValidateCallTrump(R6, joker, levelCards)
	if err == nil {
		t.Error("ValidateCallTrump() error = nil, want error (黑小王不能配红级牌)")
	}
}

func TestValidateCallTrump_LevelCardIsJoker(t *testing.T) {
	// 级牌不能是大王或小王
	joker := Card{ID: 0, Suit: Heart, Rank: R5}
	levelCards := []Card{
		{ID: 104, Suit: BigJoker, Rank: RBJ}, // 级牌是大王，非法
	}
	_, _, err := ValidateCallTrump(R5, joker, levelCards)
	if err == nil {
		t.Error("ValidateCallTrump() error = nil, want error (级牌不能是大王)")
	}
}

// ============================
// ValidateChangeTrump 改主校验
// ============================

func TestValidateChangeTrump_RedSuccess(t *testing.T) {
	// 红大王 + 一对 ♦ 级牌 → 主花色变为 ♦
	joker := Card{ID: 104, Suit: BigJoker, Rank: RBJ}
	c1 := Card{ID: 1, Suit: Diamond, Rank: R7}
	c2 := Card{ID: 55, Suit: Diamond, Rank: R7}
	suit, err := ValidateChangeTrump(R7, joker, c1, c2)
	if err != nil {
		t.Fatalf("ValidateChangeTrump() error = %v, want nil", err)
	}
	if suit != Diamond {
		t.Errorf("suit = %v, want Diamond", suit)
	}
}

func TestValidateChangeTrump_BlackSuccess(t *testing.T) {
	// 黑小王 + 一对 ♣ 级牌 → 主花色变为 ♣
	joker := Card{ID: 102, Suit: SmallJoker, Rank: RSJ}
	c1 := Card{ID: 2, Suit: Club, Rank: R8}
	c2 := Card{ID: 56, Suit: Club, Rank: R8}
	suit, err := ValidateChangeTrump(R8, joker, c1, c2)
	if err != nil {
		t.Fatalf("ValidateChangeTrump() error = %v, want nil", err)
	}
	if suit != Club {
		t.Errorf("suit = %v, want Club", suit)
	}
}

func TestValidateChangeTrump_NotLevelRank(t *testing.T) {
	// 两张改主牌不是级牌
	joker := Card{ID: 104, Suit: BigJoker, Rank: RBJ}
	c1 := Card{ID: 1, Suit: Diamond, Rank: R7} // 本队级牌是 7，这里是 9
	c2 := Card{ID: 55, Suit: Diamond, Rank: R9}
	_, err := ValidateChangeTrump(R7, joker, c1, c2)
	if err == nil {
		t.Error("ValidateChangeTrump() error = nil, want error (改主牌不是级牌)")
	}
}

func TestValidateChangeTrump_DifferentSuits(t *testing.T) {
	// 两张级牌花色不同
	joker := Card{ID: 104, Suit: BigJoker, Rank: RBJ}
	c1 := Card{ID: 0, Suit: Heart, Rank: R5}
	c2 := Card{ID: 13, Suit: Spade, Rank: R5}
	_, err := ValidateChangeTrump(R5, joker, c1, c2)
	if err == nil {
		t.Error("ValidateChangeTrump() error = nil, want error (级牌花色不一致)")
	}
}

func TestValidateChangeTrump_NotJoker(t *testing.T) {
	// 没有使用王
	joker := Card{ID: 1, Suit: Diamond, Rank: R7} // 普通牌不是王
	c1 := Card{ID: 0, Suit: Heart, Rank: R5}
	c2 := Card{ID: 54, Suit: Heart, Rank: R5}
	_, err := ValidateChangeTrump(R5, joker, c1, c2)
	if err == nil {
		t.Error("ValidateChangeTrump() error = nil, want error (必须用王)")
	}
}

func TestValidateChangeTrump_ColorMismatch_BigJokerBlack(t *testing.T) {
	// 红大王 + 黑级牌，颜色不匹配
	joker := Card{ID: 104, Suit: BigJoker, Rank: RBJ}
	c1 := Card{ID: 13, Suit: Spade, Rank: R5}
	c2 := Card{ID: 67, Suit: Spade, Rank: R5}
	_, err := ValidateChangeTrump(R5, joker, c1, c2)
	if err == nil {
		t.Error("ValidateChangeTrump() error = nil, want error (红大王配黑级牌)")
	}
}

func TestValidateChangeTrump_ColorMismatch_SmallJokerRed(t *testing.T) {
	// 黑小王 + 红级牌，颜色不匹配
	joker := Card{ID: 102, Suit: SmallJoker, Rank: RSJ}
	c1 := Card{ID: 0, Suit: Heart, Rank: R6}
	c2 := Card{ID: 54, Suit: Heart, Rank: R6}
	_, err := ValidateChangeTrump(R6, joker, c1, c2)
	if err == nil {
		t.Error("ValidateChangeTrump() error = nil, want error (黑小王配红级牌)")
	}
}

func TestValidateChangeTrump_NotNormalCard(t *testing.T) {
	// 级牌位置是王牌，非法
	joker := Card{ID: 104, Suit: BigJoker, Rank: RBJ}
	c1 := Card{ID: 103, Suit: SmallJoker, Rank: RSJ} // 不能是小王
	c2 := Card{ID: 157, Suit: SmallJoker, Rank: RSJ}
	_, err := ValidateChangeTrump(R5, joker, c1, c2)
	if err == nil {
		t.Error("ValidateChangeTrump() error = nil, want error (改主牌不能是王牌)")
	}
}

// ============================
// ValidateAttackTrump 攻主校验
// ============================

func TestValidateAttackTrump_BigJokerPair_Success(t *testing.T) {
	// 一对大王攻主
	j1 := Card{ID: 104, Suit: BigJoker, Rank: RBJ}
	j2 := Card{ID: 158, Suit: BigJoker, Rank: RBJ}
	err := ValidateAttackTrump(j1, j2)
	if err != nil {
		t.Fatalf("ValidateAttackTrump() error = %v, want nil", err)
	}
}

func TestValidateAttackTrump_SmallJokerPair_Success(t *testing.T) {
	// 一对小王攻主
	j1 := Card{ID: 102, Suit: SmallJoker, Rank: RSJ}
	j2 := Card{ID: 156, Suit: SmallJoker, Rank: RSJ}
	err := ValidateAttackTrump(j1, j2)
	if err != nil {
		t.Fatalf("ValidateAttackTrump() error = %v, want nil", err)
	}
}

func TestValidateAttackTrump_DifferentSuits(t *testing.T) {
	// 大王+小王，不是同一花色
	j1 := Card{ID: 104, Suit: BigJoker, Rank: RBJ}
	j2 := Card{ID: 102, Suit: SmallJoker, Rank: RSJ}
	err := ValidateAttackTrump(j1, j2)
	if err == nil {
		t.Error("ValidateAttackTrump() error = nil, want error (大王+小王不能攻主)")
	}
}

func TestValidateAttackTrump_NotJoker(t *testing.T) {
	// 普通牌不能攻主
	j1 := Card{ID: 0, Suit: Heart, Rank: R5}
	j2 := Card{ID: 54, Suit: Heart, Rank: R5}
	err := ValidateAttackTrump(j1, j2)
	if err == nil {
		t.Error("ValidateAttackTrump() error = nil, want error (普通牌不能攻主)")
	}
}

// ============================
// Trump 系统辅助函数
// ============================

func TestIsTrumpCard(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	tests := []struct {
		name     string
		card     Card
		expected bool
	}{
		{"大王总为主", Card{Suit: BigJoker, Rank: RBJ}, true},
		{"小王总为主", Card{Suit: SmallJoker, Rank: RSJ}, true},
		{"主花色级牌", Card{Suit: Spade, Rank: R5}, true},
		{"副花色级牌", Card{Suit: Heart, Rank: R5}, true},
		{"主花色普通牌", Card{Suit: Spade, Rank: RK}, true},
		{"副花色普通牌", Card{Suit: Heart, Rank: RK}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isTrumpCard(tt.card, trump)
			if got != tt.expected {
				t.Errorf("isTrumpCard() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestComputeSuitClass(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	tests := []struct {
		name     string
		card     Card
		expected SuitClass
	}{
		{"大王归主牌", Card{Suit: BigJoker, Rank: RBJ}, SCTrump},
		{"小王归主牌", Card{Suit: SmallJoker, Rank: RSJ}, SCTrump},
		{"级牌归主牌", Card{Suit: Heart, Rank: R5}, SCTrump},
		{"主花色归主牌", Card{Suit: Spade, Rank: RK}, SCTrump},
		{"红桃归红桃域", Card{Suit: Heart, Rank: RK}, SCH},
		{"梅花归梅花域", Card{Suit: Club, Rank: RK}, SCC},
		{"方块归方块域", Card{Suit: Diamond, Rank: RK}, SCD},
		{"黑桃归主域（HasTrumpSuit=true且Suit=Spade时，Spade归主域）", Card{Suit: Spade, Rank: RK}, SCTrump},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeSuitClass(tt.card, trump)
			if got != tt.expected {
				t.Errorf("ComputeSuitClass() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestComputeSuitClass_HardMaster(t *testing.T) {
	// 硬主（无主花色）
	trump := Trump{HasTrumpSuit: false, LevelRank: R7}

	tests := []struct {
		name     string
		card     Card
		expected SuitClass
	}{
		{"大王归主牌", Card{Suit: BigJoker, Rank: RBJ}, SCTrump},
		{"小王归主牌", Card{Suit: SmallJoker, Rank: RSJ}, SCTrump},
		{"本级牌归主牌", Card{Suit: Heart, Rank: R7}, SCTrump},
		{"其他级牌", Card{Suit: Heart, Rank: R5}, SCH},
		{"其他副牌", Card{Suit: Heart, Rank: RK}, SCH},
		{"黑桃花色", Card{Suit: Spade, Rank: RK}, SCS},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeSuitClass(tt.card, trump)
			if got != tt.expected {
				t.Errorf("ComputeSuitClass() hard master = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestComputeSuitClassAllSame(t *testing.T) {
	tests := []struct {
		name       string
		cards      []Card
		wantSc     SuitClass
		wantSame   bool
	}{
		{"全为同一花色副牌", []Card{{Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RQ, SuitClass: SCH}}, SCH, true},
		{"全为另一花色副牌", []Card{{Suit: Club, Rank: RK, SuitClass: SCC}, {Suit: Club, Rank: RQ, SuitClass: SCC}}, SCC, true},
		{"混花色", []Card{{Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Club, Rank: RK, SuitClass: SCC}}, SCMix, false},
		{"主牌", []Card{{Suit: BigJoker, Rank: RBJ, SuitClass: SCTrump}, {Suit: SmallJoker, Rank: RSJ, SuitClass: SCTrump}}, SCTrump, true},
		{"空牌", []Card{}, SCUnknown, false},
		{"单张", []Card{{Suit: Heart, Rank: RK, SuitClass: SCH}}, SCH, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sc, ok := ComputeSuitClassAllSame(tt.cards)
			if sc != tt.wantSc || ok != tt.wantSame {
				t.Errorf("ComputeSuitClassAllSame() = (%v, %v), want (%v, %v)", sc, ok, tt.wantSc, tt.wantSame)
			}
		})
	}
}

func TestRankValue(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	tests := []struct {
		name  string
		card  Card
		min   int // 牌力应大于此值
		max   int // 牌力应小于此值
	}{
		{"大王最高", Card{Suit: BigJoker, Rank: RBJ}, RVBigJoker - 1, RVBigJoker + 1},
		{"小王次高", Card{Suit: SmallJoker, Rank: RSJ}, RVSmallJoker - 1, RVSmallJoker + 1},
		{"主花色级牌", Card{Suit: Spade, Rank: R5}, RVTrumpLevel - 1, RVTrumpLevel + 1},
		{"副花色级牌", Card{Suit: Heart, Rank: R5}, RVSubLevel - 1, RVSubLevel + 1},
		{"主花色普通", Card{Suit: Spade, Rank: RK}, RVTrumpBase + RK.BaseValue() - 1, RVTrumpBase + RK.BaseValue() + 1},
		{"红桃普通", Card{Suit: Heart, Rank: RK}, RK.BaseValue() - 1, RK.BaseValue() + 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rankValue(tt.card, trump)
			if got < tt.min || got > tt.max {
				t.Errorf("rankValue() = %d, want between %d and %d", got, tt.min, tt.max)
			}
		})
	}
}

func TestRankValue_HardMaster(t *testing.T) {
	trump := Trump{HasTrumpSuit: false, LevelRank: R7}

	// 硬主下，本级牌为 RVLevel(8000)，非级牌为 BaseValue
	level := Card{Suit: Heart, Rank: R7}
	nonLevel := Card{Suit: Spade, Rank: RK}

	gotLevel := rankValue(level, trump)
	gotNonLevel := rankValue(nonLevel, trump)

	// 硬主时本级牌应为 RVLevel(8000)
	if gotLevel != RVLevel {
		t.Errorf("rankValue hard master level = %d, want %d", gotLevel, RVLevel)
	}
	// 硬主时非级牌返回 BaseValue（无 RVTrumpBase）
	if gotNonLevel != RK.BaseValue() {
		t.Errorf("rankValue hard master non-level = %d, want %d (BaseValue)", gotNonLevel, RK.BaseValue())
	}
}

func TestRankValue_DeckOrdering(t *testing.T) {
	// 验证两副牌中的同名牌（ID相差54）RankValue相同
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	cardA := Card{ID: 0, Suit: Heart, Rank: RK}
	cardB := Card{ID: 54, Suit: Heart, Rank: RK}

	if rankValue(cardA, trump) != rankValue(cardB, trump) {
		t.Error("同名牌 RankValue 应相同")
	}
}
