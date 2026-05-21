import axios, { type AxiosInstance } from 'axios'

const baseURL: string = import.meta.env.BASE_URL || 'http://localhost:8080'

export const client: AxiosInstance = axios.create({
  baseURL,
  timeout: 1000,
  headers: {
    'Content-Type': 'application/json',
  },
})
