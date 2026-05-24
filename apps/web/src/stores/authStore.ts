import { defineStore } from 'pinia'
import { login as apiLogin, register as apiRegister, getMe as apiGetMe } from '@/api/auth'
import { ref } from 'vue'
import type { User } from '@/types/api'
import router from '@/router'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const accessToken = ref(localStorage.getItem('access_token'))
  const refreshToken = ref(localStorage.getItem('refresh_token'))

  async function login(payload: { email: string; password: string }) {
    const data = await apiLogin(payload)
    accessToken.value = data.access_token
    refreshToken.value = data.refresh_token
    user.value = data.user
    localStorage.setItem('access_token', data.access_token)
    localStorage.setItem('refresh_token', data.refresh_token)
  }

  async function register(payload: { email: string; name: string; password: string }) {
    const data = await apiRegister(payload)
    accessToken.value = data.access_token
    refreshToken.value = data.refresh_token
    user.value = data.user
    localStorage.setItem('access_token', data.access_token)
    localStorage.setItem('refresh_token', data.refresh_token)
  }

  async function fetchMe() {
    const data = await apiGetMe()
    user.value = data
  }

  async function logout() {
    accessToken.value = ''
    refreshToken.value = ''
    user.value = null
    localStorage.removeItem('access_token')
    localStorage.removeItem('refresh_token')
    router.push('/login')
  }

  return {
    user,
    accessToken,
    refreshToken,
    login,
    register,
    fetchMe,
    logout,
  }
})
