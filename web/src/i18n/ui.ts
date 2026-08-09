/**
 * UI i18n — lightweight 4-language switcher.
 *
 * No external dependency. Current language is persisted to localStorage ('ui_lang').
 * Used in AppHeader, Home, Scenes, Login and other pages.
 *
 * Usage:
 *   import { t, uiLang, setUILang, LANGUAGES } from '@/i18n/ui'
 *   {{ t('nav.learn') }}
 */

import { ref, readonly } from 'vue'

export type UILang = 'zh' | 'vi' | 'ja' | 'en'

export const LANGUAGES: { code: UILang; label: string; native: string }[] = [
  { code: 'zh', label: '中文', native: '中文' },
  { code: 'vi', label: 'Tiếng Việt', native: 'Tiếng Việt' },
  { code: 'ja', label: '日本語', native: '日本語' },
  { code: 'en', label: 'English', native: 'English' },
]

function storedLang(): UILang {
  const v = localStorage.getItem('ui_lang')
  if (v === 'zh' || v === 'vi' || v === 'ja' || v === 'en') return v
  return 'zh'
}

export function setUILang(lang: UILang) {
  localStorage.setItem('ui_lang', lang)
  // Dispatch event so reactive consumers can re-render
  window.dispatchEvent(new CustomEvent('ui-lang-change', { detail: lang }))
}

// ─── Translation dictionary ──────────────────────────────────────────────────

