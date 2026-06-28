<template>
  <div class="membership-page">
    <AppHeader />
    <div class="membership-content">
      <h1>会员中心</h1>

      <div v-if="loading" v-loading="true" element-loading-text="加载中..." class="loading-container"></div>

      <template v-else>
        <!-- Current Status -->
        <section class="status-section">
          <div class="status-card" :class="{ 'is-pro': membership?.plan === 'pro' }">
            <div class="status-badge">{{ membership?.plan === 'pro' ? 'Pro' : 'Free' }}</div>
            <div class="status-info">
              <h2>{{ membership?.plan === 'pro' ? 'Pro 会员' : '免费版' }}</h2>
              <p v-if="membership?.plan === 'pro' && membership.expired_at">
                有效期至 {{ membership.expired_at }}
              </p>
              <p v-else-if="membership?.plan === 'free'">
                今日已发送 {{ membership.messages_today }}/{{ membership.messages_limit }} 条消息
              </p>
            </div>
            <div class="status-icon">
              {{ membership?.plan === 'pro' ? '👑' : '🆓' }}
            </div>
          </div>
        </section>

        <!-- Plan Comparison -->
        <section class="plans-section">
          <h2>套餐对比</h2>
          <div class="plans-grid">
            <div class="plan-card" :class="{ active: membership?.plan === 'free' }">
              <h3>免费版</h3>
              <div class="plan-price">
                <span class="price-amount">¥0</span>
                <span class="price-period">/月</span>
              </div>
              <ul class="plan-features">
                <li>✓ 每天20条消息</li>
                <li>✓ 6个学习场景</li>
                <li>✓ 生词本收藏</li>
                <li>✗ 无限对话</li>
                <li>✗ 高级发音功能</li>
              </ul>
              <el-button
                v-if="membership?.plan === 'free'"
                disabled
                style="width: 100%"
              >
                当前套餐
              </el-button>
            </div>

            <div class="plan-card pro" :class="{ active: membership?.plan === 'pro' }">
              <div class="plan-badge">推荐</div>
              <h3>Pro</h3>
              <div class="plan-price">
                <span class="price-amount">$9.9</span>
                <span class="price-period">/月</span>
              </div>
              <ul class="plan-features">
                <li>✓ 无限对话</li>
                <li>✓ 6个学习场景</li>
                <li>✓ 生词本收藏</li>
                <li>✓ 高级发音功能</li>
                <li>✓ 优先客服支持</li>
              </ul>
              <el-button
                v-if="membership?.plan === 'free'"
                type="primary"
                style="width: 100%"
                @click="handleUpgrade"
              >
                立即升级
              </el-button>
              <el-button
                v-else
                disabled
                style="width: 100%"
              >
                当前套餐
              </el-button>
            </div>
          </div>
        </section>

        <!-- Message Usage -->
        <section v-if="membership?.plan === 'free'" class="usage-section">
          <h2>今日用量</h2>
          <div class="usage-bar-container">
            <div class="usage-bar">
              <div
                class="usage-bar-inner"
                :style="{ width: usagePercent + '%' }"
              ></div>
            </div>
            <div class="usage-text">
              {{ membership.messages_today }} / {{ membership.messages_limit }}
            </div>
          </div>
          <p v-if="membership.messages_today >= membership.messages_limit" class="limit-reached">
            今日消息已达上限，升级 Pro 获得无限对话
          </p>
        </section>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import { getMembership, createCheckout, type MembershipStatus } from '@/api/membership'

const membership = ref<MembershipStatus | null>(null)
const loading = ref(true)
const router = useRouter()

const usagePercent = computed(() => {
  if (!membership.value) return 0
  return Math.min((membership.value.messages_today / membership.value.messages_limit) * 100, 100)
})

async function loadMembership() {
  loading.value = true
  try {
    const res = await getMembership()
    if (res.code === 0) {
      membership.value = res.data
    }
  } catch (e) {
    ElMessage.error('加载会员信息失败')
  } finally {
    loading.value = false
  }
}

async function handleUpgrade() {
  const successUrl = `${window.location.origin}/membership?success=true`
  const cancelUrl = `${window.location.origin}/membership?cancel=true`

  try {
    const res = await createCheckout(successUrl, cancelUrl)
    if (res.code === 0 && res.data.checkout_url) {
      window.location.href = res.data.checkout_url
    } else {
      ElMessage.warning('支付功能暂未开放，敬请期待')
    }
  } catch (e) {
    ElMessage.error('创建支付会话失败')
  }
}

