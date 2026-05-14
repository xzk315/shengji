<script setup lang="ts">
import { useGameStore } from '../../../store/game'
import { useSelection } from '../../../composables/useSelection'
import { useGameActions } from '../../../composables/useGameActions'
import { computed } from 'vue'

const game = useGameStore()
const { toArray } = useSelection()
const { splitJokers } = useGameActions()
const v = computed(() => game.view)
const mySeat = computed(() => v.value?.mySeat ?? -1)

const canCall = computed(() =>
  v.value?.phase === 'call_trump' &&
  mySeat.value >= 0 &&
  (v.value.callMode === 'race'
    ? v.value.trump.callerSeat === -1
    : mySeat.value === v.value.callTurnSeat)
)

function callTrump() {
  if (!canCall.value) return
  const ids = toArray()
  if (!v.value?.myHand || v.value.myHand.length === 0) {
    game.pushMessage('error', '手牌尚未同步，无法操作')
    return
  }
  const { jokers, others } = splitJokers(ids)
  if (jokers.length !== 1) {
    game.pushMessage('error', '定主：请选择且仅选择 1 张王（${ids.length} 张中 ${jokers.length} 张王）')
    return
  }
  const joker = jokers[0]
  if (!joker) return
  if (others.length !== 1 && others.length !== 2) {
    game.pushMessage('error', '定主：还需选择 1~2 张级牌')
    return
  }
  game.sendEvent('game.call_trump', {
    jokerId: joker.id,
    levelIds: others.map((c) => c.id),
  })
}
</script>

<template>
  <button @click="callTrump" :disabled="!canCall">定主</button>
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
