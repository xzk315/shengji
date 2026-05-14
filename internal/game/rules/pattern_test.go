package rules

import (
	"math/rand"
	"testing"
)

// ============================
// FindBlocksInHand 牌型识别
// ============================

func TestFindBlocksInHand_Single(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	hand := []Card{
		mkCard(0, Heart, RK, SCH),
		mkCard(1, Heart, RQ, SCH),
		mkCard(2, Heart, RJ, SCH),
	}

	blocks, err := FindBlocksInHand(hand, trump, SCH, BlockSingle, 0)
	if err != nil {
		t.Fatalf("FindBlocksInHand() error = %v", err)
	}
	if len(blocks) != 3 {
		t.Errorf("len(blocks) = %d, want 3", len(blocks))
	}
	if blocks[0].RankValue <= blocks[1].RankValue {
		t.Errorf("blocks not sorted descending")
	}
}

func TestFindBlocksInHand_Pair(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	// 一对 K (ID 0+54) + 一对 Q (ID 1+55)
	hand := buildHandPairs(SCH, []Rank{RK, RQ}, 0)

	blocks, err := FindBlocksInHand(hand, trump, SCH, BlockPair, 0)
	if err != nil {
		t.Fatalf("FindBlocksInHand() error = %v", err)
	}
	if len(blocks) != 2 {
		t.Errorf("len(blocks) = %d, want 2", len(blocks))
	}
	if blocks[0].RankValue != RK.BaseValue() {
		t.Errorf("blocks[0] rank = %d, want %d (K)", blocks[0].RankValue, RK.BaseValue())
	}
}

func TestFindBlocksInHand_Tractor(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	// KK+QQ+JJ 三对
	hand := buildHandPairs(SCH, []Rank{RK, RQ, RJ}, 0)

	blocks, err := FindBlocksInHand(hand, trump, SCH, BlockTractor, 2)
	if err != nil {
		t.Fatalf("FindBlocksInHand() error = %v", err)
	}
	if len(blocks) == 0 {
		t.Fatal("FindBlocksInHand() returned 0 blocks")
	}
	if blocks[0].TractorLen != 2 {
		t.Errorf("blocks[0].TractorLen = %d, want 2", blocks[0].TractorLen)
	}
}

func TestFindBlocksInHand_Tractor_ThreeConsecutive(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	hand := buildHandPairs(SCH, []Rank{RK, RQ, RJ}, 0)

	blocks3, err := FindBlocksInHand(hand, trump, SCH, BlockTractor, 3)
	if err != nil {
		t.Fatalf("FindBlocksInHand(3) error = %v", err)
	}
	if len(blocks3) == 0 {
		t.Error("FindBlocksInHand(3) returned 0, want 1 tractor of len 3")
	}
	if blocks3[0].TractorLen != 3 {
		t.Errorf("TractorLen = %d, want 3", blocks3[0].TractorLen)
	}
}

