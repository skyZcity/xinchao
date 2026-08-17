<template>
  <div class="course-page">
    <AppHeader />
    <div class="course-content">
      <div class="page-header">
        <h1>AI 课程生成</h1>
        <p>输入主题，AI 自动生成个性化越南语课程</p>
      </div>

      <div class="generate-section">
        <div class="generate-card">
          <el-form :model="form" label-width="70px">
            <el-form-item label="主题">
              <el-input
                v-model="form.topic"
                placeholder="如：餐厅点餐、旅游问路、商务会议..."
                size="large"
                class="topic-input"
              />
            </el-form-item>
            <el-row :gutter="16">
              <el-col :span="12">
                <el-form-item label="难度">
                  <el-select v-model="form.level" style="width: 100%">
                    <el-option label="入门" value="beginner" />
                    <el-option label="初级" value="elementary" />
                    <el-option label="中级" value="intermediate" />
                    <el-option label="高级" value="advanced" />
                  </el-select>
                </el-form-item>
              </el-col>
              <el-col :span="12">
                <el-form-item label="课时">
                  <el-input-number v-model="form.lessonCount" :min="3" :max="10" style="width: 100%" />
                </el-form-item>
              </el-col>
            </el-row>
            <el-form-item>
              <el-button
                type="primary"
                size="large"
                :loading="generating"
                @click="handleGenerate"
                class="generate-btn"
              >
                ✨ 生成课程
              </el-button>
            </el-form-item>
          </el-form>
        </div>
      </div>

      <div v-if="generating" class="generating-tip">
        <div class="generating-spinner"></div>
        <span>AI 正在为你定制课程...</span>
      </div>

      <div v-if="course" class="course-result">
        <div class="course-header">
          <h2>{{ course.topic }}</h2>
          <el-tag>{{ levelNames[course.level] || course.level }}</el-tag>
        </div>

        <div class="lesson-list">
          <el-card
            v-for="(lesson, idx) in course.lessons"
            :key="idx"
            shadow="hover"
            class="lesson-card"
          >
            <div class="lesson-header">
              <span class="lesson-number">第 {{ idx + 1 }} 课</span>
              <span class="lesson-title">{{ lesson.title }}</span>
            </div>

            <div class="lesson-main">
              <div class="lesson-vietnamese">{{ lesson.vietnamese }}</div>
              <div class="lesson-pronunciation">{{ lesson.pronunciation }}</div>
              <div class="lesson-chinese">{{ lesson.chinese }}</div>
              <el-button size="small" @click="playAudio(lesson.vietnamese)">
                播放
              </el-button>
            </div>

            <div class="lesson-grammar" v-if="lesson.grammar_note">
              <div class="section-label">语法说明</div>
              <div class="section-content">{{ lesson.grammar_note }}</div>
            </div>

            <div class="lesson-examples" v-if="lesson.example_sentences.length > 0">
              <div class="section-label">例句</div>
              <div
                v-for="(ex, eIdx) in lesson.example_sentences"
                :key="eIdx"
                class="example-item"
              >
                <div class="example-vi">{{ ex.vietnamese }}</div>
                <div class="example-pron">{{ ex.pronunciation }}</div>
                <div class="example-zh">{{ ex.chinese }}</div>
              </div>
            </div>

            <div class="lesson-practice" v-if="lesson.practice_questions.length > 0">
              <div class="section-label">练习</div>
              <div
                v-for="(q, qIdx) in lesson.practice_questions"
                :key="qIdx"
                class="practice-item"
              >
                {{ qIdx + 1 }}. {{ q }}
              </div>
            </div>
          </el-card>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import { generateCourse, type Course } from '@/api/course'
import { playVietnamese } from '@/utils/audio'

const form = ref({
  topic: '',
  level: 'beginner',
  lessonCount: 5,
})

const generating = ref(false)
const course = ref<Course | null>(null)

const levelNames: Record<string, string> = {
  beginner: '入门',
  elementary: '初级',
  intermediate: '中级',
  advanced: '高级',
}

async function handleGenerate() {
  if (!form.value.topic) {
    ElMessage.warning('请输入学习主题')
    return
  }
  generating.value = true
  course.value = null
  try {
    const res = await generateCourse(form.value.topic, form.value.level, form.value.lessonCount)
    if (res.code === 0) {
      course.value = res.data.course
      ElMessage.success('课程生成成功！')
    }
  } catch {
    ElMessage.error('课程生成失败，请重试')
  } finally {
    generating.value = false
  }
}

