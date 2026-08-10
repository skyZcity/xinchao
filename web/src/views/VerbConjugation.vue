<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { playAudio } from '@/utils/audio'

const router = useRouter()
const activeGroup = ref('godan')

const groups = [
  { key: 'godan', label: '五段动词' },
  { key: 'ichidan', label: '一段动词' },
  { key: 'irregular', label: '不规则动词' },
]

interface ConjForm {
  name: string
  rule: string
  examples: { dict: string; form: string; meaning: string }[]
  usage: string
  jlpt: string
}

const conjugations: Record<string, ConjForm[]> = {
  godan: [
    {
      name: 'ます形',
      rule: '词尾う段 → い段 + ます',
      examples: [
        { dict: '書く', form: '書きます', meaning: '写' },
        { dict: '話す', form: '話します', meaning: '说' },
        { dict: '待つ', form: '待ちます', meaning: '等' },
        { dict: '飲む', form: '飲みます', meaning: '喝' },
      ],
      usage: '礼貌体，用于正式场合和对长辈说话',
      jlpt: 'N5',
    },
    {
      name: 'て形',
      rule: 'く→いて / ぐ→いで / うつる→って / ぬぶむ→んで / す→して',
      examples: [
        { dict: '書く', form: '書いて', meaning: '写(连接/请求)' },
        { dict: '泳ぐ', form: '泳いで', meaning: '游泳' },
        { dict: '待つ', form: '待って', meaning: '等' },
        { dict: '話す', form: '話して', meaning: '说' },
      ],
      usage: '连接动作、请求、进行时、允许/禁止等',
      jlpt: 'N5',
    },
    {
      name: 'た形',
      rule: '与て形完全相同（て→た，で→だ）',
      examples: [
        { dict: '書く', form: '書いた', meaning: '写了' },
        { dict: '泳ぐ', form: '泳いだ', meaning: '游了' },
        { dict: '待つ', form: '待った', meaning: '等了' },
        { dict: '話す', form: '話した', meaning: '说了' },
      ],
      usage: '过去时、经历(~たことがある)、建议(~たほうがいい)',
      jlpt: 'N5',
    },
    {
      name: 'ない形',
      rule: '词尾う段 → あ段 + ない',
      examples: [
        { dict: '書く', form: '書かない', meaning: '不写' },
        { dict: '話す', form: '話さない', meaning: '不说' },
        { dict: '待つ', form: '待たない', meaning: '不等' },
        { dict: '飲む', form: '飲まない', meaning: '不喝' },
      ],
      usage: '否定形，用于否定句和ないでください等',
      jlpt: 'N5',
    },
    {
      name: '可能形',
      rule: '词尾う段 → え段 + る',
      examples: [
        { dict: '書く', form: '書ける', meaning: '能写' },
        { dict: '話す', form: '話せる', meaning: '能说' },
        { dict: '飲む', form: '飲める', meaning: '能喝' },
        { dict: '買う', form: '買える', meaning: '能买' },
      ],
      usage: '表示能力"能/会"，宾语用が标记',
      jlpt: 'N4',
    },
    {
      name: '被动形',
      rule: '词尾う段 → あ段 + れる',
      examples: [
        { dict: '書く', form: '書かれる', meaning: '被写' },
        { dict: '話す', form: '話される', meaning: '被说' },
        { dict: '飲む', form: '飲まれる', meaning: '被喝' },
        { dict: '呼ぶ', form: '呼ばれる', meaning: '被叫' },
      ],
      usage: '被动语态，日语常带有"受害/困扰"的语气',
      jlpt: 'N3',
    },
    {
      name: '使役形',
      rule: '词尾う段 → あ段 + せる',
      examples: [
        { dict: '書く', form: '書かせる', meaning: '让写' },
        { dict: '話す', form: '話させる', meaning: '让说' },
        { dict: '飲む', form: '飲ませる', meaning: '让喝' },
        { dict: '行く', form: '行かせる', meaning: '让去' },
      ],
      usage: '使役"让/使...做"，常与被动结合成使役被动',
      jlpt: 'N3',
    },
    {
      name: '命令形',
      rule: '词尾う段 → え段',
      examples: [
        { dict: '書く', form: '書け', meaning: '写！(命令)' },
        { dict: '話す', form: '話せ', meaning: '说！' },
        { dict: '飲む', form: '飲め', meaning: '喝！' },
        { dict: '行く', form: '行け', meaning: '去！' },
      ],
      usage: '强烈命令，口语中用于紧急场合或体育比赛',
      jlpt: 'N3',
    },
    {
      name: '意志形',
      rule: '词尾う段 → お段',
      examples: [
        { dict: '書く', form: '書こう', meaning: '来写吧' },
        { dict: '話す', form: '話そう', meaning: '来说吧' },
        { dict: '飲む', form: '飲もう', meaning: '来喝吧' },
        { dict: '行く', form: '行こう', meaning: '来去吧' },
      ],
      usage: '表示意志或提议"一起...吧"',
      jlpt: 'N4',
    },
  ],
  ichidan: [
    {
      name: 'ます形',
      rule: '去る + ます',
      examples: [
        { dict: '食べる', form: '食べます', meaning: '吃' },
        { dict: '見る', form: '見ます', meaning: '看' },
        { dict: '寝る', form: '寝ます', meaning: '睡觉' },
        { dict: '起きる', form: '起きます', meaning: '起床' },
      ],
      usage: '礼貌体',
      jlpt: 'N5',
    },
    {
      name: 'て形 / た形',
      rule: '去る + て / た',
      examples: [
        { dict: '食べる', form: '食べて / 食べた', meaning: '吃' },
        { dict: '見る', form: '見て / 見た', meaning: '看' },
        { dict: '寝る', form: '寝て / 寝た', meaning: '睡觉' },
        { dict: '借りる', form: '借りて / 借りた', meaning: '借' },
      ],
      usage: 'て形连接/请求，た形过去时',
      jlpt: 'N5',
    },
    {
      name: 'ない形',
      rule: '去る + ない',
      examples: [
        { dict: '食べる', form: '食べない', meaning: '不吃' },
        { dict: '見る', form: '見ない', meaning: '不看' },
        { dict: '寝る', form: '寝ない', meaning: '不睡' },
        { dict: '信じる', form: '信じない', meaning: '不相信' },
      ],
      usage: '否定形',
      jlpt: 'N5',
    },
    {
      name: '可能形',
      rule: '去る + られる（口语可去ら+れる）',
      examples: [
        { dict: '食べる', form: '食べられる', meaning: '能吃' },
        { dict: '見る', form: '見られる', meaning: '能看' },
        { dict: '寝る', form: '寝られる', meaning: '能睡' },
        { dict: '来る', form: '来られる', meaning: '能来' },
      ],
      usage: '可能"能"，口语中一段动词可省略ら',
      jlpt: 'N4',
    },
    {
      name: '被动形',
      rule: '去る + られる',
      examples: [
        { dict: '食べる', form: '食べられる', meaning: '被吃' },
        { dict: '見る', form: '見られる', meaning: '被看' },
        { dict: '褒める', form: '褒められる', meaning: '被表扬' },
        { dict: '起こす', form: '起こされる', meaning: '被叫醒' },
      ],
      usage: '被动语态',
      jlpt: 'N3',
    },
    {
      name: '使役形',
      rule: '去る + させる',
      examples: [
        { dict: '食べる', form: '食べさせる', meaning: '让吃' },
        { dict: '寝る', form: '寝させる', meaning: '让睡' },
        { dict: '見る', form: '見させる', meaning: '让看' },
        { dict: 'する', form: 'させる', meaning: '让做' },
      ],
      usage: '使役"让...做"',
      jlpt: 'N3',
    },
    {
      name: '命令形',
      rule: '去る + ろ / よ',
      examples: [
        { dict: '食べる', form: '食べろ', meaning: '吃！(命令)' },
        { dict: '見る', form: '見ろ', meaning: '看！' },
        { dict: '寝る', form: '寝ろ', meaning: '睡！' },
        { dict: '出る', form: '出ろ', meaning: '出去！' },
      ],
      usage: '强烈命令',
      jlpt: 'N3',
    },
    {
      name: '意志形',
      rule: '去る + よう',
      examples: [
        { dict: '食べる', form: '食べよう', meaning: '来吃吧' },
        { dict: '見る', form: '見よう', meaning: '来看吧' },
        { dict: '寝る', form: '寝よう', meaning: '来睡吧' },
        { dict: 'する', form: 'しよう', meaning: '来做吧' },
      ],
      usage: '意志/提议',
      jlpt: 'N4',
    },
  ],
  irregular: [
    {
      name: 'する → 各种变形',
      rule: '不规则变化',
      examples: [
        { dict: 'する', form: 'します', meaning: '礼貌体' },
        { dict: 'する', form: 'して / した', meaning: 'て形/た形' },
        { dict: 'する', form: 'しない', meaning: '否定' },
        { dict: 'する', form: 'できる', meaning: '可能(能做)' },
        { dict: 'する', form: 'される', meaning: '被动' },
        { dict: 'する', form: 'させる', meaning: '使役' },
        { dict: 'する', form: 'しろ', meaning: '命令' },
        { dict: 'する', form: 'しよう', meaning: '意志' },
      ],
      usage: 'する是最常用的不规则动词，需逐个记忆',
      jlpt: 'N5',
    },
    {
      name: '来る(くる) → 各种变形',
      rule: '不规则变化',
      examples: [
        { dict: '来る', form: '来(き)ます', meaning: '礼貌体' },
        { dict: '来る', form: '来(き)て / 来(き)た', meaning: 'て形/た形' },
        { dict: '来る', form: '来(こ)ない', meaning: '否定' },
        { dict: '来る', form: '来(ら)れる', meaning: '可能/被动' },
        { dict: '来る', form: '来(こ)させる', meaning: '使役' },
        { dict: '来る', form: '来(こ)い', meaning: '命令' },
        { dict: '来る', form: '来(こ)よう', meaning: '意志' },
      ],
      usage: '来る也是不规则动词，注意各变形读音变化',
      jlpt: 'N5',
    },
  ],
}

