<template>
  <div class="profile-page">
    <AppHeader />
    <div class="profile-content">
      <h1>个人中心</h1>

      <div v-if="loading" v-loading="true" element-loading-text="加载中..." class="loading-container"></div>

      <template v-else>
        <section class="profile-section">
          <el-card shadow="never" class="profile-card">
            <template #header>
              <span>基本信息</span>
            </template>

            <el-form :model="form" label-width="80px">
              <el-form-item label="邮箱">
                <el-input :value="profile?.email" disabled />
              </el-form-item>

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
                  placeholder="头像URL (可选)"
                />
              </el-form-item>

              <el-form-item>
                <el-button
                  type="primary"
                  :loading="saving"
                  @click="handleSave"
                >
                  保存修改
                </el-button>
              </el-form-item>
            </el-form>
          </el-card>
        </section>

        <section class="profile-section">
          <h2>账号安全</h2>
          <el-card shadow="never" class="profile-card">
            <div class="security-item">
              <div class="security-info">
                <div class="security-title">登录方式</div>
                <div class="security-desc">邮箱登录</div>
              </div>
              <div class="security-value">{{ profile?.email }}</div>
            </div>
          </el-card>
        </section>

        <section class="profile-section">
          <h2>快捷链接</h2>
          <div class="quick-links">
            <div class="quick-link-card" @click="$router.push('/settings')">
              <span class="link-icon">🤖</span>
              <span class="link-text">模型设置</span>
            </div>
            <div class="quick-link-card" @click="$router.push('/knowledge')">
              <span class="link-icon">📖</span>
              <span class="link-text">知识库</span>
            </div>
            <div class="quick-link-card" @click="$router.push('/course')">
              <span class="link-icon">🎓</span>
              <span class="link-text">AI 课程</span>
            </div>
            <div class="quick-link-card" @click="$router.push('/daily-tasks')">
              <span class="link-icon">🎯</span>
              <span class="link-text">每日任务</span>
            </div>
            <div class="quick-link-card" @click="$router.push('/stats')">
              <span class="link-icon">📊</span>
              <span class="link-text">学习记录</span>
            </div>
            <div class="quick-link-card" @click="$router.push('/vocabulary')">
              <span class="link-icon">📚</span>
              <span class="link-text">生词本</span>
            </div>
            <div class="quick-link-card" @click="$router.push('/membership')">
              <span class="link-icon">👑</span>
              <span class="link-text">会员中心</span>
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
  padding: 40px 24px;
}
.profile-content h1 {
  font-size: 28px;
  margin-bottom: 32px;
}
.loading-container {
  min-height: 200px;
  text-align: center;
  padding: 60px 0;
  color: var(--color-text-secondary);
}
.profile-section {
  margin-bottom: 32px;
}
.profile-section h2 {
  font-size: 18px;
  margin-bottom: 16px;
}
.profile-card {
  border-radius: 12px;
}
.security-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 0;
}
.security-info {
  flex: 1;
}
.security-title {
  font-size: 14px;
  color: var(--color-text);
}
.security-desc {
  font-size: 12px;
  color: var(--color-text-secondary);
  margin-top: 4px;
}
.security-value {
  font-size: 14px;
  color: var(--color-text-secondary);
}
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
  padding: 16px 12px;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.2s;
  border: 1px solid #F3F4F6;
}
.quick-link-card:hover {
  border-color: var(--color-primary);
  box-shadow: 0 2px 8px rgba(16, 185, 129, 0.15);
  transform: translateY(-2px);
}
.link-icon {
  font-size: 28px;
}
.link-text {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text);
}

@media (max-width: 768px) {
  .profile-content {
    padding: 24px 16px;
  }
  .profile-content h1 {
    font-size: 22px;
    margin-bottom: 24px;
  }
  .quick-links {
    grid-template-columns: repeat(3, 1fr);
    gap: 8px;
  }
  .quick-link-card {
    padding: 12px 8px;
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