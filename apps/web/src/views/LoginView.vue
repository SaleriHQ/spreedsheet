<script lang="ts" setup>
import { useAuthStore } from '@/stores/authStore'
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const form = reactive({
  email: '',
  password: '',
})

const error = ref('')
const loading = ref(false)

async function handleLogin() {
  error.value = ''
  if (!form.email || !form.password) {
    error.value = 'Please enter email and password.'
    return
  }

  loading.value = true
  try {
    await authStore.login(form)
    const redirect = route.query.redirect as string
    router.push(redirect || '/docs')
  } catch (err: any) {
    error.value = err.response?.data?.message || 'Login failed.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section class="auth-shell">
    <div class="auth-card">
      <h1 class="auth-title">Welcome Back</h1>
      <p class="auth-helper">Sign in to continue editing your spreadsheets.</p>

      <form class="form-grid" @submit.prevent="handleLogin">
        <label class="form-label" for="email">
          Email
          <input id="email" v-model="form.email" class="input" type="email" name="email" />
        </label>

        <label class="form-label" for="password">
          Password
          <input
            id="password"
            v-model="form.password"
            class="input"
            type="password"
            name="password"
          />
        </label>

        <p v-if="error" class="form-error">{{ error }}</p>

        <button class="btn btn-primary" type="submit" :disabled="loading">
          {{ loading ? 'Signing in...' : 'Sign in' }}
        </button>
      </form>
    </div>
  </section>
</template>
