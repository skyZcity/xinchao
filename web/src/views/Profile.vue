<template>
  <div class="profile-page">
    <AppHeader />
    <div class="profile-content">
      <p>个人中心 - 开发中</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import AppHeader from '@/components/AppHeader.vue'
</script>

<style scoped>
.profile-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.profile-content {
  padding: 24px;
}
</style>