<template>
  <div class="knowledge-page">
    <AppHeader />
    <div class="knowledge-content">
      <div class="knowledge-header">
        <h1>知识库</h1>
        <el-button type="primary" @click="showCreateDialog = true">
          添加知识源
        </el-button>
      </div>

      <div v-if="loading" class="loading">加载中...</div>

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
                <el-tag size="small" type="info">{{ source.source_type }}</el-tag>
                <el-tag size="small">{{ source.language }}</el-tag>
                <span class="chunk-count">{{ source.chunk_count }} 个分片</span>
              </div>
              <div v-if="source.description" class="source-desc">
                {{ source.description }}
              </div>
            </div>
            <div class="source-actions">
              <el-button size="small" @click="openImportDialog(source)">
                导入内容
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
      title="导入内容"
      width="600px"
    >
      <div v-if="importSource" class="import-info">
        正在向 <strong>{{ importSource.title }}</strong> 导入内容
      </div>
      <el-input
        v-model="importContent"
        type="textarea"
        :rows="10"
        placeholder="粘贴越南语学习内容，系统会自动分片并生成向量嵌入..."
      />
      <template #footer>
        <el-button @click="showImportDialog = false">取消</el-button>
        <el-button type="primary" :loading="importing" @click="handleImport">
          导入
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import {
  createKnowledgeSource,
  listKnowledgeSources,
  deleteKnowledgeSource,
  importKnowledgeContent,
  type KnowledgeSource,
} from '@/api/knowledge'

const sources = ref<KnowledgeSource[]>([])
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
const importContent = ref('')

async function loadSources() {
  loading.value = true
  try {
    const res = await listKnowledgeSources()
    if (res.code === 0) {
      sources.value = res.data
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

function openImportDialog(source: KnowledgeSource) {
  importSource.value = source
  importContent.value = ''
  showImportDialog.value = true
}

async function handleImport() {
  if (!importContent.value.trim()) {
    ElMessage.warning('请输入内容')
    return
  }
  if (!importSource.value) return

  importing.value = true
  try {
    const res = await importKnowledgeContent(importSource.value.id, importContent.value)
    if (res.code === 0) {
      ElMessage.success('导入成功')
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
  max-width: 800px;
  margin: 0 auto;
  padding: 40px 24px;
}
.knowledge-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 32px;
}
.knowledge-header h1 {
  font-size: 28px;
  margin: 0;
}
.loading {
  text-align: center;
  padding: 60px 0;
  color: var(--color-text-secondary);
}
.source-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.source-card {
  border-radius: 12px;
}
.source-card :deep(.el-card__body) {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}
.source-info {
  flex: 1;
}
.source-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 8px;
}
.source-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.chunk-count {
  font-size: 12px;
  color: var(--color-text-secondary);
}
.source-desc {
  font-size: 13px;
  color: var(--color-text-secondary);
  line-height: 1.5;
}
.source-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}
.import-info {
  margin-bottom: 16px;
  font-size: 14px;
}
</style>
