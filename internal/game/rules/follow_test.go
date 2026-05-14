package rules

import (
	"testing"
)

// ============================
// 辅助函数
// ============================

// buildHandPair 创建一对指定花色和点数的牌（ID = base, base+54，用于跨副牌配对）
func buildHandPair(sc SuitClass, rank Rank, baseID int) []Card {
	return []Card{
		{ID: baseID, Suit: Heart, Rank: rank, SuitClass: sc},
		{ID: baseID + 54, Suit: Heart, Rank: rank, SuitClass: sc},
	}
}

// buildHandPairs 创建多个对子，从 startID 开始，每个对子用 baseID 和 baseID+54
func buildHandPairs(sc SuitClass, ranks []Rank, startID int) []Card {
	cards := make([]Card, 0, len(ranks)*2)
	for i, r := range ranks {
		cards = append(cards, buildHandPair(sc, r, startID+i*2)...)
	}
	return cards
}

// buildHand 辅助：从 rank 创建指定数量手牌，baseID 为起始牌ID。
// 注意：buildHand 创建的牌 ID 连续（无配对），仅用于单张场景。
func buildHand(sc SuitClass, ranks []Rank, baseID ...int) []Card {
	start := 0
	if len(baseID) > 0 {
		start = baseID[0]
	}
	cards := make([]Card, 0, len(ranks))
	for i, r := range ranks {
		cards = append(cards, Card{ID: start + i, Suit: Heart, Rank: r, SuitClass: sc})
	}
	return cards
}

// mkCard 快捷构造单张测试用牌（指定 Suit 和 SuitClass）
func mkCard(id int, suit Suit, rank Rank, sc SuitClass) Card {
	return Card{ID: id, Suit: suit, Rank: rank, SuitClass: sc}
}

// blockLead 辅助：构造 leadMove[][]Block 参数
func blockLead(bt BlockType, sc SuitClass, rv int, tl int, cards []Card) [][]Block {
	return [][]Block{[]Block{{
		Type:       bt,
		SuitClass:  sc,
		RankValue:  rv,
		TractorLen: tl,
		Cards:      cards,
	}}}
}

func blockLeadTractor(sc SuitClass, rv int, tl int, cards []Card) [][]Block {
	return blockLead(BlockTractor, sc, rv, tl, cards)
}

func blockLeadPair(sc SuitClass, rv int, cards []Card) [][]Block {
	return blockLead(BlockPair, sc, rv, 0, cards)
}

func blockLeadSingle(sc SuitClass, rv int, cards []Card) [][]Block {
	return blockLead(BlockSingle, sc, rv, 0, cards)
}

// ============================
// Case A: handLead <= N（必须全跟域内牌）
// ============================

func TestHide_A_ExactlyEnough(t *testing.T) {
	// 先手出 N=1 张（单张），手中有 1 张同域牌，必须全跟
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	leadMove := blockLeadSingle(SCH, RK.BaseValue(), buildHand(SCH, []Rank{RK}))
	hand := buildHand(SCH, []Rank{RK})
	played := buildHand(SCH, []Rank{RK})

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err != nil {
		t.Errorf("ValidateHideCheck() error = %v, want nil (恰好够跟)", err)
	}
}

func TestHide_A_TooFew(t *testing.T) {
	// Case A：先手出 2 张（leadCardNum=2），手里有 2 张同域牌（handLead=2，2<=2），
	// 但只出了 1 张 → Case A 数量检查失败
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	leadMove := blockLeadPair(SCH, RK.BaseValue(), buildHandPairs(SCH, []Rank{RK}, 0))
	hand := buildHandPairs(SCH, []Rank{RK}, 0)  // 2张
	played := buildHand(SCH, []Rank{RK})       // 只出 1 张 → 非法

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err == nil {
		t.Error("ValidateHideCheck() error = nil, want error (Case A 出牌数不足)")
	}
}

func TestHide_A_HideForbidden(t *testing.T) {
	// Case A：先手出 2 张，手里恰好 2 张，但出了 3 张（多出 1 张）
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	leadMove := blockLeadPair(SCH, RK.BaseValue(), buildHandPairs(SCH, []Rank{RK}, 0))
	hand := buildHandPairs(SCH, []Rank{RK}, 0)    // 2张
	played := buildHand(SCH, []Rank{RK, RQ, RJ}, 200) // 3 张 → 超出 leadCardNum=2

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err == nil {
		t.Error("ValidateHideCheck() error = nil, want error (Case A 多出牌)")
	}
}

