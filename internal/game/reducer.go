package game

import (
	"fmt"
	"upgrade-lan/internal/game/rules"
)

type ReduceResult struct {
	State   GameState
	Changed bool
	Notice  string
}

func Reduce(st GameState, uid string, typ ClientEventType, payload any) (ReduceResult, *AppError) {
	switch st.Phase {
	case PhaseLobby:
		return reduceLobby(st, uid, typ, payload)
	case PhaseCallTrump:
		return reduceCallTrump(st, uid, typ, payload)
	case PhaseBottom:
		return reduceBottom(st, uid, typ, payload)
	case PhaseTrumpFight:
		return reduceTrumpFightV2(st, uid, typ, payload)
	case PhasePlayTrick:
		return reducePlayTrick(st, uid, typ, payload)
	case PhaseRoundSettle:
		return reduceStartNextRound(st, uid, typ, payload)
	case PhaseGameOver:
		return reduceGameOver(st, uid, typ, payload)
	default:
		return ReduceResult{State: st, Changed: false}, ErrStateWrongPhase.WithInfof("非法游戏阶段 %s", st.Phase)
	}
}

func reduceLobby(st GameState, uid string, typ ClientEventType, payload any) (ReduceResult, *AppError) {
	switch typ {
	case EvSit:
		p := payload.(SitPayload)
		if p.Seat < 0 || p.Seat >= 4 {
			return ReduceResult{State: st}, ErrSeatRange.WithInfof("座位号%d越界", p.Seat)
		}
		seat := &st.Seats[p.Seat]
		if seat.UID != "" && seat.UID != uid {
			return ReduceResult{State: st}, ErrStateSeatTaken.WithInfof("该座位已有玩家%s", seat.UID)
		}
		// 如果 uid 已经坐在别处，先清掉旧座位
		for i := 0; i < 4; i++ {
			if st.Seats[i].UID == uid && i != p.Seat {
				st.Seats[i] = SeatState{}
				st.Seats[i].Team = p.Seat % 2
			}
		}
		seat.UID = uid
		seat.Online = true
		seat.Ready = false
		st.Version++
		return ReduceResult{State: st, Changed: true, Notice: fmt.Sprintf("玩家%s已坐入%d号位", uid, p.Seat)}, nil

	case EvLeave:
		// uid 离开自己座位
		for i := 0; i < 4; i++ {
			if st.Seats[i].UID == uid {
				st.Seats[i] = SeatState{}
				st.Version++
				return ReduceResult{State: st, Changed: true, Notice: fmt.Sprintf("玩家%s已离开%d号位", uid, i)}, nil
			}
		}
		return ReduceResult{State: st}, ErrStateNotSeated.WithInfof("当前还未就坐")

	case EvReady, EvUnready:
		wantReady := typ == EvReady
		for i := 0; i < 4; i++ {
			if st.Seats[i].UID == uid {
				st.Seats[i].Ready = wantReady
				st.Version++
				rr := ReduceResult{State: st, Changed: true}

				// 自动 start：4 人都 ready
				if allReady(&st) {
					startDeal(&st)
					rr.State = st
					rr.Notice = "所有人已准备，系统已自动发牌"
				}
				return rr, nil
			}
		}
		return ReduceResult{State: st}, ErrStateNotSeated.WithInfof("当前还未就坐")

	case EvStart:
		// 手动 start：仅当 4 人都 ready（可限制房主）
		if !allReady(&st) {
			return ReduceResult{State: st}, ErrStateNotReady.WithInfof("还有人没准备")
		}
		startDeal(&st)
		return ReduceResult{State: st, Changed: true, Notice: "已手动发牌"}, nil

	default:
		return ReduceResult{State: st}, ErrUnknownEvent.WithInfof("未知Phase状态 %s", st.Phase)
	}
}

func startDeal(st *GameState) {
	// 进入dealing
	st.Phase = PhaseDealing

	// 生成两副牌并洗牌发牌
	deck := rules.NewDoubleDeck()
	rules.ShuffleInPlace(deck)
	hands, bottom := rules.Deal(deck)

	// 写入座位手牌
	for i := 0; i < 4; i++ {
		st.Seats[i].Hand = hands[i]
		st.Seats[i].HandCount = len(hands[i]) // 25张
		// 发牌阶段：先按"本队级牌 + 无主花色"排序，便于判断能否定主
		team := st.Seats[i].Team
		level := st.Teams[team].LevelRank
		tempTrump := rules.Trump{
			LevelRank:    level,
			HasTrumpSuit: false,
		}
		for j := range st.Seats[i].Hand {
			st.Seats[i].Hand[j].SuitClass = rules.ComputeSuitClass(st.Seats[i].Hand[j], tempTrump)
		}
		rules.SortHand(st.Seats[i].Hand, tempTrump)
	}

	// 写入底牌
	st.Bottom = bottom
	st.BottomCount = len(bottom) // 8张
	st.BottomOwnerSeat = -1

	// ---- 初始化本小局定主流转 ----
	st.CallPassMask = 0
	st.CallPassCount = 0

	if st.RoundIndex == 0 {
		// 第一小局：抢定主
		st.CallMode = CallModeRace
		st.CallerSeat = -1
		st.CallTurnSeat = -1
	} else {
		// 后续小局：按上一小局结果决定优先权
		st.CallMode = CallModeOrdered
		st.CallerSeat = st.NextStarterSeat
		st.CallTurnSeat = st.CallerSeat
	}

	st.Trump = TrumpState{
		Trump: rules.Trump{
			HasTrumpSuit: false,
			LevelRank:    rules.RPending,
		},
		DealerSeat: -1,
	}
	st.Points = 0
	st.Record = Record{}
	st.PlayedIDs = nil

	// 发牌结束后进入下一阶段（定主）
	st.Phase = PhaseCallTrump
	st.Version++
}

