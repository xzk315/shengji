<script setup lang="ts">
import { useGameStore } from '../../../store/game'
import { computed } from 'vue'

const game = useGameStore()
const v = computed(() => game.view)
const mySeat = computed(() => v.value?.mySeat ?? -1)

const canNextRound = computed(() =>
  mySeat.value >= 0 &&
  v.value?.phase === 'round_settle' &&
  mySeat.value === v.value?.nextStarterSeat
)

const canNewGame = computed(() =>
  mySeat.value >= 0 &&
  v.value?.phase === 'game_over'
)

function nextRound() {
  if (!canNextRound.value) return
  game.sendEvent('game.start_next_round', {})
}

function newGame() {
  if (!canNewGame.value) return
  game.sendEvent('game.new_game', {})
}
</script>

<template>
  <button @click="nextRound" :disabled="!canNextRound">下一小局</button>
  <button @click="newGame" :disabled="!canNewGame">开始新局</button>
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
