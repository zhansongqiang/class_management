import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', requiresAuth: false },
  },
  {
    path: '/',
    component: () => import('@/views/layout/index.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: { title: '首页' },
      },
      {
        path: 'score',
        name: 'Score',
        component: () => import('@/views/score/index.vue'),
        meta: { title: '评分录入' },
      },
      {
        path: 'score/records',
        name: 'ScoreRecords',
        component: () => import('@/views/score/records.vue'),
        meta: { title: '评分记录' },
      },
      {
        path: 'score/categories',
        name: 'ScoreCategories',
        component: () => import('@/views/score/categories.vue'),
        meta: { title: '评分项目管理', roles: ['admin'] },
      },
      {
        path: 'stats',
        name: 'Stats',
        component: () => import('@/views/stats/index.vue'),
        meta: { title: '统计分析' },
      },
      {
        path: 'stats/weekly',
        name: 'WeeklyStats',
        component: () => import('@/views/stats/weekly.vue'),
        meta: { title: '周统计' },
      },
      {
        path: 'stats/monthly',
        name: 'MonthlyStats',
        component: () => import('@/views/stats/monthly.vue'),
        meta: { title: '月统计' },
      },
      {
        path: 'stats/semester',
        name: 'SemesterStats',
        component: () => import('@/views/stats/semester.vue'),
        meta: { title: '学期统计' },
      },
      {
        path: 'class',
        name: 'Class',
        component: () => import('@/views/class/index.vue'),
        meta: { title: '班级管理' },
      },
      {
        path: 'user',
        name: 'User',
        component: () => import('@/views/user/index.vue'),
        meta: { title: '用户管理', roles: ['admin'] },
      },
      {
        path: 'award/rules',
        name: 'AwardRules',
        component: () => import('@/views/award/rules.vue'),
        meta: { title: '评比标准管理', roles: ['admin'] },
      },
      {
        path: 'system/organization',
        name: 'Organization',
        component: () => import('@/views/system/organization.vue'),
        meta: { title: '单位信息管理', roles: ['admin'] },
      },
      {
        path: 'system/semester',
        name: 'Semester',
        component: () => import('@/views/system/semester.vue'),
        meta: { title: '学期配置管理', roles: ['admin'] },
      },
      {
        path: 'system/backup',
        name: 'Backup',
        component: () => import('@/views/system/backup.vue'),
        meta: { title: '数据备份与恢复', roles: ['admin'] },
      },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

// 路由守卫
router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('token')

  if (to.meta.requiresAuth === false) {
    next()
    return
  }

  if (!token) {
    next('/login')
    return
  }

  // 角色权限检查
  const userRole = localStorage.getItem('role') || ''
  const requiredRoles = to.meta.roles as string[] | undefined

  if (requiredRoles && !requiredRoles.includes(userRole)) {
    next('/dashboard')
    return
  }

  next()
})

export default router
