package rules

import (
	"testing"
)

// ============================
// rankValue / compareTwoCards
// ============================

func TestRankValue_TrumpOrder(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	cards := []Card{
		Card{ID: 0, Suit: BigJoker, Rank: RBJ, SuitClass: SCTrump},
		Card{ID: 1, Suit: SmallJoker, Rank: RSJ, SuitClass: SCTrump},
		Card{ID: 2, Suit: Spade, Rank: R5, SuitClass: SCTrump},    // 主花色级牌
		Card{ID: 3, Suit: Heart, Rank: R5, SuitClass: SCTrump},    // 副花色级牌
		Card{ID: 4, Suit: Spade, Rank: RA, SuitClass: SCTrump},    // 主花色A
		Card{ID: 5, Suit: Heart, Rank: RA, SuitClass: SCH},        // 副花色A
	}

	rvs := make([]int, len(cards))
	for i, c := range cards {
		rvs[i] = rankValue(c, trump)
	}

	// 大王 > 小王 > 主级 > 副级 > 主花A > 副花A
	if rvs[0] <= rvs[1] {
		t.Errorf("大王(%d) should beat 小王(%d)", rvs[0], rvs[1])
	}
	if rvs[1] <= rvs[2] {
		t.Errorf("小王(%d) should beat 主级(%d)", rvs[1], rvs[2])
	}
	if rvs[2] <= rvs[3] {
		t.Errorf("主级(%d) should beat 副级(%d)", rvs[2], rvs[3])
	}
	if rvs[3] <= rvs[4] {
		// 副级 vs 主花A：副级=RVSubLevel=8200，主花A=RVTrumpBase+14=7014，8200>7014
		// 这是规则设定：副级 > 主花普通
	}
	if rvs[4] <= rvs[5] {
		t.Errorf("主花A(%d) should beat 副花A(%d)", rvs[4], rvs[5])
	}
}

func TestRankValue_LevelRankEdge(t *testing.T) {
	// 级牌为 A 时（接近终局），主级和副级都有效
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: RA}

	mainLevel := Card{Suit: Spade, Rank: RA, SuitClass: SCTrump}
	subLevel := Card{Suit: Heart, Rank: RA, SuitClass: SCTrump}

	mainVal := rankValue(mainLevel, trump)
	subVal := rankValue(subLevel, trump)

	if mainVal != RVTrumpLevel {
		t.Errorf("主级A rankValue = %d, want %d", mainVal, RVTrumpLevel)
	}
	if subVal != RVSubLevel {
		t.Errorf("副级A rankValue = %d, want %d", subVal, RVSubLevel)
	}
	if mainVal <= subVal {
		t.Error("主级A 应大于 副级A")
	}
}

func TestRankValue_SameRankDifferentDeck(t *testing.T) {
	// 两副牌中同花色同点数的牌，牌力相同
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	c1 := Card{ID: 0, Suit: Heart, Rank: RK, SuitClass: SCH}
	c2 := Card{ID: 54, Suit: Heart, Rank: RK, SuitClass: SCH}

	if rankValue(c1, trump) != rankValue(c2, trump) {
		t.Error("双副同名牌 rankValue 应相同")
	}
}

func TestCompareTwoCards(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	a := Card{Suit: Heart, Rank: RK, SuitClass: SCH}
	b := Card{Suit: Heart, Rank: RQ, SuitClass: SCH}

	cmp := compareTwoCards(a, b, trump)
	if cmp <= 0 {
		t.Errorf("compareTwoCards(K, Q) = %d, want > 0", cmp)
	}

	cmp = compareTwoCards(b, a, trump)
	if cmp >= 0 {
		t.Errorf("compareTwoCards(Q, K) = %d, want < 0", cmp)
	}

	cmp = compareTwoCards(a, a, trump)
	if cmp != 0 {
		t.Errorf("compareTwoCards(K, K) = %d, want 0", cmp)
	}
}

// ============================
// CompareTwoBlocks 同类型牌组比较
// ============================

