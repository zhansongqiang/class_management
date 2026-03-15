<template>
  <div class="login-container">
    <div class="login-box">
      <div class="login-header">
        <img v-if="systemInfo.organization?.logo" :src="systemInfo.organization.logo" class="logo" alt="Logo" />
        <h1>{{ systemInfo.organization?.school_name || '班级管理系统' }}</h1>
        <p>{{ systemInfo.organization?.description || '九年一贯制学校综合管理平台' }}</p>
      </div>

      <el-form ref="formRef" :model="form" :rules="rules" class="login-form">
        <el-form-item prop="username">
          <el-input
            v-model="form.username"
            placeholder="请输入用户名"
            prefix-icon="User"
            size="large"
          />
        </el-form-item>

        <el-form-item prop="password">
          <el-input
            v-model="form.password"
            type="password"
            placeholder="请输入密码"
            prefix-icon="Lock"
            size="large"
            show-password
            @keyup.enter="handleLogin"
          />
        </el-form-item>

        <el-form-item>
          <el-button
            type="primary"
            size="large"
            :loading="loading"
            class="login-btn"
            @click="handleLogin"
          >
            登 录
          </el-button>
        </el-form-item>
      </el-form>

      <div class="login-footer">
        <p>默认管理员账号: admin / admin123</p>
        <p class="system-info">版本: {{ systemInfo.version || 'v1.0.0' }} | 作者: {{ systemInfo.author || 'zsq' }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { useUserStore } from '@/stores/user'
import { request } from '@/api'

const router = useRouter()
const userStore = useUserStore()

const formRef = ref<FormInstance>()
const loading = ref(false)

const form = reactive({
  username: '',
  password: '',
})

const rules: FormRules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

// 系统信息
interface SystemInfo {
  version: string
  author: string
  organization?: {
    school_name: string
    address: string
    phone: string
    logo: string
    description: string
  }
}

const systemInfo = ref<SystemInfo>({
  version: 'v1.0.0',
  author: 'zsq',
})

// 获取系统信息
const fetchSystemInfo = async () => {
  try {
    const res = await request.get<{ data: SystemInfo }>('/system/info')
    systemInfo.value = res.data
  } catch (error) {
    // 使用默认值
  }
}

interface LoginResponse {
  token: string
  user: {
    id: number
    username: string
    name: string
    role: string
    avatar: string
  }
  must_change_pwd: boolean
}

const handleLogin = async () => {
  await formRef.value?.validate()

  loading.value = true
  try {
    const res = await request.post<{ data: LoginResponse }>('/login', form)

    userStore.setLoginInfo(res.data.token, res.data.user, res.data.must_change_pwd)

    ElMessage.success('登录成功')

    // 如果需要修改密码，弹出提示
    if (res.data.must_change_pwd) {
      ElMessage.warning('首次登录请修改密码')
    }

    router.push('/dashboard')
  } catch (error) {
    // 错误已在拦截器中处理
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchSystemInfo()
})
</script>

<style scoped lang="scss">
.login-container {
  width: 100%;
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.login-box {
  width: 400px;
  padding: 40px;
  background: #fff;
  border-radius: 12px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
}

.login-header {
  text-align: center;
  margin-bottom: 30px;

  .logo {
    width: 80px;
    height: 80px;
    border-radius: 50%;
    margin-bottom: 15px;
    object-fit: cover;
  }

  h1 {
    font-size: 28px;
    color: #303133;
    margin-bottom: 10px;
  }

  p {
    font-size: 14px;
    color: #909399;
  }
}

.login-form {
  .login-btn {
    width: 100%;
    height: 44px;
    font-size: 16px;
  }
}

.login-footer {
  text-align: center;
  margin-top: 20px;

  p {
    font-size: 12px;
    color: #c0c4cc;
    margin-bottom: 5px;
  }

  .system-info {
    font-size: 11px;
    color: #dcdfe6;
  }
}

// 移动端适配
@media screen and (max-width: 480px) {
  .login-box {
    width: 90%;
    padding: 30px 20px;
  }
}
</style>
