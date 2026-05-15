package room

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"
	"upgrade-lan/internal/bot"
	"upgrade-lan/internal/game"
	"upgrade-lan/internal/game/rules"
	"upgrade-lan/internal/transport"
)

// BotConfig Bot 行为配置
type BotConfig struct {
	ActionDelay time.Duration
}

type incoming struct {
	c     transport.Client
	typ   string
	raw   json.RawMessage
	reqId string
}

type Room struct {
	id string

	join  chan transport.Client
	leave chan transport.Client
	inbox chan incoming

	conns map[transport.Client]struct{}
	state game.GameState

	solo              bool
	bot               *bot.Decider
	botPendingVersion int64
	botCfg            BotConfig

	// 幂等去重：维护最近 reqId 缓存
	reqIdCache map[string]struct{}

	replayWriter *bufio.Writer
	replayFile   *os.File
}

func NewRoom(id string, botCfg BotConfig) *Room {
	st := game.GameState{
		RoomID: id,
		Phase:  game.PhaseLobby,
	}
	// 初始化座位所属队伍
	for i := 0; i < 4; i++ {
		st.Seats[i].Team = game.TeamOfSeat(i)
	}
	// 初始化双方级牌 = 2
	st.Teams[0].LevelRank = rules.R2
	st.Teams[1].LevelRank = rules.R2

	st.RoundIndex = 0
	st.NextStarterSeat = 0 // 后续小局用（结算写回）
	st.CallTurnSeat = -1   // 首局抢定主不需要turn
	st.CallPassCount = 0
	st.CallPassMask = 0
	st.CallMode = game.CallModeRace // 首局抢定主
	st.BottomOwnerSeat = -1
	st.WinnerTeam = -1
	st.Trump.DealerSeat = -1

	// Initialize replay log
	var replayFile *os.File
	var replayWriter *bufio.Writer
	if err := os.MkdirAll("data/replay", 0o755); err == nil {
		date := time.Now().Format("20060102")
		replayPath := filepath.Join("data", "replay", id+"-"+date+".jsonl")
		if f, err := os.OpenFile(replayPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			replayFile = f
			replayWriter = bufio.NewWriterSize(f, 1<<16)
		}
	}

	return &Room{
		id:    id,
		join:  make(chan transport.Client, 32),
		leave: make(chan transport.Client, 32),
		inbox: make(chan incoming, 128),
		conns: make(map[transport.Client]struct{}),
		state: st,

		solo: strings.HasPrefix(strings.ToLower(id), "solo"),
		bot:  bot.NewDecider(time.Now().UnixNano()),

		botCfg:       botCfg,
		reqIdCache:   make(map[string]struct{}),
		replayWriter: replayWriter,
		replayFile:   replayFile,
	}
}

func (r *Room) Join(c transport.Client)  { r.join <- c }
func (r *Room) Leave(c transport.Client) { r.leave <- c }

func (r *Room) Route(c transport.Client, typ string, raw json.RawMessage, reqId string) {
	r.inbox <- incoming{c: c, typ: typ, raw: raw, reqId: reqId}
}

func (r *Room) Run() {
	for {
		func() {
			// panic recover：防止单个事件处理崩溃整个 Room
			defer func() {
				if rec := recover(); rec != nil {
					slog.Error("Room.Run panic recovered", "room", r.id, "panic", rec)
				}
			}()

			select {
			case c := <-r.join:
				r.conns[c] = struct{}{}
				// 若该 uid 已经坐下，标 online
				for i := 0; i < 4; i++ {
					if r.state.Seats[i].UID == c.UID() {
						r.state.Seats[i].Online = true
					}
				}
				if r.solo {
					r.ensureSoloBots()
				}
				c.SendJSON(map[string]any{
					"type": "hello",
					"uid":  c.UID(),
				})
				r.broadcastSnapshot("")
				if r.solo {
					r.maybeScheduleBot()
				}

			case c := <-r.leave:
				delete(r.conns, c)
				for i := 0; i < 4; i++ {
					if r.state.Seats[i].UID == c.UID() {
						r.state.Seats[i].Online = false
						// 只在 lobby 阶段才清除 ready，游戏进行中保留座位
						if r.state.Phase == game.PhaseLobby {
							r.state.Seats[i].Ready = false
						}
					}
				}
				r.state.Version++
				if r.solo {
					r.ensureSoloBots()
				}
				r.broadcastSnapshot("")
				if r.solo {
					r.maybeScheduleBot()
				}
				_ = c.Close()

			case msg := <-r.inbox:
				r.handleEvent(msg.c, msg.typ, msg.raw, msg.reqId)
			}
		}()
	}
}

