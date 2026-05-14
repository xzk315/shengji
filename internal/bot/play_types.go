package bot

import (
	"sort"
	"strconv"
	"strings"

	"upgrade-lan/internal/game/rules"
)

type playCandidate struct {
	cardIDs []int
	score   float64
	kind    string
}

func (c playCandidate) key() string {
	ids := append([]int(nil), c.cardIDs...)
	sort.Ints(ids)
	sb := strings.Builder{}
	sb.WriteString(strconv.Itoa(len(ids)))
	sb.WriteByte(':')
	for i, id := range ids {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.Itoa(id))
	}
	return sb.String()
}

func hasDupSorted(ids []int) bool {
	for i := 1; i < len(ids); i++ {
		if ids[i] == ids[i-1] {
			return true
		}
	}
	return false
}

// TrumpCandidate 定主/改主/攻主候选
type TrumpCandidate struct {
	Kind     string     `json:"kind"` // "call_trump", "change_trump", "attack_trump", "pass"
	JokerID  int        `json:"jokerId,omitempty"`
	LevelIDs []int      `json:"levelIds,omitempty"`
	JokerIDs []int      `json:"jokerIds,omitempty"`
	Suit     rules.Suit `json:"suit,omitempty"`
	Score    float64    `json:"score"`
}

// BottomCandidate 扣底候选
type BottomCandidate struct {
	DiscardIDs []int     `json:"discardIds"`
	Features   []float32 `json:"-"`
	Score      float64   `json:"score"`
}
