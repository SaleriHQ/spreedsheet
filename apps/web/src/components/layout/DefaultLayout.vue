<script lang="ts" setup>
import UserInfo from '@/components/UserInfo.vue'
import { computed } from 'vue'
import { RouterLink, useRoute } from 'vue-router'

const route = useRoute()

const isAuthPage = computed(() => route.name === 'login' || route.name === 'register')
const isDocEditor = computed(() => route.path.startsWith('/doc/'))
const currentDocId = computed(() => route.params.docId as string | undefined)

const workspaceDocs = [
  { id: 'prd-roadmap', name: '产品研发管理' },
  { id: 'growth-metrics', name: '增长看板' },
  { id: 'weekly-review', name: '周会追踪' },
]

const pageTitle = computed(() => {
  if (isDocEditor.value) return '产品研发管理'
  if (route.name === 'docs') return '工作区'
  return '协作空间'
})

const pageStatus = computed(() => {
  if (isDocEditor.value) return '协作中'
  return '待命中'
})

function isActiveDoc(docId: string) {
  return currentDocId.value === docId
}
</script>

<template>
  <div v-if="isAuthPage" class="auth-layout">
    <main>
      <slot />
    </main>
  </div>

  <div v-else class="layout">
    <aside class="sidebar">
      <div class="sidebar__brand">
        <p class="brand-title">CoSheet</p>
        <p class="brand-subtitle">在线协作多维表格</p>
      </div>

      <nav class="sidebar__nav">
        <RouterLink
          class="nav-link"
          to="/docs"
          :class="{ 'nav-link--active': route.name === 'docs' }"
        >
          工作区主页
        </RouterLink>
        <button class="nav-link nav-link--ghost" type="button">我的收藏</button>
        <button class="nav-link nav-link--ghost" type="button">最近访问</button>
      </nav>

      <section class="workspace">
        <div class="workspace__head">
          <h2 class="workspace__title">文档列表</h2>
          <button class="workspace__add" type="button">新建</button>
        </div>
        <div class="workspace__list">
          <RouterLink
            v-for="doc in workspaceDocs"
            :key="doc.id"
            class="workspace-item"
            :class="{ 'workspace-item--active': isActiveDoc(doc.id) }"
            :to="`/doc/${doc.id}`"
          >
            <span class="workspace-item__dot"></span>
            <span class="workspace-item__name">{{ doc.name }}</span>
          </RouterLink>
        </div>
      </section>

      <div class="sidebar__user">
        <UserInfo />
      </div>
    </aside>

    <section class="content">
      <header class="content-topbar">
        <div class="content-topbar__title">
          <h1>{{ pageTitle }}</h1>
          <p>需求池</p>
        </div>

        <div class="content-topbar__actions">
          <div class="avatars" aria-label="collaborators">
            <span class="avatar">L</span>
            <span class="avatar">M</span>
            <span class="avatar">A</span>
            <span class="avatar">+3</span>
          </div>
          <span class="status">{{ pageStatus }}</span>
          <button class="btn-share" type="button">分享</button>
          <button class="btn-more" type="button" aria-label="more actions">···</button>
        </div>
      </header>

      <main class="content-main">
        <slot />
      </main>
    </section>
  </div>
</template>

<style lang="scss" scoped>
.auth-layout {
  min-height: 100vh;
}

.layout {
  min-height: 100vh;
  display: grid;
  grid-template-columns: 300px minmax(0, 1fr);
  background: $color-surface-soft;
}

.sidebar {
  display: grid;
  grid-template-rows: auto auto minmax(0, 1fr) auto;
  gap: $space-lg;
  padding: $space-lg;
  border-right: 1px solid $color-hairline;
  background: $color-canvas;
}

.sidebar__brand {
  border: 1px solid $color-hairline;
  border-radius: $radius-lg;
  padding: $space-md;
  background: $color-surface-soft;
}

.brand-title {
  margin: 0 0 4px;
  font-size: $text-h5;
  font-weight: 700;
  color: $color-ink;
}

