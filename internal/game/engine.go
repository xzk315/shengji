package game

import "upgrade-lan/internal/game/rules"

// Engine 封装 GameState，提供只读查询和命令式写入接口。
// Room 只依赖 Engine，不直接访问 GameState 内部字段。
type Engine struct {
	state GameState
}

// NewEngine 创建一个初始状态的 Engine
func NewEngine(roomID string) *Engine {
	st := GameState{
		RoomID:     roomID,
		Phase:      PhaseLobby,
		WinnerTeam: -1,
	}
	for i := 0; i < 4; i++ {
		st.Seats[i].Team = TeamOfSeat(i)
	}
	st.Teams[0].LevelRank = rules.R2
	st.Teams[1].LevelRank = rules.R2
	st.RoundIndex = 0
	st.NextStarterSeat = 0
	st.CallerSeat = -1
	st.CallTurnSeat = -1
	st.BottomOwnerSeat = -1
	st.Trump.CallerSeat = -1
	return &Engine{state: st}
}

// ===== Query（只读）=====

// State 返回 GameState 的副本（只读快照）
func (e *Engine) State() GameState {
	return e.state
}

// Phase 返回当前阶段
func (e *Engine) Phase() Phase {
	return e.state.Phase
}

// Version 返回当前版本号
func (e *Engine) Version() int64 {
	return e.state.Version
}

// SeatUID 返回指定座位的 UID
func (e *Engine) SeatUID(seat int) string {
	if seat < 0 || seat >= 4 {
		return ""
	}
	return e.state.Seats[seat].UID
}

// SeatOnline 返回指定座位是否在线
func (e *Engine) SeatOnline(seat int) bool {
	if seat < 0 || seat >= 4 {
		return false
	}
	return e.state.Seats[seat].Online
}

// IsBotSeatNeeded 在 solo 模式下判断是否需要 Bot 填充
func (e *Engine) IsBotSeatNeeded(seat int) bool {
	if seat < 0 || seat >= 4 {
		return false
	}
	return e.state.Seats[seat].UID == ""
}

// MakeView 生成指定 uid 的视图快照
func (e *Engine) MakeView(uid string) ViewState {
	return MakeView(e.state, uid)
}

// ===== Command（写入）=====

// Reduce 执行状态转换并更新内部 state
func (e *Engine) Reduce(uid string, typ ClientEventType, payload any) (ReduceResult, *AppError) {
	res, err := Reduce(e.state, uid, typ, payload)
	if err != nil {
		return res, err
	}
	if res.Changed {
		e.state = res.State
	}
	return res, nil
}

// SetSeatOnline 设置座位在线状态
func (e *Engine) SetSeatOnline(uid string, online bool) {
	for i := 0; i < 4; i++ {
		if e.state.Seats[i].UID == uid {
			e.state.Seats[i].Online = online
			if !online && e.state.Phase == PhaseLobby {
				e.state.Seats[i].Ready = false
			}
		}
	}
}

// SetSeatReady 清除 lobby 阶段的 ready 状态（断线时）
func (e *Engine) ClearReadyIfLobby(uid string) {
	if e.state.Phase != PhaseLobby {
		return
	}
	for i := 0; i < 4; i++ {
		if e.state.Seats[i].UID == uid {
			e.state.Seats[i].Ready = false
		}
	}
}

// SetBotSeat 将指定座位设为 Bot
func (e *Engine) SetBotSeat(seat int, uid string) {
	if seat < 0 || seat >= 4 {
		return
	}
	e.state.Seats[seat].UID = uid
	e.state.Seats[seat].Online = true
	e.state.Seats[seat].Ready = true
}

// ClearBotSeat 清除指定座位的 Bot
func (e *Engine) ClearBotSeat(seat int) {
	if seat < 0 || seat >= 4 {
		return
	}
	e.state.Seats[seat].UID = ""
	e.state.Seats[seat].Ready = false
	e.state.Seats[seat].Online = false
}

// EnsureBotReady 确保 Bot 座位为 ready 状态
func (e *Engine) EnsureBotReady(seat int, isBotUID func(string) bool) bool {
	if seat < 0 || seat >= 4 {
		return false
	}
	if !isBotUID(e.state.Seats[seat].UID) {
		return false
	}
	if !e.state.Seats[seat].Ready {
		e.state.Seats[seat].Ready = true
		e.state.Seats[seat].Online = true
		return true
	}
	return false
}

// IncVersion 递增版本号
func (e *Engine) IncVersion() {
	e.state.Version++
}

// SetCallMode 设置定主模式（solo 模式特殊逻辑）
func (e *Engine) SetCallMode(mode CallMode, callerSeat, callTurnSeat int) {
	e.state.CallMode = mode
	e.state.CallerSeat = callerSeat
	e.state.CallTurnSeat = callTurnSeat
	e.state.CallPassMask = 0
	e.state.CallPassCount = 0
	e.state.Version++
}
