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

export function loginByEmail(email: string) {
  return api.post<any, { code: number; data: LoginResponse }>('/auth/login', { email })
}

export function loginByGoogle(idToken: string) {
  return api.post<any, { code: number; data: LoginResponse }>('/auth/google', { id_token: idToken })
}