func flipBottomForTrump(st *GameState) (ReduceResult, *AppError) {
	if len(st.Bottom) == 0 {
		// No bottom yet — shouldn't happen, but handle gracefully
		st.Trump.HasTrumpSuit = false
		st.Phase = PhasePlayTrick
		st.Version++
		return ReduceResult{State: *st, Changed: true, Notice: "硬主（底牌为空）"}, nil
	}
	firstCard := st.Bottom[0]
	st.Trump.HasTrumpSuit = true
	st.Trump.Suit = firstCard.Suit
	st.Trump.LevelRank = st.Teams[0].LevelRank
	st.Trump.DealerSeat = 0
	st.CallerSeat = 0
	refreshCardsSuitClass(st)
	sortAllHands(st)
	enterBottomPhase(st, 0)
	st.Phase = PhaseBottom
	st.Version++
	return ReduceResult{State: *st, Changed: true, Notice: fmt.Sprintf("无人亮主，翻底牌定主：%s", firstCard.Suit)}, nil
}

func reduceCallTrump(st GameState, uid string, typ ClientEventType, payload any) (ReduceResult, *AppError) {
	seat, err := seatIndexByUID(&st, uid)
	if err != nil {
		return ReduceResult{State: st}, err
	}

	switch typ {
	case EvCallPass:
		bit := uint8(1 << uint(seat))
		if (st.CallPassMask & bit) != 0 {
			return ReduceResult{State: st}, ErrDuplicateOps.WithInfo("已跳过亮主")
		}
		st.CallPassMask |= bit
		st.CallPassCount++
		st.Version++

		if st.CallPassCount >= 4 {
			// 无人亮主 → 翻底牌第一张定主
			return flipBottomForTrump(&st)
		}
		return ReduceResult{State: st, Changed: true, Notice: fmt.Sprintf("玩家%d pass", seat)}, nil

	case EvCallTrump:
		p := payload.(CallTrumpPayload)
		if isUsedForTrump(&st, p.CardID) {
			return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo("该牌已使用过")
		}
		hand := st.Seats[seat].Hand
		teamLevel := st.Teams[st.Seats[seat].Team].LevelRank
		used := make(map[int]bool, len(st.UsedForTrumpIDs))
		for _, id := range st.UsedForTrumpIDs {
			used[id] = true
		}
		if err := rules.ValidateCallTrumpV2(hand, p.CardID, teamLevel, used); err != nil {
			return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo(err.Error())
		}
		c := rules.FindCardByID(hand, p.CardID)
		if c == nil {
			return ReduceResult{State: st}, ErrSystem.WithInfo("卡片查找失败")
		}
		st.Trump.HasTrumpSuit = true
		st.Trump.Suit = c.Suit
		st.Trump.LevelRank = teamLevel
		st.Trump.DealerSeat = seat
		st.CallerSeat = seat
		st.UsedForTrumpIDs = append(st.UsedForTrumpIDs, p.CardID)
		refreshCardsSuitClass(&st)
		sortAllHands(&st)
		st.Phase = PhaseTrumpFight
		st.FightPassMask = 0
		st.FightPassCount = 0
		st.Version++
		notice := fmt.Sprintf("玩家%d亮主：%s", seat, c.Suit)
		return ReduceResult{State: st, Changed: true, Notice: notice}, nil

	default:
		return ReduceResult{State: st}, ErrUnknownEvent.WithInfof("亮主阶段不支持事件 %s", typ)
	}
}


func enterBottomPhase(st *GameState, ownerSeat int) {
	st.BottomOwnerSeat = ownerSeat

	// 把底牌"复制"进坐家手牌 -> 33张
	st.Seats[ownerSeat].Hand = append(st.Seats[ownerSeat].Hand, st.Bottom...)
	st.Seats[ownerSeat].HandCount = len(st.Seats[ownerSeat].Hand) // 33张
	rules.SortHand(st.Seats[ownerSeat].Hand, st.Trump.Trump)

	st.Phase = PhaseBottom
	st.Version++
}