.brand-subtitle {
  margin: 0;
  font-size: $text-caption;
  color: $color-steel;
}

.sidebar__nav {
  display: grid;
  gap: $space-xs;
}

.nav-link {
  border: 1px solid $color-hairline;
  border-radius: $radius-md;
  background: $color-canvas;
  color: $color-slate;
  text-align: left;
  font-size: $text-body-sm;
  padding: 9px 12px;
  cursor: pointer;
}

.nav-link--active {
  border-color: $color-primary;
  color: $color-primary;
  background: $color-tint-lavender;
}

.nav-link--ghost {
  border-style: dashed;
}

.workspace {
  min-height: 0;
  border: 1px solid $color-hairline;
  border-radius: $radius-lg;
  background: $color-canvas;
  display: grid;
  grid-template-rows: auto minmax(0, 1fr);
}

.workspace__head {
  padding: $space-md;
  border-bottom: 1px solid $color-hairline;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.workspace__title {
  margin: 0;
  font-size: $text-body-sm;
  color: $color-ink;
}

.workspace__add {
  border: 1px solid $color-hairline-strong;
  border-radius: $radius-md;
  background: $color-canvas;
  color: $color-slate;
  font-size: $text-caption;
  padding: 4px 8px;
  cursor: pointer;
}

.workspace__list {
  padding: $space-sm;
  overflow: auto;
  display: grid;
  gap: $space-xs;
}

.workspace-item {
  display: flex;
  align-items: center;
  gap: 8px;
  border: 1px solid transparent;
  border-radius: $radius-md;
  padding: 8px 10px;
  color: $color-slate;
  font-size: $text-body-sm;
  min-width: 0;
}

.workspace-item:hover {
  border-color: $color-hairline;
  background: $color-surface-soft;
}

.workspace-item--active {
  border-color: $color-primary;
  background: $color-tint-lavender;
  color: $color-primary;
}

.workspace-item__dot {
  width: 7px;
  height: 7px;
  border-radius: $radius-full;
  background: $color-primary;
  flex-shrink: 0;
}

.workspace-item__name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.content {
  min-width: 0;
  display: grid;
  grid-template-rows: auto minmax(0, 1fr);
}

.content-topbar {
  height: 72px;
  border-bottom: 1px solid $color-hairline;
  background: $color-canvas;
  padding: 0 $space-xl;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: $space-md;
}

.content-topbar__title h1 {
  margin: 0;
  font-size: $text-body-md;
  color: $color-ink;
  font-weight: 600;
}

.content-topbar__title p {
  margin: 2px 0 0;
  font-size: $text-caption;
  color: $color-steel;
}

.content-topbar__actions {
  display: flex;
  align-items: center;
  gap: $space-sm;
}

.avatars {
  display: flex;
  align-items: center;
}

.avatar {
  width: 24px;
  height: 24px;
  margin-left: -6px;
  border-radius: $radius-full;
  border: 1px solid $color-canvas;
  background: $color-tint-sky;
  color: $color-slate;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 600;
}

.avatar:first-child {
  margin-left: 0;
}

.status {
  color: $color-success;
  font-size: $text-caption;
  font-weight: 600;
}

.btn-share {
  @include button-primary;
  min-height: 32px;
  padding: 6px 12px;
  font-size: $text-caption;
}

.btn-more {
  border: 1px solid $color-hairline;
  border-radius: $radius-md;
  background: $color-canvas;
  color: $color-slate;
  font-size: $text-body-sm;
  height: 32px;
  width: 36px;
  cursor: pointer;
}

.content-main {
  min-width: 0;
  min-height: 0;
}

@media (max-width: 1023px) {
  .layout {
    grid-template-columns: 1fr;
  }

  .sidebar {
    grid-template-rows: auto;
    border-right: 0;
    border-bottom: 1px solid $color-hairline;
  }

  .workspace {
    max-height: 180px;
  }
}
</style>