function playAudio(text: string) {
  playVietnamese(text)
}
</script>

<style scoped>
.course-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.course-content {
  max-width: 720px;
  margin: 0 auto;
  padding: 32px 24px;
}
.page-header {
  margin-bottom: 24px;
  text-align: center;
}
.page-header h1 {
  font-size: 26px;
  font-weight: 700;
  color: #1F2937;
  margin-bottom: 4px;
}
.page-header p {
  color: #9CA3AF;
  font-size: 14px;
}
/* Generate Card */
.generate-section {
  margin-bottom: 24px;
}
.generate-card {
  background: white;
  border-radius: 10px;
  padding: 22px;
  box-shadow: var(--shadow-xs);
  border: 1px solid var(--color-border);
}
.topic-input :deep(.el-input__wrapper) {
  border-radius: 8px !important;
}
.generate-btn {
  width: 100%;
  border-radius: 8px !important;
  height: 44px !important;
  font-size: 15px !important;
  font-weight: 600 !important;
  background: var(--color-primary) !important;
  border: 1px solid var(--color-primary-hover) !important;
  box-shadow: 0 1px 2px rgba(249,115,22,0.2) !important;
}
.generate-btn:hover {
  background: var(--color-primary-hover) !important;
  box-shadow: 0 4px 12px rgba(249,115,22,0.25) !important;
}
.generating-tip {
  text-align: center;
  padding: 32px 0;
  color: var(--color-primary);
  font-size: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
}
.generating-spinner {
  width: 20px;
  height: 20px;
  border: 3px solid #FED7AA;
  border-top-color: var(--color-primary);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}
@keyframes spin {
  to { transform: rotate(360deg); }
}
/* Course Result */
.course-result {
  margin-top: 24px;
}
.course-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 20px;
}
.course-header h2 {
  font-size: 20px;
  font-weight: 700;
  color: #1F2937;
}
.lesson-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.lesson-card {
  background: white;
  border-radius: 10px;
  padding: 20px;
  box-shadow: var(--shadow-xs);
  border: 1px solid var(--color-border);
  transition: all 0.2s;
}
.lesson-card:hover {
  box-shadow: var(--shadow-sm);
  border-color: #E5E7EB;
}
.lesson-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 14px;
}
.lesson-number {
  background: var(--color-primary);
  color: white;
  padding: 3px 12px;
  border-radius: 9999px;
  font-size: 11px;
  font-weight: 700;
}
.lesson-title {
  font-size: 16px;
  font-weight: 700;
  color: #1F2937;
}
.lesson-main {
  background: var(--color-primary-light);
  border-radius: 8px;
  padding: 16px;
  margin-bottom: 14px;
  text-align: center;
}
.lesson-vietnamese {
  font-size: 20px;
  font-weight: 700;
  color: var(--color-primary);
  margin-bottom: 2px;
}
.lesson-pronunciation {
  font-size: 13px;
  color: #9CA3AF;
  font-style: italic;
  margin-bottom: 2px;
}
.lesson-chinese {
  font-size: 14px;
  color: #374151;
  margin-bottom: 8px;
}
.section-label {
  font-size: 12px;
  font-weight: 700;
  color: #6B7280;
  margin-bottom: 6px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.section-content {
  font-size: 13px;
  line-height: 1.7;
  color: #374151;
  margin-bottom: 10px;
}
.example-item {
  background: #F9FAFB;
  padding: 10px 12px;
  border-radius: 6px;
  margin-bottom: 6px;
  border-left: 3px solid var(--color-primary);
}
.example-vi {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-primary);
}
.example-pron {
  font-size: 11px;
  color: #9CA3AF;
  font-style: italic;
}
.example-zh {
  font-size: 12px;
  color: #6B7280;
}
.practice-item {
  font-size: 13px;
  padding: 8px 0;
  border-bottom: 1px solid #F3F4F6;
  color: #374151;
}
.lesson-practice {
  margin-top: 10px;
}

@media (max-width: 768px) {
  .course-content {
    padding: 24px 16px;
  }
  .page-header h1 {
    font-size: 22px;
  }
  .generate-card {
    padding: 18px;
  }
  .lesson-vietnamese {
    font-size: 18px;
  }
}
</style>