function jlptColor(jlpt: string) {
  const map: Record<string, string> = { N5: '#10B981', N4: '#3B82F6', N3: '#F59E0B', N2: '#EF4444', N1: '#7C3AED' }
  return map[jlpt] || '#9CA3AF'
}

function play(text: string) {
  playAudio(text, 'ja').catch(() => {})
}

function goBack() {
  router.push({ path: '/learn/grammar', query: { lang: 'ja' } })
}
</script>

<template>
  <div class="conj-page">
    <div class="top-bar">
      <button class="back-btn" @click="goBack">← 返回语法</button>
      <h1 class="page-title">📖 动词变形速查表</h1>
    </div>

    <!-- Group tabs -->
    <div class="group-tabs">
      <button
        v-for="g in groups"
        :key="g.key"
        class="group-tab"
        :class="{ active: activeGroup === g.key }"
        @click="activeGroup = g.key"
      >
        {{ g.label }}
      </button>
    </div>

    <!-- Conjugation cards -->
    <transition name="content-fade" mode="out-in">
      <div :key="activeGroup" class="conj-list">
        <div
          v-for="conj in conjugations[activeGroup]"
          :key="conj.name"
          class="conj-card"
        >
        <div class="conj-header">
          <h3 class="conj-name">{{ conj.name }}</h3>
          <span class="jlpt-tag" :style="{ background: jlptColor(conj.jlpt) + '18', color: jlptColor(conj.jlpt) }">
            {{ conj.jlpt }}
          </span>
        </div>
        <div class="conj-rule">
          <span class="rule-label">变形规则：</span>
          <code class="rule-text">{{ conj.rule }}</code>
        </div>
        <div class="conj-usage">
          <span class="usage-label">💡 用法：</span>
          <span class="usage-text">{{ conj.usage }}</span>
        </div>
        <div class="conj-examples">
          <div
            v-for="ex in conj.examples"
            :key="ex.dict"
            class="ex-row"
            @click="play(ex.form)"
          >
            <span class="ex-dict">{{ ex.dict }}</span>
            <span class="ex-arrow">→</span>
            <span class="ex-form">{{ ex.form }}</span>
            <span class="ex-meaning">{{ ex.meaning }}</span>
            <span class="ex-play">🔊</span>
          </div>
        </div>
      </div>
    </div>
    </transition>
  </div>
