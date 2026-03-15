<template>
  <div class="page-container">
    <h2 class="page-title">评分记录</h2>

    <!-- 搜索筛选 -->
    <div class="card">
      <el-form :inline="true" :model="filters">
        <el-form-item label="学期">
          <el-select v-model="filters.semester" placeholder="选择学期" clearable>
            <el-option label="2025-2026学年第二学期" value="2025-2026-2" />
            <el-option label="2025-2026学年第一学期" value="2025-2026-1" />
            <el-option label="2024-2025学年第二学期" value="2024-2025-2" />
            <el-option label="2024-2025学年第一学期" value="2024-2025-1" />
          </el-select>
        </el-form-item>
        <el-form-item label="周次">
          <el-select v-model="filters.weekNumber" placeholder="选择周次" clearable>
            <el-option v-for="w in 25" :key="w" :label="`第${w}周`" :value="String(w)" />
          </el-select>
        </el-form-item>
        <el-form-item label="班级">
          <el-select v-model="filters.classId" placeholder="选择班级" clearable filterable>
            <el-option-group v-for="grade in grades" :key="grade.id" :label="grade.name">
              <el-option v-for="cls in grade.classes" :key="cls.id" :label="cls.name" :value="String(cls.id)" />
            </el-option-group>
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchRecords">查询</el-button>
          <el-button @click="resetFilters">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- 记录列表 -->
    <div class="card">
      <el-table :data="records" stripe v-loading="loading">
        <el-table-column prop="className" label="班级" width="120">
          <template #default="{ row }">
            {{ row.class?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="categoryName" label="评分项目" width="120">
          <template #default="{ row }">
            {{ row.category?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="细项" width="100">
          <template #default="{ row }">
            {{ row.item?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="得分" width="100">
          <template #default="{ row }">
            <span :class="getScoreClass(row.score, row.maxScore)">
              {{ row.score?.toFixed(1) || '0' }} / {{ row.maxScore?.toFixed(0) || '100' }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="评分人" width="100">
          <template #default="{ row }">
            {{ row.scorer?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="reason" label="说明" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.reason || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="照片" width="80">
          <template #default="{ row }">
            <el-image
              v-if="row.photoUrl"
              :src="row.photoUrl"
              :preview-src-list="[row.photoUrl]"
              fit="cover"
              style="width: 50px; height: 50px; cursor: pointer"
            />
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column label="评分时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.scoreDate) }}
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-if="!loading && records.length === 0" description="暂无评分记录" />

      <el-pagination
        v-if="pagination.total > 0"
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next"
        @size-change="fetchRecords"
        @current-change="fetchRecords"
        style="margin-top: 20px; justify-content: flex-end"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { request } from '@/api'

interface Record {
  id: number
  class: { name: string }
  category: { name: string }
  item?: { name: string }
  score: number
  maxScore: number
  scorer: { name: string }
  reason: string
  photoUrl: string
  scoreDate: string
}

interface Grade {
  id: number
  name: string
  classes: { id: number; name: string }[]
}

const loading = ref(false)
const records = ref<Record[]>([])
const grades = ref<Grade[]>([])

const filters = reactive({
  semester: '',
  weekNumber: '',
  classId: '',
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
})

const formatDate = (dateStr: string) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

const getScoreClass = (score: number, maxScore: number) => {
  if (!maxScore) return ''
  const percentage = (score / maxScore) * 100
  if (percentage >= 90) return 'score-high'
  if (percentage >= 70) return 'score-medium'
  return 'score-low'
}

const fetchRecords = async () => {
  loading.value = true
  try {
    const params = new URLSearchParams()
    params.append('page', String(pagination.page))
    params.append('page_size', String(pagination.pageSize))

    if (filters.semester) params.append('semester', filters.semester)
    if (filters.weekNumber) params.append('week_number', filters.weekNumber)
    if (filters.classId) params.append('class_id', filters.classId)

    const res = await request.get<{ data: { list: Record[]; total: number } }>(`/scores/records?${params}`)
    records.value = res.data?.list || []
    pagination.total = res.data?.total || 0
  } catch (error) {
    records.value = []
    pagination.total = 0
  } finally {
    loading.value = false
  }
}

const fetchGrades = async () => {
  try {
    const res = await request.get<{ data: Grade[] }>('/classes/grades')
    grades.value = res.data || []
  } catch (error) {
    grades.value = []
  }
}

const resetFilters = () => {
  filters.semester = ''
  filters.weekNumber = ''
  filters.classId = ''
  pagination.page = 1
  fetchRecords()
}

onMounted(() => {
  fetchRecords()
  fetchGrades()
})
</script>

<style scoped lang="scss">
.score-high { color: #67c23a; font-weight: bold; }
.score-medium { color: #e6a23c; }
.score-low { color: #f56c6c; font-weight: bold; }
</style>