func reduceBottom(st GameState, uid string, typ ClientEventType, payload any) (ReduceResult, *AppError) {
	seat, err := seatIndexByUID(&st, uid)
	if err != nil {
		return ReduceResult{State: st}, err
	}
	if seat != st.BottomOwnerSeat {
		return ReduceResult{State: st}, ErrStateNotYourTurn.WithInfof("非底牌所有者")
	}

	switch typ {
	case EvPutBottom:
		p := payload.(PutBottomPayload)
		// 校验8张牌都在坐家手牌里
		hand := st.Seats[seat].Hand
		if len(hand) != 33 {
			return ReduceResult{State: st}, ErrRuleIllegalPlay.WithInfof("当前手牌数为%d，无法扣牌", len(hand))
		}
		newBottom, err := pickCards(hand, p.DiscardIDs)
		if err != nil {
			return ReduceResult{State: st}, err
		}
		// 从手牌移除这8张 -> 回到25
		keep := deleteCards(hand, p.DiscardIDs)
		st.Seats[seat].Hand = keep
		st.Seats[seat].HandCount = 25
		st.Bottom = newBottom
		st.BottomCount = 8

		// V2: 反主已在前一阶段完成，扣底后直接进入出牌阶段
		leaderSeat := st.Trump.DealerSeat
		if leaderSeat < 0 {
			leaderSeat = st.CallerSeat
		}
		st.Phase = PhasePlayTrick
		st.Trick = TrickState{
			LeaderSeat: leaderSeat,
			TurnSeat:   leaderSeat,
			BiggerSeat: -1,
		}
		st.Version++
		notice := fmt.Sprintf("玩家%d完成扣牌，进入出牌阶段，由%d号位先手", seat, leaderSeat)
		return ReduceResult{State: st, Changed: true, Notice: notice}, nil

	default:
		return ReduceResult{State: st}, ErrUnknownEvent.WithInfof("非法事件 %s", typ)
	}
}

func reduceTrumpFightV2(st GameState, uid string, typ ClientEventType, payload any) (ReduceResult, *AppError) {
	seat, err := seatIndexByUID(&st, uid)
	if err != nil {
		return ReduceResult{State: st}, err
	}

	dealer := st.Trump.DealerSeat
	used := make(map[int]bool, len(st.UsedForTrumpIDs))
	for _, id := range st.UsedForTrumpIDs {
		used[id] = true
	}

	switch typ {
	case EvFightPass:
		bit := uint8(1 << uint(seat))
		if (st.FightPassMask & bit) != 0 {
			return ReduceResult{State: st}, ErrDuplicateOps.WithInfo("已跳过反主")
		}
		st.FightPassMask |= bit
		st.FightPassCount++
		st.Version++

		// 除庄家外3人都pass → 进入扣底
		if st.FightPassCount >= 3 {
			enterBottomPhase(&st, dealer)
			st.Phase = PhaseBottom
			st.Version++
			return ReduceResult{State: st, Changed: true, Notice: "反主结束，庄家扣底"}, nil
		}
		return ReduceResult{State: st, Changed: true}, nil

	case EvFightTrump:
		p := payload.(FightTrumpPayload)
		// 队友不能反
		if seat != dealer && st.Seats[seat].Team == st.Seats[dealer].Team {
			return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo("不能反队友的主")
		}
		// 自保后只能用王反
		if st.Trump.SelfProtected {
			isJoker, _, err := rules.ValidateFightTrumpV2(st.Seats[seat].Hand, p.CardIDs, used)
			if err != nil || !isJoker {
				return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo("已自保，只能用一对王反")
			}
		}
		for _, id := range p.CardIDs {
			if used[id] {
				return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo("该牌已使用过")
			}
		}
		hand := st.Seats[seat].Hand
		isJokerPair, newSuit, err := rules.ValidateFightTrumpV2(hand, p.CardIDs, used)
		if err != nil {
			return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo(err.Error())
		}
		// 强度比较：级牌对(1) < 小王对(2) < 大王对(3)
		newRank := calcFightRank(hand, p.CardIDs)
		if newRank <= st.Trump.FightRank {
			return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo("反主牌型强度不足，需要更强的牌型")
		}
		st.UsedForTrumpIDs = append(st.UsedForTrumpIDs, p.CardIDs...)
		st.Trump.FightRank = newRank
		if isJokerPair {
			st.Trump.HasTrumpSuit = false
		} else {
			st.Trump.Suit = newSuit
		}
		// 反主不反庄
		refreshCardsSuitClass(&st)
		sortAllHands(&st)
		// 重置反主窗口，允许更强牌型继续反
		st.FightPassMask = 0
		st.FightPassCount = 0
		st.FightPassMask |= uint8(1 << uint(seat))
		st.FightPassCount = 1
		st.Version++
		return ReduceResult{State: st, Changed: true, Notice: fmt.Sprintf("玩家%d反主成功！", seat)}, nil

	case EvSelfProtect:
		p := payload.(SelfProtectPayload)
		if seat != dealer {
			return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo("只有庄家可以自保")
		}
		if st.Trump.SelfProtected {
			return ReduceResult{State: st}, ErrDuplicateOps.WithInfo("已自保过")
		}
		if isUsedForTrump(&st, p.CardID) {
			return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo("该牌已使用过")
		}
		hand := st.Seats[seat].Hand
		teamLevel := st.Teams[st.Seats[seat].Team].LevelRank
		if err := rules.ValidateSelfProtect(hand, p.CardID, st.Trump.Suit, teamLevel, used); err != nil {
			return ReduceResult{State: st}, ErrRuleIllegalTrump.WithInfo(err.Error())
		}
		st.Trump.SelfProtected = true
		st.UsedForTrumpIDs = append(st.UsedForTrumpIDs, p.CardID)
		st.Version++
		return ReduceResult{State: st, Changed: true, Notice: "庄家自保成功！"}, nil

	default:
		return ReduceResult{State: st}, ErrUnknownEvent.WithInfof("反主阶段不支持事件 %s", typ)
	}
}

