package room

import (
	"encoding/json"
	"upgrade-lan/internal/game"
)

func ParseClientEvent(typ string, raw json.RawMessage) (game.ClientEventType, any, *game.AppError) {
	switch typ {
	case string(game.EvSit):
		var p game.SitPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, game.ErrBadJSON.WithInfo("选座请求解析错误")
		}
		if err := p.Validate(); err != nil {
			return "", nil, game.ErrInvalidPayload.WithInfo(err.Error())
		}
		return game.EvSit, p, nil
	case string(game.EvLeave):
		return game.EvLeave, struct{}{}, nil
	case string(game.EvReady):
		return game.EvReady, struct{}{}, nil
	case string(game.EvUnready):
		return game.EvUnready, struct{}{}, nil
	case string(game.EvStart):
		return game.EvStart, struct{}{}, nil

	case string(game.EvCallPass):
		return game.EvCallPass, struct{}{}, nil
	case string(game.EvCallTrump):
		var p game.CallTrumpPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, game.ErrBadJSON.WithInfo("定主请求解析错误")
		}
		if err := p.Validate(); err != nil {
			return "", nil, game.ErrInvalidPayload.WithInfo(err.Error())
		}
		return game.EvCallTrump, p, nil

	case string(game.EvPutBottom):
		var p game.PutBottomPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, game.ErrBadJSON.WithInfo("扣底请求解析错误")
		}
		if err := p.Validate(); err != nil {
			return "", nil, game.ErrInvalidPayload.WithInfo(err.Error())
		}
		return game.EvPutBottom, p, nil

	case string(game.EvFightTrump):
		var p game.FightTrumpPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, game.ErrBadJSON.WithInfo("反主请求解析错误")
		}
		if err := p.Validate(); err != nil {
			return "", nil, game.ErrInvalidPayload.WithInfo(err.Error())
		}
		return game.EvFightTrump, p, nil

	case string(game.EvFightPass):
		return game.EvFightPass, struct{}{}, nil

	case string(game.EvSelfProtect):
		var p game.SelfProtectPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, game.ErrBadJSON.WithInfo("自保请求解析错误")
		}
		if err := p.Validate(); err != nil {
			return "", nil, game.ErrInvalidPayload.WithInfo(err.Error())
		}
		return game.EvSelfProtect, p, nil

	case string(game.EvPlayCards):
		var p game.PlayCardsPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", nil, game.ErrBadJSON.WithInfo("出牌请求解析错误")
		}
		if err := p.Validate(); err != nil {
			return "", nil, game.ErrInvalidPayload.WithInfo(err.Error())
		}
		return game.EvPlayCards, p, nil
	case string(game.EvStartNextRound):
		return game.EvStartNextRound, struct{}{}, nil
	case string(game.EvNewGame):
		return game.EvNewGame, struct{}{}, nil
	default:
		return "", nil, game.ErrUnknownEvent.WithInfof("非法事件 %s", typ)
	}
}
