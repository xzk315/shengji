<script setup lang="ts">
import { useGameStore } from '../../../store/game'
import { useSelection } from '../../../composables/useSelection'
import { computed } from 'vue'

const game = useGameStore()
const { toArray } = useSelection()
const v = computed(() => game.view)
const mySeat = computed(() => v.value?.mySeat ?? -1)
const trick = computed(() => v.value?.trick)

const canPlay = computed(() =>
  v.value?.phase === 'play_trick' &&
  mySeat.value >= 0 &&
  mySeat.value === trick.value?.turnSeat
)

function playCards() {
  if (!canPlay.value) return
  const ids = toArray()
  if (ids.length === 0) {
    game.pushMessage('error', '请先选择要出的牌')
    return
  }
  game.sendEvent('game.play_cards', { cardIds: ids })
}
</script>

<template>
  <button @click="playCards" :disabled="!canPlay">出牌</button>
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
button:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}
button:hover {
  background: rgba(255, 215, 0, 0.7);
}
</style>
