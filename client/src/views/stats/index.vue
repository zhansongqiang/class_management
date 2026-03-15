<template>
  <div class="page-container">
    <h2 class="page-title">统计分析</h2>

    <!-- 快捷入口 -->
    <div class="card">
      <h3 class="card-title">选择统计类型</h3>
      <el-row :gutter="20">
        <el-col :xs="24" :sm="8" :md="8">
          <div class="stat-entry" @click="router.push('/stats/weekly')">
            <el-icon :size="48" color="#409eff"><Calendar /></el-icon>
            <h4>周统计</h4>
            <p>查看每周评分排名情况</p>
          </div>
        </el-col>
        <el-col :xs="24" :sm="8" :md="8">
          <div class="stat-entry" @click="router.push('/stats/monthly')">
            <el-icon :size="48" color="#67c23a"><TrendCharts /></el-icon>
            <h4>月统计</h4>
            <p>查看每月评分汇总数据</p>
          </div>
        </el-col>
        <el-col :xs="24" :sm="8" :md="8">
          <div class="stat-entry" @click="router.push('/stats/semester')">
            <el-icon :size="48" color="#e6a23c"><DataAnalysis /></el-icon>
            <h4>学期统计</h4>
            <p>查看学期综合统计数据</p>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 数据概览 -->
    <div class="card">
      <h3 class="card-title">数据概览</h3>
      <el-row :gutter="20">
        <el-col :xs="12" :sm="6">
          <div class="overview-item">
            <div class="overview-value">{{ stats.totalClasses }}</div>
            <div class="overview-label">班级总数</div>
          </div>
        </el-col>
        <el-col :xs="12" :sm="6">
          <div class="overview-item">
            <div class="overview-value">{{ stats.todayRecords }}</div>
            <div class="overview-label">今日评分</div>
          </div>
        </el-col>
        <el-col :xs="12" :sm="6">
          <div class="overview-item">
            <div class="overview-value">{{ stats.weekRecords }}</div>
            <div class="overview-label">本周评分</div>
          </div>
        </el-col>
        <el-col :xs="12" :sm="6">
          <div class="overview-item">
            <div class="overview-value">{{ stats.semesterRecords }}</div>
            <div class="overview-label">本学期评分</div>
          </div>
        </el-col>
      </el-row>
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

const stats = ref<DashboardStats>({
  totalClasses: 0,
  totalStudents: 0,
  totalTeachers: 0,
  todayRecords: 0,
  weekRecords: 0,
  semesterRecords: 0,
})

const fetchStats = async () => {
  try {
    const res = await request.get<{ data: DashboardStats }>('/stats/dashboard')
    stats.value = res.data
  } catch (error) {
    // 错误已处理
  }
}

onMounted(() => {
  fetchStats()
})
</script>

<style scoped lang="scss">
.card-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 20px;
  color: #303133;
}

.stat-entry {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 30px 20px;
  cursor: pointer;
  border-radius: 8px;
  transition: all 0.3s;
  border: 1px solid #eee;

  &:hover {
    background: #f5f7fa;
    border-color: #409eff;
    transform: translateY(-2px);
  }

  h4 {
    margin: 15px 0 8px;
    font-size: 18px;
    color: #303133;
  }

  p {
    font-size: 14px;
    color: #909399;
    text-align: center;
  }
}

.overview-item {
  text-align: center;
  padding: 20px;
  background: #f5f7fa;
  border-radius: 8px;

  .overview-value {
    font-size: 32px;
    font-weight: bold;
    color: #409eff;
  }

  .overview-label {
    font-size: 14px;
    color: #909399;
    margin-top: 8px;
  }
}
</style>
