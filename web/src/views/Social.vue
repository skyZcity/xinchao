<script setup lang="ts">
import { ref, onMounted } from 'vue'
import AppHeader from '@/components/AppHeader.vue'
import * as social from '@/api/social'
import { searchUser } from '@/api/user'
import { ElMessage } from 'element-plus'

type Tab = 'friends' | 'leaderboard' | 'freezes'

const activeTab = ref<Tab>('friends')
const loading = ref(true)

// Friends
const friendRequests = ref<social.FriendRequest[]>([])
const friends = ref<social.Friend[]>([])
const addFriendId = ref('')
const addFriendError = ref('')
const sendLoading = ref(false)

// Username search
const searchUsername = ref('')
const searchedUser = ref<{ id: number; username: string; nickname: string } | null>(null)
const searchLoading = ref(false)
const searchError = ref('')

async function handleSearchUser() {
  searchedUser.value = null
  searchError.value = ''
  const name = searchUsername.value.trim()
  if (!name) {
    searchError.value = '请输入用户名'
    return
  }
  searchLoading.value = true
  try {
    searchedUser.value = await searchUser(name)
  } catch (e: any) {
    searchError.value = e?.response?.data?.message || '未找到该用户'
  } finally {
    searchLoading.value = false
  }
}

// Leaderboard
const entries = ref<social.LeaderboardEntry[]>([])
const myRank = ref(0)

// Freezes
const freezes = ref<social.StreakFreeze[]>([])
const unusedCount = ref(0)
const buyLoading = ref(false)

onMounted(async () => {
  await Promise.all([loadFriends(), loadLeaderboard(), loadFreezes()])
  loading.value = false
})

async function loadFriends() {
  try {
    const [reqs, list] = await Promise.all([
      social.listFriendRequests().catch(() => ({ requests: [] })),
      social.listFriends().catch(() => ({ friends: [], count: 0 })),
    ])
    friendRequests.value = reqs.requests
    friends.value = list.friends
  } catch {
    // leave empty
  }
}

async function loadLeaderboard() {
  try {
    const res = await social.getLeaderboard().catch(() => ({ entries: [], my_rank: 0 }))
    entries.value = res.entries
    myRank.value = res.my_rank
  } catch {
    // leave empty
  }
}

async function loadFreezes() {
  try {
    const res = await social.getFreezes().catch(() => ({ freezes: [], unused_count: 0 }))
    freezes.value = res.freezes
    unusedCount.value = res.unused_count
  } catch {
    // leave empty
  }
}

async function handleSendRequest() {
  addFriendError.value = ''
  const targetId = searchedUser.value?.id || parseInt(addFriendId.value, 10)
  if (!targetId || targetId <= 0) {
    addFriendError.value = '请输入有效的用户 ID 或先搜索用户名'
    return
  }
  sendLoading.value = true
  try {
    await social.sendFriendRequest(targetId)
    ElMessage.success('好友请求已发送')
    addFriendId.value = ''
    searchUsername.value = ''
    searchedUser.value = null
    await loadFriends()
  } catch (e: any) {
    addFriendError.value = e?.response?.data?.message || e?.message || '发送请求失败'
  } finally {
    sendLoading.value = false
  }
}

async function handleAccept(req: social.FriendRequest) {
  try {
    await social.acceptFriendRequest(req.requester_id)
    await loadFriends()
  } catch { /* ignore */ }
}

async function handleDecline(req: social.FriendRequest) {
  try {
    await social.declineFriendRequest(req.requester_id)
    await loadFriends()
  } catch { /* ignore */ }
}

async function handleBuyFreeze() {
  buyLoading.value = true
  try {
    await social.buyFreeze()
    await loadFreezes()
  } catch { /* ignore */ } finally {
    buyLoading.value = false
  }
}
</script>