func (r *Room) handleEvent(c transport.Client, typ string, raw json.RawMessage, reqId string) {
	// 幂等去重：如果 reqId 非空且已处理过，则重发当前快照
	if reqId != "" {
		if _, dup := r.reqIdCache[reqId]; dup {
			view := game.MakeView(r.state, c.UID())
			snap := game.Snapshot{Type: "snapshot", State: view, AckReqId: reqId}
			_ = c.SendJSON(snap)
			return
		}
		r.reqIdCache[reqId] = struct{}{}
		// 限制缓存大小：超过 256 条则清空（简易策略）
		if len(r.reqIdCache) > 256 {
			r.reqIdCache = make(map[string]struct{})
		}
	}

	evType, payload, err := ParseClientEvent(typ, raw)
	if err != nil {
		slog.Warn(err.Error())
		_ = c.SendJSON(game.NewErrorMsg(err))
		return
	}
	res, err := game.Reduce(r.state, c.UID(), evType, payload)
	if err != nil {
		slog.Warn(err.Error())
		_ = c.SendJSON(game.NewErrorMsg(err))
		if r.isBotUID(c.UID()) {
			r.botPendingVersion = 0 // 允许 maybeScheduleBot 重试
			r.maybeScheduleBot()
		}
		return
	}
	if res.Notice != "" {
		slog.Info(res.Notice)
		for cc := range r.conns {
			_ = cc.SendJSON(game.NoticeMsg{Type: "notice", Message: res.Notice})
		}
	}
	if res.Changed {
		r.state = res.State
		r.writeReplayLog(c.UID(), typ, raw, res.Notice)
		if r.solo {
			r.ensureSoloCallMode()
			r.ensureSoloBots()
		}
		r.broadcastSnapshot(reqId)
		if r.solo {
			r.maybeScheduleBot()
		}
	}
}

func (r *Room) broadcastSnapshot(ackReqId string) {
	for c := range r.conns {
		view := game.MakeView(r.state, c.UID())
		snap := game.Snapshot{Type: "snapshot", State: view, AckReqId: ackReqId}
		_ = c.SendJSON(snap)
	}
}

func (r *Room) isBotUID(uid string) bool {
	return strings.HasPrefix(uid, "bot:")
}

func (r *Room) findHumanSeat() (int, bool) {
	for i := 0; i < 4; i++ {
		uid := r.state.Seats[i].UID
		if uid != "" && !r.isBotUID(uid) {
			return i, true
		}
	}
	return -1, false
}

func (r *Room) ensureSoloBots() {
	if !r.solo {
		return
	}
	if r.state.Phase != game.PhaseLobby {
		return
	}
	_, ok := r.findHumanSeat()
	if !ok {
		for i := 0; i < 4; i++ {
			if r.isBotUID(r.state.Seats[i].UID) {
				r.state.Seats[i].UID = ""
				r.state.Seats[i].Ready = false
				r.state.Seats[i].Online = false
			}
		}
		return
	}
	changed := false
	for i := 0; i < 4; i++ {
		uid := r.state.Seats[i].UID
		if uid == "" {
			r.state.Seats[i].UID = fmt.Sprintf("bot:%s:%d", r.id, i)
			r.state.Seats[i].Online = true
			r.state.Seats[i].Ready = true
			changed = true
			continue
		}
		if r.isBotUID(uid) {
			r.state.Seats[i].Online = true
			if !r.state.Seats[i].Ready {
				r.state.Seats[i].Ready = true
				changed = true
			}
		}
	}
	if changed {
		r.state.Version++
	}
}

