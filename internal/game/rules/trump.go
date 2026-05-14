package rules

import "fmt"

// ValidateCallTrump 定主条件：
// 红主：红大王 + 红色级牌（♥/♦）
// 黑主：黑小王 + 黑色级牌（♠/♣）
func ValidateCallTrump(teamLevel Rank, joker Card, levelCards []Card) (trumpSuit Suit, locked bool, err error) {
	// 级牌必须是本队级牌
	for _, lc := range levelCards {
		if !isNormal(lc) || lc.Rank != teamLevel {
			return "", false, fmt.Errorf("级牌选择有误，应为%s", string(teamLevel))
		}
	}
	// 级牌花色必须一致（定主花色由级牌决定）
	trumpSuit = levelCards[0].Suit
	if len(levelCards) == 2 && levelCards[1].Suit != trumpSuit {
		return "", false, fmt.Errorf("级牌花色不一致")
	}
	// Joker + color constraint
	if IsBigJoker(joker) && !isRedSuit(trumpSuit) {
		return "", false, fmt.Errorf("王和级牌颜色不一致")
	}
	if IsSmallJoker(joker) && !isBlackSuit(trumpSuit) {
		return "", false, fmt.Errorf("王和级牌颜色不一致")
	}
	// 锁主：同色王 + 一对级牌（len==2 且同花色自然成立）
	if len(levelCards) == 2 {
		locked = true
	}
	return trumpSuit, locked, nil
}

func ValidateChangeTrump(LevelRank Rank, joker Card, c1 Card, c2 Card) (trumpSuit Suit, err error) {
	if !isNormal(c1) || !isNormal(c2) {
		return "", fmt.Errorf("改主牌非法")
	}
	if c1.Rank != LevelRank || c2.Rank != LevelRank {
		return "", fmt.Errorf("改主牌非法")
	}
	if c1.Suit != c2.Suit {
		return "", fmt.Errorf("改主牌非法")
	}
	if !IsBigJoker(joker) && !IsSmallJoker(joker) {
		return "", fmt.Errorf("改主牌非法")
	}
	if IsBigJoker(joker) && !(c1.Suit == Heart || c1.Suit == Diamond) {
		return "", fmt.Errorf("改主牌非法")
	}
	if IsSmallJoker(joker) && !(c1.Suit == Spade || c1.Suit == Club) {
		return "", fmt.Errorf("改主牌非法")
	}
	return c1.Suit, nil
}

func ValidateAttackTrump(j1 Card, j2 Card) (err error) {
	if j1.Suit != j2.Suit || (!IsBigJoker(j1) && !IsSmallJoker(j1)) {
		return fmt.Errorf("攻主牌非法")
	}
	return nil
}

// ValidateCallTrumpV2 校验亮主：一张本组级牌
func ValidateCallTrumpV2(hand []Card, cardID int, teamLevel Rank, usedMap map[int]bool) error {
	if usedMap[cardID] {
		return fmt.Errorf("该牌已在本局使用过")
	}
	for _, c := range hand {
		if c.ID == cardID {
			if c.Rank != teamLevel {
				return fmt.Errorf("必须使用本组级牌(%s)，当前为%s", teamLevel, c.Rank)
			}
			return nil
		}
	}
	return fmt.Errorf("手牌中没有此牌")
}

// ValidateFightTrumpV2 校验反主
// 返回: isJokerPair, suit, error
func ValidateFightTrumpV2(hand []Card, cardIDs []int, usedMap map[int]bool) (isJokerPair bool, suit Suit, err error) {
	if len(cardIDs) != 2 {
		return false, "", fmt.Errorf("需要2张牌")
	}
	c1 := FindCardByID(hand, cardIDs[0])
	c2 := FindCardByID(hand, cardIDs[1])
	if c1 == nil || c2 == nil {
		return false, "", fmt.Errorf("手牌中没有此牌")
	}
	if usedMap[cardIDs[0]] || usedMap[cardIDs[1]] {
		return false, "", fmt.Errorf("该牌已在本局使用过")
	}
	// 一对大王
	if IsBigJoker(*c1) && IsBigJoker(*c2) {
		return true, "", nil
	}
	// 一对小王
	if IsSmallJoker(*c1) && IsSmallJoker(*c2) {
		return true, "", nil
	}
	// 一对同花色级牌
	if c1.Rank == c2.Rank && c1.Suit == c2.Suit {
		return false, c1.Suit, nil
	}
	return false, "", fmt.Errorf("非法反主牌型：需要一对级牌(同花色)或一对王")
}

// ValidateSelfProtect 校验自保：同花色另一张级牌
func ValidateSelfProtect(hand []Card, cardID int, trumpSuit Suit, teamLevel Rank, usedMap map[int]bool) error {
	c := FindCardByID(hand, cardID)
	if c == nil {
		return fmt.Errorf("手牌中没有此牌")
	}
	if usedMap[cardID] {
		return fmt.Errorf("该牌已在本局使用过")
	}
	if c.Rank != teamLevel {
		return fmt.Errorf("必须使用本组级牌(%s)", teamLevel)
	}
	if c.Suit != trumpSuit {
		return fmt.Errorf("必须与主花色(%s)相同", trumpSuit)
	}
	return nil
}

func FindCardByID(hand []Card, id int) *Card {
	for i := range hand {
		if hand[i].ID == id {
			return &hand[i]
		}
	}
	return nil
}