func calcFightRank(hand []rules.Card, cardIDs []int) int {
	c1 := rules.FindCardByID(hand, cardIDs[0])
	c2 := rules.FindCardByID(hand, cardIDs[1])
	if c1 == nil || c2 == nil {
		return 0
	}
	if rules.IsBigJoker(*c1) && rules.IsBigJoker(*c2) {
		return 3
	}
	if rules.IsSmallJoker(*c1) && rules.IsSmallJoker(*c2) {
		return 2
	}
	return 1
}

func reducePlayTrick(st GameState, uid string, typ ClientEventType, payload any) (ReduceResult, *AppError) {
	// 合法校验
	if st.Phase != PhasePlayTrick {
		return ReduceResult{State: st}, ErrUnknownEvent.WithInfo("当前不在出牌阶段")
	}
	seat, err := seatIndexByUID(&st, uid)
	if err != nil {
		return ReduceResult{State: st}, err
	}
	if st.Trick.TurnSeat < 0 {
		return ReduceResult{State: st}, ErrStateNotYourTurn.WithInfo("本小局已结束，等待结算")
	}
	if seat != st.Trick.TurnSeat {
		return ReduceResult{State: st}, ErrStateNotYourTurn.WithInfof("请先等待玩家%v出牌", st.Trick.TurnSeat)
	}
	if st.Trick.Plays[seat] != nil {
		return ReduceResult{State: st}, ErrStateNotYourTurn.WithInfo("已出过牌，请等待本回合结束")
	}
	p := payload.(PlayCardsPayload)
	// 根据cardID，从手牌中获取card
	selected, err := pickCards(st.Seats[seat].Hand, p.CardIDs)
	if err != nil {
		return ReduceResult{State: st}, err
	}
	switch typ {
	case EvPlayCards:
		currentMove := PlayedMove{}
		if seat == st.Trick.LeaderSeat {
			// 先手出牌处理
			currentMove, err = leadPlayTrick(&st, seat, selected)
			if err != nil {
				return ReduceResult{State: st}, err
			}
		} else {
			// 后手跟牌处理
			currentMove, err = followTrick(&st, seat, selected)
			if err != nil {
				return ReduceResult{State: st}, err
			}
		}
		// 从手牌移除实际出的牌
		st.Seats[seat].Hand = deleteCards(st.Seats[seat].Hand, currentMove.CardIDs)
		st.Seats[seat].HandCount = len(st.Seats[seat].Hand)
		// 更新 trick
		st.Trick.Plays[seat] = &currentMove
		notice := fmt.Sprintf("玩家%d已出牌", seat)
		if currentMove.Info != "" {
			notice += fmt.Sprintf("【%s】", currentMove.Info)
		}
		// 如果本墩已打满，则回合结算并设置下一墩先手/turnSeat
		if isTrickComplete(&st.Trick) {
			settleNotice := settleTrickEnd(&st)
			if settleNotice != "" {
				notice += "，" + settleNotice
			}
			st.Version++
			return ReduceResult{State: st, Changed: true, Notice: notice}, nil
		}
		// 否则轮到下家
		st.Trick.TurnSeat = (seat + 1) % 4
		st.Version++
		return ReduceResult{State: st, Changed: true, Notice: notice}, nil

	default:
		return ReduceResult{State: st}, ErrUnknownEvent.WithInfof("非法事件 %s", typ)
	}
}

// leadPlayTrick 先手出牌处理
func leadPlayTrick(st *GameState, seat int, selected []rules.Card) (PlayedMove, *AppError) {
	// 先手约束：必须全是同SuitClass（同副花色 或 全主）
	sc, ok := rules.ComputeSuitClassAllSame(selected)
	if !ok {
		return PlayedMove{}, ErrRuleIllegalPlay.WithInfo("所出牌的牌域不一致")
	}
	// 将所出牌解析为多组Block，同一种牌型归于一组
	blockGroups, decomposeErr := rules.DecomposeThrow(selected, st.Trump.Trump, sc)
	if decomposeErr != nil {
		return PlayedMove{}, ErrRuleIllegalPlay.WithInfo(decomposeErr.Error())
	}
	// 校验分解完整性：所有block中的cards总数应等于selected总数
	decomposedCount := 0
	for _, g := range blockGroups {
		for _, b := range g {
			decomposedCount += len(b.Cards)
		}
	}
	if decomposedCount != len(selected) {
		return PlayedMove{}, ErrRuleIllegalPlay.WithInfof("牌型分解不完整，分解%d张但选了%d张", decomposedCount, len(selected))
	}
	currentMove := PlayedMove{
		Seat:      seat,
		SuitClass: sc,
		Move: Move{
			Blocks:  blockGroups,
			CardIDs: getIDs(selected),
			Cards:   selected,
		},
	}
	// 如果有多种牌型，或者有多个同牌型，则视为甩牌，需进行判定并调整leadMove
	if len(blockGroups) > 1 || len(blockGroups[0]) > 1 {
		throwMove := ThrowMove{
			IsThrow:    true,
			IntentMove: cloneMove(currentMove.Move),
		}
		// 甩牌判定，若失败则更新selected，blockGroups
		throwOK, actualMove, info, err := canonicalizeLead(st, currentMove.Seat, sc, throwMove.IntentMove)
		if err != nil {
			return PlayedMove{}, err
		}
		throwMove.ThrowOK = throwOK
		st.Trick.Throw = &throwMove
		// 若甩牌失败，重新修改出牌
		if !throwOK {
			currentMove.Move = actualMove
			currentMove.Info = info
		}
	}
	// 出牌后，将上一回合的延迟状态清空（便于前端展示）
	for i := 0; i < 4; i++ {
		st.Trick.LastPlays[i] = nil
	}
	st.Trick.BiggerSeat = seat
	st.Trick.Resolved = false
	st.Trick.WinnerSeat = -1
	return currentMove, nil
}