</template>

<style scoped>
.conj-page {
  max-width: 760px;
  margin: 0 auto;
  padding: 24px 16px 60px;
  min-height: 100vh;
}

.top-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 24px;
}

.back-btn {
  background: none;
  border: none;
  color: var(--color-primary);
  font-size: 14px;
  cursor: pointer;
  font-weight: 600;
}

.page-title {
  flex: 1;
  font-size: 20px;
  font-weight: 800;
  color: var(--color-text);
  margin: 0;
  text-align: center;
}

/* Group tabs */
.group-tabs {
  display: flex;
  gap: 8px;
  justify-content: center;
  margin-bottom: 28px;
}

.group-tab {
  padding: 8px 20px;
  border: 2px solid var(--color-border);
  border-radius: 9999px;
  background: #fff;
  cursor: pointer;
  font-size: 14px;
  font-weight: 600;
  color: #475569;
  transition: all 0.2s;
}

.group-tab.active {
  border-color: var(--color-primary);
  background: rgba(16, 185, 129, 0.08);
  color: var(--color-primary);
}

/* Conjugation list */
.conj-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.conj-card {
  padding: 20px 22px;
  background: #fff;
  border-radius: 18px;
  border: 1px solid var(--color-border);
  transition: all 0.2s;
  animation: cardEntrance 0.35s ease both;
}
.conj-card:nth-child(1)  { animation-delay: 0ms; }
.conj-card:nth-child(2)  { animation-delay: 50ms; }
.conj-card:nth-child(3)  { animation-delay: 100ms; }
.conj-card:nth-child(4)  { animation-delay: 150ms; }
.conj-card:nth-child(5)  { animation-delay: 200ms; }
.conj-card:nth-child(6)  { animation-delay: 250ms; }
.conj-card:nth-child(7)  { animation-delay: 300ms; }
.conj-card:nth-child(8)  { animation-delay: 350ms; }

