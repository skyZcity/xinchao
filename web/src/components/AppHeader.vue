<template>
  <header class="app-header">
    <div class="app-header__inner">
      <router-link to="/" class="app-header__logo">
        <span class="logo-icon">🇻🇳</span>
        <span class="logo-text">XinChao</span>
      </router-link>
      <nav class="app-header__nav">
        <template v-if="userStore.isLoggedIn()">
          <router-link to="/learn" class="nav-link">
            <span class="nav-icon">📚</span>
            入门学习
          </router-link>
          <router-link to="/scenes" class="nav-link">
            <span class="nav-icon">💬</span>
            场景对话
          </router-link>
          <el-dropdown>
            <span class="user-dropdown">
              <el-avatar :size="32" :src="userStore.userInfo?.avatar" class="user-avatar">
                {{ (userStore.userInfo?.nickname || '我')[0] }}
              </el-avatar>
              <span class="user-name">{{ userStore.userInfo?.nickname || '我' }}</span>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="$router.push('/profile')">
                  <span class="menu-icon">👤</span> 个人中心
                </el-dropdown-item>
                <el-dropdown-item @click="$router.push('/settings')">
                  <span class="menu-icon">⚙️</span> 模型设置
                </el-dropdown-item>
                <el-dropdown-item @click="$router.push('/knowledge')">
                  <span class="menu-icon">📚</span> 知识库
                </el-dropdown-item>
                <el-dropdown-item @click="$router.push('/daily-tasks')">
                  <span class="menu-icon">🎯</span> 每日任务
                </el-dropdown-item>
                <el-dropdown-item @click="$router.push('/course')">
                  <span class="menu-icon">🎓</span> AI 课程
                </el-dropdown-item>
                <el-dropdown-item @click="$router.push('/vocabulary')">
                  <span class="menu-icon">📝</span> 生词本
                </el-dropdown-item>
                <el-dropdown-item @click="$router.push('/stats')">
                  <span class="menu-icon">📊</span> 学习记录
                </el-dropdown-item>
                <el-dropdown-item divided @click="handleLogout">
                  <span class="menu-icon">🚪</span> 退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
        <template v-else>
          <el-button @click="$router.push('/login')" class="login-btn">登录</el-button>
          <el-button type="primary" @click="$router.push('/login')" class="start-btn">
            🚀 开始学习
          </el-button>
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
  background: rgba(255,255,255,0.85);
  backdrop-filter: blur(12px);
  border-bottom: 1px solid rgba(0,0,0,0.06);
  position: sticky;
  top: 0;
  z-index: 100;
  transition: all 0.3s;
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
  font-weight: 800;
  font-size: 20px;
  transition: transform 0.3s;
}
.app-header__logo:hover {
  transform: scale(1.05);
}
.logo-icon {
  font-size: 28px;
  animation: wave 2s ease-in-out infinite;
}
@keyframes wave {
  0%, 100% { transform: rotate(0deg); }
  25% { transform: rotate(-10deg); }
  75% { transform: rotate(10deg); }
}
.logo-text {
  background: linear-gradient(135deg, #10B981, #3B82F6);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}
.app-header__nav {
  display: flex;
  align-items: center;
  gap: 16px;
}
.nav-link {
  display: flex;
  align-items: center;
  gap: 4px;
  text-decoration: none;
  color: #374151;
  font-size: 14px;
  font-weight: 500;
  padding: 6px 12px;
  border-radius: 8px;
  transition: all 0.2s;
}
.nav-link:hover {
  background: #F3F4F6;
  color: #10B981;
}
.nav-icon {
  font-size: 16px;
}
.user-dropdown {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 12px;
  transition: background 0.2s;
}
.user-dropdown:hover {
  background: #F3F4F6;
}
.user-avatar {
  background: linear-gradient(135deg, #10B981, #3B82F6) !important;
  color: white !important;
  font-weight: 700;
}
.user-name {
  font-size: 14px;
  font-weight: 500;
  color: #374151;
}
.menu-icon {
  margin-right: 8px;
  font-size: 14px;
}
.login-btn {
  border-radius: 9999px !important;
}
.start-btn {
  border-radius: 9999px !important;
  background: linear-gradient(135deg, #10B981, #059669) !important;
  border: none !important;
}

@media (max-width: 768px) {
  .nav-link {
    display: none;
  }
  .user-name {
    display: none;
  }
}
</style>
