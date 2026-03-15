<template>
  <div class="page-container">
    <h2 class="page-title">班级管理</h2>

    <!-- 操作按钮 -->
    <div class="card" style="margin-bottom: 20px;">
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
        <el-button type="info">批量导入班级</el-button>
      </el-upload>
    </div>

    <!-- 年级列表 -->
    <div class="card" v-for="grade in grades" :key="grade.id">
      <div class="grade-header">
        <h3>{{ grade.name }}</h3>
        <el-button type="primary" size="small" @click="openAddClass(grade.id)">
          添加班级
        </el-button>
      </div>

      <el-table :data="grade.classes" stripe>
        <el-table-column prop="name" label="班级名称" width="150" />
        <el-table-column prop="teacher.name" label="班主任" width="100">
          <template #default="{ row }">
            {{ row.teacher?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="student_count" label="学生人数" width="100" />
        <el-table-column label="操作" width="150">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="editClass(row)">编辑</el-button>
            <el-button type="danger" link size="small" @click="deleteClass(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 添加/编辑班级对话框 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑班级' : '添加班级'" width="500px">
      <el-form :model="classForm" :rules="classRules" ref="classFormRef" label-width="80px">
        <el-form-item label="班级名称" prop="name">
          <el-input v-model="classForm.name" placeholder="如：一年级1班" />
        </el-form-item>
        <el-form-item label="班主任">
          <el-select v-model="classForm.teacher_id" placeholder="选择班主任" clearable filterable style="width: 100%">
            <el-option v-for="t in teachers" :key="t.id" :label="t.name" :value="t.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="学生人数">
          <el-input-number v-model="classForm.student_count" :min="0" :max="100" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveClass">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { request } from '@/api'

interface Teacher {
  id: number
  name: string
}

interface ClassInfo {
  id: number
  name: string
  teacher_id?: number
  teacher?: { name: string }
  student_count: number
}

interface Grade {
  id: number
  name: string
  classes: ClassInfo[]
}

const grades = ref<Grade[]>([])
const teachers = ref<Teacher[]>([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const currentGradeId = ref<number>(0)
const classFormRef = ref<FormInstance>()

// 导入相关
const importUrl = '/api/import/classes'
const uploadHeaders = computed(() => ({
  Authorization: `Bearer ${localStorage.getItem('token')}`,
}))

const classForm = reactive({
  id: 0,
  name: '',
  teacher_id: null as number | null,
  student_count: 0,
})

const classRules: FormRules = {
  name: [{ required: true, message: '请输入班级名称', trigger: 'blur' }],
}

const fetchGrades = async () => {
  try {
    const res = await request.get<{ data: Grade[] }>('/classes/grades')
    grades.value = res.data
  } catch (error) {
    // 错误已处理
  }
}

const fetchTeachers = async () => {
  try {
    const res = await request.get<{ data: { list: Teacher[] } }>('/users?role=teacher')
    teachers.value = res.data.list
  } catch (error) {
    // 错误已处理
  }
}

const openAddClass = (gradeId: number) => {
  currentGradeId.value = gradeId
  isEdit.value = false
  classForm.id = 0
  classForm.name = ''
  classForm.teacher_id = null
  classForm.student_count = 0
  dialogVisible.value = true
}

const editClass = (row: ClassInfo) => {
  isEdit.value = true
  classForm.id = row.id
  classForm.name = row.name
  classForm.teacher_id = row.teacher_id || null
  classForm.student_count = row.student_count
  dialogVisible.value = true
}

const saveClass = async () => {
  await classFormRef.value?.validate()

  try {
    if (isEdit.value) {
      await request.put(`/classes/${classForm.id}`, {
        name: classForm.name,
        teacher_id: classForm.teacher_id,
        student_count: classForm.student_count,
      })
      ElMessage.success('修改成功')
    } else {
      await request.post('/classes', {
        name: classForm.name,
        grade_id: currentGradeId.value,
        teacher_id: classForm.teacher_id,
        student_count: classForm.student_count,
      })
      ElMessage.success('添加成功')
    }
    dialogVisible.value = false
    fetchGrades()
  } catch (error) {
    // 错误已处理
  }
}

const deleteClass = async (row: ClassInfo) => {
  await ElMessageBox.confirm(`确定删除 ${row.name} 吗？`, '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  })

  try {
    await request.delete(`/classes/${row.id}`)
    ElMessage.success('删除成功')
    fetchGrades()
  } catch (error) {
    // 错误已处理
  }
}

// 下载导入模板
const downloadTemplate = async () => {
  try {
    const response = await fetch('/api/import/template/classes', {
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
    a.download = '班级导入模板.xlsx'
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
    fetchGrades()
  }
}

// 导入失败
const handleImportError = () => {
  ElMessage.error('导入失败，请检查文件格式')
}

onMounted(() => {
  fetchGrades()
  fetchTeachers()
})
</script>

<style scoped lang="scss">
.grade-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;

  h3 {
    font-size: 16px;
    color: #303133;
  }
}
</style>
