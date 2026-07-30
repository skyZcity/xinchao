<template>
  <header class="app-header">
    <div class="app-header__inner">
      <router-link to="/" class="app-header__logo">
        <div class="logo-icon-wrapper">
          <span class="logo-icon">🇻🇳</span>
        </div>
        <span class="logo-text">XinChao</span>
      </router-link>
      <nav class="app-header__nav">
        <template v-if="userStore.isLoggedIn()">
          <router-link to="/learn" class="nav-link" active-class="nav-link--active">
            <span class="nav-icon">📚</span>
            入门学习
          </router-link>
          <router-link to="/scenes" class="nav-link" active-class="nav-link--active">
            <span class="nav-icon">💬</span>
            场景对话
          </router-link>
          <el-dropdown trigger="click">
            <span class="user-dropdown">
              <el-avatar :size="34" :src="userStore.userInfo?.avatar" class="user-avatar">
                {{ (userStore.userInfo?.nickname || '我')[0] }}
              </el-avatar>
              <span class="user-name">{{ userStore.userInfo?.nickname || '我' }}</span>
              <span class="dropdown-chevron">▾</span>
            </span>
            <template #dropdown>
              <el-dropdown-menu class="custom-dropdown-menu">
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
  background: rgba(255, 255, 255, 0.8);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border-bottom: 1px solid rgba(226, 232, 240, 0.8);
  position: sticky;
  top: 0;
  z-index: 100;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}
.app-header__inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 24px;
  height: 68px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.app-header__logo {
  display: flex;
  align-items: center;
  gap: 10px;
  text-decoration: none;
  font-weight: 800;
  font-size: 22px;
  transition: transform 0.25s ease;
}
.app-header__logo:hover {
  transform: scale(1.03);
}
.logo-icon-wrapper {
  width: 38px;
  height: 38px;
  border-radius: 12px;
  background: linear-gradient(135deg, rgba(16, 185, 129, 0.15), rgba(99, 102, 241, 0.15));
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid rgba(16, 185, 129, 0.2);
}
.logo-icon {
  font-size: 22px;
  animation: wave 2.5s ease-in-out infinite;
}
@keyframes wave {
  0%, 100% { transform: rotate(0deg); }
  25% { transform: rotate(-8deg); }
  75% { transform: rotate(8deg); }
}
.logo-text {
  background: linear-gradient(135deg, #10B981, #6366F1);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  letter-spacing: -0.5px;
}
.app-header__nav {
  display: flex;
  align-items: center;
  gap: 12px;
}
.nav-link {
  display: flex;
  align-items: center;
  gap: 6px;
  text-decoration: none;
  color: #475569;
  font-size: 14px;
  font-weight: 600;
  padding: 8px 16px;
  border-radius: 9999px;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}
.nav-link:hover {
  background: rgba(241, 245, 249, 0.9);
  color: #10B981;
}
.nav-link--active {
  background: rgba(16, 185, 129, 0.1) !important;
  color: #059669 !important;
}
.nav-icon {
  font-size: 16px;
}
.user-dropdown {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 4px 10px 4px 4px;
  border-radius: 9999px;
  border: 1px solid #E2E8F0;
  background: rgba(255, 255, 255, 0.9);
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}
.user-dropdown:hover {
  border-color: #10B981;
  box-shadow: 0 2px 8px rgba(16, 185, 129, 0.15);
}
.user-avatar {
  background: linear-gradient(135deg, #10B981, #6366F1) !important;
  color: white !important;
  font-weight: 700;
  box-shadow: 0 2px 6px rgba(16, 185, 129, 0.3);
}
.user-name {
  font-size: 14px;
  font-weight: 600;
  color: #1E293B;
}
.dropdown-chevron {
  font-size: 12px;
  color: #94A3B8;
}
.menu-icon {
  margin-right: 8px;
  font-size: 15px;
}
.login-btn {
  border-radius: 9999px !important;
  border: 1px solid #CBD5E1 !important;
  color: #475569 !important;
}
.login-btn:hover {
  border-color: #10B981 !important;
  color: #10B981 !important;
}
.start-btn {
  border-radius: 9999px !important;
  background: linear-gradient(135deg, #10B981, #059669) !important;
  border: none !important;
  padding: 10px 20px !important;
  box-shadow: 0 4px 14px rgba(16, 185, 129, 0.3) !important;
}

@media (max-width: 768px) {
  .nav-link {
    display: none;
  }
  .user-name {
    display: none;
  }
  .dropdown-chevron {
    display: none;
  }
}
</style>
