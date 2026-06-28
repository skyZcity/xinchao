<template>
  <div class="login-page">
    <AppHeader />
    <div class="login-container">
      <div class="login-card">
        <div class="login-header">
          <div class="login-emoji">👋</div>
          <h2 class="login-title">欢迎回来</h2>
          <p class="login-desc">登录后开始你的越南语学习之旅</p>
        </div>

        <el-form :model="form" label-position="top">
          <el-form-item label="📧 邮箱">
            <el-input
              v-model="form.email"
              placeholder="请输入邮箱"
              type="email"
              size="large"
              class="login-input"
            />
          </el-form-item>

          <el-form-item label="🔑 验证码">
            <div class="verify-row">
              <el-input
                v-model="form.code"
                placeholder="6 位验证码"
                size="large"
                maxlength="6"
                class="login-input"
              />
              <el-button
                size="large"
                :disabled="cooldown > 0 || sendingCode"
                :loading="sendingCode"
                @click="handleSendCode"
                class="verify-btn"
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
              class="submit-btn"
            >
              🚀 登录 / 注册
            </el-button>
          </el-form-item>
        </el-form>

        <div class="login-divider">
          <span>OR</span>
        </div>

        <el-button
          size="large"
          class="google-btn"
          @click="handleGoogleLogin"
        >
          <span class="google-icon">G</span>
          Google 登录
        </el-button>

        <p class="login-note">登录即代表同意服务条款和隐私政策</p>
      </div>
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
  background: linear-gradient(135deg, #ECFDF5 0%, #F0F9FF 50%, #F5F3FF 100%);
}
.login-container {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 60px 24px;
}
.login-card {
  width: 100%;
  max-width: 420px;
  background: rgba(255,255,255,0.9);
  backdrop-filter: blur(12px);
  border-radius: 24px;
  padding: 40px 32px;
  box-shadow: 0 8px 40px rgba(0,0,0,0.08);
  border: 1px solid rgba(255,255,255,0.5);
  animation: fadeInUp 0.6s ease;
}
@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(24px); }
  to { opacity: 1; transform: translateY(0); }
}
.login-header {
  text-align: center;
  margin-bottom: 32px;
}
.login-emoji {
  font-size: 48px;
  margin-bottom: 12px;
  animation: wave 2s ease-in-out infinite;
}
@keyframes wave {
  0%, 100% { transform: rotate(0deg); }
  25% { transform: rotate(15deg); }
  75% { transform: rotate(-15deg); }
}
.login-title {
  font-size: 28px;
  font-weight: 800;
  color: #1F2937;
  margin-bottom: 8px;
}
.login-desc {
  font-size: 14px;
  color: #9CA3AF;
}
.login-input :deep(.el-input__wrapper) {
  border-radius: 12px !important;
  padding: 4px 12px !important;
}
.verify-row {
  display: flex;
  gap: 8px;
  width: 100%;
}
.verify-row .el-input {
  flex: 1;
}
.verify-btn {
  border-radius: 12px !important;
  white-space: nowrap;
}
.submit-btn {
  width: 100%;
  border-radius: 12px !important;
  height: 48px !important;
  font-size: 16px !important;
  font-weight: 600 !important;
  background: linear-gradient(135deg, #10B981, #059669) !important;
  border: none !important;
  box-shadow: 0 4px 14px rgba(16,185,129,0.3) !important;
  transition: all 0.3s !important;
}
.submit-btn:hover:not(:disabled) {
  transform: translateY(-2px) !important;
  box-shadow: 0 6px 20px rgba(16,185,129,0.4) !important;
}
.login-divider {
  text-align: center;
  margin: 24px 0;
  position: relative;
}
.login-divider::before {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  top: 50%;
  height: 1px;
  background: #E5E7EB;
}
.login-divider span {
  position: relative;
  background: rgba(255,255,255,0.9);
  padding: 0 16px;
  font-size: 13px;
  color: #9CA3AF;
}
.google-btn {
  width: 100%;
  border-radius: 12px !important;
  height: 48px !important;
  font-size: 15px !important;
  border: 1px solid #E5E7EB !important;
  transition: all 0.3s !important;
}
.google-btn:hover {
  border-color: #3B82F6 !important;
  box-shadow: 0 4px 12px rgba(59,130,246,0.15) !important;
}
.google-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: linear-gradient(135deg, #4285F4, #34A853, #FBBC05, #EA4335);
  color: white;
  font-weight: 700;
  font-size: 14px;
  margin-right: 8px;
}
.login-note {
  text-align: center;
  margin-top: 24px;
  font-size: 12px;
  color: #D1D5DB;
}

@media (max-width: 480px) {
  .login-container {
    padding: 40px 16px;
  }
  .login-card {
    padding: 28px 20px;
  }
  .login-title {
    font-size: 24px;
  }
  .verify-row {
    flex-direction: column;
  }
}
</style>
