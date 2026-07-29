<template>
  <div class="login-page">
    <AppHeader />
    <div class="login-container">
      <div class="login-card">
        <div class="login-header">
          <div class="login-emoji">👋</div>
          <h2 class="login-title">欢迎回来</h2>
          <p class="login-desc">登录后开始你的三语学习之旅</p>
        </div>

        <!-- Tabs -->
        <div class="login-tabs">
          <div
            class="tab"
            :class="{ active: activeTab === 'email' }"
            @click="activeTab = 'email'"
          >
            📧 邮箱登录
          </div>
          <div
            class="tab"
            :class="{ active: activeTab === 'account' }"
            @click="activeTab = 'account'"
          >
            🔑 账号登录
          </div>
          <div
            class="tab"
            :class="{ active: activeTab === 'register' }"
            @click="activeTab = 'register'"
          >
            ✨ 注册
          </div>
        </div>

        <!-- Email Login -->
        <el-form v-if="activeTab === 'email'" :model="emailForm" label-position="top">
          <el-form-item label="📧 邮箱">
            <el-input
              v-model="emailForm.email"
              placeholder="请输入邮箱"
              type="email"
              size="large"
              class="login-input"
            />
          </el-form-item>

          <el-form-item label="🔑 验证码">
            <div class="verify-row">
              <el-input
                v-model="emailForm.code"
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
              @click="handleEmailLogin"
              class="submit-btn"
            >
              🚀 登录 / 注册
            </el-button>
          </el-form-item>
        </el-form>

        <!-- Account Login -->
        <el-form v-if="activeTab === 'account'" :model="accountForm" label-position="top">
          <el-form-item label="👤 用户名">
            <el-input
              v-model="accountForm.username"
              placeholder="4-32位字母、数字或下划线"
              size="large"
              class="login-input"
              maxlength="32"
            />
          </el-form-item>

          <el-form-item label="🔒 密码">
            <el-input
              v-model="accountForm.password"
              type="password"
              placeholder="8-72位密码"
              size="large"
              class="login-input"
              show-password
              @keyup.enter="handleAccountLogin"
            />
          </el-form-item>

          <el-form-item>
            <el-button
              type="primary"
              size="large"
              :loading="loading"
              @click="handleAccountLogin"
              class="submit-btn account-btn"
            >
              🚀 登录
            </el-button>
          </el-form-item>
        </el-form>

        <!-- Register -->
        <el-form v-if="activeTab === 'register'" :model="registerForm" label-position="top">
          <el-alert
            type="info"
            :closable="false"
            show-icon
            style="margin-bottom: 16px;"
          >
            <template #title>
              用户名4-32位字母/数字/下划线，密码8-72位
            </template>
          </el-alert>

          <el-form-item label="👤 用户名">
            <el-input
              v-model="registerForm.username"
              placeholder="4-32位字母、数字或下划线"
              size="large"
              class="login-input"
              maxlength="32"
            />
          </el-form-item>

          <el-form-item label="🔒 密码">
            <el-input
              v-model="registerForm.password"
              type="password"
              placeholder="8-72位密码"
              size="large"
              class="login-input"
              show-password
            />
          </el-form-item>

          <el-form-item label="🔒 确认密码">
            <el-input
              v-model="registerForm.confirmPassword"
              type="password"
              placeholder="再次输入密码"
              size="large"
              class="login-input"
              show-password
              @keyup.enter="handleRegister"
            />
          </el-form-item>

          <el-form-item>
            <el-button
              type="primary"
              size="large"
              :loading="loading"
              :disabled="!canRegister"
              @click="handleRegister"
              class="submit-btn register-btn"
            >
              ✨ 注册并登录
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
import { ref, computed, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import { useAuth } from '@/hooks/useAuth'
import { sendVerifyCode } from '@/api/auth'

const { emailLogin, usernameLogin, register } = useAuth()

const activeTab = ref<'email' | 'account' | 'register'>('account')

const emailForm = ref({ email: '', code: '' })
const accountForm = ref({ username: '', password: '' })
const registerForm = ref({ username: '', password: '', confirmPassword: '' })

const loading = ref(false)
const sendingCode = ref(false)
const cooldown = ref(0)
let timer: ReturnType<typeof setInterval> | null = null

const canAccountLogin = computed(() =>
  accountForm.value.username.length >= 4 && accountForm.value.password.length >= 8
)

const canRegister = computed(() =>
  registerForm.value.username.length >= 4 &&
  registerForm.value.password.length >= 8 &&
  registerForm.value.password === registerForm.value.confirmPassword
)

onUnmounted(() => {
  if (timer) clearInterval(timer)
})

async function handleSendCode() {
  if (!emailForm.value.email) {
    ElMessage.warning('请输入邮箱')
    return
  }
  sendingCode.value = true
  try {
    await sendVerifyCode(emailForm.value.email)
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
  if (emailForm.value.code.length !== 6) {
    ElMessage.warning('请输入 6 位验证码')
    return
  }
  loading.value = true
  try {
    await emailLogin(emailForm.value.email, emailForm.value.code)
    ElMessage.success('登录成功')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '登录失败')
  } finally {
    loading.value = false
  }
}

async function handleAccountLogin() {
  loading.value = true
  try {
    await usernameLogin(accountForm.value.username, accountForm.value.password)
    ElMessage.success('登录成功')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '用户名或密码错误')
  } finally {
    loading.value = false
  }
}

async function handleRegister() {
  if (!canRegister.value) {
    if (registerForm.value.password !== registerForm.value.confirmPassword) {
      ElMessage.warning('两次密码不一致')
      return
    }
    ElMessage.warning('请检查用户名和密码格式')
    return
  }
  loading.value = true
  try {
    await register(registerForm.value.username, registerForm.value.password)
    ElMessage.success('注册成功，已自动登录')
  } catch (e: any) {
    const msg = e.response?.data?.message || '注册失败'
    ElMessage.error(msg.includes('already') ? '用户名已被占用' : msg)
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
  max-width: 440px;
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
  margin-bottom: 24px;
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

/* Tabs */
.login-tabs {
  display: flex;
  gap: 4px;
  margin-bottom: 24px;
  background: #F3F4F6;
  border-radius: 14px;
  padding: 4px;
}
.tab {
  flex: 1;
  text-align: center;
  padding: 10px 8px;
  border-radius: 12px;
  font-size: 14px;
  font-weight: 500;
  color: #6B7280;
  cursor: pointer;
  transition: all 0.2s;
  white-space: nowrap;
}
.tab.active {
  background: #fff;
  color: #1F2937;
  font-weight: 700;
  box-shadow: 0 2px 8px rgba(0,0,0,0.06);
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
.submit-btn.account-btn {
  background: linear-gradient(135deg, #ff6b45, #e95432) !important;
  box-shadow: 0 4px 14px rgba(255,107,69,0.3) !important;
}
.submit-btn.register-btn {
  background: linear-gradient(135deg, #6d5ce7, #5a4bd1) !important;
  box-shadow: 0 4px 14px rgba(109,92,231,0.3) !important;
}
.submit-btn:hover:not(:disabled) {
  transform: translateY(-2px) !important;
  box-shadow: 0 6px 20px rgba(16,185,129,0.4) !important;
}
.submit-btn.account-btn:hover:not(:disabled) {
  box-shadow: 0 6px 20px rgba(255,107,69,0.4) !important;
}
.submit-btn.register-btn:hover:not(:disabled) {
  box-shadow: 0 6px 20px rgba(109,92,231,0.4) !important;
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
  .login-tabs {
    flex-direction: column;
  }
}
</style>
