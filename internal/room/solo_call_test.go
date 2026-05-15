package room

import (
	"testing"

	"upgrade-lan/internal/bot"
	"upgrade-lan/internal/game"
)

// TestSolo_HumanSkipsThenBotActs 精确复现：真人 skip 后 bot 是否行动。
func TestSolo_HumanSkipsThenBotActs(t *testing.T) {
	d := bot.NewDecider(42)
	eng := game.NewEngine("skip-test")

	// 真人 seat 0
	humanUID := "human"
	eng.SetBotSeat(0, humanUID)
	eng.Reduce(humanUID, game.EvSit, game.SitPayload{Seat: 0})
	eng.Reduce(humanUID, game.EvReady, struct{}{})

	// 3 bot 填充 + ready
	for seat := 1; seat < 4; seat++ {
		uid := "bot:fill:" + string(rune('0'+seat))
		eng.SetBotSeat(seat, uid)
		eng.Reduce(uid, game.EvSit, game.SitPayload{Seat: seat})
		eng.Reduce(uid, game.EvReady, struct{}{})
	}

	st := eng.State()
	if st.Phase != game.PhaseCallTrump {
		t.Fatalf("expected call_trump, got %s", st.Phase)
	}

	// 切换到 ordered，真人优先
	eng.SetCallMode(game.CallModeOrdered, 0, 0)
	st = eng.State()
	t.Logf("initial: phase=%s callMode=%s turnSeat=%d dealerSeat=%d",
		st.Phase, st.CallMode, st.CallTurnSeat, st.Trump.DealerSeat)

	// === 真人 skip ===
	t.Logf("before skip: turnSeat=%d callMode=%s passMask=%04b",
		st.CallTurnSeat, st.CallMode, st.CallPassMask)

	res, aerr := eng.Reduce(humanUID, game.EvCallPass, struct{}{})
	if aerr != nil {
		t.Fatalf("human skip failed: %s", aerr.Msg)
	}
	t.Logf("reduce result: changed=%v notice=%s", res.Changed, res.Notice)

	st = eng.State()
	t.Logf("after human skip: turnSeat=%d passCount=%d passMask=%04b callMode=%s",
		st.CallTurnSeat, st.CallPassCount, st.CallPassMask, st.CallMode)

	// CallTurnSeat 应该变为 1
	if st.CallTurnSeat != 1 {
		t.Fatalf("expected turnSeat 1 after human skip, got %d", st.CallTurnSeat)
	}

	// === bot at seat 1 应该能行动 ===
	botSeat := st.CallTurnSeat
	botUID := st.Seats[botSeat].UID
	t.Logf("bot at seat %d: uid=%s handCount=%d", botSeat, botUID, st.Seats[botSeat].HandCount)

	typ, raw, ok := d.Decide(st, botSeat)
	if !ok {
		t.Fatal("bot failed to decide")
	}
	t.Logf("bot decides: %s", typ)

	evType, payload, perr := ParseClientEvent(typ, raw)
	if perr != nil {
		t.Fatalf("parse bot event: %s", perr.Msg)
	}
	_, aerr = eng.Reduce(botUID, evType, payload)
	if aerr != nil {
		t.Fatalf("bot action failed: %s", aerr.Msg)
	}

	st = eng.State()
	t.Logf("after bot action: phase=%s turnSeat=%d passCount=%d",
		st.Phase, st.CallTurnSeat, st.CallPassCount)
	t.Log("PASS: bot acted successfully after human skip")
}

// TestSolo_HumanSkipsAllBotPass 真人+3bot 全部 skip → 翻底牌。
func TestSolo_HumanSkipsAllBotPass(t *testing.T) {
	eng := game.NewEngine("all-pass")

	humanUID := "human2"
	eng.SetBotSeat(0, humanUID)
	eng.Reduce(humanUID, game.EvSit, game.SitPayload{Seat: 0})
	eng.Reduce(humanUID, game.EvReady, struct{}{})

	for seat := 1; seat < 4; seat++ {
		uid := "bot:ap:" + string(rune('0'+seat))
		eng.SetBotSeat(seat, uid)
		eng.Reduce(uid, game.EvSit, game.SitPayload{Seat: seat})
		eng.Reduce(uid, game.EvReady, struct{}{})
	}

	eng.SetCallMode(game.CallModeOrdered, 0, 0)

	// 真人 skip
	eng.Reduce(humanUID, game.EvCallPass, struct{}{})

	// 3 个 bot 全部 skip
	for seat := 1; seat < 4; seat++ {
		st := eng.State()
		if st.Phase != game.PhaseCallTrump {
			break
		}
		botUID := st.Seats[seat].UID
		_, aerr := eng.Reduce(botUID, game.EvCallPass, struct{}{})
		if aerr != nil {
			t.Fatalf("bot %d pass failed: %s", seat, aerr.Msg)
		}
	}

	st := eng.State()
	if st.Phase != game.PhaseBottom {
		t.Fatalf("after all 4 pass, expected bottom phase, got %s", st.Phase)
	}
	if st.BottomOwnerSeat != 0 {
		t.Fatalf("expected human as bottom owner, got %d", st.BottomOwnerSeat)
	}
	t.Logf("PASS: all skip → bottom phase, owner=seat %d (human)", st.BottomOwnerSeat)
}