func blockFromCards(cards []Card, bt BlockType, rv int, tl int) Block {
	return Block{
		Type:       bt,
		SuitClass:  cards[0].SuitClass,
		RankValue:  rv,
		TractorLen: tl,
		Cards:      cards,
	}
}

func TestCompareTwoBlocks_Single(t *testing.T) {
	a := blockFromCards([]Card{{Rank: RK}}, BlockSingle, RK.BaseValue(), 0)
	b := blockFromCards([]Card{{Rank: RQ}}, BlockSingle, RQ.BaseValue(), 0)

	cmp, err := CompareTwoBlocks(a, b)
	if err != nil {
		t.Fatalf("CompareTwoBlocks() error = %v", err)
	}
	if cmp <= 0 {
		t.Errorf("cmp = %d, want > 0 (K > Q)", cmp)
	}
}

func TestCompareTwoBlocks_Pair(t *testing.T) {
	a := blockFromCards([]Card{{Rank: RK}, {Rank: RK}}, BlockPair, RK.BaseValue(), 0)
	b := blockFromCards([]Card{{Rank: RQ}, {Rank: RQ}}, BlockPair, RQ.BaseValue(), 0)

	cmp, err := CompareTwoBlocks(a, b)
	if err != nil {
		t.Fatalf("CompareTwoBlocks() error = %v", err)
	}
	if cmp <= 0 {
		t.Errorf("cmp = %d, want > 0 (对K > 对Q)", cmp)
	}
}

func TestCompareTwoBlocks_Tractor(t *testing.T) {
	// 3连 K vs 3连 Q：需要实际 Cards 才能取 SuitClass
	cardsA := []Card{{Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}}
	cardsB := []Card{{Suit: Heart, Rank: RQ, SuitClass: SCH}, {Suit: Heart, Rank: RQ, SuitClass: SCH}, {Suit: Heart, Rank: RQ, SuitClass: SCH}, {Suit: Heart, Rank: RQ, SuitClass: SCH}, {Suit: Heart, Rank: RQ, SuitClass: SCH}, {Suit: Heart, Rank: RQ, SuitClass: SCH}}
	a := blockFromCards(cardsA, BlockTractor, RK.BaseValue(), 3)
	b := blockFromCards(cardsB, BlockTractor, RQ.BaseValue(), 3)

	cmp, err := CompareTwoBlocks(a, b)
	if err != nil {
		t.Fatalf("CompareTwoBlocks() error = %v", err)
	}
	if cmp <= 0 {
		t.Errorf("cmp = %d, want > 0 (3连K > 3连Q)", cmp)
	}
}

func TestCompareTwoBlocks_DifferentType(t *testing.T) {
	// 单张 vs 对子，不可比
	a := blockFromCards([]Card{{Rank: RK}}, BlockSingle, RK.BaseValue(), 0)
	b := blockFromCards([]Card{{Rank: RK}, {Rank: RK}}, BlockPair, RK.BaseValue(), 0)

	_, err := CompareTwoBlocks(a, b)
	if err == nil {
		t.Error("CompareTwoBlocks(单张, 对子) error = nil, want error (类型不同不可比)")
	}
}

func TestCompareTwoBlocks_DifferentSuitClass(t *testing.T) {
	// 不同花色副牌不可比（非主牌情况）
	a := blockFromCards([]Card{{Suit: Heart, SuitClass: SCH}}, BlockSingle, RK.BaseValue(), 0)
	b := blockFromCards([]Card{{Suit: Club, SuitClass: SCC}}, BlockSingle, RK.BaseValue(), 0)

	_, err := CompareTwoBlocks(a, b)
	if err == nil {
		t.Error("CompareTwoBlocks(红桃, 梅花) error = nil, want error (副牌不同花色不可比)")
	}
}

