<template>
  <div class="page-container">
    <h2 class="page-title">系统概览</h2>

    <!-- 统计卡片 -->
    <el-row :gutter="20" class="stat-row">
      <el-col :xs="12" :sm="6">
        <div class="card stat-card">
          <div class="stat-value">{{ stats.totalClasses }}</div>
          <div class="stat-label">班级总数</div>
        </div>
      </el-col>
      <el-col :xs="12" :sm="6">
        <div class="card stat-card">
          <div class="stat-value">{{ stats.totalStudents }}</div>
          <div class="stat-label">学生总数</div>
        </div>
      </el-col>
      <el-col :xs="12" :sm="6">
        <div class="card stat-card">
          <div class="stat-value">{{ stats.totalTeachers }}</div>
          <div class="stat-label">教师总数</div>
        </div>
      </el-col>
      <el-col :xs="12" :sm="6">
        <div class="card stat-card">
          <div class="stat-value">{{ stats.weekRecords }}</div>
          <div class="stat-label">本周评分</div>
        </div>
      </el-col>
    </el-row>

    <!-- 快捷操作 -->
    <div class="card">
      <h3 class="card-title">快捷操作</h3>
      <el-row :gutter="20">
        <el-col :xs="12" :sm="6" :md="4" v-for="action in quickActions" :key="action.path">
          <div class="quick-action" @click="router.push(action.path)">
            <el-icon :size="32" :color="action.color">
              <component :is="action.icon" />
            </el-icon>
            <span>{{ action.name }}</span>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 最近评分记录 -->
    <div class="card">
      <h3 class="card-title">最近评分记录</h3>
      <el-table :data="recentRecords" stripe style="width: 100%">
        <el-table-column prop="class.name" label="班级" width="120" />
        <el-table-column prop="category.name" label="评分项目" width="120" />
        <el-table-column prop="score" label="得分" width="80" />
        <el-table-column prop="scorer.name" label="评分人" width="100" />
        <el-table-column prop="reason" label="说明" show-overflow-tooltip />
        <el-table-column prop="scoreDate" label="评分时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.scoreDate) }}
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { request } from '@/api'

const router = useRouter()

interface DashboardStats {
  totalClasses: number
  totalStudents: number
  totalTeachers: number
  todayRecords: number
  weekRecords: number
  semesterRecords: number
}

interface ScoreRecord {
  id: number
  class: { name: string }
  category: { name: string }
  score: number
  scorer: { name: string }
  reason: string
  scoreDate: string
}

const stats = ref<DashboardStats>({
  totalClasses: 0,
  totalStudents: 0,
  totalTeachers: 0,
  todayRecords: 0,
  weekRecords: 0,
  semesterRecords: 0,
})

const recentRecords = ref<ScoreRecord[]>([])

const quickActions = [
  { name: '课堂评分', path: '/score?category=classroom', icon: 'Edit', color: '#409eff' },
  { name: '卫生评分', path: '/score?category=hygiene', icon: 'Brush', color: '#67c23a' },
  { name: '行政巡查', path: '/score?category=inspection', icon: 'View', color: '#e6a23c' },
  { name: '眼操评分', path: '/score?category=eye_exercise', icon: 'View', color: '#f56c6c' },
  { name: '跑操评分', path: '/score?category=morning_run', icon: 'Timer', color: '#909399' },
  { name: '周统计', path: '/stats/weekly', icon: 'DataAnalysis', color: '#409eff' },
]

const formatDate = (dateStr: string) => {
  return new Date(dateStr).toLocaleString('zh-CN')
}

const fetchDashboardData = async () => {
  try {
    const res = await request.get<{ data: DashboardStats }>('/stats/dashboard')
    stats.value = res.data
  } catch (error) {
    // 错误已处理
  }
}

const fetchRecentRecords = async () => {
  try {
    const res = await request.get<{ data: { list: ScoreRecord[] } }>('/scores/records?page_size=5')
    recentRecords.value = res.data.list
  } catch (error) {
    // 错误已处理
  }
}

onMounted(() => {
  fetchDashboardData()
  fetchRecentRecords()
})
</script>

<style scoped lang="scss">
.stat-row {
  margin-bottom: 20px;
}

.card-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 15px;
}

.quick-action {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px;
  cursor: pointer;
  border-radius: 8px;
  transition: all 0.3s;

  &:hover {
    background: #f5f7fa;
  }

  span {
    margin-top: 10px;
    font-size: 14px;
    color: #606266;
  }
}
</style>