@keyframes cardEntrance {
  from { opacity: 0; transform: translateY(8px); }
  to   { opacity: 1; transform: translateY(0); }
}

.conj-card:hover {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.06);
}

.conj-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.conj-name {
  font-size: 17px;
  font-weight: 800;
  color: var(--color-text);
  margin: 0;
}

.jlpt-tag {
  font-size: 11px;
  font-weight: 800;
  padding: 3px 10px;
  border-radius: 6px;
}

.conj-rule {
  padding: 8px 12px;
  background: rgba(109, 92, 231, 0.06);
  border-radius: 10px;
  border-left: 3px solid #6D5CE7;
  margin-bottom: 8px;
  font-size: 13px;
  line-height: 1.6;
}

.rule-label {
  color: #6D5CE7;
  font-weight: 600;
}

.rule-text {
  color: #553C9A;
  font-family: monospace;
  font-size: 13px;
  background: none;
  padding: 0;
}

.conj-usage {
  font-size: 13px;
  color: var(--color-text-secondary);
  margin-bottom: 12px;
  line-height: 1.5;
}

.usage-label {
  font-weight: 600;
  color: #F59E0B;
}

/* Examples */
.conj-examples {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.ex-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
  font-size: 14px;
}

.ex-row:hover {
  background: #F9FAFB;
}

.ex-dict {
  font-size: 15px;
  font-weight: 700;
  color: var(--color-text);
  min-width: 50px;
}

.ex-arrow {
  color: var(--color-primary);
  font-weight: 700;
  font-size: 14px;
}

.ex-form {
  font-size: 15px;
  font-weight: 700;
  color: #6D5CE7;
  min-width: 80px;
}

.ex-meaning {
  font-size: 13px;
  color: var(--color-text-secondary);
  flex: 1;
}

.ex-play {
  font-size: 14px;
  opacity: 0.4;
  transition: opacity 0.2s;
}

.ex-row:hover .ex-play {
  opacity: 1;
}

@media (max-width: 768px) {
  .conj-page {
    padding: 16px 12px 40px;
  }
  .conj-card {
    padding: 16px;
  }
}
</style>
