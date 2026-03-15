<template>
  <div class="page-container">
    <h2 class="page-title">用户管理</h2>

    <!-- 搜索和操作 -->
    <div class="card">
      <el-form :inline="true" :model="filters">
        <el-form-item label="角色">
          <el-select v-model="filters.role" placeholder="全部角色" clearable>
            <el-option label="校级领导" value="principal" />
            <el-option label="年级组长" value="leader" />
            <el-option label="班主任" value="teacher" />
            <el-option label="评分员" value="scorer" />
          </el-select>
        </el-form-item>
        <el-form-item label="关键词">
          <el-input v-model="filters.keyword" placeholder="姓名/用户名" clearable />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchUsers">查询</el-button>
          <el-button type="success" @click="openAddUser">添加用户</el-button>
          <el-button type="warning" @click="downloadTemplate">下载模板</el-button>
          <el-upload
            :action="importUrl"
            :headers="uploadHeaders"
            :show-file-list="false"
            :on-success="handleImportSuccess"
            :on-error="handleImportError"
            :before-upload="beforeImportUpload"
            accept=".xlsx,.xls"
            style="display: inline-block; margin-left: 10px;"
          >
            <el-button type="info">批量导入</el-button>
          </el-upload>
        </el-form-item>
      </el-form>
    </div>

    <!-- 用户列表 -->
    <div class="card">
      <el-table :data="users" stripe v-loading="loading">
        <el-table-column prop="username" label="用户名" width="120" />
        <el-table-column prop="name" label="姓名" width="100" />
        <el-table-column prop="role" label="角色" width="100">
          <template #default="{ row }">
            <el-tag :type="getRoleType(row.role)">{{ getRoleName(row.role) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="phone" label="电话" width="130" />
        <el-table-column prop="isActive" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.isActive ? 'success' : 'danger'">
              {{ row.isActive ? '正常' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.createdAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="editUser(row)">编辑</el-button>
            <el-button type="warning" link size="small" @click="resetPassword(row)">重置密码</el-button>
            <el-button type="danger" link size="small" @click="deleteUser(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next"
        @size-change="fetchUsers"
        @current-change="fetchUsers"
        style="margin-top: 20px; justify-content: flex-end"
      />
    </div>

    <!-- 添加/编辑用户对话框 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑用户' : '添加用户'" width="500px">
      <el-form :model="userForm" :rules="userRules" ref="userFormRef" label-width="80px">
        <el-form-item label="用户名" prop="username" v-if="!isEdit">
          <el-input v-model="userForm.username" placeholder="用于登录" />
        </el-form-item>
        <el-form-item label="密码" prop="password" v-if="!isEdit">
          <el-input v-model="userForm.password" type="password" show-password placeholder="至少6位" />
        </el-form-item>
        <el-form-item label="姓名" prop="name">
          <el-input v-model="userForm.name" placeholder="真实姓名" />
        </el-form-item>
        <el-form-item label="角色" prop="role">
          <el-select v-model="userForm.role" placeholder="选择角色" style="width: 100%">
            <el-option label="校级领导" value="principal" />
            <el-option label="年级组长" value="leader" />
            <el-option label="班主任" value="teacher" />
            <el-option label="评分员" value="scorer" />
          </el-select>
        </el-form-item>
        <el-form-item label="电话" prop="phone">
          <el-input v-model="userForm.phone" placeholder="联系电话" />
        </el-form-item>
        <el-form-item label="关联年级" v-if="userForm.role === 'leader'">
          <el-select v-model="userForm.gradeId" placeholder="选择年级" clearable style="width: 100%">
            <el-option v-for="g in grades" :key="g.id" :label="g.name" :value="g.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="关联班级" v-if="userForm.role === 'teacher'">
          <el-select v-model="userForm.classId" placeholder="选择班级" clearable filterable style="width: 100%">
            <el-option-group v-for="grade in grades" :key="grade.id" :label="grade.name">
              <el-option v-for="cls in grade.classes" :key="cls.id" :label="cls.name" :value="cls.id" />
            </el-option-group>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveUser">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { request } from '@/api'

interface User {
  id: number
  username: string
  name: string
  role: string
  phone: string
  isActive: boolean
  createdAt: string
}

interface Grade {
  id: number
  name: string
  classes: { id: number; name: string }[]
}

const loading = ref(false)
const users = ref<User[]>([])
const grades = ref<Grade[]>([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const userFormRef = ref<FormInstance>()

// 导入相关
const importUrl = '/api/import/users'
const uploadHeaders = computed(() => ({
  Authorization: `Bearer ${localStorage.getItem('token')}`,
}))

const filters = reactive({
  role: '',
  keyword: '',
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
})

const userForm = reactive({
  id: 0,
  username: '',
  password: '',
  name: '',
  role: '',
  phone: '',
  gradeId: null as number | null,
  classId: null as number | null,
})

const userRules: FormRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '用户名3-20个字符', trigger: 'blur' },
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码至少6位', trigger: 'blur' },
  ],
  name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  role: [{ required: true, message: '请选择角色', trigger: 'change' }],
}

const getRoleType = (role: string): 'primary' | 'success' | 'warning' | 'danger' | 'info' => {
  const types: Record<string, 'primary' | 'success' | 'warning' | 'danger' | 'info'> = {
    admin: 'danger',
    principal: 'warning',
    leader: 'primary',
    teacher: 'success',
    scorer: 'info',
  }
  return types[role] || 'info'
}

const getRoleName = (role: string) => {
  const names: Record<string, string> = {
    admin: '管理员',
    principal: '校级领导',
    leader: '年级组长',
    teacher: '班主任',
    scorer: '评分员',
  }
  return names[role] || role
}

const formatDate = (dateStr: string) => {
  return new Date(dateStr).toLocaleDateString('zh-CN')
}

const fetchUsers = async () => {
  loading.value = true
  try {
    const params = new URLSearchParams()
    params.append('page', String(pagination.page))
    params.append('page_size', String(pagination.pageSize))
    if (filters.role) params.append('role', filters.role)
    if (filters.keyword) params.append('keyword', filters.keyword)

    const res = await request.get<{ data: { list: User[]; total: number } }>(`/users?${params}`)
    users.value = res.data.list
    pagination.total = res.data.total
  } catch (error) {
    // 错误已处理
  } finally {
    loading.value = false
  }
}

const fetchGrades = async () => {
  try {
    const res = await request.get<{ data: Grade[] }>('/classes/grades')
    grades.value = res.data
  } catch (error) {
    // 错误已处理
  }
}

const openAddUser = () => {
  isEdit.value = false
  Object.assign(userForm, {
    id: 0,
    username: '',
    password: '',
    name: '',
    role: '',
    phone: '',
    gradeId: null,
    classId: null,
  })
  dialogVisible.value = true
}

const editUser = (row: User) => {
  isEdit.value = true
  Object.assign(userForm, {
    id: row.id,
    username: row.username,
    password: '',
    name: row.name,
    role: row.role,
    phone: row.phone,
    gradeId: null,
    classId: null,
  })
  dialogVisible.value = true
}

const saveUser = async () => {
  await userFormRef.value?.validate()

  try {
    if (isEdit.value) {
      await request.put(`/users/${userForm.id}`, {
        name: userForm.name,
        phone: userForm.phone,
        grade_id: userForm.gradeId,
        class_id: userForm.classId,
      })
      ElMessage.success('修改成功')
    } else {
      await request.post('/users', {
        username: userForm.username,
        password: userForm.password,
        name: userForm.name,
        role: userForm.role,
        phone: userForm.phone,
        grade_id: userForm.gradeId,
        class_id: userForm.classId,
      })
      ElMessage.success('添加成功')
    }
    dialogVisible.value = false
    fetchUsers()
  } catch (error) {
    // 错误已处理
  }
}

const resetPassword = async (row: User) => {
  await ElMessageBox.confirm(`确定重置 ${row.name} 的密码吗？密码将重置为 123456`, '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  })

  try {
    await request.post(`/users/${row.id}/reset-password`)
    ElMessage.success('密码已重置为 123456')
  } catch (error) {
    // 错误已处理
  }
}

const deleteUser = async (row: User) => {
  await ElMessageBox.confirm(`确定删除用户 ${row.name} 吗？`, '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  })

  try {
    await request.delete(`/users/${row.id}`)
    ElMessage.success('删除成功')
    fetchUsers()
  } catch (error) {
    // 错误已处理
  }
}

// 下载导入模板
const downloadTemplate = async () => {
  try {
    const response = await fetch('/api/import/template/users', {
      headers: {
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
    })
    if (!response.ok) {
      ElMessage.error('下载失败，请检查登录状态')
      return
    }
    const blob = await response.blob()
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = '用户导入模板.xlsx'
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    window.URL.revokeObjectURL(url)
    ElMessage.success('模板下载成功')
  } catch (error) {
    ElMessage.error('下载失败')
  }
}

// 导入前校验
const beforeImportUpload = (file: File) => {
  const isExcel = file.name.endsWith('.xlsx') || file.name.endsWith('.xls')
  if (!isExcel) {
    ElMessage.error('只能上传 Excel 文件')
    return false
  }
  return true
}

// 导入成功
const handleImportSuccess = (response: { code: number; data: { success_count: number; fail_count: number; errors: string[] } }) => {
  if (response.code === 0) {
    const { success_count, fail_count, errors } = response.data
    let message = `导入完成：成功 ${success_count} 条`
    if (fail_count > 0) {
      message += `，失败 ${fail_count} 条`
      if (errors && errors.length > 0) {
        ElMessageBox.alert(errors.slice(0, 10).join('\n'), '导入结果', {
          confirmButtonText: '确定',
          type: 'warning',
        })
      }
    }
    ElMessage.success(message)
    fetchUsers()
  }
}

// 导入失败
const handleImportError = () => {
  ElMessage.error('导入失败，请检查文件格式')
}

onMounted(() => {
  fetchUsers()
  fetchGrades()
})
</script>
