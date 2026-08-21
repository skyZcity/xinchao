<template>
  <header class="app-header">
    <div class="app-header__container">
      <router-link to="/" class="app-header__brand">
        <div class="brand-mark">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M12 2L2 7L12 12L22 7L12 2Z" stroke="#F97316" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>
            <path d="M2 17L12 22L22 17" stroke="#F97316" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>
            <path d="M2 12L12 17L22 12" stroke="#F97316" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>
          </svg>
        </div>
        <span class="brand-title">XinChao</span>
        <span class="brand-badge">AI</span>
      </router-link>

      <nav class="app-header__nav">
        <!-- Language selector -->
        <el-select
          :model-value="currentLang"
          size="small"
          style="width: 90px"
          @change="handleLangChange"
        >
          <el-option
            v-for="l in LANGUAGES"
            :key="l.code"
            :label="l.native"
            :value="l.code"
          />
        </el-select>

        <template v-if="userStore.isLoggedIn">
          <router-link to="/learn" class="nav-item" active-class="nav-item--active">
            {{ t('nav.learn') }}
          </router-link>
          <router-link to="/scenes" class="nav-item" active-class="nav-item--active">
            {{ t('nav.scenes') }}
          </router-link>

          <el-dropdown trigger="click" placement="bottom-end">
            <div class="user-trigger">
              <el-avatar :size="32" :src="userStore.userInfo?.avatar" class="user-avatar">
                {{ (userStore.userInfo?.nickname || t('nav.account'))[0].toUpperCase() }}
              </el-avatar>
              <span class="user-nickname">{{ userStore.userInfo?.nickname || t('nav.account') }}</span>
              <svg class="chevron-icon" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M6 9l6 6 6-6"/>
              </svg>
            </div>
            <template #dropdown>
              <el-dropdown-menu class="header-menu">
                <el-dropdown-item @click="$router.push('/profile')">{{ t('nav.profile') }}</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/settings')">{{ t('nav.settings') }}</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/knowledge')">{{ t('nav.knowledge') }}</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/daily-tasks')">{{ t('nav.daily') }}</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/course')">{{ t('nav.course') }}</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/learn/japanese')">{{ t('nav.japanese') }}</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/vocabulary')">{{ t('nav.vocabulary') }}</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/stats')">{{ t('nav.stats') }}</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/social')">{{ t('nav.social') }}</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/weekly-challenges')">周挑战</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/share-card')">成就卡片</el-dropdown-item>
                <el-dropdown-item divided @click="handleLogout">{{ t('nav.logout') }}</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>

        <template v-else>
          <button class="btn-text" @click="$router.push('/login')">{{ t('nav.login') }}</button>
          <el-button type="primary" size="default" @click="$router.push('/login')">
            {{ t('nav.try') }}
          </el-button>
        </template>
      </nav>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useUserStore } from '@/stores/user'
import { useAuth } from '@/hooks/useAuth'
import { getUILang, setUILang, LANGUAGES, t } from '@/i18n/ui'
import type { UILang } from '@/i18n/ui'

const userStore = useUserStore()
const { logout } = useAuth()

const currentLang = ref<UILang>(getUILang())

function handleLangChange(lang: UILang) {
  currentLang.value = lang
  setUILang(lang)
}

function handleLogout() {
  logout()
}

function onLangChange() {
  currentLang.value = getUILang()
}

onMounted(() => {
  window.addEventListener('ui-lang-change', onLangChange)
})

onUnmounted(() => {
  window.removeEventListener('ui-lang-change', onLangChange)
})
</script>

<style scoped>
.app-header {
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border-bottom: 1px solid var(--color-border);
  position: sticky;
  top: 0;
  z-index: 100;
}
.app-header__container {
  max-width: 1140px;
  margin: 0 auto;
  padding: 0 24px;
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.app-header__brand {
  display: flex;
  align-items: center;
  gap: 10px;
  text-decoration: none;
}
.brand-mark {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  background: #FFF7ED;
  border: 1px solid #FFEDD5;
  display: flex;
  align-items: center;
  justify-content: center;
}
.brand-title {
  font-size: 18px;
  font-weight: 800;
  color: #0F172A;
  letter-spacing: -0.5px;
}
.brand-badge {
  font-size: 10px;
  font-weight: 700;
  color: #EA580C;
  background: #FFF7ED;
  border: 1px solid #FFEDD5;
  padding: 2px 6px;
  border-radius: 4px;
  letter-spacing: 0.5px;
}
.app-header__nav {
  display: flex;
  align-items: center;
  gap: 16px;
}
.nav-item {
  text-decoration: none;
  color: #475569;
  font-size: 14px;
  font-weight: 500;
  padding: 6px 12px;
  border-radius: 8px;
  transition: all 0.15s ease;
}
.nav-item:hover {
  color: #0F172A;
  background: #F1F5F9;
}
.nav-item--active {
  color: #EA580C !important;
  font-weight: 600;
  background: #FFF7ED !important;
}
.user-trigger {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 8px;
  transition: background 0.15s ease;
}
.user-trigger:hover {
  background: #F1F5F9;
}
.user-avatar {
  background: #F97316 !important;
  color: white !important;
  font-weight: 600;
  font-size: 13px;
}
.user-nickname {
  font-size: 14px;
  font-weight: 500;
  color: #334155;
}
.chevron-icon {
  color: #94A3B8;
}
.btn-text {
  background: transparent;
  border: none;
  font-size: 14px;
  font-weight: 500;
  color: #475569;
  cursor: pointer;
  padding: 8px 14px;
  border-radius: 8px;
  transition: all 0.15s ease;
}
.btn-text:hover {
  color: #0F172A;
  background: #F1F5F9;
}

@media (max-width: 768px) {
  .nav-item {
    display: none;
  }
  .user-nickname {
    display: none;
  }
}
</style>
