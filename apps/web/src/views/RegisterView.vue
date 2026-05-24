<script lang="ts" setup>
import { useAuthStore } from '@/stores/authStore'
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const form = reactive({
  name: '',
  email: '',
  password: '',
})

const error = ref('')
const loading = ref(false)

async function handleRegister() {
  error.value = ''
  if (!form.name || !form.email || !form.password) {
    error.value = 'Please enter name, email and password.'
    return
  }

  loading.value = true
  try {
    await authStore.register(form)
    const redirect = route.query.redirect as string
    router.push(redirect || '/docs')
  } catch (err: any) {
    error.value = err.response?.data?.message || 'Registration failed.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section class="auth-shell">
    <div class="auth-card">
      <h1 class="auth-title">Create Account</h1>
      <p class="auth-helper">Set up your workspace profile to get started.</p>

      <form class="form-grid" @submit.prevent="handleRegister">
        <label class="form-label" for="name">
          Name
          <input id="name" v-model="form.name" class="input" type="text" name="name" />
        </label>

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
          {{ loading ? 'Creating...' : 'Create account' }}
        </button>
      </form>
    </div>
  </section>
</template>
