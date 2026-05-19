import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/', redirect: '/agent/login' },
  {
    path: '/s/:token',
    name: 'tenant-survey',
    component: () => import('../views/tenant/Survey.vue'),
    meta: { title: '租房需求调研' },
  },
  {
    path: '/agent/login',
    name: 'agent-login',
    component: () => import('../views/agent/Login.vue'),
    meta: { title: '中介登录' },
  },
  {
    path: '/agent',
    name: 'agent-dashboard',
    component: () => import('../views/agent/Dashboard.vue'),
    meta: { requiresAuth: true, title: '工作台' },
  },
  {
    path: '/agent/submissions',
    name: 'agent-submissions',
    component: () => import('../views/agent/Submissions.vue'),
    meta: { requiresAuth: true, title: '需求列表' },
  },
  {
    path: '/agent/submissions/:id',
    name: 'agent-submission-detail',
    component: () => import('../views/agent/SubmissionDetail.vue'),
    meta: { requiresAuth: true, title: '需求详情' },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, _from, next) => {
  if (to.meta.title) {
    document.title = to.meta.title
  }
  if (to.meta.requiresAuth && !localStorage.getItem('token')) {
    next({ name: 'agent-login', query: { redirect: to.fullPath } })
    return
  }
  next()
})

export default router
