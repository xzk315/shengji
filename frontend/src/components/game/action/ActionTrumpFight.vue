<script setup lang="ts">
import { useGameStore } from '../../../store/game'
import { useSelection } from '../../../composables/useSelection'
import { computed } from 'vue'

const game = useGameStore()
const { toArray } = useSelection()
const v = computed(() => game.view)
const mySeat = computed(() => v.value?.mySeat ?? -1)

const inFightPhase = computed(() =>
  v.value?.phase === 'trump_fight' &&
  mySeat.value >= 0
)

const dealerSeat = computed(() => v.value?.trump.dealerSeat ?? -1)
const isDealer = computed(() => mySeat.value === dealerSeat.value)
const trumpSuit = computed(() => v.value?.trump.suit ?? '')
const selfProtected = computed(() => v.value?.trump.selfProtected ?? false)

const myTeam = computed(() => {
  if (mySeat.value < 0 || !v.value) return -1
  return v.value.seats[mySeat.value].team
})
const dealerTeam = computed(() => {
  if (dealerSeat.value < 0 || !v.value) return -1
  return v.value.seats[dealerSeat.value].team
})
const isTeammate = computed(() => myTeam.value === dealerTeam.value)

const teamLevel = computed(() => {
  if (mySeat.value < 0 || !v.value) return ''
  return v.value.teams[mySeat.value % 2].levelRank
})

const alreadyPassed = computed(() => {
  if (mySeat.value < 0 || !v.value) return true
  return v.value.fightPassedSeats[mySeat.value] === true
})

const canSelfProtect = computed(() =>
  inFightPhase.value && isDealer.value && !selfProtected.value
)

const canFight = computed(() =>
  inFightPhase.value && !isDealer.value && !isTeammate.value
)

const canPass = computed(() =>
  inFightPhase.value && !isDealer.value && !alreadyPassed.value
)

function selfProtect() {
  if (!canSelfProtect.value) return
  const ids = toArray()
  const hand = v.value?.myHand?.flat() ?? []
  if (ids.length !== 1) {
    game.pushMessage('error', '自保：请选择 1 张与主花色相同的本组级牌')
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
  if (card.suit !== trumpSuit.value) {
    game.pushMessage('error', `必须与主花色（${trumpSuit.value}）相同`)
    return
  }
  game.sendEvent('game.self_protect', { cardId: ids[0] })
}

function fightTrump() {
  if (!canFight.value) return
  const ids = toArray()
  if (ids.length !== 2) {
    game.pushMessage('error', '反主：请选择 2 张牌（一对级牌或一对王）')
    return
  }
  game.sendEvent('game.fight_trump', { cardIds: ids })
}

function fightPass() {
  if (!canPass.value) return
  game.sendEvent('game.fight_pass', {})
}
</script>

<template>
  <button v-if="canFight" @click="fightTrump">反主</button>
  <button v-if="canSelfProtect" @click="selfProtect">自保</button>
  <button v-if="canPass" @click="fightPass">跳过</button>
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