const D: Record<UILang, Record<string, string>> = {
  zh: {
    'nav.learn': '入门学习',
    'nav.scenes': '场景对话',
    'nav.profile': '个人中心',
    'nav.settings': '模型设置',
    'nav.knowledge': '知识库',
    'nav.daily': '每日任务',
    'nav.course': 'AI 课程',
    'nav.japanese': '🇯🇵 日语学习',
    'nav.vocabulary': '生词本',
    'nav.stats': '学习记录',
    'nav.logout': '退出登录',
    'nav.login': '登录',
    'nav.try': '免费体验',
    'nav.account': '我的账号',
    'home.badge': 'AI 驱动的多语陪练系统',
    'home.title': '像对话一样<br />自然掌握多国语言',
    'home.subtitle': '基于大语言模型与 Whisper 智能语音评测，24 小时在线提供即时发音纠错、语法解析与四语对照辅导',
    'home.start': '免费开始体验',
    'home.browse': '浏览练习场景',
    'home.metric.scenes': '6+',
    'home.metric.scenesLabel': '高频实用场景',
    'home.metric.ai': '24/7',
    'home.metric.aiLabel': 'AI 实时智能响应',
    'home.metric.langs': '四语',
    'home.metric.langsLabel': '越·日·英·中 对照辅导',
    'home.features.title': '全方位 AI 智能辅导体系',
    'home.features.subtitle': '打破传统死记硬背，在交互中建立自然语感',
    'home.learning.title': '系统化学习路径',
    'home.learning.subtitle': '从字母到对话，循序渐进掌握每一门语言',
    'home.learning.ja': '🇯🇵 日语学习中心',
    'home.learning.jaDesc': '五十音 · JLPT · 动词变形 · 假名配对',
    'home.learning.alphabet': '字母与发音',
    'home.learning.alphabetDesc': '越南语字母、日语假名、声调系统入门',
    'home.learning.grammar': '核心语法',
    'home.learning.grammarDesc': '高频句型、时态与常用结构梳理',
    'home.learning.flashcards': '单词卡复习',
    'home.learning.flashcardsDesc': '间隔重复记忆，高效积累词汇',
    'home.cta.title': '开启你的多语高效学习之旅',
    'home.cta.desc': '无需门槛，注册即享每日免费 AI 对话体验额度',
    'home.cta.btn': '立即免费开始',
    'home.footer': '© 2026 XinChao AI Language Platform. All rights reserved.',
    'scenes.title': '场景对话练习',
    'scenes.subtitle': '选择感兴趣的角色情境，体验 AI 导师四语对照辅导与发音纠错',
    'login.desc': '登录后开始你的多语学习之旅',
    'feat.aiChat': 'AI 流式实时对话',
    'feat.aiChatDesc': '毫秒级流式响应，高度模拟自然对话交流环境',
    'feat.kb': '专业知识库增强',
    'feat.kbDesc': '融入严谨教材与高频词库，确保 AI 回答精准地道',
    'feat.mic': 'Whisper 发音纠错',
    'feat.micDesc': '高准确率语音转写与声调检测，逐字辅导纯正发音',
    'feat.course': 'AI 课程自动生成',
    'feat.courseDesc': '根据学习目标自动设计定制化讲义与专项例句练习',
    'feat.task': '科学任务与打卡',
    'feat.taskDesc': '通过每日目标与打卡机制建立持久的复习习惯',
    'feat.audio': '标准语音示范跟读',
    'feat.audioDesc': '提供清晰示范读音，支持录音对比与评测反馈',
  },
  vi: {
    'nav.learn': 'Học tập',
    'nav.scenes': 'Tình huống',
    'nav.profile': 'Cá nhân',
    'nav.settings': 'Cài đặt',
    'nav.knowledge': 'Kiến thức',
    'nav.daily': 'Nhiệm vụ',
    'nav.course': 'AI Khóa học',
    'nav.japanese': '🇯🇵 Tiếng Nhật',
    'nav.vocabulary': 'Từ vựng',
    'nav.stats': 'Thống kê',
    'nav.logout': 'Đăng xuất',
    'nav.login': 'Đăng nhập',
    'nav.try': 'Dùng thử miễn phí',
    'nav.account': 'Tài khoản',
    'home.badge': 'Hệ thống luyện nói AI đa ngôn ngữ',
    'home.title': 'Thành thạo đa ngôn ngữ<br />một cách tự nhiên như hội thoại',
    'home.subtitle': 'Dựa trên mô hình ngôn ngữ lớn và đánh giá giọng nói Whisper, hỗ trợ 24/7 với sửa lỗi phát âm, phân tích ngữ pháp và hướng dẫn 4 ngôn ngữ',
    'home.start': 'Bắt đầu miễn phí',
    'home.browse': 'Duyệt tình huống',
    'home.metric.scenes': '6+',
    'home.metric.scenesLabel': 'Tình huống thực tế',
    'home.metric.ai': '24/7',
    'home.metric.aiLabel': 'AI phản hồi thông minh',
    'home.metric.langs': '4 NN',
    'home.metric.langsLabel': 'Việt·Nhật·Anh·Trung',
    'home.features.title': 'Hệ thống hướng dẫn AI toàn diện',
    'home.features.subtitle': 'Phá vỡ cách học vẹt truyền thống, xây dựng cảm giác ngôn ngữ tự nhiên qua tương tác',
    'home.learning.title': 'Lộ trình học tập hệ thống',
    'home.learning.subtitle': 'Từ bảng chữ cái đến hội thoại, tiến bộ từng bước',
    'home.learning.ja': '🇯🇵 Trung tâm Tiếng Nhật',
    'home.learning.jaDesc': '50 âm · JLPT · Chia động từ · Trò chơi kana',
    'home.learning.alphabet': 'Bảng chữ cái & Phát âm',
    'home.learning.alphabetDesc': 'Làm quen bảng chữ cái, kana và thanh điệu',
    'home.learning.grammar': 'Ngữ pháp cốt lõi',
    'home.learning.grammarDesc': 'Mẫu câu, thì và cấu trúc thông dụng',
    'home.learning.flashcards': 'Thẻ từ vựng',
    'home.learning.flashcardsDesc': 'Ghi nhớ hiệu quả với lặp lại ngắt quãng',
    'home.cta.title': 'Bắt đầu hành trình học đa ngôn ngữ',
    'home.cta.desc': 'Không yêu cầu, đăng ký để nhận hạn mức AI hội thoại miễn phí mỗi ngày',
    'home.cta.btn': 'Bắt đầu miễn phí',
    'home.footer': '© 2026 XinChao AI Language Platform. All rights reserved.',
    'scenes.title': 'Luyện tập tình huống',
    'scenes.subtitle': 'Chọn tình huống bạn quan tâm, trải nghiệm hướng dẫn 4 ngôn ngữ và sửa lỗi phát âm',
    'login.desc': 'Đăng nhập để bắt đầu hành trình học đa ngôn ngữ',
    'feat.aiChat': 'Hội thoại AI thời gian thực',
    'feat.aiChatDesc': 'Phản hồi streaming mili-giây, mô phỏng hội thoại tự nhiên',
    'feat.kb': 'Tăng cường thư viện kiến thức',
    'feat.kbDesc': 'Tích hợp giáo trình và từ vựng tần suất cao, đảm bảo AI trả lời chính xác',
    'feat.mic': 'Sửa lỗi phát âm Whisper',
    'feat.micDesc': 'Chuyển giọng nói chính xác và phát hiện thanh điệu, hướng dẫn phát âm chuẩn',
    'feat.course': 'Tạo khóa học AI tự động',
    'feat.courseDesc': 'Tự động thiết kế bài giảng và bài tập theo mục tiêu học',
    'feat.task': 'Nhiệm vụ và điểm danh',
    'feat.taskDesc': 'Thiết lập thói quen ôn tập bền vững qua mục tiêu hàng ngày',
    'feat.audio': 'Đọc mẫu giọng chuẩn',
    'feat.audioDesc': 'Cung cấp mẫu phát âm rõ ràng, hỗ trợ ghi âm so sánh và đánh giá',
  },
  ja: {
    'nav.learn': '学習',
    'nav.scenes': '場面会話',
    'nav.profile': 'プロフィール',
    'nav.settings': '設定',
    'nav.knowledge': 'ナレッジ',
    'nav.daily': 'デイリー',
    'nav.course': 'AI コース',
    'nav.japanese': '🇯🇵 日本語',
    'nav.vocabulary': '単語帳',
    'nav.stats': '学習記録',
    'nav.logout': 'ログアウト',
    'nav.login': 'ログイン',
    'nav.try': '無料で始める',
    'nav.account': 'アカウント',
    'home.badge': 'AI 駆動 多言語トレーニングシステム',
    'home.title': '会話のように自然と<br />多言語をマスター',
    'home.subtitle': '大規模言語モデルと Whisper 音声評価により、24 時間体制で発音纠错・文法解析・4 言語対応辅导を提供',
    'home.start': '無料で始める',
    'home.browse': '場面を閲覧',
    'home.metric.scenes': '6+',
    'home.metric.scenesLabel': '実践場面',
    'home.metric.ai': '24/7',
    'home.metric.aiLabel': 'AI リアルタイム応答',
    'home.metric.langs': '4 言語',
    'home.metric.langsLabel': '越・日・英・中',
    'home.features.title': '全方位 AI 辅导システム',
    'home.features.subtitle': '従来の暗記を打破、対話の中で自然な語感を築く',
    'home.learning.title': 'システム学習パス',
    'home.learning.subtitle': '字母から会話まで、段階的に習得',
    'home.learning.ja': '🇯🇵 日本語学習センター',
    'home.learning.jaDesc': '五十音 · JLPT · 動詞活用 · 仮名マッチ',
    'home.learning.alphabet': '字母と発音',
    'home.learning.alphabetDesc': '字母・仮名・声調の入門',
    'home.learning.grammar': '核心文法',
    'home.learning.grammarDesc': '頻出文型・時制・常用構造',
    'home.learning.flashcards': '単語カード',
    'home.learning.flashcardsDesc': '間隔反復で効率的に語彙を蓄積',
    'home.cta.title': '多言語学習の旅を始めよう',
    'home.cta.desc': '登録だけで毎日無料の AI 会話体験枠を利用可能',
    'home.cta.btn': '今すぐ無料で始める',
    'home.footer': '© 2026 XinChao AI Language Platform. All rights reserved.',
    'scenes.title': '場面会話練習',
    'scenes.subtitle': '興味のある場面を選び、AI 講師による4言語対応辅导と発音纠错を体験',
    'login.desc': 'ログインして多言語学習の旅を始めよう',
    'feat.aiChat': 'AI リアルタイム会話',
    'feat.aiChatDesc': 'ミリ秒級のストリーミング応答、自然な対話環境を再現',
    'feat.kb': '専門ナレッジ強化',
    'feat.kbDesc': '厳密な教材と頻出語彙を統合、AI の回答を正確に',
    'feat.mic': 'Whisper 発音纠错',
    'feat.micDesc': '高精度音声転写と声調検出、一字一句正確な発音を辅导',
    'feat.course': 'AI コース自動生成',
    'feat.courseDesc': '学習目標に合わせてカスタム讲义と例文練習を自動設計',
    'feat.task': 'タスクとチェックイン',
    'feat.taskDesc': '毎日の目標とチェックインで持続的な復習習慣を構築',
    'feat.audio': '標準音声デモ',
    'feat.audioDesc': '明確な発音デモを提供、録音比較と評価フィードバック対応',
  },
  en: {
    'nav.learn': 'Learn',
    'nav.scenes': 'Scenes',
    'nav.profile': 'Profile',
    'nav.settings': 'Settings',
    'nav.knowledge': 'Knowledge',
    'nav.daily': 'Daily',
    'nav.course': 'AI Course',
    'nav.japanese': '🇯🇵 Japanese',
    'nav.vocabulary': 'Vocabulary',
    'nav.stats': 'Stats',
    'nav.logout': 'Logout',
    'nav.login': 'Login',
    'nav.try': 'Try for free',
    'nav.account': 'Account',
    'home.badge': 'AI-Powered Multilingual Training',
    'home.title': 'Master multiple languages<br />as naturally as conversation',
    'home.subtitle': 'Powered by LLMs and Whisper speech evaluation — 24/7 instant pronunciation correction, grammar analysis, and 4-language tutoring',
    'home.start': 'Start for free',
    'home.browse': 'Browse scenes',
    'home.metric.scenes': '6+',
    'home.metric.scenesLabel': 'Practical scenes',
    'home.metric.ai': '24/7',
    'home.metric.aiLabel': 'AI real-time response',
    'home.metric.langs': '4 Lang',
    'home.metric.langsLabel': 'VI · JA · EN · ZH',
    'home.features.title': 'Comprehensive AI Tutoring System',
    'home.features.subtitle': 'Break free from rote memorization — build natural language sense through interaction',
    'home.learning.title': 'Structured Learning Path',
    'home.learning.subtitle': 'From alphabet to conversation, master each language step by step',
    'home.learning.ja': '🇯🇵 Japanese Learning Hub',
    'home.learning.jaDesc': 'Kana · JLPT · Verb conjugation · Kana match game',
    'home.learning.alphabet': 'Alphabet & Sounds',
    'home.learning.alphabetDesc': 'Letters, kana, and tone system basics',
    'home.learning.grammar': 'Core Grammar',
    'home.learning.grammarDesc': 'High-frequency patterns, tenses, and structures',
    'home.learning.flashcards': 'Flashcards',
    'home.learning.flashcardsDesc': 'Build vocabulary efficiently with spaced repetition',
    'home.cta.title': 'Start your multilingual learning journey',
    'home.cta.desc': 'No barriers — register to get daily free AI conversation credits',
    'home.cta.btn': 'Start for free',
    'home.footer': '© 2026 XinChao AI Language Platform. All rights reserved.',
    'scenes.title': 'Scene Practice',
    'scenes.subtitle': 'Pick a scenario you like and experience 4-language AI tutoring with pronunciation feedback',
    'login.desc': 'Log in to start your multilingual learning journey',
    'feat.aiChat': 'AI Real-time Conversation',
    'feat.aiChatDesc': 'Millisecond streaming responses that simulate natural dialogue',
    'feat.kb': 'Knowledge Base Enhancement',
    'feat.kbDesc': 'Integrated textbooks and high-frequency vocabulary for accurate AI answers',
    'feat.mic': 'Whisper Pronunciation Fix',
    'feat.micDesc': 'High-accuracy speech-to-text and tone detection for precise coaching',
    'feat.course': 'AI Auto Course Gen',
    'feat.courseDesc': 'Automatically designs custom lessons and example exercises by goal',
    'feat.task': 'Tasks & Check-ins',
    'feat.taskDesc': 'Build lasting review habits through daily goals and streaks',
    'feat.audio': 'Standard Pronunciation Demo',
    'feat.audioDesc': 'Clear pronunciation demos with recording comparison and scoring',
  },
}

