import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface UserInfo {
  id: number
  username: string
  name: string
  role: string
  avatar: string
}

// 从 localStorage 恢复用户信息
function loadUserFromStorage(): UserInfo | null {
  const userStr = localStorage.getItem('user')
  if (userStr) {
    try {
      return JSON.parse(userStr)
    } catch {
      return null
    }
  }
  return null
}

export const useUserStore = defineStore('user', () => {
  const token = ref<string>(localStorage.getItem('token') || '')
  const userInfo = ref<UserInfo | null>(loadUserFromStorage())
  const mustChangePwd = ref(false)

  // 设置登录信息
  function setLoginInfo(tokenVal: string, user: UserInfo, mustChange: boolean) {
    token.value = tokenVal
    userInfo.value = user
    mustChangePwd.value = mustChange

    localStorage.setItem('token', tokenVal)
    localStorage.setItem('role', user.role)
    localStorage.setItem('user', JSON.stringify(user))
  }

  // 退出登录
  function logout() {
    token.value = ''
    userInfo.value = null
    mustChangePwd.value = false

    localStorage.removeItem('token')
    localStorage.removeItem('role')
    localStorage.removeItem('user')
  }

  // 检查是否登录
  function isLoggedIn() {
    return !!token.value
  }

  // 检查是否有某个角色
  function hasRole(role: string) {
    return userInfo.value?.role === role
  }

  // 检查是否有某个权限
  function hasPermission(roles: string[]) {
    if (!userInfo.value) return false
    return roles.includes(userInfo.value.role)
  }

  return {
    token,
    userInfo,
    mustChangePwd,
    setLoginInfo,
    logout,
    isLoggedIn,
    hasRole,
    hasPermission,
  }
})