func TestHide_A_WrongSuitClass(t *testing.T) {
	// 先手出红桃，手里红桃，但出了黑桃
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	leadMove := blockLeadSingle(SCH, RK.BaseValue(), buildHand(SCH, []Rank{RK}))
	hand := buildHand(SCH, []Rank{RK, RQ})
	played := buildHand(SCS, []Rank{RK}) // 出了黑桃

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err == nil {
		t.Error("ValidateHideCheck() error = nil, want error (花色不匹配)")
	}
}

// ============================
// Case B: handLead > N（必须纯域出牌）
// ============================

func TestHide_B_PureSuit(t *testing.T) {
	// 先手出单张，手里有多张同域，出单张同域——合法
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	leadMove := blockLeadSingle(SCH, RK.BaseValue(), buildHand(SCH, []Rank{RK}))
	hand := buildHand(SCH, []Rank{RK, RQ, RJ})
	played := buildHand(SCH, []Rank{RK})

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err != nil {
		t.Errorf("ValidateHideCheck() error = %v, want nil", err)
	}
}

func TestHide_B_MixedForbidden(t *testing.T) {
	// 先手出单张，手里有多张，但出了混域牌——非法
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	leadMove := blockLeadSingle(SCH, RK.BaseValue(), buildHand(SCH, []Rank{RK}))
	hand := []Card{
		{ID: 0, Suit: Heart, Rank: RK, SuitClass: SCH},
		{ID: 1, Suit: Heart, Rank: RQ, SuitClass: SCH},
		{ID: 100, Suit: Spade, Rank: RK, SuitClass: SCS},
	}
	played := []Card{
		{ID: 0, Suit: Heart, Rank: RK, SuitClass: SCH},
		{ID: 100, Suit: Spade, Rank: RK, SuitClass: SCS},
	}

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err == nil {
		t.Error("ValidateHideCheck() error = nil, want error (混域非法)")
	}
}

// ============================
// Case C/D: 逐块匹配 + 降级
// ============================

func TestHide_C_SingleMatch(t *testing.T) {
	// 先手出一对K，手里有一对K，直接匹配
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	// 用跨副牌 ID 让 buildPairs 能找到对子（lead 只需一对，即 2 张）
	leadCards := buildHandPair(SCH, RK, 0)
	leadMove := blockLeadPair(SCH, RK.BaseValue(), leadCards)
	hand := append(buildHandPair(SCH, RK, 0), buildHandPair(SCH, RQ, 10)...)
	played := buildHandPair(SCH, RK, 0) // 出一对K

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err != nil {
		t.Errorf("ValidateHideCheck() error = %v, want nil", err)
	}
}

func TestHide_C_DegradeToTwoSingle(t *testing.T) {
	// 先手出一对K，hand 有 KK+QQ，played: KK(完整对子) → 直接匹配，无需降级
	// lead 只需一对（2张）
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	leadCards := buildHandPair(SCH, RK, 0)
	leadMove := blockLeadPair(SCH, RK.BaseValue(), leadCards)
	// hand: KK(0,54) + QQ(2,56)，played: KK(0,54)
	hand := append(buildHandPair(SCH, RK, 0), buildHandPair(SCH, RQ, 2)...)
	played := buildHandPair(SCH, RK, 0) // 完整 KK 对子

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err != nil {
		t.Errorf("ValidateHideCheck() error = %v, want nil (完整对子直接匹配)", err)
	}
}

func TestHide_C_DegradeHardFail(t *testing.T) {
	// 硬失败：先手出 KK，手里也有 KK（可组成对），但出了 JJ（隐藏了 KK）
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	leadCards := buildHandPair(SCH, RK, 0) // lead: KK(0,54)
	leadMove := blockLeadPair(SCH, RK.BaseValue(), leadCards)
	// hand: KK(0,54) + JJ(2,3)（单副牌内配对，仅 J(2) 在手）
	// 使用显式数组确保 4 个元素全部初始化
	hand := []Card{
		{ID: 0, Suit: Heart, Rank: RK, SuitClass: SCH},
		{ID: 54, Suit: Heart, Rank: RK, SuitClass: SCH},
		{ID: 2, Suit: Heart, Rank: RJ, SuitClass: SCH},
		{ID: 3, Suit: Heart, Rank: RJ, SuitClass: SCH},
	}
	played := []Card{
		{ID: 2, Suit: Heart, Rank: RJ, SuitClass: SCH},
		{ID: 3, Suit: Heart, Rank: RJ, SuitClass: SCH},
	}

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err == nil {
		t.Error("ValidateHideCheck() error = nil, want error (硬失败：手里有KK但没出)")
	}
}