// ─── Public API ──────────────────────────────────────────────────────────────

let currentLang: UILang = storedLang()
const _uiLangRef = ref<UILang>(currentLang)

// Listen for cross-tab / cross-component language changes
window.addEventListener('ui-lang-change', (e: Event) => {
  const ce = e as CustomEvent<UILang>
  if (ce.detail) {
    currentLang = ce.detail
    _uiLangRef.value = ce.detail
  }
})

/** Reactive current UI language. */
export const uiLang = readonly(_uiLangRef)

/**
 * Vue composable: returns a reactive `lang` ref and a reactive `t(key)` function.
 * Use in <script setup>: const { t } = useUI()
 */
export function useUI() {
  return {
    lang: uiLang,
    t: (key: string) => t(key),
  }
}

/** Get the current UI language code. */
export function getUILang(): UILang {
  return currentLang
}

/**
 * Translate a key into the current UI language.
 * Falls back to Chinese (zh) if the key is missing in the current language.
 * Supports dot-notation keys: t('home.title')
 */
export function t(key: string): string {
  return D[currentLang]?.[key] ?? D.zh[key] ?? key
}

/** Translate using an explicit language (ignores currentLang). */
export function tLang(lang: UILang, key: string): string {
  return D[lang]?.[key] ?? D.zh[key] ?? key
}
