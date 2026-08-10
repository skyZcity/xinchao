<template>
  <div class="login-page">
    <AppHeader />
    <div class="login-container">
      <div class="login-card">
        <div class="login-header">
          <div class="login-emoji">👋</div>
          <h2 class="login-title">欢迎回来</h2>
          <p class="login-desc">登录后开始你的多语学习之旅</p>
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
        <transition name="cross-fade" mode="out-in">
          <el-form v-if="activeTab === 'email'" :key="'email'" :model="emailForm" label-position="top">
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
        <el-form v-if="activeTab === 'account'" :key="'account'" :model="accountForm" label-position="top">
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
        <el-form v-if="activeTab === 'register'" :key="'register'" :model="registerForm" label-position="top">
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
        </transition>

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
  background: var(--color-bg);
}
.login-container {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 60px 24px 80px;
}
.login-card {
  width: 100%;
  max-width: 420px;
  background: #FFFFFF;
  border-radius: 16px;
  padding: 40px 32px;
  box-shadow: var(--shadow-md);
  border: 1px solid var(--color-border);
}
.login-header {
  text-align: center;
  margin-bottom: 28px;
}
.login-title {
  font-size: 26px;
  font-weight: 800;
  color: #0F172A;
  margin-bottom: 6px;
  letter-spacing: -0.5px;
}
.login-desc {
  font-size: 14px;
  color: #64748B;
}

/* Tabs */
.login-tabs {
  display: flex;
  gap: 4px;
  margin-bottom: 28px;
  background: #F1F5F9;
  border-radius: 10px;
  padding: 3px;
}
.tab {
  flex: 1;
  text-align: center;
  padding: 8px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 500;
  color: #64748B;
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
}
.tab.active {
  background: #FFFFFF;
  color: #0F172A;
  font-weight: 600;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
}

.login-input :deep(.el-input__wrapper) {
  border-radius: 10px !important;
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
  border-radius: 10px !important;
  font-weight: 600 !important;
}
.submit-btn {
  width: 100%;
  border-radius: 10px !important;
  height: 46px !important;
  font-size: 15px !important;
  font-weight: 600 !important;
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
  background: #E2E8F0;
}
.login-divider span {
  position: relative;
  background: #FFFFFF;
  padding: 0 14px;
  font-size: 12px;
  color: #94A3B8;
}
.google-btn {
  width: 100%;
  border-radius: 10px !important;
  height: 44px !important;
  font-size: 14px !important;
  border: 1px solid #CBD5E1 !important;
  color: #334155 !important;
  font-weight: 600 !important;
}
.google-btn:hover {
  border-color: #0F172A !important;
}
.google-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: linear-gradient(135deg, #4285F4, #34A853, #FBBC05, #EA4335);
  color: white;
  font-weight: 700;
  font-size: 12px;
  margin-right: 8px;
}
.login-note {
  text-align: center;
  margin-top: 20px;
  font-size: 12px;
  color: #94A3B8;
}

@media (max-width: 480px) {
  .login-container {
    padding: 30px 16px;
  }
  .login-card {
    padding: 28px 20px;
  }
  .verify-row {
    flex-direction: column;
  }
}
</style>
