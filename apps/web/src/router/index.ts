import DocumentListView from '@/views/DocumentListView.vue'
import LoginView from '@/views/LoginView.vue'
import NotFoundView from '@/views/NotFoundView.vue'
import RegisterView from '@/views/RegisterView.vue'
import TableEditorView from '@/views/TableEditorView.vue'
import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      redirect: '/login',
    },
    {
      path: '/login',
      name: 'login',
      component: LoginView,
    },
    {
      path: '/register',
      name: 'register',
      component: RegisterView,
    },
    {
      path: '/docs',
      name: 'docs',
      component: DocumentListView,
      meta: {
        requiresAuth: true,
      },
    },
    {
      path: '/doc/:docId',
      component: TableEditorView,
      meta: {
        requiresAuth: true,
      },
    },
    {
      path: '/:pathMatch(.*)*',
      component: NotFoundView,
    },
  ],
})

router.beforeEach(to => {
  const token = localStorage.getItem('access_token')
  const requiresAuth = to.meta.requiresAuth

  if (requiresAuth && !token) {
    return {
      name: 'login',
      query: {
        redirect: to.fullPath,
      },
    }
  }

  if (!requiresAuth && token && (to.name === 'login' || to.name === 'register')) {
    return { name: 'docs' }
  }
})

export default router