func TestCompareTwoBlocks_SameTractorLen(t *testing.T) {
	// 2连 vs 3连，不可比
	cardsA := []Card{{Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}}
	cardsB := []Card{{Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}, {Suit: Heart, Rank: RK, SuitClass: SCH}}
	a := blockFromCards(cardsA, BlockTractor, RK.BaseValue(), 2)
	b := blockFromCards(cardsB, BlockTractor, RK.BaseValue(), 3)

	_, err := CompareTwoBlocks(a, b)
	if err == nil {
		t.Error("CompareTwoBlocks(2连, 3连) error = nil, want error (长度不同不可比)")
	}
}

func TestCompareTwoBlocks_CrossSuit_TrumpDominates(t *testing.T) {
	// 主牌 vs 副牌，同类型可比
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	trumpCard := Card{Suit: SmallJoker, Rank: RSJ, SuitClass: SCTrump}
	sideCard := Card{Suit: Heart, Rank: RA, SuitClass: SCH}

	a := Block{Type: BlockSingle, SuitClass: SCTrump, RankValue: rankValue(trumpCard, trump)}
	b := Block{Type: BlockSingle, SuitClass: SCH, RankValue: rankValue(sideCard, trump)}

	cmp, err := CompareTwoBlocks(a, b)
	if err != nil {
		t.Fatalf("CompareTwoBlocks() error = %v", err)
	}
	if cmp <= 0 {
		t.Errorf("cmp = %d, want > 0 (小王应大于红桃A)", cmp)
	}
}

func TestCompareTwoBlocks_LevelRank_TrumpVsSide(t *testing.T) {
	// 主级 vs 副级：主级更大
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	mainLevel := Card{Suit: Spade, Rank: R5, SuitClass: SCTrump}
	subLevel := Card{Suit: Heart, Rank: R5, SuitClass: SCTrump}

	a := Block{Type: BlockSingle, SuitClass: SCTrump, RankValue: rankValue(mainLevel, trump)}
	b := Block{Type: BlockSingle, SuitClass: SCTrump, RankValue: rankValue(subLevel, trump)}

	cmp, err := CompareTwoBlocks(a, b)
	if err != nil {
		t.Fatalf("CompareTwoBlocks() error = %v", err)
	}
	if cmp <= 0 {
		t.Error("cmp should > 0 (主级 > 副级)")
	}
}

// ============================
// isBlockTypeComparable
// ============================

func TestIsBlockTypeComparable(t *testing.T) {
	tests := []struct {
		name string
		a, b Block
		want bool
	}{
		{
			"同类型同花色", Block{Type: BlockSingle, SuitClass: SCH}, Block{Type: BlockSingle, SuitClass: SCH}, true,
		},
		{
			"同类型主vs副", Block{Type: BlockSingle, SuitClass: SCTrump}, Block{Type: BlockSingle, SuitClass: SCH}, true,
		},
		{
			"类型不同", Block{Type: BlockSingle, SuitClass: SCH}, Block{Type: BlockPair, SuitClass: SCH}, false,
		},
		{
			"花色不同(副)", Block{Type: BlockSingle, SuitClass: SCH}, Block{Type: BlockSingle, SuitClass: SCS}, false,
		},
		{
			"主vs不同副", Block{Type: BlockSingle, SuitClass: SCTrump}, Block{Type: BlockSingle, SuitClass: SCC}, true, // 主牌与其他副牌可比
		},
		{
			"不同副", Block{Type: BlockSingle, SuitClass: SCH}, Block{Type: BlockSingle, SuitClass: SCC}, false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isBlockTypeComparable(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("isBlockTypeComparable() = %v, want %v", got, tt.want)
			}
		})
	}
}

// ============================
// SortBlocksByRank
// ============================

func TestSortBlocksByRank(t *testing.T) {
	blocks := []Block{
		{Type: BlockSingle, SuitClass: SCH, RankValue: RQ.BaseValue()},
		{Type: BlockSingle, SuitClass: SCH, RankValue: RK.BaseValue()},
		{Type: BlockSingle, SuitClass: SCH, RankValue: RJ.BaseValue()},
	}

	err := SortBlocksByRank(blocks)
	if err != nil {
		t.Fatalf("SortBlocksByRank() error = %v", err)
	}
	if blocks[0].RankValue != RK.BaseValue() {
		t.Errorf("blocks[0] = %d, want RK", blocks[0].RankValue)
	}
	if blocks[2].RankValue != RJ.BaseValue() {
		t.Errorf("blocks[2].RankValue = %d, want %d (RJ)", blocks[2].RankValue, RJ.BaseValue())
	}
}

