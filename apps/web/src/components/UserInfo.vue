<script lang="ts" setup>
import { computed } from 'vue'
import { useAuthStore } from '@/stores/authStore'

const authStore = useAuthStore()
const apiBase = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'
const fallbackAvatar = '/default.png'

const avatarUrl = computed(() => {
  if (authStore.user?.avatar) {
    const avatar = authStore.user?.avatar
    if (avatar.startsWith('http://') || avatar.startsWith('https://')) {
      return avatar
    }
    return `${apiBase}${avatar}`
  } else {
    return fallbackAvatar
  }
})

const displayName = computed(() => authStore.user?.name || 'Guest')
const displayEmail = computed(() => authStore.user?.email || 'No email')
</script>

<template>
  <div class="user-info">
    <div class="user-info__profile">
      <img :src="avatarUrl" class="user-info__avatar" alt="avatar" />
      <div class="user-info__meta">
        <p class="user-info__name">{{ displayName }}</p>
        <p class="user-info__email" :title="displayEmail">{{ displayEmail }}</p>
      </div>
    </div>
    <button class="btn btn-secondary user-info__logout" @click="() => authStore.logout()">退出</button>
  </div>
</template>

<style lang="scss" scoped>
.user-info {
  display: grid;
  gap: $space-sm;
  min-width: 0;
  padding: $space-sm;
  border: 1px solid $color-hairline;
  border-radius: $radius-lg;
  background: $color-canvas;
}

.user-info__profile {
  display: flex;
  align-items: center;
  gap: $space-sm;
  min-width: 0;
}

.user-info__meta {
  min-width: 0;
}

.user-info__avatar {
  width: 40px;
  height: 40px;
  border-radius: $radius-full;
  border: 1px solid $color-hairline;
  background: $color-surface;
}

.user-info__name {
  margin: 0 0 2px;
  color: $color-ink;
  font-size: $text-body-sm;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-info__email {
  margin: 0;
  color: $color-steel;
  font-size: $text-caption;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-info__logout {
  width: 100%;
}
</style>
