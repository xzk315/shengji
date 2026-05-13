package bot

import (
	"encoding/json"
	"fmt"

	"upgrade-lan/internal/game"
	"upgrade-lan/internal/game/rules"
)

// NewSimState 初始化仿真用 GameState（无玩家、race 定主模式）
func NewSimState(roomID string) game.GameState {
	st := game.GameState{
		RoomID: roomID,
		Phase:  game.PhaseLobby,
	}
	for i := 0; i < 4; i++ {
		st.Seats[i].Team = game.TeamOfSeat(i)
	}
	st.Teams[0].LevelRank = rules.R2
	st.Teams[1].LevelRank = rules.R2
	st.RoundIndex = 0
	st.NextStarterSeat = 0
	st.CallerSeat = -1
	st.CallTurnSeat = -1
	st.CallPassCount = 0
	st.CallPassMask = 0
	st.CallMode = game.CallModeRace
	st.BottomOwnerSeat = -1
	st.Trump.CallerSeat = -1
	return st
}

// MustReduce reducer 包装，失败时 panic
func MustReduce(st game.GameState, uid string, typ game.ClientEventType, payload any) game.GameState {
	res, err := game.Reduce(st, uid, typ, payload)
	if err != nil {
		panic(err.Error())
	}
	return res.State
}

// CurrentActor 根据当前 phase 确定应操作的座位
func CurrentActor(st game.GameState) int {
	switch st.Phase {
	case game.PhaseCallTrump:
		if st.CallMode == game.CallModeOrdered {
			return st.CallTurnSeat
		}
		for i := 0; i < 4; i++ {
			if st.Seats[i].UID == "" {
				continue
			}
			bit := uint8(1 << uint(i))
			if (st.CallPassMask & bit) != 0 {
				continue
			}
			return i
		}
		return 0
	case game.PhaseBottom:
		return st.BottomOwnerSeat
	case game.PhaseTrumpFight:
		for i := 0; i < 4; i++ {
			if i == st.BottomOwnerSeat {
				continue
			}
			bit := uint8(1 << uint(i))
			if (st.FightPassMask & bit) != 0 {
				continue
			}
			return i
		}
		return 0
	case game.PhasePlayTrick:
		return st.Trick.TurnSeat
	default:
		return 0
	}
}

// ParseAction 将 Bot 决策的 typ/raw JSON 解析为事件类型和 payload
func ParseAction(typ string, raw json.RawMessage) (game.ClientEventType, any, error) {
	switch typ {
	case string(game.EvCallPass):
		return game.EvCallPass, struct{}{}, nil
	case string(game.EvCallTrump):
		var p game.CallTrumpPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, err
		}
		return game.EvCallTrump, p, nil
	case string(game.EvPutBottom):
		var p game.PutBottomPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, err
		}
		return game.EvPutBottom, p, nil
	case string(game.EvChangeTrump):
		var p game.ChangeTrumpPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, err
		}
		return game.EvChangeTrump, p, nil
	case string(game.EvAttackTrump):
		var p game.AttackTrumpPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, err
		}
		return game.EvAttackTrump, p, nil
	case string(game.EvPlayCards):
		var p game.PlayCardsPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, err
		}
		return game.EvPlayCards, p, nil
	default:
		return "", nil, fmt.Errorf("unknown typ %s", typ)
	}
}

// WinningTeam 根据得分判断获胜方（caller 方 或 defender 方）
func WinningTeam(st game.GameState) int {
	cs := st.CallerSeat
	if cs < 0 || cs > 3 {
		return 0
	}
	callerTeam := st.Seats[cs].Team
	defTeam := 1 - callerTeam
	if st.Points >= 80 {
		return defTeam
	}
	return callerTeam
}

// EncodeObs 将 GameState 从 seat 视角编码为神经网络特征向量
func EncodeObs(st game.GameState, seat int) []float32 {
	ranks := []rules.Rank{rules.R2, rules.R3, rules.R4, rules.R5, rules.R6, rules.R7, rules.R8, rules.R9, rules.R10, rules.RJ, rules.RQ, rules.RK, rules.RA, rules.RSJ, rules.RBJ}
	ridx := map[rules.Rank]int{}
	for i, r := range ranks {
		ridx[r] = i
	}
	scs := []rules.SuitClass{rules.SCTrump, rules.SCH, rules.SCS, rules.SCC, rules.SCD}
	scidx := map[rules.SuitClass]int{}
	for i, sc := range scs {
		scidx[sc] = i
	}

	hand := st.Seats[seat].Hand
	handVec := make([]float32, 5*len(ranks))
	for _, c := range hand {
		sci, ok := scidx[c.SuitClass]
		if !ok {
			continue
		}
		ri, ok := ridx[c.Rank]
		if !ok {
			continue
		}
		handVec[sci*len(ranks)+ri] += 1
	}

	phaseVec := make([]float32, 7)
	switch st.Phase {
	case game.PhaseLobby:
		phaseVec[0] = 1
	case game.PhaseDealing:
		phaseVec[1] = 1
	case game.PhaseCallTrump:
		phaseVec[2] = 1
	case game.PhaseBottom:
		phaseVec[3] = 1
	case game.PhaseTrumpFight:
		phaseVec[4] = 1
	case game.PhasePlayTrick:
		phaseVec[5] = 1
	case game.PhaseRoundSettle:
		phaseVec[6] = 1
	}

	levelVec := make([]float32, 13)
	levelRanks := []rules.Rank{rules.R2, rules.R3, rules.R4, rules.R5, rules.R6, rules.R7, rules.R8, rules.R9, rules.R10, rules.RJ, rules.RQ, rules.RK, rules.RA}
	for i, r := range levelRanks {
		if st.Trump.LevelRank == r {
			levelVec[i] = 1
			break
		}
	}

	trumpSuitVec := make([]float32, 5)
	if !st.Trump.HasTrumpSuit {
		trumpSuitVec[4] = 1
	} else {
		switch st.Trump.Suit {
		case rules.Heart:
			trumpSuitVec[0] = 1
		case rules.Spade:
			trumpSuitVec[1] = 1
		case rules.Diamond:
			trumpSuitVec[2] = 1
		case rules.Club:
			trumpSuitVec[3] = 1
		default:
			trumpSuitVec[4] = 1
		}
	}

	seatVec := make([]float32, 4)
	seatVec[seat] = 1
	teamVec := make([]float32, 2)
	teamVec[st.Seats[seat].Team] = 1

	leadVec := make([]float32, 5)
	leadType := make([]float32, 3)
	leadLen := float32(0)
	if st.Phase == game.PhasePlayTrick {
		ls := st.Trick.LeaderSeat
		if ls >= 0 && ls < 4 {
			lm := st.Trick.Plays[ls]
			if lm != nil && len(lm.Blocks) > 0 && len(lm.Blocks[0]) > 0 {
				b := lm.Blocks[0][0]
				if idx, ok := scidx[b.SuitClass]; ok && idx >= 0 && idx < 5 {
					leadVec[idx] = 1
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
	}

	out := make([]float32, 0, len(handVec)+len(phaseVec)+len(levelVec)+len(trumpSuitVec)+len(seatVec)+len(teamVec)+len(leadVec)+len(leadType)+1)
	out = append(out, handVec...)
	out = append(out, phaseVec...)
	out = append(out, levelVec...)
	out = append(out, trumpSuitVec...)
	out = append(out, seatVec...)
	out = append(out, teamVec...)
	out = append(out, leadVec...)
	out = append(out, leadType...)
	out = append(out, leadLen)
	return out
}