<template>
  <div class="social-page">
    <AppHeader />

    <div class="social-container">
      <div class="hero">
        <div class="hero-icon">🤝</div>
        <h1 class="hero-title">社交与留存</h1>
        <p class="hero-subtitle">添加好友 · 排行榜 · 连续学习冻结卡</p>
      </div>

      <!-- Tab nav -->
      <div class="tab-nav">
        <button
          v-for="tab in [{ key: 'friends', label: '👥 好友' }, { key: 'leaderboard', label: '🏆 排行榜' }, { key: 'freezes', label: '❄️ 冻结卡' }]"
          :key="tab.key"
          :class="['tab-btn', { 'tab-btn--active': activeTab === tab.key }]"
          @click="activeTab = tab.key as Tab"
        >
          {{ tab.label }}
        </button>
      </div>

      <div v-if="loading" class="loading">加载中…</div>

      <!-- Friends tab -->
      <div v-else-if="activeTab === 'friends'" class="tab-panel">
        <!-- Add friend -->
        <div class="card add-friend-card">
          <h2 class="card-title">添加好友</h2>

          <!-- Username search -->
          <div class="add-row">
            <el-input
              v-model="searchUsername"
              placeholder="输入对方用户名搜索"
              class="add-input"
              @keyup.enter="handleSearchUser"
            />
            <el-button :loading="searchLoading" @click="handleSearchUser">
              搜索
            </el-button>
          </div>
          <p v-if="searchError" class="error-text">{{ searchError }}</p>

          <!-- Search result -->
          <div v-if="searchedUser" class="searched-user">
            <el-avatar :size="32" class="su-avatar">
              {{ (searchedUser.nickname || searchedUser.username)[0] }}
            </el-avatar>
            <span class="su-name">{{ searchedUser.nickname || searchedUser.username }}</span>
            <span class="su-un text-muted">@{{ searchedUser.username }}</span>
            <el-button size="small" type="primary" :loading="sendLoading" @click="handleSendRequest">
              发送请求
            </el-button>
          </div>

          <!-- Or by ID -->
          <div class="add-by-id">
            <span class="text-muted" style="font-size:12px">或按 ID 添加：</span>
            <div class="add-row" style="margin-top:6px">
              <el-input
                v-model="addFriendId"
                placeholder="用户 ID"
                class="add-input"
                @keyup.enter="handleSendRequest"
              />
              <el-button type="primary" :loading="sendLoading" @click="handleSendRequest">
                发送请求
              </el-button>
            </div>
          </div>
          <p v-if="addFriendError" class="error-text">{{ addFriendError }}</p>
        </div>

        <!-- Incoming requests -->
        <div v-if="friendRequests.length" class="card">
          <h2 class="card-title">收到的请求 ({{ friendRequests.length }})</h2>
          <div class="request-list">
            <div v-for="req in friendRequests" :key="req.id" class="request-item">
              <div class="req-info">
                <span class="req-nick">{{ req.requester_nickname || req.requester_username || `用户 #${req.requester_id}` }}</span>
                <span class="req-time">{{ req.created_at?.slice(0, 10) }}</span>
              </div>
              <div class="req-actions">
                <el-button size="small" type="success" @click="handleAccept(req)">接受</el-button>
                <el-button size="small" type="info" @click="handleDecline(req)">拒绝</el-button>
              </div>
            </div>
          </div>
        </div>

        <!-- Friend list -->
        <div class="card">
          <h2 class="card-title">我的好友 ({{ friends.length }})</h2>
          <div v-if="friends.length === 0" class="empty">还没有好友，去添加第一个吧 🌱</div>
          <div v-else class="friend-grid">
            <div v-for="f in friends" :key="f.user_id" class="friend-item">
              <el-avatar :size="36" class="friend-avatar">
                {{ (f.nickname || f.username || '?')[0] }}
              </el-avatar>
              <div class="friend-info">
                <div class="friend-nick">{{ f.nickname || f.username || '未知' }}</div>
                <div class="friend-user text-muted">{{ f.username }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Leaderboard tab -->
      <div v-else-if="activeTab === 'leaderboard'" class="tab-panel">
        <div v-if="entries.length === 0" class="card empty">
          添加好友后即可看到排行榜 🏆
        </div>
        <div v-else>
          <div class="my-rank-bar card">
            我的排名：第 <strong>{{ myRank }}</strong> 名
          </div>
          <div class="card">
            <div class="lb-list">
              <div
                v-for="e in entries"
                :key="e.user_id"
                :class="['lb-item', { 'lb-item--me': e.is_me }]"
              >
                <div class="lb-rank">
                  <span v-if="e.rank === 1">🥇</span>
                  <span v-else-if="e.rank === 2">🥈</span>
                  <span v-else-if="e.rank === 3">🥉</span>
                  <span v-else>#{{ e.rank }}</span>
                </div>
                <el-avatar :size="32" class="lb-avatar">
                  {{ (e.nickname || e.username || '?')[0] }}
                </el-avatar>
                <div class="lb-name">
                  {{ e.nickname || e.username || '未知' }}
                  <span v-if="e.is_me" class="me-tag">我</span>
                </div>
                <div class="lb-stats">
                  <span class="lb-points">⚡ {{ e.points }}</span>
                  <span class="lb-level">Lv.{{ e.level }}</span>
                  <span class="lb-streak">🔥 {{ e.streak }}天</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Freezes tab -->
      <div v-else-if="activeTab === 'freezes'" class="tab-panel">
        <div class="card freeze-hero">
          <div class="freeze-hero-icon">❄️</div>
          <h2 class="card-title">连续学习冻结卡</h2>
          <p class="freeze-desc">
            忘记学习时，冻结卡可以保护你的连续学习天数不断签。
            <br>每张 <strong>50 积分</strong>，自动在未学习的次日生效。
          </p>
          <div class="freeze-count">
            当前持有（未使用）：<strong>{{ unusedCount }}</strong> 张
          </div>
          <el-button type="primary" size="large" :loading="buyLoading" @click="handleBuyFreeze">
            花费 50 积分购买一张
          </el-button>
        </div>

        <div class="card">
          <h2 class="card-title">冻结记录</h2>
          <div v-if="freezes.length === 0" class="empty">暂无冻结记录</div>
          <div v-else class="freeze-list">
            <div v-for="f in freezes" :key="f.id" class="freeze-item">
              <span class="freeze-date">{{ f.freeze_date }}</span>
              <el-tag :type="f.used ? 'info' : 'success'" size="small">
                {{ f.used ? '已使用' : '未使用' }}
              </el-tag>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.social-page {
  min-height: 100vh;
  background: linear-gradient(135deg, #f5f7fa 0%, #e8ecff 100%);
}
.social-container {
  max-width: 720px;
  margin: 0 auto;
  padding: 24px 16px 64px;
}
.hero {
  text-align: center;
  padding: 32px 0 24px;
}
.hero-icon { font-size: 48px; }
.hero-title {
  font-size: 26px;
  font-weight: 700;
  color: #1a1a2e;
  margin: 8px 0 4px;
}
.hero-subtitle {
  font-size: 14px;
  color: #6b7280;
  margin: 0;
}
.tab-nav {
  display: flex;
  gap: 8px;
  justify-content: center;
  margin: 20px 0;
}
.tab-btn {
  padding: 8px 20px;
  border-radius: 20px;
  border: 1.5px solid #d1d5db;
  background: #fff;
  color: #4b5563;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
}
.tab-btn:hover { border-color: #6366f1; color: #6366f1; }
.tab-btn--active {
  background: #6366f1;
  border-color: #6366f1;
  color: #fff;
}
.tab-panel { margin-top: 8px; }
.card {
  background: #fff;
  border-radius: 12px;
  padding: 20px 24px;
  margin-bottom: 16px;
  box-shadow: 0 1px 6px rgba(0,0,0,0.06);
}
.card-title {
  font-size: 16px;
  font-weight: 600;
  color: #1a1a2e;
  margin: 0 0 14px;
}
.loading, .empty {
  text-align: center;
  color: #9ca3af;
  padding: 32px;
  font-size: 14px;
}
.error-text { color: #ef4444; font-size: 13px; margin-top: 6px; }
.text-muted { color: #9ca3af; font-size: 12px; }

/* Add friend */
.add-row { display: flex; gap: 8px; }
.add-input { flex: 1; }
.searched-user {
  display: flex; align-items: center; gap: 10px;
  padding: 10px 12px; margin-top: 8px;
  background: #f5f3ff; border-radius: 8px;
}
.su-avatar { flex-shrink: 0; }
.su-name { font-size: 14px; font-weight: 600; }
.su-un { font-size: 12px; flex: 1; }
.add-by-id { margin-top: 12px; padding-top: 12px; border-top: 1px solid #f0f0f0; }

/* Requests */
.request-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 0;
  border-bottom: 1px solid #f0f0f0;
}
.request-item:last-child { border-bottom: none; }
.req-info { display: flex; flex-direction: column; gap: 2px; }
.req-nick { font-size: 14px; font-weight: 500; }
.req-time { font-size: 12px; color: #9ca3af; }
.req-actions { display: flex; gap: 6px; }

/* Friends */
.friend-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 10px;
}
.friend-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid #f0f0f0;
}
.friend-nick { font-size: 14px; font-weight: 500; }

/* Leaderboard */
.my-rank-bar {
  text-align: center;
  font-size: 15px;
  color: #6366f1;
}
.lb-list { display: flex; flex-direction: column; }
.lb-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 0;
  border-bottom: 1px solid #f5f5f5;
}
.lb-item:last-child { border-bottom: none; }
.lb-item--me {
  background: #f5f3ff;
  border-radius: 8px;
  padding: 10px 12px;
  margin: 0 -12px;
}
.lb-rank { width: 36px; font-size: 16px; text-align: center; }
.lb-name { flex: 1; font-size: 14px; font-weight: 500; }
.me-tag {
  display: inline-block;
  background: #6366f1;
  color: #fff;
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 4px;
  margin-left: 6px;
}
.lb-stats { display: flex; gap: 12px; font-size: 13px; color: #6b7280; }
.lb-points { color: #6366f1; font-weight: 600; }

/* Freezes */
.freeze-hero { text-align: center; }
.freeze-hero-icon { font-size: 40px; }
.freeze-desc {
  font-size: 14px;
  color: #6b7280;
  line-height: 1.7;
  margin: 10px 0;
}
.freeze-count {
  font-size: 16px;
  color: #1a1a2e;
  margin: 12px 0 16px;
}
.freeze-list { display: flex; flex-direction: column; gap: 6px; }
.freeze-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 0;
  border-bottom: 1px solid #f5f5f5;
}
.freeze-item:last-child { border-bottom: none; }
.freeze-date { font-size: 14px; color: #4b5563; font-family: monospace; }
</style>
