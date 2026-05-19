<template>
  <div class="membership-page">
    <AppHeader />
    <div class="membership-content">
      <p>会员订阅 - 开发中</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import AppHeader from '@/components/AppHeader.vue'
</script>

<style scoped>
.membership-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.membership-content {
  padding: 24px;
}
</style>