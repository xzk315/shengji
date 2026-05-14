package bot

import (
	"upgrade-lan/internal/game"
	"upgrade-lan/internal/game/rules"
)

const CandidateFeatDim = 24

func BuildCandidateFeatures(st game.GameState, seat int, cardIDs []int) []float32 {
	out := make([]float32, CandidateFeatDim)
	if seat < 0 || seat > 3 {
		return out
	}
	if len(cardIDs) == 0 {
		return out
	}

	handIdx := game.NewCardIndex(st.Seats[seat].Hand)
	cards := make([]rules.Card, 0, len(cardIDs))
	for _, id := range cardIDs {
		c, ok := handIdx.Get(id)
		if !ok {
			return out
		}
		cards = append(cards, c)
	}

	n := float32(len(cards))
	out[0] = n / 10.0

	points := 0
	powerSum := 0
	powerMax := 0
	trumpN := 0
	for _, c := range cards {
		switch c.Rank {
		case rules.R5:
			points += 5
		case rules.R10, rules.RK:
			points += 10
		}
		p := cardPower(c, st.Trump.Trump)
		powerSum += p
		if p > powerMax {
			powerMax = p
		}
		if c.SuitClass == rules.SCTrump {
			trumpN++
		}
	}
	out[1] = float32(points) / 40.0
	out[2] = float32(powerSum) / 5000.0
	out[3] = float32(powerMax) / 2000.0
	out[4] = float32(trumpN) / 10.0

	sc, allSame := rules.ComputeSuitClassAllSame(cards)
	if allSame && sc != rules.SCMix && sc != rules.SCUnknown {
		out[5] = 1
		switch sc {
		case rules.SCTrump:
			out[6] = 1
		case rules.SCH:
			out[7] = 1
		case rules.SCS:
			out[8] = 1
		case rules.SCC:
			out[9] = 1
		case rules.SCD:
			out[10] = 1
		}
	}

	hasPair := float32(0)
	hasTractor := float32(0)
	tractorMaxLen := float32(0)
	blockCount := float32(0)
	if allSame && sc != rules.SCMix && sc != rules.SCUnknown {
		if groups, err := rules.DecomposeThrow(cards, st.Trump.Trump, sc); err == nil && len(groups) > 0 {
			for _, g := range groups {
				for _, b := range g {
					blockCount += 1
					switch b.Type {
					case rules.BlockPair:
						hasPair = 1
					case rules.BlockTractor:
						hasTractor = 1
						if float32(b.TractorLen) > tractorMaxLen {
							tractorMaxLen = float32(b.TractorLen)
						}
					}
				}
			}
		}
	}
	out[11] = hasPair
	out[12] = hasTractor
	out[13] = tractorMaxLen / 6.0
	out[14] = blockCount / 8.0

	leadScOh := [5]float32{}
	leadTypeOh := [3]float32{}
	leadN := float32(0)
	if st.Phase == game.PhasePlayTrick && st.Trick.LeaderSeat >= 0 && st.Trick.LeaderSeat < 4 {
		lead := st.Trick.Plays[st.Trick.LeaderSeat]
		if lead != nil {
			leadN = float32(len(lead.CardIDs))
			switch lead.SuitClass {
			case rules.SCTrump:
				leadScOh[0] = 1
			case rules.SCH:
				leadScOh[1] = 1
			case rules.SCS:
				leadScOh[2] = 1
			case rules.SCC:
				leadScOh[3] = 1
			case rules.SCD:
				leadScOh[4] = 1
			}
			if len(lead.Blocks) > 0 && len(lead.Blocks[0]) > 0 {
				b := lead.Blocks[0][0]
				switch b.Type {
				case rules.BlockSingle:
					leadTypeOh[0] = 1
				case rules.BlockPair:
					leadTypeOh[1] = 1
				case rules.BlockTractor:
					leadTypeOh[2] = 1
				}
			}
		}
	}
	out[15] = leadN / 10.0
	out[16] = leadTypeOh[0]
	out[17] = leadTypeOh[1]
	out[18] = leadTypeOh[2]
	out[19] = leadScOh[0]
	out[20] = leadScOh[1]
	out[21] = leadScOh[2]
	out[22] = leadScOh[3]
	out[23] = leadScOh[4]

	return out
}

// BuildCandidateFeaturesAny 通用的候选特征构造
func BuildCandidateFeaturesAny(st game.GameState, seat int, cardIDs []int, phase game.Phase) []float32 {
	switch phase {
	case game.PhasePlayTrick:
		return BuildCandidateFeatures(st, seat, cardIDs)
	case game.PhaseCallTrump, game.PhaseTrumpFight:
		return make([]float32, CandidateFeatDim)
	case game.PhaseBottom:
		return make([]float32, BottomFeatDim)
	default:
		return make([]float32, CandidateFeatDim)
	}
}
