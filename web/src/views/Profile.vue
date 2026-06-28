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
  background: linear-gradient(180deg, #ECFDF5 0%, #F9FAFB 100%);
}
.profile-content {
  max-width: 600px;
  margin: 0 auto;
  padding: 40px 24px;
}
.page-header {
  margin-bottom: 28px;
  animation: fadeInUp 0.5s ease;
}
.page-header h1 {
  font-size: 32px;
  font-weight: 800;
  color: #1F2937;
}
@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(16px); }
  to { opacity: 1; transform: translateY(0); }
}
.loading-container {
  min-height: 200px;
}
.profile-section {
  margin-bottom: 24px;
  animation: fadeInUp 0.5s ease both;
}
.section-title {
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 16px;
  color: #374151;
}
/* User Banner */
.user-banner {
  display: flex;
  align-items: center;
  gap: 20px;
  background: linear-gradient(135deg, #10B981, #059669);
  border-radius: 20px;
  padding: 28px 24px;
  color: white;
}
.user-banner__avatar {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  background: rgba(255,255,255,0.25);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28px;
  font-weight: 800;
  flex-shrink: 0;
}
.user-banner__info h2 {
  font-size: 22px;
  font-weight: 700;
  margin-bottom: 4px;
}
.user-banner__info p {
  font-size: 14px;
  opacity: 0.85;
}
/* Section Card */
.section-card {
  background: white;
  border-radius: 16px;
  padding: 24px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.06);
  border: 1px solid #F3F4F6;
}
.section-card h3 {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 16px;
  color: #374151;
}
.edit-form :deep(.el-input__wrapper) {
  border-radius: 10px !important;
}
.save-btn {
  border-radius: 10px !important;
  background: linear-gradient(135deg, #10B981, #059669) !important;
  border: none !important;
}
/* Quick Links */
.quick-links {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 12px;
}
.quick-link-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  background: white;
  padding: 20px 12px;
  border-radius: 16px;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  border: 1px solid #F3F4F6;
  position: relative;
  overflow: hidden;
}
.quick-link-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: var(--link-color, #10B981);
  transform: scaleX(0);
  transition: transform 0.3s;
}
.quick-link-card:hover::before {
  transform: scaleX(1);
}
.quick-link-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0,0,0,0.1);
  border-color: transparent;
}
.link-icon {
  font-size: 32px;
  transition: transform 0.3s;
}
.quick-link-card:hover .link-icon {
  transform: scale(1.15);
}
.link-text {
  font-size: 13px;
  font-weight: 600;
  color: #374151;
}

@media (max-width: 768px) {
  .profile-content {
    padding: 24px 16px;
  }
  .page-header h1 {
    font-size: 24px;
  }
  .user-banner {
    padding: 20px 16px;
  }
  .user-banner__avatar {
    width: 48px;
    height: 48px;
    font-size: 22px;
  }
  .user-banner__info h2 {
    font-size: 18px;
  }
  .quick-links {
    grid-template-columns: repeat(3, 1fr);
    gap: 8px;
  }
  .quick-link-card {
    padding: 14px 8px;
  }
  .link-icon {
    font-size: 24px;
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