import api from './index'

export interface UserProfile {
  id: number
  email: string
  nickname: string
  avatar: string
}

export function getProfile() {
  return api.get<any, { code: number; data: UserProfile }>('/user/profile')
}

export function updateProfile(data: { nickname?: string; avatar?: string }) {
  return api.put<any, { code: number; data: UserProfile }>('/user/profile', data)
}