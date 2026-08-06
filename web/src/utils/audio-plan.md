你这段代码里，英文发音难听的主要问题不是 `SpeechSynthesis` 本身，而是这一段逻辑：

```ts
const match = voices.find((v) => v.lang === code)

```

它会直接拿到**浏览器返回的第一个** `en-US` **Voice**。如果第一个刚好是那个机械感很强的男性声音，你每次都会固定用它。

Web Speech API 本身只有 `name / lang / localService / voiceURI / default` 等信息，**没有“男声/女声”字段，也没有“音质评分”字段**，所以最好自己做“Voice 选择 + 优先级 + 用户设置”。([MDN Web Docs](https://developer.mozilla.org/en-US/docs/Web/API/SpeechSynthesisVoice?utm_source=chatgpt.com "SpeechSynthesisVoice - Web APIs | MDN"))

## 先做一个测试

你在 Chrome 控制台执行：

```js
speechSynthesis.getVoices().map(v => ({
  name: v.name,
  lang: v.lang,
  local: v.localService,
  default: v.default,
  uri: v.voiceURI
}))

```

看看 `en-US` 有哪些声音。

Chrome/系统实际提供哪些 Voice 取决于操作系统和浏览器，`getVoices()` 返回的就是当前设备可用列表。([MDN Web Docs](https://developer.mozilla.org/en-US/docs/Web/API/SpeechSynthesis/getVoices?utm_source=chatgpt.com "SpeechSynthesis: getVoices() method - Web APIs | MDN"))

你现在代码最值得改成下面这种结构。

---

# 1. 不要再使用“第一个 en-US”

把：

```ts
function selectVoice(lang: string): SpeechSynthesisVoice | null {
  const langCodes = LANG_MAP[lang] || [lang]

  for (const code of langCodes) {
    const match = voices.find((v) => v.lang === code)
    if (match) return match
  }

  for (const code of langCodes) {
    const prefix = code.split('-')[0]
    const match = voices.find((v) => v.lang.startsWith(prefix))
    if (match) return match
  }

  return null
}

```

改成：

```ts
/**
 * Voice preference.
 *
 * 注意：
 * SpeechSynthesisVoice 没有 gender / quality 字段，
 * 所以只能根据 voice.name 做偏好排序。
 */
const VOICE_PREFERENCES: Record<string, string[]> = {
  en: [
    // Chrome / Google Voice
    'Google US English',

    // macOS 常见高质量 Voice
    'Ava',
    'Samantha',
    'Allison',
    'Serena',

    // Windows 上可能出现
    'Microsoft Aria',
    'Microsoft Jenny',
    'Microsoft Zira',
  ],

  vi: [
    'Google Tiếng Việt',
  ],

  ja: [
    'Google 日本語',
    'Kyoko',
  ],
}

function selectVoice(lang: string): SpeechSynthesisVoice | null {
  const langCodes = LANG_MAP[lang] || [lang]

  const candidates = voices.filter((voice) => {
    return langCodes.some((code) => {
      const prefix = code.split('-')[0]
      return (
        voice.lang === code ||
        voice.lang.toLowerCase().startsWith(prefix.toLowerCase())
      )
    })
  })

  if (!candidates.length) {
    return null
  }

  // ① 用户手动设置最高优先级
  const savedVoice = localStorage.getItem(`tts_voice_${lang}`)

  if (savedVoice) {
    const match = candidates.find(
      (v) => v.name === savedVoice
    )

    if (match) {
      return match
    }
  }

  // ② 根据推荐 Voice 名称排序
  const preferences = VOICE_PREFERENCES[lang] || []

  for (const preferred of preferences) {
    const match = candidates.find((voice) =>
      voice.name
        .toLowerCase()
        .includes(preferred.toLowerCase())
    )

    if (match) {
      return match
    }
  }

  // ③ Natural / Premium / Enhanced 类型优先
  const highQuality = candidates.find((voice) =>
    /natural|premium|enhanced/i.test(voice.name)
  )

  if (highQuality) {
    return highQuality
  }

  // ④ en-US 优先
  const usVoice = candidates.find(
    (voice) => voice.lang.toLowerCase() === 'en-us'
  )

  if (usVoice) {
    return usVoice
  }

  // ⑤ 最终 fallback
  return candidates[0]
}

```

这里最重要的是：

```ts
localStorage.getItem(`tts_voice_${lang}`)

```

以后让用户自己选声音，而不是由浏览器随机决定。

---

# 2. 设置页面一定要增加 Voice 选择

你现在已经有：

```ts
getVoiceNames(lang)

```

建议升级成：

```ts
export interface TTSVoiceInfo {
  name: string
  lang: string
  local: boolean
  default: boolean
}

export function getVoicesFor(
  lang: string
): TTSVoiceInfo[] {
  const langCodes = LANG_MAP[lang] || [lang]

  return voices
    .filter((voice) => {
      return langCodes.some((code) => {
        const prefix = code.split('-')[0]

        return voice.lang
          .toLowerCase()
          .startsWith(prefix.toLowerCase())
      })
    })
    .map((voice) => ({
      name: voice.name,
      lang: voice.lang,
      local: voice.localService,
      default: voice.default,
    }))
}

```

设置的时候：

```ts
export function setPreferredVoice(
  lang: string,
  voiceName: string
) {
  localStorage.setItem(
    `tts_voice_${lang}`,
    voiceName
  )
}

```

例如：

```ts
setPreferredVoice(
  'en',
  'Google US English'
)

```

之后：

```ts
utter.voice = selectVoice('en')

```

就会固定使用它。

这也是 Web Speech API 官方推荐的基本思路：从 `getVoices()` 返回结果中找到指定 `SpeechSynthesisVoice`，然后赋给 `utterance.voice`。([MDN Web Docs](https://developer.mozilla.org/en-US/docs/Web/API/SpeechSynthesisUtterance/voice?utm_source=chatgpt.com "SpeechSynthesisUtterance: voice property - Web APIs | MDN"))

---

# 3. 你的 `rate = 0.8` 也会让声音变难听

这一点很容易被忽略。

你目前：

```ts
const savedRate =
  parseFloat(
    localStorage.getItem('tts_rate') || '0.8'
  )

```

然后：

```ts
utter.rate = 0.8

```

很多系统 Voice 在：

```text
1.0

```

最自然。

降到：

```text
0.8

```

以后不是 AI 重新“慢慢说”，而更像语音合成器改变发声节奏，所以有些声音会变得：

> 拖沓  
> 机械  
> 男低音感明显  
> 单词音节不自然

英语学习我更推荐：

```ts
utter.rate = 0.92

```

或者：

```ts
utter.rate = 0.95

```

修改默认：

```ts
const savedRate =
  parseFloat(
    localStorage.getItem('tts_rate') || '0.92'
  )

```

我会使用：

```text
单词：0.90
句子：0.95
文章：1.00

```

甚至可以自动处理：

```ts
function getNaturalRate(
  text: string,
  lang: string,
  savedRate?: number
) {
  if (savedRate) return savedRate

  if (lang === 'en') {
    const words = text.trim().split(/\s+/)

    if (words.length === 1) {
      return 0.90
    }

    if (words.length <= 8) {
      return 0.95
    }

    return 1.0
  }

  return 0.95
}

```

---

# 4. pitch 不要乱调

你现在：

```ts
utter.pitch = 1.0

```

这个是正确的。

不要为了让男性声音变女声写：

```ts
pitch = 1.3

```

这种声音通常会更奇怪。

保持：

```ts
utter.pitch = 1.0

```

甚至：

```ts
utter.pitch = 1
utter.volume = 1

```

就可以。

---

# 5. 我建议直接修改 `playBrowserTTS`

变成：

```ts
function playBrowserTTS(
  text: string,
  lang: string,
  rate?: number
): Promise<void> {
  return new Promise((resolve, reject) => {
    if (!('speechSynthesis' in window)) {
      reject(
        new Error(
          'SpeechSynthesis not supported'
        )
      )
      return
    }

    stopAll()

    const utter =
      new SpeechSynthesisUtterance(text)

    const langCodes =
      LANG_MAP[lang] || [lang]

    utter.lang = langCodes[0]

    // English 使用更自然的速度
    if (rate !== undefined) {
      utter.rate = rate
    } else if (lang === 'en') {
      const wordCount =
        text.trim().split(/\s+/).length

      utter.rate =
        wordCount === 1
          ? 0.90
          : wordCount <= 8
            ? 0.95
            : 1.0
    } else {
      utter.rate = 0.95
    }

    utter.pitch = 1.0
    utter.volume = 1.0

    const voice =
      selectVoice(lang)

    if (voice) {
      utter.voice = voice

      console.debug('[TTS]', {
        voice: voice.name,
        lang: voice.lang,
        local: voice.localService,
        rate: utter.rate,
      })
    }

    utter.onend = () => {
      resolve()
    }

    utter.onerror = (e) => {
      if (e.error === 'canceled') {
        resolve()
        return
      }

      reject(
        new Error(
          `speech error: ${e.error}`
        )
      )
    }

    speechSynthesis.speak(utter)
  })
}

```

这样你打开 DevTools 就能看到：

```text
[TTS]
voice: Google US English
lang: en-US
local: false
rate: 0.9

```

至少以后很容易定位“到底是哪个声音在说话”。

---

# 6. 不要强制优先 local voice

你代码里的注释：

```ts
/** Find the best voice for a language.
 * Prefer local/native voices.
 */

```

我建议直接删掉：

> `Prefer local/native voices`

因为：

```ts
voice.localService === true

```

仅仅代表**本地语音服务**，并不代表：

> 更自然  
> 更好听  
> 更高质量

MDN 对这个字段的定义只是区分本地服务与远程语音服务。远程 Voice 反而可能拥有更好的合成质量。([MDN Web Docs](https://developer.mozilla.org/en-US/docs/Web/API/SpeechSynthesisVoice/localService?utm_source=chatgpt.com "SpeechSynthesisVoice: localService property - Web APIs | MDN"))

所以不要这样：

```ts
voices.sort((a, b) =>
  Number(b.localService) -
  Number(a.localService)
)

```

没有必要。

---

# 7. 如果真的追求“自然”，Server TTS 应该才是默认

你的架构：

```text
local
↓
SpeechSynthesis

server
↓
OpenAI TTS

```

但现在默认：

```ts
const mode =
  localStorage.getItem('tts_mode')
  || 'local'

```

所以用户第一次使用：

```text
一定是 Browser SpeechSynthesis

```

如果这是一个**语言学习产品**，我反而建议：

```ts
const mode =
  (
    localStorage.getItem('tts_mode')
    as 'local' | 'server'
  ) || 'server'

```

也就是：

### 默认

```text
Server AI Voice

```

### 网络异常

```text
↓
Browser Voice

```

这样用户第一次听到的就是最好听的声音。

---

# 8. Server TTS 也建议修改

你现在前端：

```ts
body: JSON.stringify({
  text,
  language: lang
})

```

信息太少。

可以改成：

```ts
body: JSON.stringify({
  text,
  language: lang,

  voice:
    lang === 'en'
      ? 'marin'
      : undefined,

  speed:
    lang === 'en'
      ? 0.95
      : 1.0,

  style:
    lang === 'en'
      ? 'natural_language_tutor'
      : 'natural',
})

```

当前 OpenAI Speech API 支持 `gpt-4o-mini-tts`，并提供 `voice`、`instructions` 和 `speed` 等控制项；目前内置 Voice 包括 `marin`、`cedar`、`coral`、`nova` 等。([OpenAI平台](https://platform.openai.com/docs/api-reference/audio/voice-consent-list?lang=curl&utm_source=chatgpt.com "Audio | OpenAI API Reference"))

后端例如：

```ts
const speech =
  await openai.audio.speech.create({
    model: 'gpt-4o-mini-tts',

    voice: 'marin',

    input: text,

    speed: 0.95,

    instructions: `
Speak in natural American English.

Style:
- warm and friendly
- clear pronunciation
- natural rhythm
- neutral American accent
- suitable for English learners
- slightly slower than normal conversation
- do not sound robotic
- avoid exaggerated intonation
`.trim(),
  })

```

这种“慢”与：

```ts
speechSynthesis.rate = 0.8

```

不是一个级别的效果。

前者可以让模型以：

> 正常、自然但略慢的方式讲话

而不是单纯拉慢播放节奏。

---

# 9. 你的缓存 Key 也要改

你现在：

```ts
function cacheKey(
  text: string,
  lang: string
): string {
  return `${text}|${lang}`
}

```

以后如果更换：

```text
voice
speed
style

```

缓存还是会命中老声音。

这会导致一个非常典型的问题：

> 明明改成女声了，怎么播放出来还是那个男声？

因为拿到的是旧缓存。

建议：

```ts
function cacheKey(
  text: string,
  lang: string,
  voice = '',
  rate = 1
): string {
  return [
    text,
    lang,
    voice,
    rate,
  ].join('|')
}

```

例如：

```ts
const voice =
  localStorage.getItem(
    `tts_server_voice_${lang}`
  ) || 'marin'

const key = cacheKey(
  text,
  lang,
  voice,
  actualRate
)

```

---

# 10. 最终推荐架构

如果这是你的英语学习项目，我会最终做成：

```text
                 playAudio()
                     │
            ┌────────┴────────┐
            │                 │
         AI Voice         Browser Voice
         高质量              免费
            │                 │
     gpt-4o-mini-tts      SpeechSynthesis
            │                 │
       marin / cedar       用户选择 Voice
            │                 │
      speed 0.95         Google US English
            │                 │
      AI instructions       rate 0.90

```

设置页面提供：

```text
英文发音

发音引擎
● AI 自然语音
○ 浏览器语音

英语口音
● 美式英语
○ 英式英语

AI Voice
● Marin
○ Cedar
○ Coral
○ Nova

浏览器 Voice
● Google US English
○ Ava
○ Samantha
○ ...

语速
慢 ━━━━━●━━ 快
      0.95

[ ▶ 试听 Hello, how are you? ]

```

## 我最建议你先改的 4 个地方

按收益排序：

1. **取消** `voices.find(en-US)` **的第一个 Voice 策略**
2. **增加“英文 Voice 选择器”，把选择保存到** `localStorage`
3. **默认速度从** `0.8` **改成** `0.90～0.95`
4. **正式产品默认使用 Server AI TTS，Browser TTS 只做 fallback**

尤其是第 **1 条**。你现在那个难听的男性音，基本就是：

```ts
voices.find((v) => v.lang === 'en-US')

```

**刚好选中了系统返回列表里的第一个男性 Voice。**

如果让我直接改这份 TTS Engine，我会进一步把它重构成 `auto / ai / browser` **三档模式 + Voice 自动评分 + 美音/英音选择 + 单词/句子不同语速 + AI/浏览器统一缓存配置**，这样比较适合你这个语言学习场景。