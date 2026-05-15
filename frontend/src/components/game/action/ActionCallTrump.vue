<script setup lang="ts">
import { useGameStore } from '../../../store/game'
import { useSelection } from '../../../composables/useSelection'
import { computed } from 'vue'

const game = useGameStore()
const { toArray } = useSelection()
const v = computed(() => game.view)
const mySeat = computed(() => v.value?.mySeat ?? -1)

const canCall = computed(() =>
  v.value?.phase === 'call_trump' &&
  mySeat.value >= 0 &&
  (v.value.callMode === 'race'
    ? v.value.trump.dealerSeat === -1
    : mySeat.value === v.value.callTurnSeat)
)

const teamLevel = computed(() => {
  if (mySeat.value < 0 || !v.value) return ''
  return v.value.teams[mySeat.value % 2].levelRank
})

function callTrump() {
  if (!canCall.value) return
  const ids = toArray()
  const hand = v.value?.myHand?.flat() ?? []
  if (ids.length !== 1) {
    game.pushMessage('error', '亮主：请选择 1 张本组级牌')
    return
  }
  const card = hand.find(c => c.id === ids[0])
  if (!card) {
    game.pushMessage('error', '手牌中找不到所选牌')
    return
  }
  if (card.rank !== teamLevel.value) {
    game.pushMessage('error', `必须使用本组级牌（${teamLevel.value}）`)
    return
  }
  game.sendEvent('game.call_trump', { cardId: ids[0] })
}

function callPass() {
  if (!canCall.value) return
  game.sendEvent('game.call_pass', {})
}
</script>

<template>
  <button @click="callTrump" :disabled="!canCall">亮主</button>
  <button @click="callPass" :disabled="!canCall">跳过</button>
</template>

<style scoped>
button {
  background: rgba(255, 215, 0, 1);
  margin-right: 6px;
  margin-bottom: 6px;
  min-width: 60px;
  min-height: 44px;
  border: 1px solid transparent;
  outline: none;
}
button:disabled { opacity: 0.3; cursor: not-allowed; }
button:hover { background: rgba(255, 215, 0, 0.7); }
</style>
