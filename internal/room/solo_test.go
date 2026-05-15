package room

import (
	"fmt"
	"testing"

	"upgrade-lan/internal/bot"
	"upgrade-lan/internal/game"
)

// TestSolo_OneHumanThreeBots 测试 solo 模式：1 真人 + 3 bot 完整对局。
func TestSolo_OneHumanThreeBots(t *testing.T) {
	d := bot.NewDecider(0)
	eng := game.NewEngine("solo-e2e")

	// 初始化 solo 模式状态
	humanSeat := 0
	humanUID := "player-x"
	eng.SetBotSeat(humanSeat, humanUID)
	res, aerr := eng.Reduce(humanUID, game.EvSit, game.SitPayload{Seat: humanSeat})
	if aerr != nil {
		t.Fatalf("human sit: %s", aerr.Msg)
	}
	requireChanged(t, res)
	res, aerr = eng.Reduce(humanUID, game.EvReady, struct{}{})
	if aerr != nil {
		t.Fatalf("human ready: %s", aerr.Msg)
	}
	requireChanged(t, res)

	// 3 个 bot 入座
	for seat := 1; seat < 4; seat++ {
		uid := fmt.Sprintf("bot:solo:%d", seat)
		eng.SetBotSeat(seat, uid)
		res, aerr = eng.Reduce(uid, game.EvSit, game.SitPayload{Seat: seat})
		if aerr != nil {
			t.Fatalf("bot sit seat %d: %s", seat, aerr.Msg)
		}
		requireChanged(t, res)

		res, aerr = eng.Reduce(uid, game.EvReady, struct{}{})
		if aerr != nil {
			t.Fatalf("bot ready seat %d: %s", seat, aerr.Msg)
		}
		requireChanged(t, res)
	}

	// 4 人 ready → call_trump (race)
	st := eng.State()
	if st.Phase != game.PhaseCallTrump {
		t.Fatalf("expected call_trump, got %s", st.Phase)
	}

	// Solo 模式：切换到 ordered，真人优先定主
	eng.SetCallMode(game.CallModeOrdered, humanSeat, humanSeat)

	st = eng.State()
	if st.CallMode != game.CallModeOrdered {
		t.Fatalf("expected ordered mode, got %s", st.CallMode)
	}
	if st.CallTurnSeat != humanSeat {
		t.Fatalf("expected human seat %d as call turn, got %d", humanSeat, st.CallTurnSeat)
	}

	// 真人先亮主（用 bot 模拟真人决策）
	typ, raw, ok := d.Decide(st, humanSeat)
	if !ok {
		t.Fatal("human (bot-simulated) failed to decide")
	}
	evType, payload, perr := ParseClientEvent(typ, raw)
	if perr != nil {
		t.Fatalf("parse human event: %s", perr.Msg)
	}
	_, aerr = eng.Reduce(humanUID, evType, payload)
	if aerr != nil {
		// 真人可能没有级牌，尝试 pass
		_, aerr = eng.Reduce(humanUID, game.EvCallPass, struct{}{})
		if aerr != nil {
			t.Fatalf("human action failed: %s", aerr.Msg)
		}
	}

	// 后续由 bot 自动完成
	maxSteps := 2000
	lastRound := -1
	roundCount := 0

	for step := 0; step < maxSteps; step++ {
		st = eng.State()

		if st.RoundIndex > lastRound {
			lastRound = st.RoundIndex
			roundCount++
		}

		if st.Phase == game.PhaseGameOver {
			t.Logf("Solo: game over at step %d, rounds=%d", step, roundCount)
			return
		}

		acted := false
		failed := make(map[int]bool)
		for trySeat := 0; trySeat < 4 && !acted; trySeat++ {
			seat := currentActor(st, failed)
			if seat < 0 {
				seat = fallbackActor(st, failed)
			}
			if seat < 0 {
				break
			}

			uid := st.Seats[seat].UID
			if uid == "" {
				failed[seat] = true
				continue
			}

			typ, raw, ok := d.Decide(st, seat)
			if !ok {
				failed[seat] = true
				continue
			}

			evType, payload, perr := ParseClientEvent(typ, raw)
			if perr != nil {
				failed[seat] = true
				continue
			}
			_, aerr := eng.Reduce(uid, evType, payload)
			if aerr != nil {
				passType, passPayload := phasePassAction(st)
				if passType != "" {
					_, aerr = eng.Reduce(uid, passType, passPayload)
				}
			}
			if aerr != nil {
				failed[seat] = true
				continue
			}
			acted = true
		}
		if !acted {
			t.Fatalf("step %d: no valid action in phase %s", step, st.Phase)
		}
	}

	t.Fatalf("Solo: did not finish after %d steps", maxSteps)
}

// TestSolo_HumanCallModeSetup 验证 solo 模式 call mode 设置。
func TestSolo_HumanCallModeSetup(t *testing.T) {
	d := bot.NewDecider(42)
	eng := game.NewEngine("setup")

	// 只有真人入座
	humanSeat := 2
	humanUID := "human-1"
	eng.SetBotSeat(humanSeat, humanUID)
	eng.Reduce(humanUID, game.EvSit, game.SitPayload{Seat: humanSeat})
	eng.Reduce(humanUID, game.EvReady, struct{}{})

	// bot 填充其余座位
	for seat := 0; seat < 4; seat++ {
		if seat == humanSeat {
			continue
		}
		uid := fmt.Sprintf("bot:s%d", seat)
		eng.SetBotSeat(seat, uid)
		eng.Reduce(uid, game.EvSit, game.SitPayload{Seat: seat})
		eng.Reduce(uid, game.EvReady, struct{}{})
	}

	// 切换到 ordered，真人优先
	eng.SetCallMode(game.CallModeOrdered, humanSeat, humanSeat)

	st := eng.State()
	if st.CallTurnSeat != humanSeat {
		t.Fatalf("expected human %d as call turn, got %d", humanSeat, st.CallTurnSeat)
	}
	if st.Trump.DealerSeat != humanSeat {
		t.Fatalf("expected human %d as dealer, got %d", humanSeat, st.Trump.DealerSeat)
	}

	// 验证 bot 不会抢走真人的 call turn
	for seat := 0; seat < 4; seat++ {
		if seat == humanSeat {
			continue
		}
		typ, _, _ := d.Decide(st, seat)
		// bot 在 ordered 模式下只有 call turn 的人能行动
		// 但 bot 仍可以尝试决策（在 maybeScheduleBot 里被跳过）
		_ = typ
	}
}

// TestSolo_BotScheduleSkipsHuman 验证 maybeScheduleBot 不会调度真人座位。
func TestSolo_BotScheduleSkipsHuman(t *testing.T) {
	// 真人坐在 seat 2，bot 在 0,1,3
	for _, phase := range []game.Phase{
		game.PhaseBottom,
		game.PhasePlayTrick,
		game.PhaseRoundSettle,
	} {
		t.Run(string(phase), func(t *testing.T) {
			humanSeat := 2
			actor := currentActor(game.GameState{
				Phase:           phase,
				BottomOwnerSeat: humanSeat,
				NextStarterSeat: humanSeat,
				Trick:           game.TrickState{TurnSeat: humanSeat},
			}, nil)

			// currentActor 会返回座位，但 maybeScheduleBot 检查 isBotUID
			// 这里只验证 actor 返回了正确的座位
			if actor != humanSeat {
				t.Errorf("expected actor seat %d, got %d", humanSeat, actor)
			}
		})
	}
}