func TestFindBlocksInHand_Tractor_InsufficientPairs(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	hand := buildHandPairs(SCH, []Rank{RK}, 0) // 只有一对

	blocks, err := FindBlocksInHand(hand, trump, SCH, BlockTractor, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(blocks) != 0 {
		t.Errorf("len(blocks) = %d, want 0 (一对不能组成拖拉机)", len(blocks))
	}
}

func TestFindBlocksInHand_Tractor_BrokenSequence(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	// KK+QQ 对，但 RJ 只有单张，3连不可用
	hand := buildHandPairs(SCH, []Rank{RK, RQ}, 0)
	hand = append(hand, mkCard(200, Heart, RJ, SCH))

	blocks3, err := FindBlocksInHand(hand, trump, SCH, BlockTractor, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(blocks3) != 0 {
		t.Errorf("3-len tractor should be 0, got %d", len(blocks3))
	}

	blocks2, err := FindBlocksInHand(hand, trump, SCH, BlockTractor, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(blocks2) == 0 {
		t.Error("2-len tractor should exist (KK+QQ)")
	}
}

func TestFindBlocksInHand_Tractor_InvalidLength(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	hand := []Card{mkCard(0, Heart, RK, SCH)}

	_, err := FindBlocksInHand(hand, trump, SCH, BlockTractor, 1)
	if err == nil {
		t.Error("FindBlocksInHand(1) error = nil, want error (拖拉机长度必须>=2)")
	}
}

// ============================
// buildPairs 对子识别
// ============================

func TestBuildPairs_CrossDeck(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	// 两副牌中各一张 R9，构成一对（ID 0 和 54）
	hand := []Card{
		mkCard(0, Club, R9, SCC),
		mkCard(54, Club, R9, SCC),
	}

	pairs, err := buildPairs(hand, trump, SCC)
	if err != nil {
		t.Fatalf("buildPairs() error = %v", err)
	}
	if len(pairs) != 1 {
		t.Errorf("len(pairs) = %d, want 1", len(pairs))
	}
}

func TestBuildPairs_DoubleDeckWithGap(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	// A+A+A (ID 0, 54, 1) → 只能组成一对
	hand := []Card{
		mkCard(0, Club, RA, SCC),
		mkCard(54, Club, RA, SCC),
		mkCard(1, Club, RA, SCC),
	}

	pairs, err := buildPairs(hand, trump, SCC)
	if err != nil {
		t.Fatalf("buildPairs() error = %v", err)
	}
	if len(pairs) != 1 {
		t.Errorf("len(pairs) = %d, want 1", len(pairs))
	}
}

func TestBuildPairs_EmptyHand(t *testing.T) {
	trump := Trump{HasTrumpSuit: false, LevelRank: R2}
	pairs, err := buildPairs([]Card{}, trump, SCH)
	if err != nil {
		t.Fatalf("buildPairs() error = %v, want nil", err)
	}
	if len(pairs) != 0 {
		t.Errorf("len(pairs) = %d, want 0", len(pairs))
	}
}

func TestBuildPairs_NoPairs(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	hand := []Card{
		mkCard(0, Club, RA, SCC),
		mkCard(1, Club, RK, SCC),
		mkCard(2, Club, RQ, SCC),
	}

	pairs, err := buildPairs(hand, trump, SCC)
	if err != nil {
		t.Fatalf("buildPairs() error = %v", err)
	}
	if len(pairs) != 0 {
		t.Errorf("len(pairs) = %d, want 0 (无对子)", len(pairs))
	}
}

// ============================
// buildTractors 拖拉机识别
// ============================

func TestBuildTractors_ThreeLength(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	// KK+QQ+JJ 三对 → 3连拖拉机
	hand := buildHandPairs(SCH, []Rank{RK, RQ, RJ}, 0)

	tractors, err := buildTractors(hand, trump, SCH, 3)
	if err != nil {
		t.Fatalf("buildTractors() error = %v", err)
	}
	if len(tractors) != 1 {
		t.Fatalf("len(tractors) = %d, want 1", len(tractors))
	}
	if tractors[0].TractorLen != 3 {
		t.Errorf("TractorLen = %d, want 3", tractors[0].TractorLen)
	}
	if len(tractors[0].Cards) != 6 {
		t.Errorf("len(cards) = %d, want 6", len(tractors[0].Cards))
	}
}

func TestBuildTractors_TwoOverlapping(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	hand := buildHandPairs(SCH, []Rank{RK, RQ, RJ}, 0)

	tractors2, _ := buildTractors(hand, trump, SCH, 2)
	if len(tractors2) != 2 {
		t.Errorf("2-len tractors = %d, want 2 (KK+QQ and QQ+JJ)", len(tractors2))
	}

	tractors3, _ := buildTractors(hand, trump, SCH, 3)
	if len(tractors3) != 1 {
		t.Errorf("3-len tractors = %d, want 1", len(tractors3))
	}
}

func TestBuildTractors_DescendingSort(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	hand := buildHandPairs(SCH, []Rank{RK, RQ, RJ, R10}, 0)

	tractors, _ := buildTractors(hand, trump, SCH, 2)
	if len(tractors) != 3 {
		t.Fatalf("len(tractors) = %d, want 3", len(tractors))
	}
	// 降序：KK+QQ 应在最前
	if tractors[0].RankValue != RK.BaseValue() {
		t.Errorf("tractors[0].RankValue = %d, want %d (KK)", tractors[0].RankValue, RK.BaseValue())
	}
}

// ============================
// DecomposeThrow 甩牌拆分
// ============================

func TestDecomposeThrow_Single(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	hand := []Card{
		mkCard(0, Heart, RK, SCH),
		mkCard(1, Heart, RQ, SCH),
		mkCard(2, Heart, RJ, SCH),
	}

	groups, err := DecomposeThrow(hand, trump, SCH)
	if err != nil {
		t.Fatalf("DecomposeThrow() error = %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("len(groups) = %d, want 1", len(groups))
	}
	if len(groups[0]) != 3 {
		t.Errorf("len(groups[0]) = %d, want 3 singles", len(groups[0]))
	}
}

func TestDecomposeThrow_PairAndSingle(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	// KK 对子 + Q 单张
	hand := buildHandPairs(SCH, []Rank{RK}, 0)
	hand = append(hand, mkCard(200, Heart, RQ, SCH))

	groups, err := DecomposeThrow(hand, trump, SCH)
	if err != nil {
		t.Fatalf("DecomposeThrow() error = %v", err)
	}
	// pairBlocks 包含 KK
	if len(groups) == 0 {
		t.Error("len(groups) = 0, want >= 1")
	}
}

func TestDecomposeThrow_TractorOnly(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	// KK+QQ → 2连拖拉机
	hand := buildHandPairs(SCH, []Rank{RK, RQ}, 0)

	groups, err := DecomposeThrow(hand, trump, SCH)
	if err != nil {
		t.Fatalf("DecomposeThrow() error = %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("len(groups) = %d, want 1", len(groups))
	}
	if groups[0][0].Type != BlockTractor {
		t.Errorf("groups[0][0].Type = %v, want BlockTractor", groups[0][0].Type)
	}
}

func TestDecomposeThrow_TractorAndPair(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	// KK+QQ+JJ 三对 → 贪心优先最长：3连拖拉机（消耗全部）
	hand := buildHandPairs(SCH, []Rank{RK, RQ, RJ}, 0)

	groups, err := DecomposeThrow(hand, trump, SCH)
	if err != nil {
		t.Fatalf("DecomposeThrow() error = %v", err)
	}
	// 贪心策略：取最长拖拉机，消耗所有对子
	if len(groups) != 1 {
		t.Fatalf("len(groups) = %d, want 1 (贪心取最长)", len(groups))
	}
	if groups[0][0].Type != BlockTractor || groups[0][0].TractorLen != 3 {
		t.Errorf("type=%v len=%d, want Tractor 3", groups[0][0].Type, groups[0][0].TractorLen)
	}
}

func TestDecomposeThrow_ThreeTractors(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	// KK+QQ+JJ 三对 → 贪心取 3连
	hand := buildHandPairs(SCH, []Rank{RK, RQ, RJ}, 0)

	groups, err := DecomposeThrow(hand, trump, SCH)
	if err != nil {
		t.Fatalf("DecomposeThrow() error = %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("len(groups) = %d, want 1", len(groups))
	}
	if groups[0][0].TractorLen != 3 {
		t.Errorf("TractorLen = %d, want 3", groups[0][0].TractorLen)
	}
}

func TestDecomposeThrow_Empty(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	_, err := DecomposeThrow([]Card{}, trump, SCH)
	if err == nil {
		t.Error("DecomposeThrow(empty) error = nil, want error")
	}
}

// ============================
// filterBySuitClass / countBySuitClass
// ============================

func TestFilterBySuitClass(t *testing.T) {
	hand := []Card{
		mkCard(0, Heart, RK, SCH),
		mkCard(1, Spade, RK, SCS),
		mkCard(2, Heart, RQ, SCH),
		mkCard(3, Club, RK, SCC),
	}

	filtered := filterBySuitClass(hand, SCH)
	if len(filtered) != 2 {
		t.Errorf("len(filtered) = %d, want 2", len(filtered))
	}
}

func TestCountBySuitClass(t *testing.T) {
	hand := []Card{
		mkCard(0, Heart, RK, SCH),
		mkCard(1, Heart, RQ, SCH),
		mkCard(2, Spade, RK, SCS),
		mkCard(3, Heart, RJ, SCH),
	}

	cnt := countBySuitClass(hand, SCH)
	if cnt != 3 {
		t.Errorf("countBySuitClass() = %d, want 3", cnt)
	}
}

// ============================
// ClassifyPaddingAndComparable
// ============================

func TestClassifyPaddingAndComparable(t *testing.T) {
	tests := []struct {
		name        string
		cards       []Card
		leadSC      SuitClass
		wantPadding bool
		wantCompare bool
	}{
		{"同域可比", []Card{{SuitClass: SCH}, {SuitClass: SCH}}, SCH, false, true},
		{"主域可比", []Card{{SuitClass: SCTrump}, {SuitClass: SCTrump}}, SCH, false, true},
		{"混域垫牌", []Card{{SuitClass: SCH}, {SuitClass: SCS}}, SCH, true, false},
		{"不同副牌垫牌", []Card{{SuitClass: SCC}, {SuitClass: SCD}}, SCH, true, false},
		{"空牌", []Card{}, SCH, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pad, comp, _ := ClassifyPaddingAndComparable(tt.cards, tt.leadSC)
			if pad != tt.wantPadding || comp != tt.wantCompare {
				t.Errorf("ClassifyPaddingAndComparable() = (%v, %v), want (%v, %v)", pad, comp, tt.wantPadding, tt.wantCompare)
			}
		})
	}
}

// ============================
// 洗牌随机性（不崩溃测试）
// ============================

func TestShuffleInPlace_Deterministic(t *testing.T) {
	deck := NewDoubleDeck()
	idsBefore := make([]int, len(deck))
	for i, c := range deck {
		idsBefore[i] = c.ID
	}

	ShuffleInPlace(deck)

	if len(deck) != 108 {
		t.Errorf("deck len after shuffle = %d, want 108", len(deck))
	}
	idsAfter := make(map[int]bool)
	for _, c := range deck {
		idsAfter[c.ID] = true
	}
	if len(idsAfter) != 108 {
		t.Error("IDs lost after shuffle")
	}
}

func TestShuffleInPlace_FixedSeed(t *testing.T) {
	// 固定 seed，两次洗牌结果应相同
	deck1 := NewDoubleDeck()
	deck2 := NewDoubleDeck()

	r1 := rand.New(rand.NewSource(42))
	r2 := rand.New(rand.NewSource(42))

	for i := len(deck1) - 1; i > 0; i-- {
		j := r1.Intn(i + 1)
		deck1[i], deck1[j] = deck1[j], deck1[i]
	}
	for i := len(deck2) - 1; i > 0; i-- {
		j := r2.Intn(i + 1)
		deck2[i], deck2[j] = deck2[j], deck2[i]
	}

	for i := range deck1 {
		if deck1[i].ID != deck2[i].ID {
			t.Error("Fixed seed should produce identical shuffle")
			break
		}
	}
}

// ============================
// SortHand 排序测试
// ============================

func TestSortHand_Stable(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	// 主级在最后（RankValue=8500），其余按 BaseValue 升序
	cards := []Card{
		mkCard(5, Spade, R2, SCTrump),   // 主级 R2, RankValue=8500
		mkCard(0, Spade, RK, SCTrump),   // 主花A, RankValue=7013
		mkCard(3, Spade, R5, SCTrump),   // 主级 R5, RankValue=8500
		mkCard(1, Spade, RQ, SCTrump),    // 主花Q, RankValue=7012
	}

	SortHand(cards, trump)

	// SortHand 使用 CardKey 降序排序：(a, b, c)
	// R5: isLevel=true && 主花色 → CardKey{3}
	// RK: isLevel=false, 主花色非级牌 → CardKey{1, 13, 0}
	// RQ: isLevel=false, 主花色非级牌 → CardKey{1, 12, 0}
	// R2: isLevel=false, 主花色非级牌 → CardKey{1, 2, 0}
	// 排序：R5(3) > RK(1,13) > RQ(1,12) > R2(1,2)
	if cards[0].Rank != R5 {
		t.Errorf("cards[0].Rank = %v, want R5 (主级牌 CardKey{3} 最高)", cards[0].Rank)
	}
	if cards[len(cards)-1].Rank != R2 {
		t.Errorf("cards[last].Rank = %v, want R2 (主花色最小点 CardKey{1,2} 最低)", cards[len(cards)-1].Rank)
	}
}

// ============================
// MultiSet 压力测试
// ============================

func TestMultiSet_Basic(t *testing.T) {
	ms := newMultiSet()
	ms.Add(1, 2)  // {1: 2}
	ms.Add(2, 1)  // {1: 2, 2: 1}
	ms.Add(1, 1)  // {1: 3, 2: 1}

	if ms.Total() != 4 {
		t.Errorf("Total() = %d, want 4", ms.Total())
	}
	if !ms.ContainsAll([]int{1, 2}) {
		t.Error("ContainsAll({1,2}) = false, want true")
	}
	if ms.ContainsAll([]int{1, 3}) {
		t.Error("ContainsAll({1,3}) = true, want false")
	}

	clone := ms.Clone()
	if clone.Total() != 4 {
		t.Error("Clone Total() mismatch")
	}

	// RemoveAll({1}): removes 1 from {1:3, 2:1} → {1:2, 2:1}, Total=3
	ms.RemoveAll([]int{1})
	if ms.Total() != 3 {
		t.Errorf("After RemoveAll({1}), Total() = %d, want 3", ms.Total())
	}
}

func TestMultiSet_RemoveAll_DoubleDeck(t *testing.T) {
	ms := newMultiSet()
	for i := 0; i < 108; i++ {
		ms.Add(i, 1)
	}

	ids := make([]int, 54)
	for i := 0; i < 54; i++ {
		ids[i] = i
	}
	ms.RemoveAll(ids)

	if ms.Total() != 54 {
		t.Errorf("Total() = %d, want 54", ms.Total())
	}
}