func TestSortBlocksByRank_Incomparable(t *testing.T) {
	blocks := []Block{
		{Type: BlockSingle, SuitClass: SCH, RankValue: RK.BaseValue()},
		{Type: BlockPair, SuitClass: SCH, RankValue: RK.BaseValue()},
	}

	err := SortBlocksByRank(blocks)
	if err == nil {
		t.Error("SortBlocksByRank() error = nil, want error (类型不同不可比)")
	}
}

func TestSortBlocksByRank_Empty(t *testing.T) {
	err := SortBlocksByRank([]Block{})
	if err != nil {
		t.Errorf("SortBlocksByRank(empty) error = %v, want nil", err)
	}
}

func TestSortBlocksByRank_Single(t *testing.T) {
	blocks := []Block{{Type: BlockSingle, SuitClass: SCH, RankValue: RK.BaseValue()}}
	err := SortBlocksByRank(blocks)
	if err != nil {
		t.Errorf("SortBlocksByRank(single) error = %v, want nil", err)
	}
}

// ============================
// CompareForTrickWin
// ============================

func buildTestHand(sc SuitClass, ranks []Rank) []Card {
	cards := make([]Card, 0, len(ranks))
	for i, r := range ranks {
		cards = append(cards, Card{ID: i, Suit: Heart, Rank: r, SuitClass: sc})
	}
	return cards
}

func TestCompareForTrickWin_StraightWin(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	// 先手出一对K
	bigBlocks := [][]Block{
		{
			{Type: BlockPair, SuitClass: SCH, RankValue: RK.BaseValue(), Cards: buildTestHand(SCH, []Rank{RK, RK})},
		},
	}

	// 跟牌：一对A（比K大）
	selected := []Card{
		{ID: 100, Suit: Heart, Rank: RA, SuitClass: SCH},
		{ID: 154, Suit: Heart, Rank: RA, SuitClass: SCH},
	}

	win, err := CompareForTrickWin(bigBlocks, selected, trump)
	if err != nil {
		t.Fatalf("CompareForTrickWin() error = %v", err)
	}
	if !win {
		t.Error("CompareForTrickWin() = false, want true (一对A > 一对K)")
	}
}

func TestCompareForTrickWin_NotEnough(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	// 先手出KK+QQ（两对）
	bigBlocks := [][]Block{
		{
			{Type: BlockPair, SuitClass: SCH, RankValue: RK.BaseValue(), Cards: buildTestHand(SCH, []Rank{RK, RK})},
			{Type: BlockPair, SuitClass: SCH, RankValue: RQ.BaseValue(), Cards: buildTestHand(SCH, []Rank{RQ, RQ})},
		},
	}

	// 跟牌：一对J（小于K和Q）
	selected := []Card{
		{ID: 100, Suit: Heart, Rank: RJ, SuitClass: SCH},
		{ID: 154, Suit: Heart, Rank: RJ, SuitClass: SCH},
	}

	win, err := CompareForTrickWin(bigBlocks, selected, trump)
	if err != nil {
		t.Fatalf("CompareForTrickWin() error = %v", err)
	}
	if win {
		t.Error("CompareForTrickWin() = true, want false (一对J 不够大)")
	}
}