// canonicalizeLead 对先手选牌进行甩牌判定
// 规则：若对手能用同花色的任一子结构压制甩牌中的一部分，甩牌作废并裁剪为可甩出的最大子集
// 返回：是否甩牌成功、最终出牌、失败原因，错误
func canonicalizeLead(st *GameState, leaderSeat int, sc rules.SuitClass, intentMove Move) (bool, Move, string, *AppError) {
	groups := intentMove.Blocks
	// 收集每个对手在该牌域下各类牌型的最大值
	defMaxBlocks := make([]map[rules.BlockType]rules.Block, 4) // defMaxBlocks[seat][blockType] = 最大block
	for off := 1; off <= 3; off++ {
		def := (leaderSeat + off) % 4
		defHand := st.Seats[def].Hand
		maxMap := make(map[rules.BlockType]rules.Block)
		// 对每种牌型查找对手手中最大的
		for _, bt := range []rules.BlockType{rules.BlockSingle, rules.BlockPair, rules.BlockTractor} {
			// 拖拉机需要检查各长度
			if bt == rules.BlockTractor {
				for tl := 2; tl <= 6; tl++ {
					defBlocks, err := rules.FindBlocksInHand(defHand, st.Trump.Trump, sc, bt, tl)
					if err != nil || len(defBlocks) == 0 {
						continue
					}
					key := rules.BlockTractor
					if existing, ok := maxMap[key]; !ok || defBlocks[0].RankValue > existing.RankValue {
						maxMap[key] = defBlocks[0]
					}
				}
			} else {
				defBlocks, err := rules.FindBlocksInHand(defHand, st.Trump.Trump, sc, bt, 0)
				if err != nil || len(defBlocks) == 0 {
					continue
				}
				if existing, ok := maxMap[bt]; !ok || defBlocks[0].RankValue > existing.RankValue {
					maxMap[bt] = defBlocks[0]
				}
			}
		}
		defMaxBlocks[def] = maxMap
	}

	// 对甩牌中每个block，检查是否有任一对手能压住
	// 甩牌失败的block被裁剪掉；保留的block组成最终出牌
	var keptBlocks [][]rules.Block
	var keptCards []rules.Card
	failedAny := false

	for _, g := range groups {
		var groupKept []rules.Block
		for _, throwBlock := range g {
			blocked := false
			// 检查任一对手是否能压制此block
			for off := 1; off <= 3; off++ {
				def := (leaderSeat + off) % 4
				maxMap := defMaxBlocks[def]
				defMax, ok := maxMap[throwBlock.Type]
				if !ok {
					continue
				}
				// 对手的最大同牌型 block 能压住此甩牌block
				cmp, err := rules.CompareTwoBlocks(throwBlock, defMax)
				if err != nil {
					continue
				}
				if cmp < 0 {
					// 对手能压制此子结构
					blocked = true
					break
				}
			}
			if !blocked {
				groupKept = append(groupKept, throwBlock)
				keptCards = append(keptCards, throwBlock.Cards...)
			} else {
				failedAny = true
			}
		}
		if len(groupKept) > 0 {
			keptBlocks = append(keptBlocks, groupKept)
		}
	}

	if !failedAny {
		// 无人可压，甩牌成功
		return true, intentMove, "甩牌成功", nil
	}

	// 甩牌失败：裁剪为保留的blocks
	if len(keptBlocks) == 0 || len(keptCards) == 0 {
		// 全部被压住，只能出原始甩牌中最小的一个block
		smallest := findSmallestBlock(groups)
		return false, Move{
			Blocks:  [][]rules.Block{{smallest}},
			Cards:   smallest.Cards,
			CardIDs: getIDs(smallest.Cards),
		}, fmt.Sprintf("⚠️甩牌失败，原计划甩出%v张%v⚠️", len(intentMove.CardIDs), sc), nil
	}

	return false, Move{
		Blocks:  keptBlocks,
		Cards:   keptCards,
		CardIDs: getIDs(keptCards),
	}, fmt.Sprintf("⚠️甩牌失败，原计划甩出%v张%v，部分被裁剪⚠️", len(intentMove.CardIDs), sc), nil
}