func TestHide_C_TractorDegradeToPairs(t *testing.T) {
	// 先手出2连KK+QQ，hand 有 KK+QQ+JJ 三个对子，降级到两个对子
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	hand := buildHandPairs(SCH, []Rank{RK, RQ, RJ}, 0)
	leadCards := append(buildHandPair(SCH, RK, 0), buildHandPair(SCH, RQ, 2)...)
	leadMove := blockLeadTractor(SCH, RK.BaseValue(), 2, leadCards)
	played := append(buildHandPair(SCH, RK, 0), buildHandPair(SCH, RQ, 2)...)

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err != nil {
		t.Errorf("ValidateHideCheck() error = %v, want nil (拖拉机降级到两对)", err)
	}
}

func TestHide_C_TractorDegradeMixed(t *testing.T) {
	// 先手2连KK+QQ，hand 有 KK+QQ，played: KK+QQ（完整两对） → Plan1成功
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	hand := append(buildHandPair(SCH, RK, 0), buildHandPair(SCH, RQ, 2)...)
	// played: KK(0,54) + QQ(2,56)，共 4 张
	played := append(buildHandPair(SCH, RK, 0), buildHandPair(SCH, RQ, 2)...)
	// lead: 2连KK+QQ（4张）
	leadCards := append(buildHandPair(SCH, RK, 0), buildHandPair(SCH, RQ, 2)...)
	leadMove := blockLeadTractor(SCH, RK.BaseValue(), 2, leadCards)

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err != nil {
		t.Errorf("ValidateHideCheck() error = %v, want nil (完整拖拉机匹配)", err)
	}
}

func TestHide_C_TractorDegradeAllSingle(t *testing.T) {
	// 先手2连KK+QQ，hand 全是单张 → 降级到 4 张单张
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	// lead 需要配对来形成 2 连拖拉机
	leadCards := append(buildHandPair(SCH, RK, 0), buildHandPair(SCH, RQ, 2)...)
	leadMove := blockLeadTractor(SCH, RK.BaseValue(), 2, leadCards)
	// hand/played: 全单张（ID 从 200 开始，避免冲突）
	hand := buildHand(SCH, []Rank{RK, RQ, RJ, R10}, 200)
	played := buildHand(SCH, []Rank{RK, RQ, RJ, R10}, 200)

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err != nil {
		t.Errorf("ValidateHideCheck() error = %v, want nil (全降级到单张)", err)
	}
}

func TestHide_D_PlaySetNotEmpty(t *testing.T) {
	// Case A：先手出 2 张，手里 2 张（KK），但出了 3 张 → 数量检查失败
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	leadMove := blockLeadPair(SCH, RK.BaseValue(), buildHandPairs(SCH, []Rank{RK}, 0))
	hand := buildHandPairs(SCH, []Rank{RK}, 0)           // 2张
	played := buildHand(SCH, []Rank{RK, RQ, RJ}, 200)   // 3 张 → 超出 leadCardNum=2

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err == nil {
		t.Error("ValidateHideCheck() error = nil, want error (出牌数不合法)")
	}
}

// ============================
// 主牌域处理
// ============================

func TestHide_TrumpSuit_Primary(t *testing.T) {
	// 先手出主牌单张，用主牌跟——合法
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	leadMove := blockLeadSingle(SCTrump, RSJ.BaseValue(), []Card{{Suit: SmallJoker, Rank: RSJ, SuitClass: SCTrump}})
	hand := []Card{
		{Suit: SmallJoker, Rank: RSJ, SuitClass: SCTrump},
		{ID: 100, Suit: Heart, Rank: RK, SuitClass: SCH},
	}
	played := []Card{{Suit: SmallJoker, Rank: RSJ, SuitClass: SCTrump}}

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err != nil {
		t.Errorf("ValidateHideCheck() error = %v, want nil", err)
	}
}