func (r *Room) ensureSoloCallMode() {
	if !r.solo {
		return
	}
	if r.state.Phase != game.PhaseCallTrump {
		return
	}
	if r.state.RoundIndex != 0 {
		return
	}
	if r.state.CallMode != game.CallModeRace {
		return
	}
	hs, ok := r.findHumanSeat()
	if !ok {
		return
	}
	r.state.CallMode = game.CallModeOrdered
	r.state.Trump.DealerSeat = hs
	r.state.CallTurnSeat = hs
	r.state.CallPassMask = 0
	r.state.CallPassCount = 0
	r.state.Version++
}

func (r *Room) maybeScheduleBot() {
	if !r.solo {
		return
	}
	if r.botPendingVersion == r.state.Version {
		return
	}

	var seat int
	var ok bool
	switch r.state.Phase {
	case game.PhaseCallTrump:
		if r.state.CallMode == game.CallModeOrdered {
			seat, ok = r.state.CallTurnSeat, true
		} else {
			// race mode: 任一未 pass 的 bot 可亮主
			for i := 0; i < 4; i++ {
				if r.isBotUID(r.state.Seats[i].UID) && (r.state.CallPassMask&(1<<uint(i))) == 0 {
					seat, ok = i, true
					break
				}
			}
		}
	case game.PhaseBottom:
		seat, ok = r.state.BottomOwnerSeat, true
	case game.PhaseTrumpFight:
		seat, ok = r.pickTrumpFightBotSeat()
	case game.PhasePlayTrick:
		seat, ok = r.state.Trick.TurnSeat, true
	case game.PhaseRoundSettle:
		seat, ok = r.state.NextStarterSeat, true
	case game.PhaseGameOver:
		for i := 0; i < 4; i++ {
			if r.isBotUID(r.state.Seats[i].UID) {
				seat, ok = i, true
				break
			}
		}
	default:
		return
	}
	if !ok || seat < 0 || seat > 3 {
		return
	}
	if !r.isBotUID(r.state.Seats[seat].UID) {
		return
	}

	typ, raw, ok := r.bot.Decide(r.state, seat)
	if !ok {
		return
	}
	r.botPendingVersion = r.state.Version

	bc := &botClient{uid: r.state.Seats[seat].UID, roomID: r.id}
	go func() {
		time.Sleep(r.botCfg.ActionDelay)
		r.Route(bc, typ, raw, "") // Bot 事件不带 reqId
	}()
}

func (r *Room) pickTrumpFightBotSeat() (int, bool) {
	for i := 0; i < 4; i++ {
		if i == r.state.BottomOwnerSeat {
			continue
		}
		if !r.isBotUID(r.state.Seats[i].UID) {
			continue
		}
		bit := uint8(1 << uint(i))
		if (r.state.FightPassMask & bit) != 0 {
			continue
		}
		return i, true
	}
	return -1, false
}


func (r *Room) writeReplayLog(uid string, typ string, raw json.RawMessage, notice string) {
	if r.replayWriter == nil {
		return
	}
	entry := map[string]interface{}{
		"roomId":  r.id,
		"ts":      time.Now().UnixMilli(),
		"version": r.state.Version,
		"uid":     uid,
		"type":    typ,
		"phase":   string(r.state.Phase),
	}
	if len(raw) > 0 {
		entry["payload"] = json.RawMessage(raw)
	}
	if notice != "" {
		entry["notice"] = notice
	}
	b, _ := json.Marshal(entry)
	r.replayWriter.Write(append(b, '\n'))
}

func (r *Room) Close() {
	if r.replayWriter != nil {
		r.replayWriter.Flush()
	}
	if r.replayFile != nil {
		r.replayFile.Close()
	}
}
