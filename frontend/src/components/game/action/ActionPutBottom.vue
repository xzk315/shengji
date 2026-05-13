<script setup lang="ts">
import { useGameStore } from '../../../store/game'
import { useSelection } from '../../../composables/useSelection'
import { computed } from 'vue'

const game = useGameStore()
const { toArray } = useSelection()
const v = computed(() => game.view)
const mySeat = computed(() => v.value?.mySeat ?? -1)

const canPut = computed(() =>
  v.value?.phase === 'bottom' &&
  mySeat.value >= 0 &&
  mySeat.value === v.value?.bottomOwnerSeat
)

function putBottom() {
  if (!canPut.value) return
  const ids = toArray()
  if (ids.length !== 8) {
    game.pushMessage('error', '扣底必须选择正好 8 张牌')
    return
  }
  game.sendEvent('game.put_bottom', { discardIds: ids })
}
</script>

<template>
  <button @click="putBottom" :disabled="!canPut">扣底</button>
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
