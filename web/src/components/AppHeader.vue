<template>
  <header class="app-header">
    <div class="app-header__inner">
      <router-link to="/" class="app-header__logo">
        <span class="logo-icon">🇻🇳</span>
        <span class="logo-text">越南语陪练</span>
      </router-link>
      <nav class="app-header__nav">
        <template v-if="userStore.isLoggedIn()">
          <router-link to="/scenes">开始学习</router-link>
          <el-dropdown>
            <span class="user-dropdown">
              <el-avatar :size="32" :src="userStore.userInfo?.avatar" />
              <span>{{ userStore.userInfo?.nickname || '我' }}</span>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="$router.push('/profile')">个人中心</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/settings')">模型设置</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/knowledge')">知识库</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/daily-tasks')">每日任务</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/course')">AI 课程</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/vocabulary')">生词本</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/stats')">学习记录</el-dropdown-item>
                <el-dropdown-item divided @click="handleLogout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
        <template v-else>
          <el-button @click="$router.push('/login')">登录</el-button>
          <el-button type="primary" @click="$router.push('/login')">开始学习</el-button>
        </template>
      </nav>
    </div>
  </header>
</template>

<script setup lang="ts">
import { useUserStore } from '@/stores/user'
import { useAuth } from '@/hooks/useAuth'

const userStore = useUserStore()
const { logout } = useAuth()

function handleLogout() {
  logout()
}
</script>

<style scoped>
.app-header {
  background: white;
  border-bottom: 1px solid var(--color-border);
  position: sticky;
  top: 0;
  z-index: 100;
}
.app-header__inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 24px;
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.app-header__logo {
  display: flex;
  align-items: center;
  gap: 8px;
  text-decoration: none;
  color: var(--color-text);
  font-weight: 600;
  font-size: 18px;
}
.logo-icon { font-size: 24px; }
.app-header__nav {
  display: flex;
  align-items: center;
  gap: 16px;
}
.user-dropdown {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}
</style>