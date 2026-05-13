<script setup lang="ts">
import { ref } from 'vue'
import GameStatusBar from '../components/game/board/GameStatusBar.vue'
import RoundStatusBar from '../components/game/board/RoundStatusBar.vue'
import SeatBar from '../components/game/seat/SeatBar.vue'
import ActionBar from '../components/ActionBar.vue'
import HandArea from '../components/game/hand/HandArea.vue'
import MessagePanel from '../components/game/board/MessagePanel.vue'
import BottomArea from '../components/game/board/BottomArea.vue'
import Record from "../components/game/board/Record.vue";

const selectedIds = ref<number[]>([])

function clearSelection() {
  selectedIds.value = []
}
</script>

<template>
  <div class="view-container">
    <GameStatusBar />
    <RoundStatusBar />
    <SeatBar />

    <HandArea
        v-model:selected-ids="selectedIds"
        @clear="clearSelection"
    />
    <ActionBar
        :selected-ids="selectedIds"
        @clear-selection="clearSelection"
    />
    <BottomArea />
    <MessagePanel />
    <Record />
  </div>
</template>
