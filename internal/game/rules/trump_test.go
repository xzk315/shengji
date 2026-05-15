package rules

import (
	"testing"
)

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

// ============================
// ValidateCallTrumpV2 亮主校验
// ============================

func TestValidateCallTrumpV2_Success(t *testing.T) {
	hand := []Card{
		{ID: 10, Suit: Spade, Rank: R2},
		{ID: 11, Suit: Heart, Rank: R3},
	}
	err := ValidateCallTrumpV2(hand, 10, R2, map[int]bool{})
	if err != nil {
		t.Fatalf("ValidateCallTrumpV2() error = %v, want nil", err)
	}
}

func TestValidateCallTrumpV2_WrongRank(t *testing.T) {
	hand := []Card{
		{ID: 10, Suit: Spade, Rank: R2},
	}
	err := ValidateCallTrumpV2(hand, 10, R5, map[int]bool{})
	if err == nil {
		t.Error("expected error for wrong rank")
	}
}

func TestValidateCallTrumpV2_AlreadyUsed(t *testing.T) {
	hand := []Card{
		{ID: 10, Suit: Spade, Rank: R2},
	}
	err := ValidateCallTrumpV2(hand, 10, R2, map[int]bool{10: true})
	if err == nil {
		t.Error("expected error for already used card")
	}
}

func TestValidateCallTrumpV2_NotFound(t *testing.T) {
	hand := []Card{
		{ID: 10, Suit: Spade, Rank: R2},
	}
	err := ValidateCallTrumpV2(hand, 99, R2, map[int]bool{})
	if err == nil {
		t.Error("expected error for card not in hand")
	}
}

// ============================
// ValidateFightTrumpV2 反主校验
// ============================

func TestValidateFightTrumpV2_LevelPair(t *testing.T) {
	hand := []Card{
		{ID: 10, Suit: Spade, Rank: R2},
		{ID: 11, Suit: Spade, Rank: R2},
	}
	isJoker, suit, err := ValidateFightTrumpV2(hand, []int{10, 11}, map[int]bool{})
	if err != nil {
		t.Fatal(err)
	}
	if isJoker {
		t.Error("level pair should not be joker pair")
	}
	if suit != Spade {
		t.Errorf("suit = %v, want Spade", suit)
	}
}

func TestValidateFightTrumpV2_BigJokerPair(t *testing.T) {
	hand := []Card{
		{ID: 106, Suit: BigJoker, Rank: RBJ},
		{ID: 107, Suit: BigJoker, Rank: RBJ},
	}
	isJoker, _, err := ValidateFightTrumpV2(hand, []int{106, 107}, map[int]bool{})
	if err != nil {
		t.Fatal(err)
	}
	if !isJoker {
		t.Error("big joker pair should be joker pair")
	}
}

func TestValidateFightTrumpV2_DifferentSuits(t *testing.T) {
	hand := []Card{
		{ID: 10, Suit: Spade, Rank: R2},
		{ID: 20, Suit: Heart, Rank: R2},
	}
	_, _, err := ValidateFightTrumpV2(hand, []int{10, 20}, map[int]bool{})
	if err == nil {
		t.Error("expected error for level cards of different suits")
	}
}

func TestValidateFightTrumpV2_WrongCount(t *testing.T) {
	hand := []Card{
		{ID: 10, Suit: Spade, Rank: R2},
	}
	_, _, err := ValidateFightTrumpV2(hand, []int{10}, map[int]bool{})
	if err == nil {
		t.Error("expected error for single card")
	}
}

// ============================
// ValidateSelfProtect 自保校验
// ============================

func TestValidateSelfProtect_Success(t *testing.T) {
	hand := []Card{
		{ID: 10, Suit: Heart, Rank: R2},
	}
	err := ValidateSelfProtect(hand, 10, Heart, R2, map[int]bool{})
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidateSelfProtect_WrongSuit(t *testing.T) {
	hand := []Card{
		{ID: 10, Suit: Heart, Rank: R2},
	}
	err := ValidateSelfProtect(hand, 10, Spade, R2, map[int]bool{})
	if err == nil {
		t.Error("expected error for wrong suit")
	}
}

func TestValidateSelfProtect_WrongRank(t *testing.T) {
	hand := []Card{
		{ID: 10, Suit: Heart, Rank: R2},
	}
	err := ValidateSelfProtect(hand, 10, Heart, R5, map[int]bool{})
	if err == nil {
		t.Error("expected error for wrong rank")
	}
}
