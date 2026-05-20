import { useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { loginByEmail, loginByGoogle } from '@/api/auth'
import { getProfile } from '@/api/user'

export function useAuth() {
  const router = useRouter()
  const userStore = useUserStore()

  async function emailLogin(email: string, code: string) {
    const res = await loginByEmail(email, code)
    userStore.setToken(res.data.token)
    userStore.setUserInfo(res.data.user)
    const redirect = (router.currentRoute.value.query.redirect as string) || '/scenes'
    router.push(redirect)
  }

  async function googleLogin(idToken: string) {
    const res = await loginByGoogle(idToken)
    userStore.setToken(res.data.token)
    userStore.setUserInfo(res.data.user)
    const redirect = (router.currentRoute.value.query.redirect as string) || '/scenes'
    router.push(redirect)
  }

  async function fetchProfile() {
    const res = await getProfile()
    userStore.setUserInfo(res.data)
  }

  function logout() {
    userStore.logout()
    router.push('/')
  }

  return { emailLogin, googleLogin, fetchProfile, logout }
}
