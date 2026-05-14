package game

type ClientEventType string

const (
	EvSit     ClientEventType = "room.sit"
	EvLeave   ClientEventType = "room.leave_seat"
	EvReady   ClientEventType = "room.ready"
	EvUnready ClientEventType = "room.unready"

	EvStart          ClientEventType = "game.start"
	EvStartNextRound ClientEventType = "game.start_next_round"
	EvNewGame        ClientEventType = "game.new_game"

	EvCallTrump   ClientEventType = "game.call_trump"
	EvCallPass    ClientEventType = "game.call_pass"
	EvPutBottom   ClientEventType = "game.put_bottom"
	EvFightTrump  ClientEventType = "game.fight_trump"
	EvFightPass   ClientEventType = "game.fight_pass"
	EvSelfProtect ClientEventType = "game.self_protect"

	EvPlayCards ClientEventType = "game.play_cards"
)

// ---- 请求Payload ----

type SitPayload struct {
	Seat int `json:"seat"`
}

type CallTrumpPayload struct {
	CardID int `json:"cardId"`
}

func (p CallTrumpPayload) Validate() *AppError {
	if p.CardID <= 0 {
		return ErrEmptyCards.WithInfo("请选择一张级牌")
	}
	return nil
}

type FightTrumpPayload struct {
	CardIDs []int `json:"cardIds"`
}

func (p FightTrumpPayload) Validate() *AppError {
	if len(p.CardIDs) != 2 {
		return ErrWrongCardsNum.WithInfof("反主需要2张牌，当前%d张", len(p.CardIDs))
	}
	if p.CardIDs[0] == p.CardIDs[1] {
		return ErrDuplicateIDs.WithInfo("反主需要2张不同的牌")
	}
	return nil
}

type SelfProtectPayload struct {
	CardID int `json:"cardId"`
}

func (p SelfProtectPayload) Validate() *AppError {
	if p.CardID <= 0 {
		return ErrEmptyCards.WithInfo("请选择一张级牌")
	}
	return nil
}

type PutBottomPayload struct {
	DiscardIDs []int `json:"discardIds"` // 必须正好8张，从33张手牌里选
}

type PlayCardsPayload struct {
	CardIDs []int `json:"cardIds"`
}

// ---- PayLoad 校验 ----

func (p SitPayload) Validate() *AppError {
	if p.Seat < 0 || p.Seat >= 4 {
		return ErrSeatRange
	}
	return nil
}


func (p PutBottomPayload) Validate() *AppError {
	if err := validateLen(p.DiscardIDs, 8); err != nil {
		return err
	}
	if err := validateUnique(p.DiscardIDs); err != nil {
		return err
	}
	return nil
}

func (p PlayCardsPayload) Validate() *AppError {
	if err := validateNonEmpty(p.CardIDs); err != nil {
		return err
	}
	if err := validateUnique(p.CardIDs); err != nil {
		return err
	}
	return nil
}
