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
	st.Trump.DealerSeat = -1
	st.WinnerTeam = -1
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
	case string(game.EvFightTrump):
		var p game.FightTrumpPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, err
		}
		return game.EvFightTrump, p, nil
	case string(game.EvFightPass):
		return game.EvFightPass, struct{}{}, nil
	case string(game.EvSelfProtect):
		var p game.SelfProtectPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, err
		}
		return game.EvSelfProtect, p, nil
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
	cs := st.Trump.DealerSeat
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
	return EncodeState(st, seat)
}
