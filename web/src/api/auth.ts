import api from './index'

export interface LoginResponse {
  token: string
  user: {
    id: number
    email: string
    nickname: string
    avatar: string
  }
}

export function sendVerifyCode(email: string) {
  return api.post<{ code: number; data: { message: string } }>('/auth/verify', { email })
}

export function loginByEmail(email: string, code: string) {
  return api.post<LoginResponse>('/auth/login', { email, code })
}

export function loginByUsername(username: string, password: string) {
  return api.post<LoginResponse>('/auth/username-login', { username, password })
}

export function registerByUsername(username: string, password: string) {
  return api.post<LoginResponse>('/auth/register', { username, password })
}

export function loginByGoogle(idToken: string) {
  return api.post<LoginResponse>('/auth/google', { id_token: idToken })
}
