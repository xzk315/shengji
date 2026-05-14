package bot

import (
	"upgrade-lan/internal/game"
	"upgrade-lan/internal/game/rules"
)

const ObsDim = 191

var (
	allRanks = []rules.Rank{rules.R2, rules.R3, rules.R4, rules.R5, rules.R6, rules.R7, rules.R8, rules.R9, rules.R10, rules.RJ, rules.RQ, rules.RK, rules.RA}
	allSC    = []rules.SuitClass{rules.SCTrump, rules.SCH, rules.SCS, rules.SCC, rules.SCD}
	rankIdx  map[rules.Rank]int
	scIdx    map[rules.SuitClass]int
)

func init() {
	rankIdx = make(map[rules.Rank]int, len(allRanks))
	for i, r := range allRanks {
		rankIdx[r] = i
	}
	scIdx = make(map[rules.SuitClass]int, len(allSC))
	for i, sc := range allSC {
		scIdx[sc] = i
	}
}

// EncodeState 将 GameState 从 seat 视角编码为固定维度特征向量
func EncodeState(st game.GameState, seat int) []float32 {
	if seat < 0 || seat > 3 {
		return make([]float32, ObsDim)
	}

	out := make([]float32, 0, ObsDim)
	// 手牌分布: 5×13 = 65
	out = append(out, encodeHandDist(st.Seats[seat].Hand)...)
	// 玩家视角: 4
	out = append(out, oneHot(seat, 4)...)
	// 队伍: 2
	out = append(out, oneHot(st.Seats[seat].Team, 2)...)
	// 阶段: 8
	out = append(out, oneHot(phaseIndex(st.Phase), 8)...)
	// 级牌等级: 13
	out = append(out, oneHot(levelRankIndex(st.Trump.LevelRank), 13)...)
	// 主花色: 5
	out = append(out, encodeTrumpSuit(st.Trump)...)
	// 各座状态: 4×3 = 12
	for i := 0; i < 4; i++ {
		s := st.Seats[i]
		if s.UID != "" {
			if s.Online {
				out = append(out, 0, 1, 0)
			} else {
				out = append(out, 1, 0, 0)
			}
			if s.Ready {
				out[len(out)-1] = 1
			}
		} else {
			out = append(out, 0, 0, 0)
		}
	}
	// 已出牌记录: 5×13 = 65
	out = append(out, encodePlayedRecord(st)...)
	// 当前墩信息: 10
	out = append(out, encodeTrickInfo(st, seat)...)
	// 底牌/抠底: 5
	out = append(out, encodeBottomInfo(st)...)
	// 得分: 2
	out = append(out, float32(st.Points)/80.0, float32(st.Points)/160.0)

	return out
}

func encodeHandDist(hand []rules.Card) []float32 {
	v := make([]float32, 5*13)
	for _, c := range hand {
		si, ok := scIdx[c.SuitClass]
		if !ok {
			continue
		}
		ri, ok := rankIdx[c.Rank]
		if !ok {
			continue
		}
		v[si*13+ri] += 1
	}
	return v
}

func encodeTrumpSuit(t game.TrumpState) []float32 {
	v := make([]float32, 5)
	if !t.HasTrumpSuit {
		v[4] = 1
		return v
	}
	switch t.Suit {
	case rules.Heart:
		v[0] = 1
	case rules.Spade:
		v[1] = 1
	case rules.Diamond:
		v[2] = 1
	case rules.Club:
		v[3] = 1
	default:
		v[4] = 1
	}
	return v
}

func encodePlayedRecord(st game.GameState) []float32 {
	v := make([]float32, 5*13)
	for _, id := range st.PlayedIDs {
		for i := 0; i < 4; i++ {
			for _, c := range st.Seats[i].Hand {
				if c.ID == id {
					si, ok := scIdx[c.SuitClass]
					if !ok {
						continue
					}
					ri, ok := rankIdx[c.Rank]
					if !ok {
						continue
					}
					v[si*13+ri] += 1
				}
			}
		}
	}
	return v
}

func encodeTrickInfo(st game.GameState, seat int) []float32 {
	v := make([]float32, 0, 10)
	if st.Phase != game.PhasePlayTrick {
		return append(v, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	}
	t := st.Trick
	if t.LeaderSeat == seat {
		v = append(v, 1)
	} else {
		v = append(v, 0)
	}
	leadSC := make([]float32, 5)
	leadType := make([]float32, 3)
	leadLen := float32(0)
	if t.LeaderSeat >= 0 && t.LeaderSeat < 4 {
		lm := t.Plays[t.LeaderSeat]
		if lm != nil && len(lm.Blocks) > 0 && len(lm.Blocks[0]) > 0 {
			b := lm.Blocks[0][0]
			if idx, ok := scIdx[b.SuitClass]; ok && idx >= 0 && idx < 5 {
				leadSC[idx] = 1
			}
			switch b.Type {
			case rules.BlockSingle:
				leadType[0] = 1
			case rules.BlockPair:
				leadType[1] = 1
			case rules.BlockTractor:
				leadType[2] = 1
				leadLen = float32(b.TractorLen)
			}
		}
	}
	v = append(v, leadSC...)
	v = append(v, leadType...)
	v = append(v, leadLen/6.0)
	return v
}

func encodeBottomInfo(st game.GameState) []float32 {
	v := make([]float32, 0, 5)
	v = append(v, float32(st.BottomPoints)/40.0)
	v = append(v, float32(st.BottomMul)/4.0)
	v = append(v, float32(st.BottomAward)/160.0)
	if st.BottomRevealed {
		v = append(v, 1)
	} else {
		v = append(v, 0)
	}
	if st.Phase == game.PhaseBottom {
		v = append(v, float32(st.BottomCount)/8.0)
	} else {
		v = append(v, 0)
	}
	return v
}

func phaseIndex(p game.Phase) int {
	switch p {
	case game.PhaseLobby:
		return 0
	case game.PhaseDealing:
		return 1
	case game.PhaseCallTrump:
		return 2
	case game.PhaseBottom:
		return 3
	case game.PhaseTrumpFight:
		return 4
	case game.PhasePlayTrick:
		return 5
	case game.PhaseRoundSettle:
		return 6
	case game.PhaseGameOver:
		return 7
	default:
		return 0
	}
}

func levelRankIndex(r rules.Rank) int {
	for i, rr := range []rules.Rank{rules.R2, rules.R3, rules.R4, rules.R5, rules.R6, rules.R7, rules.R8, rules.R9, rules.R10, rules.RJ, rules.RQ, rules.RK, rules.RA} {
		if r == rr {
			return i
		}
	}
	return 0
}

func oneHot(idx, dim int) []float32 {
	v := make([]float32, dim)
	if idx >= 0 && idx < dim {
		v[idx] = 1
	}
	return v
}
