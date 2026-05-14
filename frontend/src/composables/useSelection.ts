import { ref, watch, computed } from 'vue'
import { useGameStore } from '../store/game'

// 模块级共享状态 — 所有组件共享同一选中集合
const selected = ref<Set<number>>(new Set())

export function useSelection() {
  const game = useGameStore()

  const phase = computed(() => game.view?.phase)
  const hand = computed(() => game.view?.myHand ?? [])
  const totalCount = computed(() =>
    hand.value.reduce((sum: number, group: any[]) => sum + group.length, 0)
  )

  function toggle(id: number) {
    if (selected.value.has(id)) selected.value.delete(id)
    else selected.value.add(id)
  }

  function clear() {
    selected.value.clear()
  }

  function toArray(): number[] {
    return Array.from(selected.value)
  }

  // phase 变化 → 清空
  watch(phase, () => clear())
  // 手牌总数变化 → 清空
  watch(totalCount, () => clear())

  return { selected, toggle, clear, toArray }
}
