<template>
  <div class="login-page">
    <AppHeader />
    <div class="login-container">
      <el-card class="login-card" shadow="never">
        <h2 class="login-title">欢迎回来</h2>

        <el-form :model="form" label-position="top">
          <el-form-item label="邮箱">
            <el-input
              v-model="form.email"
              placeholder="请输入邮箱"
              type="email"
              size="large"
            />
          </el-form-item>

          <el-form-item label="验证码">
            <div class="verify-row">
              <el-input
                v-model="form.code"
                placeholder="6 位验证码"
                size="large"
                maxlength="6"
              />
              <el-button
                size="large"
                :disabled="cooldown > 0 || sendingCode"
                :loading="sendingCode"
                @click="handleSendCode"
              >
                {{ cooldown > 0 ? `${cooldown}s` : '发送验证码' }}
              </el-button>
            </div>
          </el-form-item>

          <el-form-item>
            <el-button
              type="primary"
              size="large"
              :loading="loading"
              :disabled="form.code.length !== 6"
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
import { ref, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import { useAuth } from '@/hooks/useAuth'
import { sendVerifyCode } from '@/api/auth'

const { emailLogin } = useAuth()

const form = ref({ email: '', code: '' })
const loading = ref(false)
const sendingCode = ref(false)
const cooldown = ref(0)
let timer: ReturnType<typeof setInterval> | null = null

onUnmounted(() => {
  if (timer) clearInterval(timer)
})

async function handleSendCode() {
  if (!form.value.email) {
    ElMessage.warning('请输入邮箱')
    return
  }
  sendingCode.value = true
  try {
    await sendVerifyCode(form.value.email)
    ElMessage.success('验证码已发送')
    cooldown.value = 60
    timer = setInterval(() => {
      cooldown.value--
      if (cooldown.value <= 0 && timer) {
        clearInterval(timer)
        timer = null
      }
    }, 1000)
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '发送失败')
  } finally {
    sendingCode.value = false
  }
}

async function handleEmailLogin() {
  if (form.value.code.length !== 6) {
    ElMessage.warning('请输入 6 位验证码')
    return
  }
  loading.value = true
  try {
    await emailLogin(form.value.email, form.value.code)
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
.verify-row {
  display: flex;
  gap: 8px;
  width: 100%;
}
.verify-row .el-input {
  flex: 1;
}
.login-note {
  text-align: center;
  margin-top: 24px;
  font-size: 12px;
  color: var(--color-text-secondary);
}

@media (max-width: 480px) {
  .login-container {
    padding: 40px 16px;
  }
  .login-card {
    border-radius: 12px;
  }
  .login-title {
    font-size: 20px;
    margin-bottom: 24px;
  }
  .verify-row {
    flex-direction: column;
  }
  .verify-row .el-button {
    width: 100%;
  }
}
</style>
