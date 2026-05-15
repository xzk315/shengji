package room

import (
	"fmt"
	"testing"

	"upgrade-lan/internal/bot"
	"upgrade-lan/internal/game"
)

func TestE2E_FourBotsFullGame(t *testing.T) {
	d := bot.NewDecider(0)
	eng := game.NewEngine("e2e")

	for seat := 0; seat < 4; seat++ {
		uid := fmt.Sprintf("bot:%d", seat)
		eng.SetBotSeat(seat, uid)

		res, aerr := eng.Reduce(uid, game.EvSit, game.SitPayload{Seat: seat})
		if aerr != nil {
			t.Fatalf("sit seat %d: %s", seat, aerr.Msg)
		}
		requireChanged(t, res)

		res, aerr = eng.Reduce(uid, game.EvReady, struct{}{})
		if aerr != nil {
			t.Fatalf("ready seat %d: %s", seat, aerr.Msg)
		}
		requireChanged(t, res)
	}

	st := eng.State()
	if st.Phase != game.PhaseCallTrump {
		t.Fatalf("expected call_trump after 4 ready, got %s", st.Phase)
	}

	maxSteps := 2000
	roundCount := 0
	lastRound := -1

	for step := 0; step < maxSteps; step++ {
		st = eng.State()

		if st.RoundIndex > lastRound {
			lastRound = st.RoundIndex
			roundCount++
		}

		if st.Phase == game.PhaseGameOver {
			t.Logf("E2E: game over at step %d, rounds=%d", step, roundCount)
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

	t.Fatalf("E2E: did not finish after %d steps (phase=%s, round=%d)", maxSteps, st.Phase, st.RoundIndex)
}

func TestE2E_MultipleGames(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping multi-game E2E in short mode")
	}
	for g := 0; g < 3; g++ {
		t.Run(fmt.Sprintf("game_%d", g), func(t *testing.T) {
			TestE2E_FourBotsFullGame(t)
		})
	}
}

func currentActor(st game.GameState, skip map[int]bool) int {
	switch st.Phase {
	case game.PhaseCallTrump:
		if st.CallMode == game.CallModeOrdered {
			s := st.CallTurnSeat
			if !skip[s] && (st.CallPassMask&(1<<uint(s))) == 0 {
				return s
			}
			return -1
		}
		for i := 0; i < 4; i++ {
			if !skip[i] && (st.CallPassMask&(1<<uint(i))) == 0 {
				return i
			}
		}
		return -1
	case game.PhaseBottom:
		return st.BottomOwnerSeat
	case game.PhaseTrumpFight:
		for i := 0; i < 4; i++ {
			if i == st.Trump.DealerSeat {
				continue
			}
			if !skip[i] && (st.FightPassMask&(1<<uint(i))) == 0 {
				return i
			}
		}
		return -1
	case game.PhasePlayTrick:
		return st.Trick.TurnSeat
	case game.PhaseRoundSettle:
		if !skip[st.NextStarterSeat] {
			return st.NextStarterSeat
		}
		return -1
	case game.PhaseGameOver:
		for i := 0; i < 4; i++ {
			if !skip[i] && st.Seats[i].UID != "" {
				return i
			}
		}
		return -1
	}
	return -1
}

func phasePassAction(st game.GameState) (game.ClientEventType, any) {
	switch st.Phase {
	case game.PhaseCallTrump:
		return game.EvCallPass, struct{}{}
	case game.PhaseTrumpFight:
		return game.EvFightPass, struct{}{}
	}
	return "", nil
}

func fallbackActor(st game.GameState, skip map[int]bool) int {
	for i := 0; i < 4; i++ {
		if !skip[i] && st.Seats[i].UID != "" {
			return i
		}
	}
	return -1
}

func requireChanged(t *testing.T, res game.ReduceResult) {
	t.Helper()
	if !res.Changed {
		t.Error("expected state to change")
	}
}
