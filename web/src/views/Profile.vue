<template>
  <div class="profile-page">
    <AppHeader />
    <div class="profile-content">
      <div class="page-header">
        <h1>个人中心</h1>
      </div>

      <div v-if="loading" v-loading="true" element-loading-text="加载中..." class="loading-container"></div>

      <template v-else>
        <!-- User Info Card -->
        <section class="profile-section user-banner">
          <div class="user-banner__avatar">
            {{ (profile?.nickname || profile?.email || '?')[0].toUpperCase() }}
          </div>
          <div class="user-banner__info">
            <h2>{{ profile?.nickname || '未设置昵称' }}</h2>
            <p>{{ profile?.email }}</p>
          </div>
        </section>

        <!-- Edit Form -->
        <section class="profile-section">
          <div class="section-card">
            <h3>编辑资料</h3>
            <el-form :model="form" label-width="70px" class="edit-form">
              <el-form-item label="昵称">
                <el-input
                  v-model="form.nickname"
                  placeholder="请输入昵称"
                  maxlength="50"
                />
              </el-form-item>
              <el-form-item label="头像">
                <el-input
                  v-model="form.avatar"
                  placeholder="头像 URL（可选）"
                />
              </el-form-item>
              <el-form-item>
                <el-button
                  type="primary"
                  :loading="saving"
                  @click="handleSave"
                  class="save-btn"
                >
                  保存修改
                </el-button>
              </el-form-item>
            </el-form>
          </div>
        </section>

        <!-- Quick Links -->
        <section class="profile-section">
          <h3 class="section-title">快捷功能入口</h3>
          <div class="quick-links">
            <div
              v-for="link in quickLinks"
              :key="link.path"
              class="quick-link-card"
              :style="{ '--link-color': link.color }"
              @click="$router.push(link.path)"
            >
              <span class="link-icon">{{ link.icon }}</span>
              <span class="link-text">{{ link.name }}</span>
            </div>
          </div>
        </section>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import { getProfile, updateProfile, type UserProfile } from '@/api/user'

const profile = ref<UserProfile | null>(null)
const form = ref({
  nickname: '',
  avatar: '',
})
const loading = ref(true)
const saving = ref(false)

const quickLinks = [
  { icon: '🤖', name: '模型设置', path: '/settings', color: '#3B82F6' },
  { icon: '📖', name: '知识库', path: '/knowledge', color: '#8B5CF6' },
  { icon: '🎓', name: 'AI 课程', path: '/course', color: '#F97316' },
  { icon: '🎯', name: '每日任务', path: '/daily-tasks', color: '#10B981' },
  { icon: '📊', name: '学习记录', path: '/stats', color: '#EC4899' },
  { icon: '📚', name: '生词本', path: '/vocabulary', color: '#6366F1' },
  { icon: '👑', name: '会员中心', path: '/membership', color: '#F59E0B' },
]

async function loadProfile() {
  loading.value = true
  try {
    const res = await getProfile()
    if (res.code === 0) {
      profile.value = res.data
      form.value.nickname = res.data.nickname
      form.value.avatar = res.data.avatar
    }
  } catch (e) {
    ElMessage.error('加载个人信息失败')
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  saving.value = true
  try {
    const res = await updateProfile({
      nickname: form.value.nickname || undefined,
      avatar: form.value.avatar || undefined,
    })
    if (res.code === 0) {
      profile.value = res.data
      ElMessage.success('保存成功')
    }
  } catch (e) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  loadProfile()
})
</script>

<style scoped>
.profile-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.profile-content {
  max-width: 600px;
  margin: 0 auto;
  padding: 36px 24px 56px;
}
.page-header {
  margin-bottom: 24px;
  text-align: center;
}
.page-header h1 {
  font-size: 24px;
  font-weight: 700;
  color: #0F172A;
  letter-spacing: -0.4px;
}
.loading-container {
  min-height: 200px;
}
.profile-section {
  margin-bottom: 20px;
}
.section-title {
  font-size: 16px;
  font-weight: 700;
  margin-bottom: 12px;
  color: #0F172A;
}
/* User Banner */
.user-banner {
  display: flex;
  align-items: center;
  gap: 16px;
  background: #1E293B;
  border-radius: 10px;
  padding: 20px;
  color: white;
  box-shadow: var(--shadow-xs);
}
.user-banner__avatar {
  width: 52px;
  height: 52px;
  border-radius: 50%;
  background: #F97316;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 22px;
  font-weight: 800;
  flex-shrink: 0;
  color: white;
}
.user-banner__info h2 {
  font-size: 18px;
  font-weight: 700;
  margin-bottom: 2px;
}
.user-banner__info p {
  font-size: 13px;
  opacity: 0.8;
}
/* Section Card */
.section-card {
  background: white;
  border-radius: 10px;
  padding: 20px;
  border: 1px solid var(--color-border);
  box-shadow: var(--shadow-xs);
}
.section-card h3 {
  font-size: 15px;
  font-weight: 700;
  margin-bottom: 14px;
  color: #0F172A;
}
.edit-form :deep(.el-input__wrapper) {
  border-radius: 8px !important;
}
.save-btn {
  border-radius: 6px !important;
  font-weight: 600 !important;
}
/* Quick Links */
.quick-links {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(110px, 1fr));
  gap: 10px;
}
.quick-link-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  background: white;
  padding: 16px 10px;
  border-radius: 8px;
  cursor: pointer;
  border: 1px solid var(--color-border);
  position: relative;
  overflow: hidden;
  box-shadow: var(--shadow-xs);
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.quick-link-card:hover {
  border-color: #CBD5E1;
  box-shadow: var(--shadow-sm);
}
.link-icon {
  font-size: 24px;
}
.link-text {
  font-size: 12px;
  font-weight: 600;
  color: #334155;
}

@media (max-width: 768px) {
  .profile-content {
    padding: 24px 16px 44px;
  }
  .page-header h1 {
    font-size: 20px;
  }
  .user-banner {
    padding: 16px;
  }
  .quick-links {
    grid-template-columns: repeat(3, 1fr);
  }
}

@media (max-width: 360px) {
  .quick-links {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>