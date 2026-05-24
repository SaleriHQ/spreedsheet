<script setup lang="ts">
import { onMounted } from 'vue'
import { useAuthStore } from './stores/authStore'
import DefaultLayout from './components/layout/DefaultLayout.vue'

const authStore = useAuthStore()

onMounted(async () => {
  const token = localStorage.getItem('access_token')
  if (!token) return
  try {
    await authStore.fetchMe()
  } catch {
    await authStore.logout()
  }
})
</script>

<template>
  <DefaultLayout>
    <RouterView />
  </DefaultLayout>
</template>

<style lang="scss" scoped></style>