// findSmallestBlock 在多组blocks中找到RankValue最小的block
func findSmallestBlock(groups [][]rules.Block) rules.Block {
	var smallest rules.Block
	first := true
	for _, g := range groups {
		for _, b := range g {
			if first || b.RankValue < smallest.RankValue {
				smallest = b
				first = false
			}
		}
	}
	return smallest
}

// followTrick 后手跟牌处理
// 跟牌合法性（是否藏牌）：必须"尽可能满足"先手要求（同牌域/主牌域内），并且满足的形态受"优先同牌型，否则次级牌型"约束。
// 此约束由 ValidateHideCheck 的 buildPlans 降级方案和 hardFail 机制显式保证：
//   - buildPlans 按优先级排列：同结构 > 降级结构（如对子>两单张，拖拉机>对子>单张）
//   - matchOneSubReq 对"手中有但没出"的牌型返回 hardFail，阻止藏牌
//
// 跟牌比较性（是否参与赢墩比较）：只有"整手不垫牌"（同牌域，或全主）时，才进入牌型一致/可比、以及 BiggerSeat 更新。
func followTrick(st *GameState, seat int, selected []rules.Card) (PlayedMove, *AppError) {
	leadSeat := st.Trick.LeaderSeat
	if leadSeat < 0 || leadSeat > 3 {
		return PlayedMove{}, ErrSystem.WithInfof("先手座位%d非法", leadSeat)
	}
	leadPlayed := st.Trick.Plays[leadSeat]
	if leadPlayed == nil {
		return PlayedMove{}, ErrStateNotYourTurn.WithInfof("请等待%d号位先手出牌", leadSeat)
	}
	leadSC := leadPlayed.SuitClass
	leadBlocks := leadPlayed.Move.Blocks
	if len(leadBlocks) == 0 {
		return PlayedMove{}, ErrSystem.WithInfo("先手 blocks 为空，无法跟牌校验")
	}
	// 1) 藏牌校验（含同结构优先的显式约束）
	if err := rules.ValidateHideCheck(st.Seats[seat].Hand, selected, leadBlocks, st.Trump.Trump); err != nil {
		return PlayedMove{}, ErrRuleIllegalFollow.WithInfo(err.Error())
	}
	// 2) 垫牌判定（只按 SuitClass 快判；垫牌不需要分解 blocks）
	padding, blockComparable, sc := rules.ClassifyPaddingAndComparable(selected, leadSC)
	// 3) 组装 currentMove
	currentMove := PlayedMove{
		Seat:      seat,
		SuitClass: sc,
		Move: Move{
			Blocks:  nil,
			CardIDs: getIDs(selected),
			Cards:   selected,
		},
	}
	if padding {
		currentMove.Info = "垫牌"
	} else {
		// 纯域出牌：分解 blocks 供前端展示和后续比较
		blockGroups, decomposeErr := rules.DecomposeThrow(selected, st.Trump.Trump, sc)
		if decomposeErr != nil {
			return PlayedMove{}, ErrSystem.WithInfo(decomposeErr.Error())
		}
		currentMove.Move.Blocks = blockGroups
	}
	// 4) 比较计算（仅纯域出牌参与）
	if blockComparable {
		if st.Trick.BiggerSeat < 0 {
			return PlayedMove{}, ErrSystem.WithInfo("跟牌比较出错，非法BiggerSeat")
		}
		bigSeat := st.Trick.BiggerSeat
		bigMove := st.Trick.Plays[bigSeat]
		if bigMove == nil {
			return PlayedMove{}, ErrSystem.WithInfo("跟牌比较出错，无法找到当前最大出牌方")
		}
		win, err := rules.CompareForTrickWin(bigMove.Blocks, selected, st.Trump.Trump)
		if err != nil {
			return PlayedMove{}, ErrRuleIllegalPlay.WithInfo(err.Error())
		}
		if win {
			st.Trick.BiggerSeat = seat
		}
	}
	return currentMove, nil
}

