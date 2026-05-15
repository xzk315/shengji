<script setup lang="ts">
import { ref, computed } from 'vue'
import { useGameStore } from '../../store/game'

const game = useGameStore()

const wsBase = ref(import.meta.env.VITE_WS_URL || 'ws://localhost:8080/ws')
const roomId = ref('solo')

const uid = ref(localStorage.getItem('uid') ?? '')

const statusLabel = computed(() => {
  switch (game.wsStatus) {
    case 'connecting': return '连接中...'
    case 'open': return '已连接'
    case 'reconnecting': return '重连中...'
    case 'closed': return '已断开'
    default: return ''
  }
})

const statusColor = computed(() => {
  switch (game.wsStatus) {
    case 'connecting':
    case 'reconnecting': return '#f0a030'
    case 'open': return '#40c040'
    case 'closed': return '#e04040'
    default: return '#888'
  }
})

function connect() {
  const room = encodeURIComponent(roomId.value.trim() || 'default')
  const u = uid.value.trim()

  const url =
      u.length > 0
          ? `${wsBase.value}?room=${room}&uid=${encodeURIComponent(u)}`
          : `${wsBase.value}?room=${room}`

  localStorage.setItem('uid', u)
  game.connect(url)
}
</script>

<template>

  <h3>房间信息</h3>
  <div class="panel">
    <div class="row">
      <label>用户昵称</label>
      <input v-model="uid" placeholder="（可空，将根据时间赋值）" />
    </div>

    <div class="row">
      <label>房间ID</label>
      <input v-model="roomId" />
    </div>

    <div class="row">
      <label>WS地址</label>
      <input v-model="wsBase" />
    </div>

    <div class="row">
      <button @click="connect">连接</button>
      <span v-if="statusLabel" class="status">
        <span class="dot" :style="{ background: statusColor }"></span>
        {{ statusLabel }}
      </span>
    </div>

  </div>
</template>

<style scoped>
.panel {
  background: var(--bg-panel);
  padding: 16px 18px;
  border-radius: var(--radius);
}

/* 标题层级更清晰 */
.panel h3 {
  margin: 0 0 14px 0;
  font-size: 18px;
  font-weight: 600;
}

/* 每一行对齐更规整 */
.row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}

/* label 对齐与层级 */
label {
  width: 100px;
  flex-shrink: 0;
  color: var(--text-muted);
  font-size: 16px;
  text-align: left;
  letter-spacing: 0.5px;
}

/* 输入框统一尺寸 */
input {
  flex: 1;
  height: 38px;
  padding: 0 10px;
  border-radius: 6px;
  font-size: 14px;
  line-height: 38px;
  box-sizing: border-box;
  border-color: #ffffff;
}

/* 连接按钮 */
.panel button {
  margin-top: 6px;
  height: 38px;
  padding: 0 18px;
  font-size: 16px;
  font-weight: 500;
  border-radius: 6px;
  background: #4da3ff;
  color: #fff;
}

/* hover 保留你原来的逻辑 */
@media (hover: hover) and (pointer: fine) {
  .panel button:hover {
    filter: brightness(1.1);
  }
}

/* 去掉你原本的 !important 覆盖式 hover */
button:hover {
  background: rgba(77, 163, 255, 0.7);
}

/* 底部提示信息 */
.hint {
  margin-top: 12px;
  padding-top: 8px;
  font-size: 12px;
  color: var(--text-muted);
  border-top: 1px solid rgba(2, 2, 2, 0.6);
}

.status {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--text-muted);
}

.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  display: inline-block;
}

</style>
