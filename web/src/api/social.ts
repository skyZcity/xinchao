import request from './index'

// --- Types ---

export interface StreakFreeze {
  id: number
  user_id: number
  freeze_date: string
  used: boolean
  created_at: string
}

export interface WeeklyChallenge {
  id: number
  user_id: number
  challenge_type: string
  target: number
  reward: number
  week_start: string
  week_end: string
  progress: number
  completed: boolean
  claimed: boolean
  created_at: string
}

export interface FriendRequest {
  id: number
  requester_id: number
  addressee_id: number
  status: string
  created_at: string
  requester_username: string
  requester_nickname: string
}

export interface Friend {
  user_id: number
  username: string
  nickname: string
}

export interface LeaderboardEntry {
  user_id: number
  username: string
  nickname: string
  points: number
  level: number
  streak: number
  rank: number
  is_me: boolean
}

// --- API ---

export function buyFreeze(): Promise<{ points: number; level: number; freeze_date: string }> {
  return request.post('/social/freeze').then(r => r.data)
}

export function getFreezes(): Promise<{ freezes: StreakFreeze[]; unused_count: number }> {
  return request.get('/social/freezes').then(r => r.data)
}

export function createChallenge(challengeType: string, target: number, reward: number): Promise<{ status: string }> {
  return request.post('/social/weekly-challenge', { challenge_type: challengeType, target, reward }).then(r => r.data)
}

export function listChallenges(): Promise<{ challenges: WeeklyChallenge[] }> {
  return request.get('/social/weekly-challenges').then(r => r.data)
}

export function claimChallenge(id: number): Promise<{ points: number; level: number }> {
  return request.post(`/social/weekly-challenge/${id}/claim`).then(r => r.data)
}

export function sendFriendRequest(addresseeId: number): Promise<{ status: string }> {
  return request.post('/social/friends/request', { addressee_id: addresseeId }).then(r => r.data)
}

export function acceptFriendRequest(requesterId: number): Promise<{ status: string }> {
  return request.post('/social/friends/accept', { requester_id: requesterId }).then(r => r.data)
}

export function declineFriendRequest(requesterId: number): Promise<{ status: string }> {
  return request.post('/social/friends/decline', { requester_id: requesterId }).then(r => r.data)
}

export function listFriendRequests(): Promise<{ requests: FriendRequest[] }> {
  return request.get('/social/friends/requests').then(r => r.data)
}

export function listFriends(): Promise<{ friends: Friend[]; count: number }> {
  return request.get('/social/friends').then(r => r.data)
}

export function getLeaderboard(): Promise<{ entries: LeaderboardEntry[]; my_rank: number }> {
  return request.get('/social/leaderboard').then(r => r.data)
}
