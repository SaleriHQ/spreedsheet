import axios, { AxiosError, type AxiosInstance, type InternalAxiosRequestConfig } from 'axios'

const baseURL: string = import.meta.env.BASE_URL || 'http://localhost:8080'

export const client: AxiosInstance = axios.create({
  baseURL,
  timeout: 1000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 请求包装自动 token
client.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  const token = localStorage.getItem('access_token')
  if (token && config.headers) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 请求失败自动刷新 token 并重试请求，失败重定向会 /login
client.interceptors.response.use(
  response => response,
  async (error: AxiosError<{ code: number; message: string }>) => {
    // Token 无效或过期，尝试刷新 Token
    if (error.response?.status === 401) {
      const refreshToken = localStorage.getItem('refresh_token')

      if (refreshToken) {
        try {
          const res = await axios.post(`${baseURL}/api/auth/refresh`, {
            refresh_token: refreshToken,
          })
          const { access_token } = res.data.data
          localStorage.setItem('access_token', access_token)
          if (error.config) {
            error.config.headers.Authorization = `Bearer ${access_token}`
            return client.request(error.config)
          }
        } catch {
          localStorage.removeItem('access_token')
          localStorage.removeItem('refresh_token')
          window.location.href = '/login'
        }
      }
    }
    return Promise.reject(error)
  }
)

export default client
