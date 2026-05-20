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

export function loginByGoogle(idToken: string) {
  return api.post<LoginResponse>('/auth/google', { id_token: idToken })
}
