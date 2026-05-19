<template>
  <div class="vocabulary-page">
    <AppHeader />
    <div class="vocabulary-content">
      <p>生词本 - 开发中</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import AppHeader from '@/components/AppHeader.vue'
</script>

<style scoped>
.vocabulary-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.vocabulary-content {
  padding: 24px;
}
</style>