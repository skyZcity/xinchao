<template>
  <div class="course-page">
    <AppHeader />
    <div class="course-content">
      <h1>AI 课程生成</h1>
      <p class="course-desc">输入你想学习的主题，AI 自动生成个性化越南语课程</p>

      <div class="generate-section">
        <el-card shadow="never" class="generate-card">
          <el-form :model="form" label-width="80px">
            <el-form-item label="学习主题" required>
              <el-input
                v-model="form.topic"
                placeholder="如：餐厅点餐、旅游问路、商务会议..."
                size="large"
              />
            </el-form-item>
            <el-form-item label="难度">
              <el-select v-model="form.level" style="width: 100%">
                <el-option label="入门" value="beginner" />
                <el-option label="初级" value="elementary" />
                <el-option label="中级" value="intermediate" />
                <el-option label="高级" value="advanced" />
              </el-select>
            </el-form-item>
            <el-form-item label="课程数">
              <el-input-number v-model="form.lessonCount" :min="3" :max="10" />
            </el-form-item>
            <el-form-item>
              <el-button
                type="primary"
                size="large"
                :loading="generating"
                @click="handleGenerate"
                style="width: 100%"
              >
                生成课程
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <div v-if="generating" class="generating-tip">
        <el-icon class="rotating"><Loading /></el-icon>
        AI 正在生成课程，请稍候...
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
import { Loading } from '@element-plus/icons-vue'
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
  max-width: 800px;
  margin: 0 auto;
  padding: 40px 24px;
}
.course-content h1 {
  font-size: 28px;
  margin-bottom: 8px;
}
.course-desc {
  color: var(--color-text-secondary);
  margin-bottom: 32px;
}
.generate-card {
  border-radius: 16px;
  margin-bottom: 24px;
}
.generating-tip {
  text-align: center;
  padding: 40px 0;
  color: var(--color-primary);
  font-size: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}
.rotating {
  animation: spin 1s linear infinite;
}
@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
.course-result {
  margin-top: 32px;
}
.course-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 24px;
}
.course-header h2 {
  font-size: 24px;
  margin: 0;
}
.lesson-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}
.lesson-card {
  border-radius: 16px;
}
.lesson-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}
.lesson-number {
  background: var(--color-primary);
  color: white;
  padding: 4px 12px;
  border-radius: 20px;
  font-size: 12px;
  font-weight: 600;
}
.lesson-title {
  font-size: 18px;
  font-weight: 600;
}
.lesson-main {
  background: #F0FDF4;
  border-radius: 12px;
  padding: 16px;
  margin-bottom: 16px;
  text-align: center;
}
.lesson-vietnamese {
  font-size: 24px;
  font-weight: 600;
  color: #059669;
  margin-bottom: 4px;
}
.lesson-pronunciation {
  font-size: 14px;
  color: #6B7280;
  margin-bottom: 4px;
}
.lesson-chinese {
  font-size: 16px;
  color: #374151;
  margin-bottom: 8px;
}
.section-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-secondary);
  margin-bottom: 8px;
}
.section-content {
  font-size: 14px;
  line-height: 1.6;
  margin-bottom: 12px;
}
.example-item {
  background: #F9FAFB;
  padding: 10px 12px;
  border-radius: 8px;
  margin-bottom: 8px;
}
.example-vi {
  font-size: 15px;
  font-weight: 500;
  color: #059669;
}
.example-pron {
  font-size: 12px;
  color: #9CA3AF;
}
.example-zh {
  font-size: 13px;
  color: #6B7280;
}
.practice-item {
  font-size: 14px;
  padding: 8px 0;
  border-bottom: 1px solid #F3F4F6;
}
.lesson-practice {
  margin-top: 12px;
}

@media (max-width: 768px) {
  .course-content {
    padding: 24px 16px;
  }
  .course-content h1 {
    font-size: 22px;
  }
  .lesson-vietnamese {
    font-size: 20px;
  }
}
</style>
