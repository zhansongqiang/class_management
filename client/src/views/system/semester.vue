<template>
  <div class="page-container">
    <h2 class="page-title">学期配置管理</h2>

    <div class="card">
      <div class="card-header">
        <el-button type="primary" @click="showDialog()">新增学期</el-button>
      </div>

      <el-table :data="semesters" stripe v-loading="loading">
        <el-table-column prop="name" label="学期名称" min-width="180" />
        <el-table-column prop="code" label="学期代码" width="130" />
        <el-table-column label="开始日期" width="120">
          <template #default="{ row }">
            {{ formatDate(row.start_date) }}
          </template>
        </el-table-column>
        <el-table-column label="结束日期" width="120">
          <template #default="{ row }">
            {{ row.end_date ? formatDate(row.end_date) : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="当前学期" width="100" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.is_active" type="success">是</el-tag>
            <el-tag v-else type="info">否</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="showDialog(row)">编辑</el-button>
            <el-button
              v-if="!row.is_active"
              type="success"
              link
              @click="setActive(row)"
            >设为当前</el-button>
            <el-button
              type="danger"
              link
              @click="deleteSemester(row)"
              :disabled="row.is_active"
            >删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-if="!loading && semesters.length === 0" description="暂无学期配置" />
    </div>

    <!-- 新增/编辑对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑学期' : '新增学期'"
      width="500px"
    >
      <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
        <el-form-item label="学期名称" prop="name">
          <el-input v-model="form.name" placeholder="如：2025-2026学年第二学期" />
        </el-form-item>
        <el-form-item label="学期代码" prop="code">
          <el-input v-model="form.code" placeholder="如：2025-2026-2" />
        </el-form-item>
        <el-form-item label="开始日期" prop="start_date">
          <el-date-picker
            v-model="form.start_date"
            type="date"
            placeholder="选择开始日期"
            format="YYYY-MM-DD"
            value-format="YYYY-MM-DD"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="结束日期" prop="end_date">
          <el-date-picker
            v-model="form.end_date"
            type="date"
            placeholder="选择结束日期（可选）"
            format="YYYY-MM-DD"
            value-format="YYYY-MM-DD"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="设为当前">
          <el-switch v-model="form.is_active" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <!-- 说明卡片 -->
    <div class="card" style="margin-top: 20px;">
      <h3>使用说明</h3>
      <el-alert type="info" :closable="false" show-icon>
        <template #title>
          <div style="line-height: 1.8;">
            <p><strong>学期配置用于自动计算评分记录所属的周次、月份和学年。</strong></p>
            <p>1. 设置学期开始日期后，系统会根据评分日期自动计算该分数属于第几周。</p>
            <p>2. 例如：2026年3月1日设置为学期开始日期（第1周），则3月8日提交的评分将自动归类为第2周。</p>
            <p>3. 设为"当前学期"后，新提交的评分会默认使用该学期代码。</p>
          </div>
        </template>
      </el-alert>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { request } from '@/api'

interface Semester {
  id: number
  name: string
  code: string
  start_date: string
  end_date: string
  is_active: boolean
}

const loading = ref(false)
const submitting = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)

const semesters = ref<Semester[]>([])
const formRef = ref<FormInstance>()

const form = reactive({
  name: '',
  code: '',
  start_date: '',
  end_date: '',
  is_active: false,
})

const rules: FormRules = {
  name: [{ required: true, message: '请输入学期名称', trigger: 'blur' }],
  code: [{ required: true, message: '请输入学期代码', trigger: 'blur' }],
  start_date: [{ required: true, message: '请选择开始日期', trigger: 'change' }],
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return '-'
  return dateStr.substring(0, 10)
}

const fetchSemesters = async () => {
  loading.value = true
  try {
    const res = await request.get<{ data: Semester[] }>('/semesters')
    semesters.value = res.data || []
  } catch (error) {
    // 错误已处理
  } finally {
    loading.value = false
  }
}

const showDialog = (row?: Semester) => {
  if (row) {
    isEdit.value = true
    editId.value = row.id
    form.name = row.name
    form.code = row.code
    form.start_date = row.start_date ? row.start_date.substring(0, 10) : ''
    form.end_date = row.end_date ? row.end_date.substring(0, 10) : ''
    form.is_active = row.is_active
  } else {
    isEdit.value = false
    editId.value = null
    form.name = ''
    form.code = ''
    form.start_date = ''
    form.end_date = ''
    form.is_active = false
  }
  dialogVisible.value = true
}

const submitForm = async () => {
  await formRef.value?.validate()

  submitting.value = true
  try {
    const data = {
      name: form.name,
      code: form.code,
      start_date: form.start_date,
      end_date: form.end_date || undefined,
      is_active: form.is_active,
    }

    if (isEdit.value && editId.value) {
      await request.put(`/semesters/${editId.value}`, data)
      ElMessage.success('更新成功')
    } else {
      await request.post('/semesters', data)
      ElMessage.success('创建成功')
    }

    dialogVisible.value = false
    fetchSemesters()
  } catch (error) {
    // 错误已处理
  } finally {
    submitting.value = false
  }
}

const setActive = async (row: Semester) => {
  try {
    await request.put(`/semesters/${row.id}`, {
      name: row.name,
      code: row.code,
      start_date: row.start_date,
      end_date: row.end_date,
      is_active: true,
    })
    ElMessage.success('已设为当前学期')
    fetchSemesters()
  } catch (error) {
    // 错误已处理
  }
}

const deleteSemester = async (row: Semester) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除学期"${row.name}"吗？`,
      '删除确认',
      { type: 'warning' }
    )

    await request.delete(`/semesters/${row.id}`)
    ElMessage.success('删除成功')
    fetchSemesters()
  } catch (error) {
    // 用户取消或请求失败
  }
}

onMounted(() => {
  fetchSemesters()
})
</script>

<style scoped lang="scss">
.card {
  background: #fff;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20px;
  }

  h3 {
    margin-bottom: 15px;
    font-size: 16px;
    font-weight: 500;
  }
}
</style>