onMounted(() => {
  loadMembership()
  // Check for Stripe success/cancel params and clean up URL
  if (window.location.search.includes('success=true')) {
    ElMessage.success('支付成功！正在更新会员状态...')
    loadMembership()
    router.replace('/membership')
  } else if (window.location.search.includes('cancel=true')) {
    ElMessage.info('支付已取消')
    router.replace('/membership')
  }
})
</script>

<style scoped>
.membership-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.membership-content {
  max-width: 900px;
  margin: 0 auto;
  padding: 40px 24px;
}
.membership-content h1 {
  font-size: 28px;
  margin-bottom: 32px;
}
.loading-container {
  min-height: 200px;
  text-align: center;
  padding: 60px 0;
  color: var(--color-text-secondary);
}
.status-section {
  margin-bottom: 40px;
}
.status-card {
  background: white;
  border-radius: 16px;
  padding: 24px;
  display: flex;
  align-items: center;
  gap: 16px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.status-card.is-pro {
  background: linear-gradient(135deg, #1F2937 0%, #374151 100%);
  color: white;
}
.status-badge {
  background: #F3F4F6;
  color: var(--color-text);
  padding: 4px 12px;
  border-radius: 9999px;
  font-size: 14px;
  font-weight: 500;
}
.status-card.is-pro .status-badge {
  background: #10B981;
  color: white;
}
.status-info h2 {
  font-size: 20px;
  margin-bottom: 4px;
}
.status-info p {
  font-size: 14px;
  color: var(--color-text-secondary);
}
.status-card.is-pro .status-info p {
  color: rgba(255,255,255,0.7);
}
.status-icon {
  margin-left: auto;
  font-size: 48px;
}
.plans-section {
  margin-bottom: 40px;
}
.plans-section h2 {
  font-size: 18px;
  margin-bottom: 20px;
}
.plans-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 24px;
}
.plan-card {
  background: white;
  border-radius: 16px;
  padding: 24px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
  position: relative;
}
.plan-card.active {
  border: 2px solid var(--color-primary);
}
.plan-card.pro {
  background: linear-gradient(135deg, #1F2937 0%, #374151 100%);
  color: white;
}
.plan-card.pro.active {
  border-color: #10B981;
}
.plan-badge {
  position: absolute;
  top: -12px;
  right: 16px;
  background: var(--color-primary);
  color: white;
  padding: 4px 12px;
  border-radius: 9999px;
  font-size: 12px;
}
.plan-card h3 {
  font-size: 24px;
  margin-bottom: 8px;
}
.plan-price {
  margin-bottom: 20px;
}
.price-amount {
  font-size: 36px;
  font-weight: 700;
}
.price-period {
  font-size: 14px;
  color: var(--color-text-secondary);
}
.plan-card.pro .price-period {
  color: rgba(255,255,255,0.7);
}
.plan-features {
  list-style: none;
  padding: 0;
  margin: 0 0 20px 0;
}
.plan-features li {
  padding: 8px 0;
  font-size: 14px;
}
.usage-section {
  margin-bottom: 40px;
}
.usage-section h2 {
  font-size: 18px;
  margin-bottom: 16px;
}
.usage-bar-container {
  background: white;
  border-radius: 8px;
  padding: 16px;
}
.usage-bar {
  height: 8px;
  background: #E5E7EB;
  border-radius: 4px;
  overflow: hidden;
}
.usage-bar-inner {
  height: 100%;
  background: var(--color-primary);
  transition: width 0.3s ease;
}
.usage-text {
  margin-top: 8px;
  font-size: 14px;
  color: var(--color-text-secondary);
  text-align: right;
}
.limit-reached {
  margin-top: 12px;
  font-size: 14px;
  color: #EF4444;
}

@media (max-width: 768px) {
  .membership-content {
    padding: 24px 16px;
  }
  .membership-content h1 {
    font-size: 22px;
  }
  .plans-grid {
    grid-template-columns: 1fr;
  }
  .status-card {
    flex-direction: column;
    text-align: center;
  }
  .status-icon {
    margin-left: 0;
  }
  .price-amount {
    font-size: 28px;
  }
}
</style>