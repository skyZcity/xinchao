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

export function searchUser(username: string): Promise<{ id: number; username: string; nickname: string }> {
  return api.get<any, { code: number; data: { id: number; username: string; nickname: string } }>('/user/search', { params: { username } }).then(r => r.data)
}