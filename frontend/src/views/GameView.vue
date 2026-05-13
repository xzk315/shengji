<script setup lang="ts">
import { computed } from 'vue'
import { useGameStore } from '../store/game'
import GameStatusBar from '../components/game/board/GameStatusBar.vue'
import RoundStatusBar from '../components/game/board/RoundStatusBar.vue'
import SeatBar from '../components/game/seat/SeatBar.vue'
import HandArea from '../components/game/hand/HandArea.vue'
import MessagePanel from '../components/game/board/MessagePanel.vue'
import BottomArea from '../components/game/board/BottomArea.vue'
import Record from '../components/game/board/Record.vue'
import ActionPlayCard from '../components/game/action/ActionPlayCard.vue'
import ActionCallTrump from '../components/game/action/ActionCallTrump.vue'
import ActionTrumpFight from '../components/game/action/ActionTrumpFight.vue'
import ActionPutBottom from '../components/game/action/ActionPutBottom.vue'
import ActionRoundSettle from '../components/game/action/ActionRoundSettle.vue'
import ActionClear from '../components/game/action/ActionClear.vue'

const game = useGameStore()
const v = computed(() => game.view)
</script>

<template>
  <div class="view-container">
    <GameStatusBar />
    <RoundStatusBar />
    <SeatBar />
    <HandArea />
    <ActionPlayCard v-if="v?.phase === 'play_trick'" />
    <ActionCallTrump v-if="v?.phase === 'call_trump'" />
    <ActionPutBottom v-if="v?.phase === 'bottom'" />
    <ActionTrumpFight v-if="v?.phase === 'trump_fight'" />
    <ActionRoundSettle v-if="v?.phase === 'round_settle' || v?.phase === 'game_over'" />
    <ActionClear v-if="v?.phase === 'play_trick' || v?.phase === 'call_trump' || v?.phase === 'bottom' || v?.phase === 'trump_fight'" />
    <BottomArea />
    <MessagePanel />
    <Record />
  </div>
</template>
