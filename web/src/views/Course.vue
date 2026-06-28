<template>
  <div class="course-page">
    <AppHeader />
    <div class="course-content">
      <div class="page-header">
        <h1>🎓 AI 课程生成</h1>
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
                    <el-option label="🌱 入门" value="beginner" />
                    <el-option label="📗 初级" value="elementary" />
                    <el-option label="📘 中级" value="intermediate" />
                    <el-option label="📕 高级" value="advanced" />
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
  background: linear-gradient(180deg, #FFF7ED 0%, #F9FAFB 100%);
}
.course-content {
  max-width: 800px;
  margin: 0 auto;
  padding: 40px 24px;
}
.page-header {
  margin-bottom: 28px;
  animation: fadeInUp 0.5s ease;
}
.page-header h1 {
  font-size: 32px;
  font-weight: 800;
  color: #1F2937;
  margin-bottom: 4px;
}
.page-header p {
  color: #9CA3AF;
  font-size: 14px;
}
@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(16px); }
  to { opacity: 1; transform: translateY(0); }
}
/* Generate Card */
.generate-section {
  animation: fadeInUp 0.5s ease 0.1s both;
}
.generate-card {
  background: white;
  border-radius: 20px;
  padding: 28px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.06);
  border: 1px solid #F3F4F6;
}
.topic-input :deep(.el-input__wrapper) {
  border-radius: 12px !important;
}
.generate-btn {
  width: 100%;
  border-radius: 12px !important;
  height: 48px !important;
  font-size: 16px !important;
  font-weight: 600 !important;
  background: linear-gradient(135deg, #F97316, #EA580C) !important;
  border: none !important;
  box-shadow: 0 4px 14px rgba(249,115,22,0.3) !important;
}
.generate-btn:hover {
  transform: translateY(-2px) !important;
  box-shadow: 0 6px 20px rgba(249,115,22,0.4) !important;
}
.generating-tip {
  text-align: center;
  padding: 40px 0;
  color: #F97316;
  font-size: 15px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
}
.generating-spinner {
  width: 24px;
  height: 24px;
  border: 3px solid #FED7AA;
  border-top-color: #F97316;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}
@keyframes spin {
  to { transform: rotate(360deg); }
}
/* Course Result */
.course-result {
  margin-top: 32px;
  animation: fadeInUp 0.5s ease;
}
.course-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 24px;
}
.course-header h2 {
  font-size: 24px;
  font-weight: 700;
  color: #1F2937;
}
.lesson-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.lesson-card {
  background: white;
  border-radius: 20px;
  padding: 24px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.06);
  border: 1px solid #F3F4F6;
  transition: all 0.3s;
}
.lesson-card:hover {
  box-shadow: 0 8px 24px rgba(0,0,0,0.08);
  border-color: #E5E7EB;
}
.lesson-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}
.lesson-number {
  background: linear-gradient(135deg, #F97316, #EA580C);
  color: white;
  padding: 4px 14px;
  border-radius: 20px;
  font-size: 12px;
  font-weight: 700;
}
.lesson-title {
  font-size: 18px;
  font-weight: 700;
  color: #1F2937;
}
.lesson-main {
  background: linear-gradient(135deg, #FFF7ED, #FFEDD5);
  border-radius: 14px;
  padding: 20px;
  margin-bottom: 16px;
  text-align: center;
}
.lesson-vietnamese {
  font-size: 24px;
  font-weight: 700;
  background: linear-gradient(135deg, #F97316, #EA580C);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  margin-bottom: 4px;
}
.lesson-pronunciation {
  font-size: 14px;
  color: #9CA3AF;
  font-style: italic;
  margin-bottom: 4px;
}
.lesson-chinese {
  font-size: 16px;
  color: #374151;
  margin-bottom: 8px;
}
.section-label {
  font-size: 13px;
  font-weight: 700;
  color: #6B7280;
  margin-bottom: 8px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.section-content {
  font-size: 14px;
  line-height: 1.7;
  color: #374151;
  margin-bottom: 12px;
}
.example-item {
  background: #F9FAFB;
  padding: 12px 14px;
  border-radius: 10px;
  margin-bottom: 8px;
  border-left: 3px solid #F97316;
}
.example-vi {
  font-size: 15px;
  font-weight: 600;
  color: #F97316;
}
.example-pron {
  font-size: 12px;
  color: #9CA3AF;
  font-style: italic;
}
.example-zh {
  font-size: 13px;
  color: #6B7280;
}
.practice-item {
  font-size: 14px;
  padding: 10px 0;
  border-bottom: 1px solid #F3F4F6;
  color: #374151;
}
.lesson-practice {
  margin-top: 12px;
}

@media (max-width: 768px) {
  .course-content {
    padding: 24px 16px;
  }
  .page-header h1 {
    font-size: 24px;
  }
  .generate-card {
    padding: 20px;
  }
  .lesson-vietnamese {
    font-size: 20px;
  }
}
</style>
