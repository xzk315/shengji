<script setup lang="ts">
import { computed } from 'vue'
import { useGameStore } from '../../../store/game'
import { useSeatStatus } from '../../../composables/useSeatStatus'
import TrickPlayView from './TrickPlayView.vue'

const game = useGameStore()
const v = computed(() => game.view)

const seats = computed(() => v.value?.seats ?? [])
const seatOrder = [0, 1, 3, 2]

const orderedSeats = computed(() =>
    seatOrder.map((idx) => ({ idx, s: seats.value[idx] }))
)

const isPlayPhase = computed(() => v.value?.phase === 'play_trick')

const trickToShow = computed(() => {
  if (!isPlayPhase.value) return null

  const t = v.value?.trick
  if (!t) return null

  // 已结算：展示上一墩
  if (t.resolved && t.lastMoves) {
    return {
      ...t,
      playedMoves: t.lastMoves,
    }
  }

  // 未结算：展示当前墩
  return t
})
const liveTrick = computed(() => {
  if (!isPlayPhase.value) return null
  return v.value?.trick
})

const biggerSeat = computed(() => {
  if (!isPlayPhase.value) return null
  return v.value?.trick
})

const { seatStatus, isActiveSeat } = useSeatStatus()

function seatLabel(idx: number): string {
  const map = ['⓪', '①', '②', '③']
  return map[idx] ?? String(idx)
}

</script>

<template>
  <div class="seat-bar">
    <div
        v-for="item in orderedSeats"
        :key="item.idx"
        class="seat"
        :class="{
    me: item.idx === v?.mySeat,
    active: isActiveSeat(item.idx),
  }"
    >
      <div class="seat-head">
        <strong>
          {{ seatLabel(item.idx) }}{{' ' + item.s.uid}}
          <span v-if="item.idx === v?.mySeat">{{ '(我)' }}</span>
        </strong>
      </div>

      <div class="status">
        <span class="badge">{{ seatStatus(item.idx) }}</span>
      </div>

      <!-- ✅ 右上角浮层 -->
      <div class="corner-badges">
        <span v-if="item.idx === trickToShow?.leaderSeat" class="badge leader" title="先手">🚩</span>
        <span v-if="item.idx === liveTrick?.turnSeat" class="badge turn" title="轮到">👈</span>
        <span v-if="item.idx === biggerSeat?.biggerSeat " class="badge bigger" title="当前最大">🔥</span> <!-- 可供替换的emoji 👍⭐️☀️🌟🔥⚡️-->
      </div>
      <div class="play-area">
        <TrickPlayView
            :move="trickToShow?.playedMoves?.[item.idx] ?? null"
        />
      </div>

    </div>

  </div>
</template>

<style scoped>
.seat-bar {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 8px;
}

.seat {
  background: #c7edcc;
  padding: 8px;
  border-radius: var(--radius);
}

.seat-head {
  margin-bottom: 4px;
}

.status { margin-top: 4px; }
.badge {
  display: inline-block;
  padding: 2px 6px;
  border-radius: 999px;
  background: #0abc24;
  font-size: 15px;
  color: white;
}

.seat.me {
  background: rgba(77, 163, 255, 0.35);
}
.seat.me .badge {
  background: rgba(77, 163, 255, 0.85);
  color: white;
}

.seat.active {
  box-shadow: 0 0 0 4px #f5d000 inset; /* 黄框 */
}

.play-area {
  border-radius: 8px;
  background: #c7edcc;
}

.seat.me .play-area {
  background: #bfddfd;
}
.seat.me .trick-mini {
  background: #bfddfd;
}

.seat {
  position: relative;
}

.corner-badges {
  position: absolute;
  top: 6px;
  right: 6px;
  display: flex;
  gap: 8px;
  z-index: 3;
  pointer-events: none; /* 不挡点击 */
}

/* 每一个角标的外观（这里调大） */
.corner-badges .badge {
  width: 30px;
  height: 30px;
  border-radius: 8px;

  display: inline-flex;
  align-items: center;
  justify-content: center;

  font-size: 18px;
  line-height: 1;

  background: #ffffff;
  border: 2px solid #444;
}

/* 轮到 / 先手：用边框强调 */
.corner-badges .badge.turn {
  background: white;
  border-color: #f5d000;
}
.corner-badges .badge.leader {
  background: white;
  border-color: pink;
}

.corner-badges .badge.bigger {
  background: white;
  border-color: rgba(255, 69, 0, 0.5);
}

.seat-head strong {
  font-size: 20px;
}

</style>
