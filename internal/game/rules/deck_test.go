package rules

import (
	"testing"
)

func TestNewDoubleDeck(t *testing.T) {
	deck := NewDoubleDeck()
	if len(deck) != 108 {
		t.Fatalf("NewDoubleDeck() len = %d, want 108", len(deck))
	}

	// 统计各花色数量
	counts := map[Suit]int{}
	for _, c := range deck {
		counts[c.Suit]++
	}

	// 每副牌：黑桃13 + 红桃13 + 梅花13 + 方块13 + 小王1 + 大王1 = 54
	// 双副牌：2 * 54 = 108
	if counts[Spade] != 26 {
		t.Errorf("Spade count = %d, want 26", counts[Spade])
	}
	if counts[Heart] != 26 {
		t.Errorf("Heart count = %d, want 26", counts[Heart])
	}
	if counts[Diamond] != 26 {
		t.Errorf("Diamond count = %d, want 26", counts[Diamond])
	}
	if counts[Club] != 26 {
		t.Errorf("Club count = %d, want 26", counts[Club])
	}
	if counts[SmallJoker] != 2 {
		t.Errorf("SmallJoker count = %d, want 2", counts[SmallJoker])
	}
	if counts[BigJoker] != 2 {
		t.Errorf("BigJoker count = %d, want 2", counts[BigJoker])
	}
}

func TestDeal(t *testing.T) {
	deck := NewDoubleDeck()
	hands, bottom := Deal(deck)

	// 每人25张，底牌8张，总计 25*4+8 = 108
	if len(bottom) != 8 {
		t.Fatalf("Deal() bottom len = %d, want 8", len(bottom))
	}
	for i, h := range hands {
		if len(h) != 25 {
			t.Errorf("Deal() hands[%d] len = %d, want 25", i, len(h))
		}
	}

	// 检查所有牌 ID 唯一
	ids := map[int]bool{}
	for _, h := range hands {
		for _, c := range h {
			if ids[c.ID] {
				t.Errorf("duplicate card ID %d in hands", c.ID)
			}
			ids[c.ID] = true
		}
	}
	for _, c := range bottom {
		if ids[c.ID] {
			t.Errorf("duplicate card ID %d in bottom", c.ID)
		}
		ids[c.ID] = true
	}
	if len(ids) != 108 {
		t.Errorf("total unique IDs = %d, want 108", len(ids))
	}
}

func TestShuffleInPlace(t *testing.T) {
	deck1 := NewDoubleDeck()
	deck2 := NewDoubleDeck()

	// 记录 deck1 原始 ID 顺序
	origIDs := make([]int, 108)
	for i, c := range deck1 {
		origIDs[i] = c.ID
	}

	ShuffleInPlace(deck1)

	// 洗牌后长度不变
	if len(deck1) != 108 {
		t.Fatalf("ShuffleInPlace() len = %d, want 108", len(deck1))
	}

	// deck2 未洗牌，应该与原始顺序相同
	same := true
	for i := range deck2 {
		if deck2[i].ID != origIDs[i] {
			same = false
			break
		}
	}
	if !same {
		t.Error("deck2 should not have been shuffled")
	}

	// deck1 洗牌后，ID 集合不变
	ids := map[int]bool{}
	for _, c := range deck1 {
		ids[c.ID] = true
	}
	if len(ids) != 108 {
		t.Errorf("after shuffle, unique IDs = %d, want 108", len(ids))
	}
}
