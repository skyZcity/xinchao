<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getExamCatalog } from '@/api/mockexam'
import type { ExamSpec } from '@/api/mockexam'
import AppHeader from '@/components/AppHeader.vue'

const router = useRouter()
const exams = ref<ExamSpec[]>([])
const loading = ref(true)

onMounted(async () => {
  try {
    const res = await getExamCatalog()
    exams.value = res.exams
  } catch {
    // If catalog fails, show empty state.
  }
  loading.value = false
})

function start(exam: ExamSpec) {
  router.push({ path: '/learn/mock-exam/take', query: { type: exam.exam_type, level: exam.level } })
}
</script>

<template>
  <div class="mockexam-page">
    <AppHeader />

    <div class="mockexam-container">
      <div class="hero">
        <div class="hero-icon">📝</div>
        <h1 class="hero-title">能力考模考</h1>
        <p class="hero-subtitle">全真模拟 · 计时作答 · 自动评分 · 弱点分析</p>
      </div>

      <div v-if="loading" class="loading">加载中…</div>

      <div v-else-if="exams.length === 0" class="empty">
        <p>暂无可用的模拟测试。</p>
      </div>

      <div v-else class="exam-grid">
        <div
          v-for="exam in exams"
          :key="exam.exam_type + exam.level"
          class="exam-card"
        >
          <div class="exam-badge">{{ exam.language.toUpperCase() }} · {{ exam.level }}</div>
          <h2 class="exam-name">{{ exam.display_name }}</h2>
          <p class="exam-desc">{{ exam.description }}</p>
          <div class="exam-meta">
            <span class="meta-item">⏱ {{ exam.duration_min }} 分钟</span>
            <span class="meta-item">📚 {{ exam.sections.length }} 部分</span>
          </div>
          <div class="exam-sections">
            <span v-for="s in exam.sections" :key="s" class="section-tag">{{ s }}</span>
          </div>
          <button class="start-btn" @click="start(exam)">开始模考</button>
        </div>
      </div>

      <div class="back-row">
        <button class="back-btn" @click="router.push('/learn')">← 返回学习中心</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.mockexam-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.mockexam-container {
  max-width: 960px;
  margin: 0 auto;
  padding: 24px 20px 56px;
}

/* ── Hero ─────────────────────────────────────────────── */
.hero {
  text-align: center;
  margin-bottom: 32px;
}
.hero-icon { font-size: 48px; margin-bottom: 4px; }
.hero-title {
  font-size: 26px;
  font-weight: 900;
  color: #0F172A;
  margin: 0 0 6px;
}
.hero-subtitle {
  font-size: 14px;
  color: #6B7280;
  margin: 0;
}

/* ── Grid ─────────────────────────────────────────────── */
.exam-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
  margin-bottom: 32px;
}
.exam-card {
  background: white;
  border-radius: 14px;
  padding: 22px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.06);
  display: flex;
  flex-direction: column;
  gap: 8px;
  transition: transform 0.15s, box-shadow 0.15s;
}
.exam-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(0,0,0,0.1);
}
.exam-badge {
  display: inline-block;
  font-size: 11px;
  font-weight: 800;
  color: #6D5CE7;
  background: rgba(109,92,231,0.08);
  padding: 3px 8px;
  border-radius: 9999px;
  align-self: flex-start;
  letter-spacing: 0.5px;
}
.exam-name {
  font-size: 17px;
  font-weight: 800;
  color: #0F172A;
  margin: 0;
}
.exam-desc {
  font-size: 13px;
  color: #6B7280;
  margin: 0;
  line-height: 1.6;
  flex: 1;
}
.exam-meta {
  display: flex;
  gap: 12px;
}
.meta-item {
  font-size: 12px;
  color: #9CA3AF;
  font-weight: 600;
}
.exam-sections {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.section-tag {
  font-size: 11px;
  color: #6B7280;
  background: #F3F4F6;
  padding: 2px 8px;
  border-radius: 9999px;
  font-weight: 600;
}
.start-btn {
  margin-top: 8px;
  width: 100%;
  padding: 10px;
  background: #6D5CE7;
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  transition: opacity 0.2s;
}
.start-btn:hover { opacity: 0.88; }

/* ── Loading / empty ──────────────────────────────────── */
.loading, .empty {
  text-align: center;
  padding: 48px 24px;
  color: var(--color-text-secondary);
}
.back-row { text-align: center; margin-top: 8px; }
.back-btn {
  padding: 8px 24px;
  background: transparent;
  color: #6B7280;
  border: 1px solid #D1D5DB;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}
.back-btn:hover { border-color: #6D5CE7; color: #6D5CE7; }

@media (max-width: 768px) {
  .mockexam-container { padding: 16px 12px 40px; }
  .exam-grid { grid-template-columns: 1fr; }
}
</style>
