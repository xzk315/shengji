<script setup lang="ts">
import { computed } from 'vue'
import { useGameStore } from '../../../store/game'
import { useSelection } from '../../../composables/useSelection'
import CardItem from '../../common/CardItem.vue'

type Card = {
  id: number
  suit: string
  rank: string
}

const game = useGameStore()
const { selected, toggle } = useSelection()

const hand = computed<Card[][]>(() => game.view?.myHand ?? [])
</script>

<template>
  <div class="panel hand-area">
    <h4>当前手牌</h4>

    <div class="suit-groups">
      <!-- 外层 suitClass -->
      <div
          v-for="(group, i) in hand"
          :key="i"
          class="cards-row"
      >
        <!-- 内层 具体牌 -->
        <CardItem
            v-for="c in group"
            :key="c.id"
            :card="c"
            :selected="selected.has(c.id)"
            @toggle="toggle"
        />
      </div>
    </div>

  </div>
</template>

<style scoped>
.hand-area {
  margin-top: 8px;
}

/* 整体纵向排列 */
.suit-groups {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

/* 每一行横向排列 */
.cards-row {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
</style>
