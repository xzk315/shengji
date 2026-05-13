import { computed } from 'vue'
import { useGameStore } from '../store/game'

export function useSeatStatus() {
  const game = useGameStore()
  const v = computed(() => game.view)

  function seatStatus(idx: number): string {
    const view = v.value
    if (!view) return ''
    const s = view.seats[idx]
    if (!s.uid) return '空位'
    if (!s.online) return '离线'
    if (view.phase === 'lobby') return s.ready ? '已准备' : '未准备'

    if (view.phase === 'call_trump') {
      if (view.callPassedSeats[idx]) return '已跳过'
      if (idx === view.callTurnSeat && view.callMode === 'ordered') return '轮到定主'
      if (view.callMode === 'race') return '抢主中'
      return '等待定主'
    }
    if (view.phase === 'bottom') {
      return idx === view.bottomOwnerSeat ? '扣底中' : '等待扣底'
    }
    if (view.phase === 'trump_fight') {
      if (idx === view.bottomOwnerSeat) return '等待他人改主/攻主'
      if (view.fightPassedSeats[idx]) return '已跳过'
      return '改主/攻主思考中'
    }
    if (view.phase === 'play_trick' || view.phase === 'follow_trick') {
      const pm = view.trick?.playedMoves?.[idx]
      const hasPlayed = !!pm
      if (hasPlayed) return idx === view.trick?.leaderSeat ? '已先手出牌' : '已出牌'
      if (idx === view.trick?.turnSeat) return '轮到出牌'
      return '等待出牌'
    }
    return ''
  }

  function isActiveSeat(idx: number): boolean {
    const view = v.value
    if (!view) return false
    if (view.phase === 'call_trump') {
      if (view.callMode === 'ordered') return idx === view.callTurnSeat
      return view.trump.callerSeat === -1 && !view.callPassedSeats[idx]
    }
    if (view.phase === 'bottom') {
      return idx === view.bottomOwnerSeat
    }
    if (view.phase === 'trump_fight') {
      if (idx === view.bottomOwnerSeat) return false
      return !view.fightPassedSeats[idx]
    }
    if (view.phase === 'play_trick' || view.phase === 'follow_trick') {
      return idx === view.trick?.turnSeat
    }
    return false
  }

  return { seatStatus, isActiveSeat }
}
