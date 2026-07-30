<template>
  <div class="profile-page">
    <AppHeader />
    <div class="profile-content">
      <div class="page-header">
        <h1>👤 个人中心</h1>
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
            <h3>✏️ 编辑资料</h3>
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
                  💾 保存修改
                </el-button>
              </el-form-item>
            </el-form>
          </div>
        </section>

        <!-- Quick Links -->
        <section class="profile-section">
          <h3 class="section-title">🚀 快捷入口</h3>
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
  background: radial-gradient(circle at 50% 0%, #FFF2E8 0%, #FAF8F5 60%);
}
.profile-content {
  max-width: 680px;
  margin: 0 auto;
  padding: 48px 24px 80px;
}
.page-header {
  margin-bottom: 28px;
  animation: fadeInUp 0.5s ease;
}
.page-header h1 {
  font-size: 34px;
  font-weight: 900;
  color: #1E1915;
  letter-spacing: -0.5px;
}
@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(16px); }
  to { opacity: 1; transform: translateY(0); }
}
.loading-container {
  min-height: 200px;
}
.profile-section {
  margin-bottom: 28px;
  animation: fadeInUp 0.5s ease both;
}
.section-title {
  font-size: 19px;
  font-weight: 800;
  margin-bottom: 18px;
  color: #1E1915;
  letter-spacing: -0.3px;
}
/* User Banner */
.user-banner {
  display: flex;
  align-items: center;
  gap: 24px;
  background: linear-gradient(135deg, #FF6B00, #FF3D00);
  border-radius: 24px;
  padding: 32px 28px;
  color: white;
  box-shadow: 0 8px 28px -4px rgba(255, 107, 0, 0.35);
}
.user-banner__avatar {
  width: 72px;
  height: 72px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.25);
  backdrop-filter: blur(8px);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32px;
  font-weight: 900;
  flex-shrink: 0;
  border: 2px solid rgba(255, 255, 255, 0.5);
  box-shadow: 0 4px 14px rgba(0, 0, 0, 0.1);
}
.user-banner__info h2 {
  font-size: 24px;
  font-weight: 800;
  margin-bottom: 4px;
  letter-spacing: -0.3px;
}
.user-banner__info p {
  font-size: 14px;
  opacity: 0.9;
}
/* Section Card */
.section-card {
  background: white;
  border-radius: 20px;
  padding: 28px;
  box-shadow: 0 4px 20px -2px rgba(0, 0, 0, 0.04);
  border: 1px solid #EFE7E1;
}
.section-card h3 {
  font-size: 18px;
  font-weight: 800;
  margin-bottom: 20px;
  color: #1E1915;
}
.edit-form :deep(.el-input__wrapper) {
  border-radius: 12px !important;
}
.save-btn {
  border-radius: 12px !important;
  background: linear-gradient(135deg, #FF6B00, #FF3D00) !important;
  border: none !important;
  padding: 12px 24px !important;
  font-weight: 700 !important;
  box-shadow: 0 4px 14px rgba(255, 107, 0, 0.35) !important;
}
/* Quick Links */
.quick-links {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
  gap: 14px;
}
.quick-link-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  background: white;
  padding: 22px 14px;
  border-radius: 18px;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  border: 1px solid #EFE7E1;
  position: relative;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0,0,0,0.03);
}
.quick-link-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: var(--link-color, #FF6B00);
  transform: scaleX(0);
  transition: transform 0.3s ease;
}
.quick-link-card:hover::before {
  transform: scaleX(1);
}
.quick-link-card:hover {
  transform: translateY(-6px);
  box-shadow: 0 12px 28px rgba(255, 107, 0, 0.12);
  border-color: rgba(255, 107, 0, 0.25);
}
.link-icon {
  font-size: 34px;
  transition: transform 0.3s ease;
}
.quick-link-card:hover .link-icon {
  transform: scale(1.15) rotate(4deg);
}
.link-text {
  font-size: 13px;
  font-weight: 700;
  color: #1E1915;
}

@media (max-width: 768px) {
  .profile-content {
    padding: 28px 16px 60px;
  }
  .page-header h1 {
    font-size: 26px;
  }
  .user-banner {
    padding: 22px 18px;
    gap: 16px;
  }
  .user-banner__avatar {
    width: 56px;
    height: 56px;
    font-size: 24px;
  }
  .user-banner__info h2 {
    font-size: 20px;
  }
  .quick-links {
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
  }
  .quick-link-card {
    padding: 16px 10px;
  }
  .link-icon {
    font-size: 28px;
  }
  .link-text {
    font-size: 12px;
  }
}

@media (max-width: 360px) {
  .quick-links {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>