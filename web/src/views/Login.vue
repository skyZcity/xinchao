<template>
  <div class="login-page">
    <AppHeader />
    <div class="login-container">
      <el-card class="login-card" shadow="never">
        <h2 class="login-title">欢迎回来</h2>

        <el-form :model="form" @submit.prevent="handleEmailLogin" label-position="top">
          <el-form-item label="邮箱">
            <el-input
              v-model="form.email"
              placeholder="请输入邮箱"
              type="email"
              size="large"
            />
          </el-form-item>

          <el-form-item>
            <el-button
              type="primary"
              size="large"
              :loading="loading"
              @click="handleEmailLogin"
              style="width: 100%"
            >
              登录 / 注册
            </el-button>
          </el-form-item>
        </el-form>

        <el-divider>OR</el-divider>

        <el-button
          size="large"
          style="width: 100%"
          @click="handleGoogleLogin"
        >
          <span style="margin-right: 8px">G</span>
          Google 登录
        </el-button>

        <p class="login-note">登录即代表同意服务条款和隐私政策</p>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import { useAuth } from '@/hooks/useAuth'

const { emailLogin, googleLogin } = useAuth()

const form = ref({ email: '' })
const loading = ref(false)

async function handleEmailLogin() {
  if (!form.value.email) {
    ElMessage.warning('请输入邮箱')
    return
  }
  loading.value = true
  try {
    await emailLogin(form.value.email)
    ElMessage.success('登录成功')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '登录失败')
  } finally {
    loading.value = false
  }
}

function handleGoogleLogin() {
  ElMessage.info('Google 登录需要配置 Client ID')
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.login-container {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 80px 24px;
}
.login-card {
  width: 100%;
  max-width: 420px;
  border-radius: 16px;
}
.login-title {
  text-align: center;
  margin-bottom: 32px;
  font-size: 24px;
}
.login-note {
  text-align: center;
  margin-top: 24px;
  font-size: 12px;
  color: var(--color-text-secondary);
}
</style>