func settleTrickEnd(st *GameState) string {
	tr := &st.Trick
	if tr.BiggerSeat < 0 || tr.BiggerSeat > 3 {
		tr.BiggerSeat = tr.LeaderSeat
	}
	winner := tr.BiggerSeat
	tr.WinnerSeat = winner
	tr.Resolved = true

	// 统计本墩分数，记牌
	points := 0
	for i := 0; i < 4; i++ {
		mv := tr.Plays[i]
		if mv == nil {
			continue
		}
		points += rules.TrickPoints(mv.Move.Cards)
		updateRecord(st, mv.Move.Cards)
		for _, c := range mv.Move.Cards {
			st.PlayedIDs = append(st.PlayedIDs, c.ID)
		}
	}
	if !inCallerGroup(st, winner) {
		st.Points += points
	}

	// 准备下一墩：先把本墩搬到 LastPlays，再清空 Plays
	tr.LeaderSeat = winner
	tr.TurnSeat = winner
	for i := 0; i < 4; i++ {
		tr.LastPlays[i] = tr.Plays[i]
		tr.Plays[i] = nil
	}
	tr.Throw = nil

	st.TrickIndex++
	notice := ""
	if inCallerGroup(st, winner) {
		notice = fmt.Sprintf("本墩结束，赢家:%d号位（坐家），共跑分:%d，打家不得分", winner, points)
	} else {
		notice = fmt.Sprintf("本墩结束，赢家:%d号位（打家），共吃分:%d，打家累计分:%d", winner, points, st.Points)
	}

	// 末墩抠底：在"所有人手牌为空"时触发
	if isLastTrickAfterThisTrick(st) {
		st.Trick.TurnSeat = -1
		digNotice := settleDigBottom(st, winner)
		notice += "。" + digNotice
		roundNotice := settleRoundEnd(st)
		if roundNotice != "" {
			notice += "。" + roundNotice
		}
	}

	return notice
}

func settleDigBottom(st *GameState, winner int) string {
	if st.BottomRevealed { // 幂等：防重复触发
		return ""
	}
	st.BottomRevealed = true

	base := rules.TrickPoints(st.Bottom) // 底牌分（5/10/K）
	mul := 1
	if winner >= 0 && winner < 4 {
		if pm := st.Trick.LastPlays[winner]; pm != nil {
			if len(pm.Blocks) > 0 && len(pm.Blocks[0]) > 0 {
				mul = rules.DigMultiplierByWinnerMove(pm.Blocks[0][0].Type)
			}
		}
	}
	award := base * mul

	st.BottomPoints = base
	st.BottomMul = mul
	dig, reason := canDigBottom(st, winner)
	if dig {
		st.Points += award
		st.BottomAward = award
	} else {
		st.BottomAward = 0
	}
	st.BottomReveal = append([]rules.Card(nil), st.Bottom...)
	if !dig {
		return reason
	}
	return fmt.Sprintf("末墩抠底，底牌分=%d×%d，打家累计分=%d", base, mul, st.Points)
}

func settleRoundEnd(st *GameState) string {
	if st.Phase == PhaseRoundSettle {
		return ""
	}
	out := computeRoundOutcome(st)

	// callerTeam 以庄家所在队为准（硬主也成立）
	cs := st.Trump.DealerSeat
	if cs < 0 || cs > 3 {
		return fmt.Sprintf("Fatal! DealerSeat非法取值:%d", cs)
	}
	callerTeam := st.Seats[cs].Team
	defTeam := 1 - callerTeam

	// 写入升级（先记录旧等级用于判定 game_over）
	callerOldRank := st.Teams[callerTeam].LevelRank
	defenderOldRank := st.Teams[defTeam].LevelRank
	st.Teams[callerTeam].LevelRank = rules.AddRank(st.Teams[callerTeam].LevelRank, out.CallerDelta)
	st.Teams[defTeam].LevelRank = rules.AddRank(st.Teams[defTeam].LevelRank, out.DefenderDelta)

	// 检测整局结束：某队升级后到达或超过 RA
	// 由于 AddRank 超过 RA 会 wrap 回 R2，需要用 canReachA 判定
	winnerTeam := -1
	if out.CallerDelta > 0 && canReachA(callerOldRank, out.CallerDelta) {
		winnerTeam = callerTeam
	} else if out.DefenderDelta > 0 && canReachA(defenderOldRank, out.DefenderDelta) {
		winnerTeam = defTeam
	}

	if winnerTeam >= 0 {
		// 整局结束
		st.WinnerTeam = winnerTeam
		st.Phase = PhaseGameOver
		teamLabel := "⓪②队"
		if winnerTeam == 1 {
			teamLabel = "①③队"
		}
		notice := fmt.Sprintf(
			"🎉 整局结束！%s获胜！打家得分=%d，结果=%s",
			teamLabel, st.Points, out.Label,
		)
		return notice
	}

	// 写入下一局先手
	st.NextStarterSeat = out.NextStarterSeat
	st.CallMode = CallModeOrdered
	// 给前端展示用字段
	st.RoundPointsFinal = st.Points
	st.RoundResultLabel = out.Label
	st.CallerDelta = out.CallerDelta
	st.DefenderDelta = out.DefenderDelta

	// 切 phase：等待 nextStarter 点击开始下一局
	st.Phase = PhaseRoundSettle

	// 注意：这里不清 Points/Trick 等，让前端还能看到本局结果
	notice := fmt.Sprintf(
		"小局结束：打家得分=%d，结果=%s，坐家+%d 打家+%d，下一局先手定主权=玩家%d（需其点击开始下一局）",
		st.RoundPointsFinal, st.RoundResultLabel, st.CallerDelta, st.DefenderDelta, st.NextStarterSeat,
	)
	if st.Points >= 80 {
		notice += fmt.Sprintf("（换坐：叫主起点从%d号位顺延到%d号位）", st.Trump.DealerSeat, st.NextStarterSeat)
	}
	return notice
}

