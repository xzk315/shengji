// ===== ViewState：与后端 snapshot.go ViewState 一一对应 =====

export type Phase =
  | 'lobby'
  | 'dealing'
  | 'call_trump'
  | 'bottom'
  | 'trump_fight'
  | 'play_trick'
  | 'round_settle'
  | 'game_over'

export type Suit = string
export type Rank = string
export type SuitClass = string

export type Card = {
  id: number
  suit?: Suit
  rank: Rank
  suit_class?: SuitClass
}

export type SeatView = {
  uid: string
  ready: boolean
  online: boolean
  team: number
  handCount: number
}

export type TeamView = {
  levelRank: Rank
}

export type TrumpState = {
  hasTrumpSuit: boolean
  suit: Suit
  levelRank: Rank
  selfProtected: boolean
  dealerSeat: number
}

export type Block = {
  type: string
  suitClass: SuitClass
  cards: Card[]
  tractorLen: number
}

export type Move = {
  blocks: Block[][]
  actualIds: number[]
  cards: Card[]
}

export type PlayedMove = {
  followMove: Move
  seat: number
  suitClass: SuitClass
  info: string
}

export type ThrowMove = {
  isThrow: boolean
  throwOk: boolean
  intentMove: Move
}

export type TrickState = {
  leaderSeat: number
  turnSeat: number
  playedMoves: (PlayedMove | null)[]
  throwMove: ThrowMove | null
  biggerSeat: number
  resolved: boolean
  winnerSeat: number
  lastMoves: (PlayedMove | null)[]
}

export type SuitRecord = {
  a: number
  k: number
  ten: number
  num: number
}

export type Record = {
  spade: SuitRecord
  heart: SuitRecord
  diamond: SuitRecord
  club: SuitRecord
  bigJoker: number
  smallJoker: number
}

export type CallMode = 'race' | 'ordered'

export type ViewState = {
  roomId: string
  phase: Phase
  version: number
  seats: [SeatView, SeatView, SeatView, SeatView]
  teams: [TeamView, TeamView]

  roundIndex: number
  callMode: CallMode
  callPassedSeats: [boolean, boolean, boolean, boolean]
  starterSeat: number
  callTurnSeat: number
  callPassCount: number
  fightPassedSeats: [boolean, boolean, boolean, boolean]
  fightPassCount: number
  bottomOwnerSeat: number

  trickIndex: number
  trump: TrumpState
  trick: TrickState
  points: number
  hideRecord: boolean
  record: Record

  // 末墩抠底
  bottomRevealed: boolean
  bottomReveal: Card[]
  bottomPoints: number
  bottomMul: number
  bottomAward: number

  // 小局结算
  roundPointsFinal: number
  roundResultLabel: string
  callerDelta: number
  defenderDelta: number
  nextStarterSeat: number

  // 整局结束
  winnerTeam: number // 0 or 1, -1 表示未结束

  // 私有（按 uid 过滤）
  mySeat: number
  myBottom: Card[]
  myHand: Card[][]
}
