<template>
  <div class="not-found-page">
    <AppHeader />
    <div class="not-found-content">
      <div class="not-found-icon">404</div>
      <h1>页面未找到</h1>
      <p>你访问的页面不存在或已被移除</p>
      <el-button type="primary" @click="$router.push('/')">
        返回首页
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import AppHeader from '@/components/AppHeader.vue'
</script>

<style scoped>
.not-found-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.not-found-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 120px 24px;
  text-align: center;
}
.not-found-icon {
  font-size: 96px;
  font-weight: 700;
  color: #E5E7EB;
  margin-bottom: 16px;
}
.not-found-content h1 {
  font-size: 24px;
  margin-bottom: 8px;
}
.not-found-content p {
  color: var(--color-text-secondary);
  margin-bottom: 32px;
}
</style>