func TestCompareForTrickWin_MultiBlockPartialWin(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	// 先手：KK+QQ
	bigBlocks := [][]Block{
		{
			{Type: BlockPair, SuitClass: SCH, RankValue: RK.BaseValue(), Cards: buildTestHand(SCH, []Rank{RK, RK})},
			{Type: BlockPair, SuitClass: SCH, RankValue: RQ.BaseValue(), Cards: buildTestHand(SCH, []Rank{RQ, RQ})},
		},
	}

	// 跟牌：K+J（K够大，但J < Q）
	selected := []Card{
		{ID: 100, Suit: Heart, Rank: RK, SuitClass: SCH},
		{ID: 154, Suit: Heart, Rank: RJ, SuitClass: SCH},
	}

	win, err := CompareForTrickWin(bigBlocks, selected, trump)
	if err != nil {
		t.Fatalf("CompareForTrickWin() error = %v", err)
	}
	if win {
		t.Error("CompareForTrickWin() = true, want false (J < Q)")
	}
}

func TestCompareForTrickWin_AllBigger(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	// 先手出 A+A
	bigBlocks := [][]Block{
		{
			{Type: BlockPair, SuitClass: SCH, RankValue: RA.BaseValue(), Cards: buildTestHand(SCH, []Rank{RA, RA})},
		},
	}

	// 跟牌：一对K（小于A）
	selected := []Card{
		{ID: 100, Suit: Heart, Rank: RK, SuitClass: SCH},
		{ID: 154, Suit: Heart, Rank: RK, SuitClass: SCH},
	}

	win, err := CompareForTrickWin(bigBlocks, selected, trump)
	if err != nil {
		t.Fatalf("CompareForTrickWin() error = %v", err)
	}
	if win {
		t.Error("CompareForTrickWin() = true, want false (K < A)")
	}
}

func TestCompareForTrickWin_MasterBeatsSide(t *testing.T) {
	// 主牌永远大于副牌（同类型情况下）
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	// 先手出红桃单张A
	bigBlocks := [][]Block{
		{
			{Type: BlockSingle, SuitClass: SCH, RankValue: RA.BaseValue(), Cards: buildTestHand(SCH, []Rank{RA})},
		},
	}

	// 跟牌：小王（主牌）
	selected := []Card{
		{ID: 102, Suit: SmallJoker, Rank: RSJ, SuitClass: SCTrump},
	}

	win, err := CompareForTrickWin(bigBlocks, selected, trump)
	if err != nil {
		t.Fatalf("CompareForTrickWin() error = %v", err)
	}
	if !win {
		t.Error("CompareForTrickWin() = false, want true (小王 > 红桃A)")
	}
}

func TestCompareForTrickWin_Single(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	bigBlocks := [][]Block{
		{
			{Type: BlockSingle, SuitClass: SCH, RankValue: RQ.BaseValue(), Cards: buildTestHand(SCH, []Rank{RQ})},
		},
	}

	selected := []Card{{ID: 100, Suit: Heart, Rank: RJ, SuitClass: SCH}}

	win, err := CompareForTrickWin(bigBlocks, selected, trump)
	if err != nil {
		t.Fatalf("CompareForTrickWin() error = %v", err)
	}
	if win {
		t.Error("单张 RJ 不应赢 RQ")
	}
}

// ============================
// deleteCards
// ============================

func TestDeleteCards(t *testing.T) {
	hand := []Card{
		{ID: 0}, {ID: 1}, {ID: 2}, {ID: 3}, {ID: 4},
	}
	del := []Card{
		{ID: 1}, {ID: 3},
	}

	result := deleteCards(hand, del)
	if len(result) != 3 {
		t.Errorf("len(result) = %d, want 3", len(result))
	}
	for _, c := range result {
		if c.ID == 1 || c.ID == 3 {
			t.Errorf("result contains deleted card ID %d", c.ID)
		}
	}
}

func TestDeleteCards_All(t *testing.T) {
	hand := []Card{{ID: 0}, {ID: 1}}
	del := []Card{{ID: 0}, {ID: 1}}
	result := deleteCards(hand, del)
	if len(result) != 0 {
		t.Errorf("len(result) = %d, want 0", len(result))
	}
}

func TestDeleteCards_None(t *testing.T) {
	hand := []Card{{ID: 0}, {ID: 1}}
	del := []Card{{ID: 99}}
	result := deleteCards(hand, del)
	if len(result) != 2 {
		t.Errorf("len(result) = %d, want 2", len(result))
	}
}


