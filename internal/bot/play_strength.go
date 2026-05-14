package bot

import (
	"sort"
	"upgrade-lan/internal/game/rules"
)

func cardPower(c rules.Card, t rules.Trump) int {
	if rules.IsBigJoker(c) {
		return 1_000_000
	}
	if rules.IsSmallJoker(c) {
		return 900_000
	}

	isTrump := c.SuitClass == rules.SCTrump
	isLevel := c.Rank == t.LevelRank
	if isLevel && isTrump {
		return 800_000 + suitColorPower(c)
	}
	if isLevel {
		return 700_000 + suitColorPower(c)
	}
	if isTrump {
		return 600_000 + c.Rank.BaseValue()*10 + suitColorPower(c)
	}
	return c.Rank.BaseValue()*10 + suitColorPower(c)
}

func suitColorPower(c rules.Card) int {
	switch c.Suit {
	case rules.Heart:
		return 4
	case rules.Spade:
		return 3
	case rules.Diamond:
		return 2
	case rules.Club:
		return 1
	default:
		return 0
	}
}

func sortByPowerDesc(cards []rules.Card, t rules.Trump) {
	sort.SliceStable(cards, func(i, j int) bool {
		pi, pj := cardPower(cards[i], t), cardPower(cards[j], t)
		if pi != pj {
			return pi > pj
		}
		return cards[i].ID > cards[j].ID
	})
}

func structuralBlocksScore(blocks [][]rules.Block) float64 {
	if len(blocks) == 0 || len(blocks[0]) == 0 {
		return 0
	}
	b := blocks[0][0]
	score := 0.0
	if b.SuitClass == rules.SCTrump {
		score += 1_000_000
	}
	switch b.Type {
	case rules.BlockTractor:
		score += 200_000 + float64(50_000*b.TractorLen)
	case rules.BlockPair:
		score += 120_000
	case rules.BlockSingle:
		score += 60_000
	}
	score += float64(b.RankValue) * 1_000
	return score
}

