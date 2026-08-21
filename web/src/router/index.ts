import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'Home',
      component: () => import('@/views/Home.vue'),
    },
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/Login.vue'),
    },
    {
      path: '/scenes',
      name: 'Scenes',
      component: () => import('@/views/Scenes.vue'),
    },
    {
      path: '/scenes/:key',
      name: 'SceneDetail',
      component: () => import('@/views/SceneDetail.vue'),
    },
    {
      path: '/chat/:id',
      name: 'Chat',
      component: () => import('@/views/Chat.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/vocabulary',
      name: 'Vocabulary',
      component: () => import('@/views/Vocabulary.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/stats',
      name: 'Stats',
      component: () => import('@/views/Stats.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/membership',
      name: 'Membership',
      component: () => import('@/views/Membership.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/profile',
      name: 'Profile',
      component: () => import('@/views/Profile.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/settings',
      name: 'Settings',
      component: () => import('@/views/Settings.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/knowledge',
      name: 'Knowledge',
      component: () => import('@/views/Knowledge.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/daily-tasks',
      name: 'DailyTasks',
      component: () => import('@/views/DailyTasks.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/course',
      name: 'Course',
      component: () => import('@/views/Course.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/learn',
      name: 'Learn',
      component: () => import('@/views/Learn.vue'),
    },
    {
      path: '/learn/alphabet',
      name: 'Alphabet',
      component: () => import('@/views/Alphabet.vue'),
    },
    {
      path: '/learn/grammar',
      name: 'Grammar',
      component: () => import('@/views/Grammar.vue'),
    },
    {
      path: '/learn/grammar/:id',
      name: 'GrammarDetail',
      component: () => import('@/views/GrammarDetail.vue'),
    },
    {
      path: '/learn/grammar/review',
      name: 'GrammarReview',
      component: () => import('@/views/GrammarReview.vue'),
    },
    {
      path: '/learn/listening',
      name: 'ListeningExercise',
      component: () => import('@/views/ListeningExercise.vue'),
    },
    {
      path: '/learn/flashcards',
      name: 'Flashcards',
      component: () => import('@/views/Flashcards.vue'),
    },
    {
      path: '/learn/flashcards/review',
      name: 'FlashcardReview',
      component: () => import('@/views/FlashcardReview.vue'),
    },
    {
      path: '/learn/japanese',
      name: 'Japanese',
      component: () => import('@/views/Japanese.vue'),
    },
    {
      path: '/learn/flashcards/quiz',
      name: 'VocabularyQuiz',
      component: () => import('@/views/VocabularyQuiz.vue'),
    },
    {
      path: '/learn/flashcards/study',
      name: 'FlashcardStudy',
      component: () => import('@/views/FlashcardStudy.vue'),
    },
    {
      path: '/learn/kana-match',
      name: 'KanaMatch',
      component: () => import('@/views/KanaMatch.vue'),
    },
    {
      path: '/learn/verb-conjugation',
      name: 'VerbConjugation',
      component: () => import('@/views/VerbConjugation.vue'),
    },
    {
      path: '/learn/mock-exam',
      name: 'MockExamLanding',
      component: () => import('@/views/MockExamLanding.vue'),
    },
    {
      path: '/learn/mock-exam/take',
      name: 'MockExam',
      component: () => import('@/views/MockExam.vue'),
    },
    {
      path: '/learn/mock-exam/result',
      name: 'MockExamResult',
      component: () => import('@/views/MockExamResult.vue'),
    },
    {
      path: '/social',
      name: 'Social',
      component: () => import('@/views/Social.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/weekly-challenges',
      name: 'WeeklyChallenges',
      component: () => import('@/views/WeeklyChallenges.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/share-card',
      name: 'ShareCard',
      component: () => import('@/views/ShareCard.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'NotFound',
      component: () => import('@/views/NotFound.vue'),
    },
  ],
})

router.beforeEach((to) => {
  const token = localStorage.getItem('token')
  if (to.meta.requiresAuth && !token) {
    return { name: 'Login', query: { redirect: to.fullPath } }
  }
})

export default router