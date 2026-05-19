<template>
  <div class="stats-page">
    <AppHeader />
    <div class="stats-content">
      <p>学习记录 - 开发中</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import AppHeader from '@/components/AppHeader.vue'
</script>

<style scoped>
.stats-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.stats-content {
  padding: 24px;
}
</style>