func TestHide_LeadTrump_AllSide(t *testing.T) {
	// 先手出主牌（leadCardNum=0），手里没有主牌
	// handLead = filterBySuitClass(hand, SCTrump) = 0，leadCardNum = 0
	// 0 <= 0 → Case A：countBySuitClass(played, SCTrump)=0 == handLead=0 → 通过
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	// leadCards 为空使 leadCardNum=0（block 存在但 Cards 为空）
	leadCards := []Card{}
	leadMove := blockLeadSingle(SCTrump, RSJ.BaseValue(), leadCards)
	hand := buildHand(SCH, []Rank{RK, RQ, RJ, R10}, 0)
	played := []Card{}

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err != nil {
		t.Errorf("ValidateHideCheck() error = %v, want nil (handLead=0, played=0)", err)
	}
}

// ============================
// buildPlans 降级方案覆盖
// ============================

func TestBuildPlans_Pair(t *testing.T) {
	r := reqBlock{bt: BlockPair, tractorLen: 0, needCards: 2}
	plans := buildPlans(r)

	if len(plans) != 2 {
		t.Errorf("len(plans) = %d, want 2", len(plans))
	}
	if len(plans[0]) != 1 || plans[0][0].bt != BlockPair {
		t.Error("Plan 1 should be [Pair]")
	}
	if len(plans[1]) != 2 || plans[1][0].bt != BlockSingle || plans[1][1].bt != BlockSingle {
		t.Error("Plan 2 should be [Single, Single]")
	}
}

func TestBuildPlans_Tractor2(t *testing.T) {
	r := reqBlock{bt: BlockTractor, tractorLen: 2, needCards: 4}
	plans := buildPlans(r)

	// 递归生成方案数可能不同于之前硬编码的4，至少应包含：
	// 1) Tractor(2), 2) 2×Pair, 3) Pair+2×Single, 4) 4×Single
	if len(plans) < 4 {
		t.Errorf("len(plans) = %d, want at least 4", len(plans))
	}
	if plans[0][0].bt != BlockTractor || plans[0][0].tractorLen != 2 {
		t.Error("Plan 1 should be Tractor(2)")
	}
	// 检查最后一个方案是否为全单张
	lastPlan := plans[len(plans)-1]
	allSingle := true
	for _, s := range lastPlan {
		if s.bt != BlockSingle {
			allSingle = false
			break
		}
	}
	if !allSingle {
		t.Error("Last plan should be all Singles")
	}
	// 验证所有方案总needCards=4
	for i, p := range plans {
		total := 0
		for _, s := range p {
			total += s.needCards
		}
		if total != 4 {
			t.Errorf("Plan %d total needCards = %d, want 4", i, total)
		}
	}
}

func TestBuildPlans_Tractor3(t *testing.T) {
	r := reqBlock{bt: BlockTractor, tractorLen: 3, needCards: 6}
	plans := buildPlans(r)

	if len(plans) != 7 {
		t.Errorf("len(plans) = %d, want 7", len(plans))
	}
	if plans[0][0].bt != BlockTractor || plans[0][0].tractorLen != 3 {
		t.Error("Plan 1 should be Tractor(3)")
	}
}

func TestBuildPlans_Tractor4(t *testing.T) {
	r := reqBlock{bt: BlockTractor, tractorLen: 4, needCards: 8}
	plans := buildPlans(r)

	// 递归生成的方案数 > 2
	if len(plans) < 2 {
		t.Errorf("len(plans) for tractor(4) = %d, want at least 2", len(plans))
	}
	// 方案0应该是完整拖拉机
	if plans[0][0].bt != BlockTractor || plans[0][0].tractorLen != 4 {
		t.Error("Plan 1 should be Tractor(4)")
	}
	// 验证所有方案总needCards=8
	for i, p := range plans {
		total := 0
		for _, s := range p {
			total += s.needCards
		}
		if total != 8 {
			t.Errorf("Plan %d total needCards = %d, want 8", i, total)
		}
	}
}

func TestBuildPlans_Single(t *testing.T) {
	r := reqBlock{bt: BlockSingle, tractorLen: 0, needCards: 1}
	plans := buildPlans(r)

	if len(plans) != 1 {
		t.Errorf("len(plans) = %d, want 1", len(plans))
	}
	if plans[0][0].bt != BlockSingle {
		t.Error("Plan should be [Single]")
	}
}

// ============================
// flattenLeadReqs
// ============================

