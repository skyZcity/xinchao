import { useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { loginByEmail, loginByGoogle, loginByUsername, registerByUsername } from '@/api/auth'
import { getProfile } from '@/api/user'

export function useAuth() {
  const router = useRouter()
  const userStore = useUserStore()

  function onLoginSuccess(res: any) {
    userStore.setToken(res.data.token)
    userStore.setUserInfo(res.data.user)
    const redirect = (router.currentRoute.value.query.redirect as string) || '/scenes'
    router.push(redirect)
  }

  async function emailLogin(email: string, code: string) {
    const res = await loginByEmail(email, code)
    onLoginSuccess(res)
  }

  async function usernameLogin(username: string, password: string) {
    const res = await loginByUsername(username, password)
    onLoginSuccess(res)
  }

  async function register(username: string, password: string) {
    const res = await registerByUsername(username, password)
    onLoginSuccess(res)
  }

  async function googleLogin(idToken: string) {
    const res = await loginByGoogle(idToken)
    onLoginSuccess(res)
  }

  async function fetchProfile() {
    const res = await getProfile()
    userStore.setUserInfo(res.data)
  }

  function logout() {
    userStore.logout()
    router.push('/')
  }

  return { emailLogin, usernameLogin, register, googleLogin, fetchProfile, logout }
}
