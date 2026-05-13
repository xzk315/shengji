<script setup lang="ts">
import { computed } from 'vue'
import { useGameStore } from '../../../store/game'

const game = useGameStore()

const teams = computed(() => game.view?.teams)
const roundIndex = computed(() => game.view?.roundIndex ?? 0)
const phase = computed(() => game.view?.phase)
const winnerTeam = computed(() => game.view?.winnerTeam ?? -1)

const isGameOver = computed(() => phase.value === 'game_over')
const winnerLabel = computed(() => {
  if (winnerTeam.value === 0) return '⓪②队'
  if (winnerTeam.value === 1) return '①③队'
  return ''
})
</script>

<template>
  <div class="panel">
    <!-- 整局结束横幅 -->
    <div v-if="isGameOver" class="game-over-banner">
      🎉 整局结束！{{ winnerLabel }}获胜！
    </div>

    <div class="row">
      <div class="round">
        第 <span class="round-num">{{ roundIndex + 1 }}</span> 小局
      </div>

      <div v-if="teams" class="teams">
        <div class="team">
          <span class="team-label">⓪②队</span>
          <span class="level">{{ teams[0].levelRank }}</span>
          <span class="unit">级</span>
        </div>

        <div class="divider"></div>

        <div class="team">
          <span class="team-label">①③队</span>
          <span class="level">{{ teams[1].levelRank }}</span>
          <span class="unit">级</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.game-over-banner {
  text-align: center;
  font-size: 22px;
  font-weight: 700;
  color: #e53935;
  background: linear-gradient(90deg, #fff8e1, #ffe082, #fff8e1);
  padding: 12px 16px;
  border-radius: 8px;
  margin-bottom: 8px;
  animation: pulse 1.5s ease-in-out infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.85; }
}

.row {
  display: flex;
  align-items: center;
  gap: 24px;   /* 控制两个元素之间的距离 */
}

.panel {
  padding: 8px 16px;
}

/* 小局标题 */
.round {
  font-size: 16px;
  font-weight: 500;
  color: #333;
}

.round-num {
  font-size: 20px;
  font-weight: 700;
  color: #1a73e8;
}

/* 队伍区域 */
.teams {
  display: flex;
  align-items: center;
  gap: 20px;
  padding: 4px 12px;
  background: rgba(0, 0, 0, 0.04);
  border-radius: 8px;
}

/* 单个队伍 */
.team {
  display: flex;
  align-items: baseline;
  gap: 6px;
}

.team-label {
  font-size: 15px;
  color: #666;
}

.level {
  font-size: 18px;
  font-weight: 700;
  color: #222;
}

.unit {
  font-size: 15px;
  color: #888;
}

/* 中间分隔线 */
.divider {
  width: 1px;
  height: 18px;
  background: rgba(0, 0, 0, 0.15);
}

</style>