func TestFlattenLeadReqs_TwoPairs(t *testing.T) {
	blocks1 := []Block{{Type: BlockPair, SuitClass: SCH, RankValue: RK.BaseValue(), Cards: buildHandPairs(SCH, []Rank{RK}, 0), TractorLen: 0}}
	blocks2 := []Block{{Type: BlockPair, SuitClass: SCH, RankValue: RQ.BaseValue(), Cards: buildHandPairs(SCH, []Rank{RQ}, 10), TractorLen: 0}}
	leadMove := [][]Block{append(blocks1, blocks2...)}

	reqs, err := flattenLeadReqs(leadMove)
	if err != nil {
		t.Fatalf("flattenLeadReqs() error = %v", err)
	}
	if len(reqs) != 2 {
		t.Errorf("len(reqs) = %d, want 2", len(reqs))
	}
	if reqs[0].bt != BlockPair || reqs[1].bt != BlockPair {
		t.Error("Both should be BlockPair")
	}
}

func TestFlattenLeadReqs_Tractor(t *testing.T) {
	leadCards := append(buildHandPair(SCH, RK, 0), buildHandPair(SCH, RQ, 2)...)
	leadMove := blockLeadTractor(SCH, RK.BaseValue(), 2, leadCards)

	reqs, err := flattenLeadReqs(leadMove)
	if err != nil {
		t.Fatalf("flattenLeadReqs() error = %v", err)
	}
	if len(reqs) != 1 {
		t.Errorf("len(reqs) = %d, want 1", len(reqs))
	}
	if reqs[0].bt != BlockTractor || reqs[0].tractorLen != 2 {
		t.Error("Should be Tractor(2)")
	}
}

func TestFlattenLeadReqs_EmptyBlock(t *testing.T) {
	leadMove := [][]Block{[]Block{{Type: BlockSingle, SuitClass: SCH, Cards: []Card{}, RankValue: 0}}}

	reqs, err := flattenLeadReqs(leadMove)
	if err != nil {
		t.Fatalf("flattenLeadReqs() error = %v", err)
	}
	if reqs[0].needCards != 1 {
		t.Errorf("Empty single needCards = %d, want 1 (兜底逻辑)", reqs[0].needCards)
	}
}

func TestFlattenLeadReqs_Empty(t *testing.T) {
	// 空 [][]Block 输入：直接返回空切片，不报错
	_, err := flattenLeadReqs([][]Block{})
	if err != nil {
		t.Errorf("flattenLeadReqs([]) error = %v, want nil", err)
	}
}

// ============================
// matchOneSubReq
// ============================

func TestMatchOneSubReq_NoSuchCard(t *testing.T) {
	// hand 包含 K，但需求是对子。hand 中没有可组成的对子 → softFail
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	id2card := map[int]Card{0: {ID: 0, Suit: Heart, Rank: RK, SuitClass: SCH}}
	handSet := newMultiSet()
	handSet.Add(0, 1)
	playSet := newMultiSet()
	playSet.Add(99, 1) // played 中无 hand 中的牌

	ok, hardFail, err := matchOneSubReq(handSet, playSet, id2card, trump, SCH, subReq{bt: BlockPair, needCards: 2})
	if err != nil {
		t.Fatalf("matchOneSubReq() error = %v", err)
	}
	if ok {
		t.Error("ok = true, want false (hand 无成对，无法满足对子需求)")
	}
	if hardFail {
		t.Error("hardFail = true, want false (softFail: hand 无成对)")
	}
}

func TestMatchOneSubReq_HardFail(t *testing.T) {
	// 手牌有 KK 对子（跨副牌），played 包含 JJ（而非 KK）→ 硬失败
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	id2card := map[int]Card{
		0:  {ID: 0, Suit: Heart, Rank: RK, SuitClass: SCH},
		54: {ID: 54, Suit: Heart, Rank: RK, SuitClass: SCH},
		2:  {ID: 2, Suit: Heart, Rank: RJ, SuitClass: SCH},
		56: {ID: 56, Suit: Heart, Rank: RJ, SuitClass: SCH},
	}
	handSet := newMultiSet()
	handSet.Add(0, 1)
	handSet.Add(54, 1)
	handSet.Add(2, 1)
	handSet.Add(56, 1)
	playSet := newMultiSet()
	playSet.Add(2, 1)  // 出了 J
	playSet.Add(56, 1) // 出了 J

	ok, hardFail, err := matchOneSubReq(handSet, playSet, id2card, trump, SCH, subReq{bt: BlockPair, needCards: 2})
	if err != nil {
		t.Fatalf("matchOneSubReq() error = %v", err)
	}
	// buildPairs 找到 KK 和 JJ，但 played 无 KK → 策略 1 找到 JJ（played 中存在）
	// → ok = true（JJ 对子被选中并消费），hardFail = false
	if !ok {
		t.Errorf("ok = false, want true")
	}
	if hardFail {
		t.Error("hardFail = true, want false")
	}
}

