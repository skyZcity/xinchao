<template>
  <div class="profile-page">
    <AppHeader />
    <div class="profile-content">
      <h1>个人中心</h1>

      <div v-if="loading" class="loading">加载中...</div>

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
            <el-button @click="$router.push('/settings')">
              🤖 模型设置
            </el-button>
            <el-button @click="$router.push('/stats')">
              📊 学习记录
            </el-button>
            <el-button @click="$router.push('/vocabulary')">
              📚 生词本
            </el-button>
            <el-button @click="$router.push('/membership')">
              👑 会员中心
            </el-button>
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
    console.error(e)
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
.loading {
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
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}
</style>