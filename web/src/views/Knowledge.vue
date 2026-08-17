<template>
  <div class="knowledge-page">
    <AppHeader />
    <div class="knowledge-content">
      <div class="page-header">
        <div class="page-header__left">
          <h1>知识库</h1>
          <p>导入教材，让 AI 基于你的资料回答</p>
        </div>
        <el-button type="primary" class="add-btn" @click="showCreateDialog = true">
          + 添加
        </el-button>
      </div>

      <div v-if="loading" class="skeleton-source-list">
        <div class="skeleton-source-card" v-for="i in 3" :key="i">
          <div class="skeleton-source-title"></div>
          <div class="skeleton-source-tags">
            <div class="skeleton-tag"></div>
            <div class="skeleton-tag"></div>
          </div>
          <div class="skeleton-source-desc"></div>
        </div>
      </div>

      <template v-else>
        <div v-if="sources.length === 0" class="empty">
          <el-empty description="还没有知识源，点击上方按钮添加" />
        </div>

        <div v-else class="source-list">
          <el-card
            v-for="source in sources"
            :key="source.id"
            shadow="hover"
            class="source-card"
          >
            <div class="source-info">
              <div class="source-title">{{ source.title }}</div>
              <div class="source-meta">
                <el-tag size="small" type="info">{{ sourceTypeNames[source.source_type] || source.source_type }}</el-tag>
                <el-tag size="small">{{ languageNames[source.language] || source.language }}</el-tag>
                <span class="chunk-count">{{ source.chunk_count }} 个分片</span>
              </div>
              <div v-if="source.description" class="source-desc">
                {{ source.description }}
              </div>
            </div>
            <div class="source-actions">
              <el-button size="small" @click="openImportDialog(source, 'text')">
                导入文本
              </el-button>
              <el-button size="small" @click="openImportDialog(source, 'pdf')">
                导入 PDF
              </el-button>
              <el-button size="small" @click="openImportDialog(source, 'url')">
                导入网页
              </el-button>
              <el-button size="small" type="danger" @click="handleDelete(source)">
                删除
              </el-button>
            </div>
          </el-card>
        </div>
      </template>
    </div>

    <el-dialog
      v-model="showCreateDialog"
      title="添加知识源"
      width="500px"
    >
      <el-form :model="createForm" label-width="80px">
        <el-form-item label="标题" required>
          <el-input v-model="createForm.title" placeholder="如：越南语基础词汇" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input
            v-model="createForm.description"
            type="textarea"
            :rows="3"
            placeholder="知识源描述（可选）"
          />
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="createForm.source_type" style="width: 100%">
            <el-option label="文本" value="text" />
            <el-option label="词汇表" value="vocabulary" />
            <el-option label="对话模板" value="dialogue" />
            <el-option label="语法" value="grammar" />
          </el-select>
        </el-form-item>
        <el-form-item label="语言">
          <el-select v-model="createForm.language" style="width: 100%">
            <el-option label="越南语" value="vi" />
            <el-option label="中文" value="zh" />
            <el-option label="双语" value="vi-zh" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" :loading="creating" @click="handleCreate">
          创建
        </el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="showImportDialog"
      :title="importDialogTitle"
      width="600px"
    >
      <div v-if="importSource" class="import-info">
        正在向 <strong>{{ importSource.title }}</strong> 导入内容
      </div>

      <el-tabs v-model="importMode" v-if="!importSource || importMode === 'text'">
        <el-tab-pane label="文本导入" name="text">
          <el-input
            v-model="importContent"
            type="textarea"
            :rows="10"
            placeholder="粘贴越南语学习内容，系统会自动分片并生成向量嵌入..."
          />
        </el-tab-pane>
      </el-tabs>

      <div v-if="importMode === 'pdf'" class="import-section">
        <el-upload
          ref="pdfUploadRef"
          :auto-upload="false"
          :limit="1"
          accept=".pdf"
          :on-change="handlePDFChange"
          :on-exceed="() => ElMessage.warning('只能上传一个文件')"
          drag
        >
          <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
          <div class="el-upload__text">
            将 PDF 文件拖到此处，或<em>点击上传</em>
          </div>
          <template #tip>
            <div class="el-upload__tip">支持 PDF 格式，自动提取文字内容</div>
          </template>
        </el-upload>
      </div>

      <div v-if="importMode === 'url'" class="import-section">
        <el-input
          v-model="importURL"
          placeholder="https://example.com/vietnamese-lesson"
          size="large"
        >
          <template #prepend>网址</template>
        </el-input>
        <div class="url-tip">输入越南语学习相关网页地址，系统将自动抓取正文内容</div>
      </div>

      <template #footer>
        <el-button @click="showImportDialog = false">取消</el-button>
        <el-button type="primary" :loading="importing" @click="handleImport">
          {{ importMode === 'pdf' ? '上传并导入' : importMode === 'url' ? '抓取并导入' : '导入' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { UploadFilled } from '@element-plus/icons-vue'
import AppHeader from '@/components/AppHeader.vue'
import {
  createKnowledgeSource,
  listKnowledgeSources,
  deleteKnowledgeSource,
  importKnowledgeContent,
  importKnowledgeFromPDF,
  importKnowledgeFromURL,
  getKnowledgeStats,
  type KnowledgeSource,
  type KnowledgeStats,
} from '@/api/knowledge'

const sources = ref<KnowledgeSource[]>([])
const stats = ref<KnowledgeStats | null>(null)
const loading = ref(true)
const creating = ref(false)
const importing = ref(false)

const showCreateDialog = ref(false)
const createForm = ref({
  title: '',
  description: '',
  source_type: 'text',
  language: 'vi',
})

const showImportDialog = ref(false)
const importSource = ref<KnowledgeSource | null>(null)
const importMode = ref<'text' | 'pdf' | 'url'>('text')
const importContent = ref('')
const importURL = ref('')
const pdfFile = ref<File | null>(null)

const sourceTypeNames: Record<string, string> = {
  text: '文本',
  vocabulary: '词汇表',
  dialogue: '对话模板',
  grammar: '语法',
  pdf: 'PDF',
  url: '网页',
}

const languageNames: Record<string, string> = {
  vi: '越南语',
  zh: '中文',
  'vi-zh': '双语',
}

const importDialogTitle = computed(() => {
  switch (importMode.value) {
    case 'pdf': return '导入 PDF'
    case 'url': return '导入网页'
    default: return '导入文本'
  }
})

async function loadSources() {
  loading.value = true
  try {
    const [sourcesRes, statsRes] = await Promise.all([
      listKnowledgeSources(),
      getKnowledgeStats(),
    ])
    if (sourcesRes.code === 0) {
      sources.value = sourcesRes.data
    }
    if (statsRes.code === 0) {
      stats.value = statsRes.data
    }
  } catch {
    ElMessage.error('加载知识源失败')
  } finally {
    loading.value = false
  }
}

async function handleCreate() {
  if (!createForm.value.title) {
    ElMessage.warning('请输入标题')
    return
  }
  creating.value = true
  try {
    const res = await createKnowledgeSource(createForm.value)
    if (res.code === 0) {
      ElMessage.success('知识源创建成功')
      showCreateDialog.value = false
      createForm.value = { title: '', description: '', source_type: 'text', language: 'vi' }
      await loadSources()
    }
  } catch {
    ElMessage.error('创建失败')
  } finally {
    creating.value = false
  }
}

async function handleDelete(source: KnowledgeSource) {
  try {
    await ElMessageBox.confirm(
      `确定删除知识源"${source.title}"？所有关联的分片也会被删除。`,
      '确认删除',
      { type: 'warning' }
    )
    const res = await deleteKnowledgeSource(source.id)
    if (res.code === 0) {
      ElMessage.success('已删除')
      await loadSources()
    }
  } catch {
    // cancelled
  }
}

function openImportDialog(source: KnowledgeSource, mode: 'text' | 'pdf' | 'url') {
  importSource.value = source
  importMode.value = mode
  importContent.value = ''
  importURL.value = ''
  pdfFile.value = null
  showImportDialog.value = true
}

function handlePDFChange(file: any) {
  pdfFile.value = file.raw
}

async function handleImport() {
  if (!importSource.value) return

  importing.value = true
  try {
    let res: any

    switch (importMode.value) {
      case 'text':
        if (!importContent.value.trim()) {
          ElMessage.warning('请输入内容')
          return
        }
        res = await importKnowledgeContent(importSource.value.id, importContent.value)
        break
      case 'pdf':
        if (!pdfFile.value) {
          ElMessage.warning('请选择 PDF 文件')
          return
        }
        res = await importKnowledgeFromPDF(importSource.value.id, pdfFile.value)
        break
      case 'url':
        if (!importURL.value.trim()) {
          ElMessage.warning('请输入网址')
          return
        }
        res = await importKnowledgeFromURL(importSource.value.id, importURL.value)
        break
    }

    if (res && res.code === 0) {
      const msg = res.data.text_length
        ? `导入成功（${res.data.text_length} 字符）`
        : '导入成功'
      ElMessage.success(msg)
      showImportDialog.value = false
      await loadSources()
    }
  } catch {
    ElMessage.error('导入失败')
  } finally {
    importing.value = false
  }
}

onMounted(() => {
  loadSources()
})
</script>

<style scoped>
.knowledge-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.knowledge-content {
  max-width: 720px;
  margin: 0 auto;
  padding: 36px 24px;
}
.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 24px;
}
.page-header__left h1 {
  font-size: 26px;
  font-weight: 700;
  color: #1F2937;
  margin-bottom: 2px;
}
.page-header__left p {
  color: #9CA3AF;
  font-size: 13px;
}
.add-btn {
  border-radius: 8px !important;
  white-space: nowrap;
}

/* Skeleton loading */
@keyframes shimmer {
  0% { background-position: -200% 0; }
  100% { background-position: 200% 0; }
}

.skeleton-source-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.skeleton-source-card {
  background: #fff;
  border-radius: 10px;
  padding: 20px;
  border: 1px solid var(--color-border);
  box-shadow: var(--shadow-xs);
}

.skeleton-source-title {
  height: 18px;
  width: 50%;
  margin-bottom: 12px;
  border-radius: 6px;
  background: linear-gradient(90deg, #F0F0F0 25%, #E0E0E0 50%, #F0F0F0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
}

.skeleton-source-tags {
  display: flex;
  gap: 8px;
  margin-bottom: 10px;
}

.skeleton-tag {
  height: 20px;
  width: 60px;
  border-radius: 6px;
  background: linear-gradient(90deg, #F0F0F0 25%, #E0E0E0 50%, #F0F0F0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
}

.skeleton-source-desc {
  height: 14px;
  width: 70%;
  border-radius: 4px;
  background: linear-gradient(90deg, #F0F0F0 25%, #E0E0E0 50%, #F0F0F0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
}
.loading-container {
  min-height: 200px;
}
.source-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.source-card {
  border-radius: 10px !important;
  transition: all 0.2s !important;
}
.source-card :deep(.el-card__body) {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}
.source-info {
  flex: 1;
}
.source-title {
  font-size: 15px;
  font-weight: 700;
  color: #1F2937;
  margin-bottom: 6px;
}
.source-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 6px;
}
.chunk-count {
  font-size: 11px;
  color: #9CA3AF;
}
.source-desc {
  font-size: 13px;
  color: #6B7280;
  line-height: 1.5;
}
.source-actions {
  display: flex;
  gap: 6px;
  flex-shrink: 0;
  flex-wrap: wrap;
}
.import-info {
  margin-bottom: 16px;
  font-size: 14px;
}
.import-section {
  margin: 16px 0;
}
.url-tip {
  font-size: 12px;
  color: #9CA3AF;
  margin-top: 8px;
}

@media (max-width: 768px) {
  .knowledge-content {
    padding: 24px 16px;
  }
  .page-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }
  .page-header__left h1 {
    font-size: 22px;
  }
  .source-card :deep(.el-card__body) {
    flex-direction: column;
  }
  .source-actions {
    width: 100%;
    justify-content: flex-end;
  }
}
</style>
