package rules

import "fmt"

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
