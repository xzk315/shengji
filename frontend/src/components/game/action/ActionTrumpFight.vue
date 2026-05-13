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

const canFight = computed(() =>
  v.value?.phase === 'trump_fight' &&
  mySeat.value >= 0 &&
  mySeat.value !== v.value?.bottomOwnerSeat
)

const canChange = computed(() => canFight.value && v.value?.trump.locked === false)
const canAttack = computed(() => canFight.value)

const canPass = computed(() => {
  if (mySeat.value < 0) return false
  if (v.value?.phase === 'trump_fight') {
    if (mySeat.value === v.value?.bottomOwnerSeat) return false
    return !v.value?.fightPassedSeats?.[mySeat.value]
  }
  return false
})

function changeTrump() {
  if (!canChange.value) return
  const ids = toArray()
  const { jokers, others } = splitJokers(ids)
  if (jokers.length !== 1) {
    game.pushMessage('error', '改主：请选择且仅选择 1 张王')
    return
  }
  const joker = jokers[0]
  if (!joker) return
  if (others.length !== 2) {
    game.pushMessage('error', '改主：还需选择 2 张级牌')
    return
  }
  game.sendEvent('game.change_trump', {
    jokerId: joker.id,
    levelIds: others.map((c) => c.id),
  })
}

function attackTrump() {
  if (!canAttack.value) return
  const ids = toArray()
  const { jokers, others } = splitJokers(ids)
  if (others.length !== 0) {
    game.pushMessage('error', '攻主：只能选择王牌（2 张）')
    return
  }
  if (jokers.length !== 2) {
    game.pushMessage('error', '攻主：请选择正好 2 张王')
    return
  }
  game.sendEvent('game.attack_trump', {
    jokerIds: jokers.map((c) => c.id),
  })
}

function callPass() {
  if (!canPass.value) return
  game.sendEvent('game.call_pass', {})
}
</script>

<template>
  <button @click="changeTrump" :disabled="!canChange">改主</button>
  <button @click="attackTrump" :disabled="!canAttack">攻主</button>
  <button @click="callPass" :disabled="!canPass">跳过</button>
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
