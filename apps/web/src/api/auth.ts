import type { ApiResponse, User } from '@/types/api'
import client from './client'

export interface AuthData {
  access_token: string
  refresh_token: string
  expires_in: number
  user: User
}

export async function register(data: { email: string; password: string; name: string }) {
  const res = await client.post<ApiResponse<AuthData>>('/api/auth/register', data)
  return res.data.data
}

export async function login(data: { email: string; password: string }) {
  const res = await client.post<ApiResponse<AuthData>>('/api/auth/login', data)
  return res.data.data
}

export async function refresh(refreshToken: string) {
  const res = await client.post<
    ApiResponse<{
      access_token: string
      expires_in: number
    }>
  >('/api/auth/refresh', { refresh_token: refreshToken })
  return res.data.data
}

export async function getMe() {
  const res = await client.get<ApiResponse<User>>('/api/auth/me')
  return res.data.data
}
