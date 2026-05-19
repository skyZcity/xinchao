<template>
  <div class="chat-page">
    <AppHeader />
    <div class="chat-content">
      <p>聊天页面 - 开发中</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import AppHeader from '@/components/AppHeader.vue'
</script>

<style scoped>
.chat-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.chat-content {
  padding: 24px;
}
</style>