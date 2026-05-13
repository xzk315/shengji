<script setup lang="ts">
import ConnectionPanel from '../components/lobby/ConnectionPanel.vue'
import SeatList from '../components/lobby/SeatList.vue'
</script>

<template>
  <div class="view-container">
    <h2>大厅-房间界面</h2>

    <ConnectionPanel />

    <SeatList />
  </div>
</template>