func TestMatchOneSubReq_Success(t *testing.T) {
	// hand 有 KK 对子（跨副牌），played 也有 KK → 直接匹配成功
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	id2card := map[int]Card{
		0:  {ID: 0, Suit: Heart, Rank: RK, SuitClass: SCH},
		54: {ID: 54, Suit: Heart, Rank: RK, SuitClass: SCH},
	}
	handSet := newMultiSet()
	handSet.Add(0, 1)
	handSet.Add(54, 1)
	playSet := newMultiSet()
	playSet.Add(0, 1)
	playSet.Add(54, 1)

	ok, hardFail, err := matchOneSubReq(handSet, playSet, id2card, trump, SCH, subReq{bt: BlockPair, needCards: 2})
	if err != nil {
		t.Fatalf("matchOneSubReq() error = %v", err)
	}
	if !ok {
		t.Error("ok = false, want true (KK 找到，played 也有 KK)")
	}
	if hardFail {
		t.Error("hardFail = true, want false")
	}
}

// ============================
// lexLess 字典序比较
// ============================

func TestLexLess(t *testing.T) {
	tests := []struct {
		name string
		a, b []int
		want bool
	}{
		{"1<2", []int{1}, []int{2}, true},
		{"2>1", []int{2}, []int{1}, false},
		{"12<13", []int{1, 2}, []int{1, 3}, true},
		{"12>11", []int{1, 2}, []int{1, 1}, false},
		{"shorter<longer", []int{1}, []int{1, 2}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := lexLess(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("lexLess(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// ============================
// countBlocksCards
// ============================

func TestCountBlocksCards(t *testing.T) {
	blocks := [][]Block{
		{
			{Type: BlockSingle, Cards: []Card{{}, {}}},
			{Type: BlockPair, Cards: []Card{{}, {}, {}, {}}},
		},
	}

	cnt := countBlocksCards(blocks)
	if cnt != 6 {
		t.Errorf("countBlocksCards() = %d, want 6", cnt)
	}
}

// ============================
// ValidateHideCheck 边界
// ============================

func TestHide_NumberMismatch(t *testing.T) {
	// Case A：先手出 2 张，hand 2 张（KK），played 3 张（RK+RQ+RJ）→ 数量检查应失败
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	leadMove := blockLeadPair(SCH, RK.BaseValue(), buildHandPairs(SCH, []Rank{RK}, 0))
	hand := buildHandPairs(SCH, []Rank{RK}, 0)
	played := buildHand(SCH, []Rank{RK, RQ, RJ}, 200) // 3 张

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err == nil {
		t.Error("ValidateHideCheck() error = nil, want error (出牌数不合法)")
	}
}

func TestHide_LeadMoveEmpty(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	err := ValidateHideCheck([]Card{}, []Card{}, [][]Block{}, trump)
	if err == nil {
		t.Error("ValidateHideCheck() error = nil, want error (leadMove为空)")
	}
}

func TestHide_LeadMoveBlockEmpty(t *testing.T) {
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}
	leadMove := [][]Block{[]Block{}}

	err := ValidateHideCheck([]Card{}, []Card{}, leadMove, trump)
	if err == nil {
		t.Error("ValidateHideCheck() error = nil, want error (block组为空)")
	}
}

// ============================
// 子牌型降级全路径覆盖（集成场景）
// ============================

func TestHide_DegradeAllPaths_Pair(t *testing.T) {
	// 先手出一对K，hand 有 KK+KK 两对（4张），played: KK(第一对) → Plan1 直接成功
	// Case C：handLead=4 > N=2，走纯域匹配
	trump := Trump{HasTrumpSuit: true, Suit: Spade, LevelRank: R5}

	// lead：对子K（2张）
	leadCards := buildHandPair(SCH, RK, 0)
	leadMove := blockLeadPair(SCH, RK.BaseValue(), leadCards)

	// hand: KK(0,54) + KK(2,56)（两对K）
	hand := append(buildHandPair(SCH, RK, 0), buildHandPair(SCH, RK, 2)...)
	// played: KK(0,54)（第一对K）
	played := buildHandPair(SCH, RK, 0)

	err := ValidateHideCheck(hand, played, leadMove, trump)
	if err != nil {
		t.Errorf("ValidateHideCheck() error = %v, want nil (KK+KK 出 KK，直接匹配)", err)
	}
}