func computeRoundOutcome(st *GameState) RoundOutcome {
	p := st.Points
	callerSeat := st.Trump.DealerSeat
	nextSeat := callerSeat
	if p >= 80 {
		nextSeat = (callerSeat + 1) % 4
	}
	// 0 分光头必须单独判定，避免被 <40 吞掉
	if p == 0 {
		return RoundOutcome{"光头", 3, 0, nextSeat} // nextSeat 在 p>=80? 不会，0<80，因此仍是 callerSeat
	}
	if p >= 200 {
		return RoundOutcome{"满分", 0, 3, nextSeat}
	}
	if p >= 160 {
		return RoundOutcome{"大胜", 0, 2, nextSeat}
	}
	if p >= 120 {
		return RoundOutcome{"过大关", 0, 1, nextSeat}
	}
	if p >= 80 {
		return RoundOutcome{"换坐", 0, 0, nextSeat}
	} // 仅让先手
	if p >= 40 {
		return RoundOutcome{"过小关", 1, 0, nextSeat}
	}
	return RoundOutcome{"不过小关", 2, 0, nextSeat} // 1–39
}

func reduceStartNextRound(st GameState, uid string, typ ClientEventType, payload any) (ReduceResult, *AppError) {
	if typ != EvStartNextRound {
		return ReduceResult{State: st}, ErrUnknownEvent.WithInfof("非法事件 %s", typ)
	}
	if st.Phase != PhaseRoundSettle {
		return ReduceResult{State: st}, ErrUnknownEvent.WithInfo("当前不在小局结算阶段")
	}
	seat, err := seatIndexByUID(&st, uid)
	if err != nil {
		return ReduceResult{State: st}, err
	}
	if seat != st.NextStarterSeat {
		return ReduceResult{State: st}, ErrStateNotYourTurn.WithInfof("请等待%d号位开始下一局", st.NextStarterSeat)
	}
	// ---- 跨小局推进：RoundIndex + 清场 ----
	st.RoundIndex++

	// 下一局 ordered 定主起点：CallerSeat = NextStarterSeat
	st.CallerSeat = st.NextStarterSeat
	st.CallTurnSeat = st.NextStarterSeat
	st.CallPassMask = 0
	st.CallPassCount = 0
	st.FightPassMask = 0
	st.FightPassCount = 0

	// 清理本局积分与末墩信息（你若实现了底牌公开/抠底字段，也在这里清）
	st.Points = 0
	st.RoundPointsFinal = 0
	st.RoundResultLabel = ""
	st.CallerDelta = 0
	st.DefenderDelta = 0

	// 清理回合状态
	st.TrickIndex = 0
	st.Trick = TrickState{} // 下一局进入 PhasePlayTrick 时再初始化
	st.BottomOwnerSeat = -1
	st.BottomCount = 0
	st.BottomRevealed = false
	st.PlayedIDs = nil
	st.UsedForTrumpIDs = nil
	// st.Bottom / st.Seats[i].Hand 等会在发牌时覆盖（Bottom 是 json:"-" 私有字段）

	// 清理 Trump（下一局重新定主）
	st.Trump = TrumpState{DealerSeat: -1}

	// 发牌
	st.Phase = PhaseDealing
	startDeal(&st)
	notice := fmt.Sprintf("玩家%d开始下一小局（第%d局），%d号位优先定主", seat, st.RoundIndex, st.CallerSeat)
	return ReduceResult{State: st, Changed: true, Notice: notice}, nil
}

func reduceGameOver(st GameState, uid string, typ ClientEventType, payload any) (ReduceResult, *AppError) {
	switch typ {
	case EvNewGame:
		// 重置整局状态，回到 lobby
		st.Phase = PhaseLobby
		st.RoundIndex = 0
		st.WinnerTeam = -1
		st.Points = 0
		st.RoundPointsFinal = 0
		st.RoundResultLabel = ""
		st.CallerDelta = 0
		st.DefenderDelta = 0
		st.TrickIndex = 0
		st.Trick = TrickState{}
		st.BottomOwnerSeat = -1
		st.BottomCount = 0
		st.BottomRevealed = false
		st.BottomReveal = nil
		st.BottomPoints = 0
		st.BottomMul = 0
		st.BottomAward = 0
		st.PlayedIDs = nil
		st.Trump = TrumpState{DealerSeat: -1}
		st.CallMode = CallModeRace
		st.CallerSeat = -1
		st.CallTurnSeat = -1
		st.CallPassMask = 0
		st.CallPassCount = 0
		st.FightPassMask = 0
		st.FightPassCount = 0
		st.NextStarterSeat = 0
		st.Record = Record{}
		// 重置双方级牌
		st.Teams[0].LevelRank = rules.R2
		st.Teams[1].LevelRank = rules.R2
		// 保留座位玩家，清除手牌，取消准备
		for i := 0; i < 4; i++ {
			st.Seats[i].Hand = nil
			st.Seats[i].HandCount = 0
			st.Seats[i].Ready = false
		}
		st.Version++
		return ReduceResult{State: st, Changed: true, Notice: "新一局已开始，请重新准备"}, nil
	default:
		return ReduceResult{State: st}, ErrUnknownEvent.WithInfof("非法事件 %s", typ)
	}
}
