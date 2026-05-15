package room

import (
	"encoding/json"
	"testing"

	"upgrade-lan/internal/game"
)

func TestParseClientEvent_Sit(t *testing.T) {
	raw := json.RawMessage(`{"seat": 0}`)
	typ, p, err := ParseClientEvent("room.sit", raw)
	if err != nil {
		t.Fatal(err)
	}
	if typ != game.EvSit {
		t.Errorf("expected EvSit, got %s", typ)
	}
	pl := p.(game.SitPayload)
	if pl.Seat != 0 {
		t.Errorf("expected seat 0, got %d", pl.Seat)
	}
}

func TestParseClientEvent_SitBadJSON(t *testing.T) {
	_, _, err := ParseClientEvent("room.sit", json.RawMessage(`bad`))
	if err == nil {
		t.Fatal("expected error for bad JSON")
	}
}

func TestParseClientEvent_SitInvalidSeat(t *testing.T) {
	_, _, err := ParseClientEvent("room.sit", json.RawMessage(`{"seat": 5}`))
	if err == nil {
		t.Fatal("expected error for seat out of range")
	}
}

func TestParseClientEvent_Simple(t *testing.T) {
	tests := []struct {
		typ  string
		raw  string
		want game.ClientEventType
	}{
		{"room.leave_seat", `{}`, game.EvLeave},
		{"room.ready", `{}`, game.EvReady},
		{"room.unready", `{}`, game.EvUnready},
		{"game.start", `{}`, game.EvStart},
		{"game.call_pass", `{}`, game.EvCallPass},
		{"game.fight_pass", `{}`, game.EvFightPass},
		{"game.start_next_round", `{}`, game.EvStartNextRound},
		{"game.new_game", `{}`, game.EvNewGame},
	}
	for _, tt := range tests {
		t.Run(tt.typ, func(t *testing.T) {
			typ, _, err := ParseClientEvent(tt.typ, json.RawMessage(tt.raw))
			if err != nil {
				t.Fatal(err)
			}
			if typ != tt.want {
				t.Errorf("expected %s, got %s", tt.want, typ)
			}
		})
	}
}

func TestParseClientEvent_CallTrump(t *testing.T) {
	raw := json.RawMessage(`{"cardId": 42}`)
	typ, p, err := ParseClientEvent("game.call_trump", raw)
	if err != nil {
		t.Fatal(err)
	}
	if typ != game.EvCallTrump {
		t.Errorf("expected EvCallTrump, got %s", typ)
	}
	pl := p.(game.CallTrumpPayload)
	if pl.CardID != 42 {
		t.Errorf("expected cardID 42, got %d", pl.CardID)
	}
}

func TestParseClientEvent_CallTrumpInvalid(t *testing.T) {
	_, _, err := ParseClientEvent("game.call_trump", json.RawMessage(`{"cardId": -1}`))
	if err == nil {
		t.Fatal("expected error for invalid cardId")
	}
}

func TestParseClientEvent_FightTrump(t *testing.T) {
	raw := json.RawMessage(`{"cardIds": [10, 20]}`)
	typ, p, err := ParseClientEvent("game.fight_trump", raw)
	if err != nil {
		t.Fatal(err)
	}
	if typ != game.EvFightTrump {
		t.Errorf("expected EvFightTrump, got %s", typ)
	}
	pl := p.(game.FightTrumpPayload)
	if len(pl.CardIDs) != 2 || pl.CardIDs[0] != 10 || pl.CardIDs[1] != 20 {
		t.Errorf("unexpected card IDs: %v", pl.CardIDs)
	}
}

func TestParseClientEvent_FightTrumpNotPair(t *testing.T) {
	_, _, err := ParseClientEvent("game.fight_trump", json.RawMessage(`{"cardIds": [10]}`))
	if err == nil {
		t.Fatal("expected error for single card fight")
	}
}

func TestParseClientEvent_SelfProtect(t *testing.T) {
	raw := json.RawMessage(`{"cardId": 7}`)
	typ, p, err := ParseClientEvent("game.self_protect", raw)
	if err != nil {
		t.Fatal(err)
	}
	if typ != game.EvSelfProtect {
		t.Errorf("expected EvSelfProtect, got %s", typ)
	}
	pl := p.(game.SelfProtectPayload)
	if pl.CardID != 7 {
		t.Errorf("expected cardID 7, got %d", pl.CardID)
	}
}

func TestParseClientEvent_PlayCards(t *testing.T) {
	raw := json.RawMessage(`{"cardIds": [1, 2, 3]}`)
	typ, p, err := ParseClientEvent("game.play_cards", raw)
	if err != nil {
		t.Fatal(err)
	}
	if typ != game.EvPlayCards {
		t.Errorf("expected EvPlayCards, got %s", typ)
	}
	pl := p.(game.PlayCardsPayload)
	if len(pl.CardIDs) != 3 {
		t.Errorf("expected 3 cards, got %d", len(pl.CardIDs))
	}
}

func TestParseClientEvent_PlayCardsEmpty(t *testing.T) {
	_, _, err := ParseClientEvent("game.play_cards", json.RawMessage(`{"cardIds": []}`))
	if err == nil {
		t.Fatal("expected error for empty card list")
	}
}

func TestParseClientEvent_PutBottom(t *testing.T) {
	raw := json.RawMessage(`{"discardIds": [1,2,3,4,5,6,7,8]}`)
	typ, p, err := ParseClientEvent("game.put_bottom", raw)
	if err != nil {
		t.Fatal(err)
	}
	if typ != game.EvPutBottom {
		t.Errorf("expected EvPutBottom, got %s", typ)
	}
	pl := p.(game.PutBottomPayload)
	if len(pl.DiscardIDs) != 8 {
		t.Errorf("expected 8 cards, got %d", len(pl.DiscardIDs))
	}
}

func TestParseClientEvent_PutBottomWrongCount(t *testing.T) {
	_, _, err := ParseClientEvent("game.put_bottom", json.RawMessage(`{"discardIds": [1,2,3]}`))
	if err == nil {
		t.Fatal("expected error for wrong discard count")
	}
}

func TestParseClientEvent_UnknownEvent(t *testing.T) {
	_, _, err := ParseClientEvent("game.unknown_thing", json.RawMessage(`{}`))
	if err == nil {
		t.Fatal("expected error for unknown event type")
	}
}
