<template>
  <div class="page-container">
    <h2 class="page-title">学期统计与评优</h2>

    <!-- 筛选条件 -->
    <div class="card">
      <el-form :inline="true" :model="filters">
        <el-form-item label="学期">
          <el-select v-model="filters.semester" placeholder="选择学期">
            <el-option label="2025-2026学年第二学期" value="2025-2026-2" />
            <el-option label="2025-2026学年第一学期" value="2025-2026-1" />
            <el-option label="2024-2025学年第二学期" value="2024-2025-2" />
            <el-option label="2024-2025学年第一学期" value="2024-2025-1" />
          </el-select>
        </el-form-item>
        <el-form-item label="评选周期">
          <el-select v-model="filters.periodType" placeholder="选择周期">
            <el-option label="学期总评" value="semester" />
            <el-option label="按周评选" value="week" />
            <el-option label="按月评选" value="month" />
          </el-select>
        </el-form-item>
        <el-form-item label="周次" v-if="filters.periodType === 'week'">
          <el-select v-model="filters.weekNumber" placeholder="选择周次">
            <el-option v-for="w in 25" :key="w" :label="`第${w}周`" :value="String(w)" />
          </el-select>
        </el-form-item>
        <el-form-item label="月份" v-if="filters.periodType === 'month'">
          <el-select v-model="filters.month" placeholder="选择月份">
            <el-option label="2026年3月" value="2026-03" />
            <el-option label="2026年4月" value="2026-04" />
            <el-option label="2026年5月" value="2026-05" />
            <el-option label="2026年6月" value="2026-06" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="success" @click="calculateAwards" :loading="calculating">
            <el-icon><Trophy /></el-icon>
            评选获奖班级
          </el-button>
          <el-button type="primary" @click="fetchStats">查询统计</el-button>
          <el-button @click="exportData">导出</el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- 年级获奖统计图表 -->
    <div class="card" v-if="gradeStats.length > 0" style="margin-bottom: 20px;">
      <h3 class="card-title">
        <el-icon><DataAnalysis /></el-icon>
        各年级获奖情况统计
      </h3>
      <div class="chart-container">
        <div class="grade-stat-card" v-for="stat in gradeStats" :key="stat.gradeId">
          <div class="grade-name">{{ stat.gradeName }}</div>
          <div class="stat-row">
            <div class="stat-item civilized">
              <div class="stat-value">{{ stat.civilizedCount }}</div>
              <div class="stat-label">文明班</div>
            </div>
            <div class="stat-item excellent">
              <div class="stat-value">{{ stat.doubleExcellentCount }}</div>
              <div class="stat-label">双优班</div>
            </div>
            <div class="stat-item total">
              <div class="stat-value">{{ stat.totalClasses }}</div>
              <div class="stat-label">总班级</div>
            </div>
          </div>
          <el-progress
            :percentage="getAwardPercentage(stat)"
            :stroke-width="10"
            :color="getProgressColor(getAwardPercentage(stat))"
          >
            <span>{{ getAwardPercentage(stat) }}% 获奖</span>
          </el-progress>
        </div>
      </div>
    </div>

    <!-- 获奖班级展示 -->
    <div class="card award-section" v-if="awardedClasses.length > 0" style="margin-bottom: 20px;">
      <h3 class="card-title">
        <el-icon style="color: #e6a23c;"><Trophy /></el-icon>
        获奖班级 ({{ awardedClasses.length }}个)
      </h3>
      <el-row :gutter="15">
        <el-col :xs="24" :sm="12" :md="8" :lg="6" v-for="cls in awardedClasses" :key="`${cls.classId}-${cls.awardType}`">
          <div class="award-card" :class="cls.awardType === '双优班' ? 'double-excellent' : 'civilized'">
            <div class="award-badge">
              <el-icon :size="24"><Trophy /></el-icon>
            </div>
            <div class="award-info">
              <div class="award-type">{{ cls.awardType }}</div>
              <div class="class-name">{{ cls.gradeName }} {{ cls.className }}</div>
              <div class="award-score">
                得分率: {{ cls.scoreRatio.toFixed(1) }}%
                <el-tag size="small" :type="cls.rank === 1 ? 'danger' : cls.rank <= 3 ? 'warning' : 'success'">
                  第{{ cls.rank }}名
                </el-tag>
              </div>
            </div>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 未获奖班级 -->
    <div class="card" v-if="notAwardedClasses.length > 0" style="margin-bottom: 20px;">
      <h3 class="card-title">
        <el-icon><Warning /></el-icon>
        未获奖班级 ({{ notAwardedClasses.length }}个)
      </h3>
      <el-table :data="notAwardedClasses" stripe max-height="300">
        <el-table-column prop="gradeName" label="年级" width="100" />
        <el-table-column prop="className" label="班级" width="120" />
        <el-table-column prop="rank" label="年级排名" width="100">
          <template #default="{ row }">
            <el-tag :type="row.rank <= 5 ? 'warning' : 'info'" size="small">第{{ row.rank }}名</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="scoreRatio" label="得分率" width="150">
          <template #default="{ row }">
            <el-progress :percentage="Math.round(row.scoreRatio)" :stroke-width="8" />
          </template>
        </el-table-column>
        <el-table-column label="差距分析">
          <template #default="{ row }">
            <span v-if="row.scoreRatio < 90">
              距文明班标准还差 {{ (90 - row.scoreRatio).toFixed(1) }}%
            </span>
            <span v-else-if="row.scoreRatio < 95">
              得分率已达标，需提升排名
            </span>
            <span v-else>
              表现优秀，继续努力
            </span>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 统计表格 -->
    <div class="card">
      <h3 class="card-title">详细统计排名</h3>
      <el-table :data="stats" stripe v-loading="loading">
        <el-table-column prop="rank" label="排名" width="80" fixed>
          <template #default="{ row }">
            <el-tag v-if="row.rank <= 3" :type="getRankType(row.rank)" size="small">
              {{ row.rank }}
            </el-tag>
            <span v-else>{{ row.rank }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="gradeName" label="年级" width="100" />
        <el-table-column prop="className" label="班级" width="120" />
        <el-table-column prop="totalScore" label="总得分" width="100" sortable>
          <template #default="{ row }">
            <span class="score">{{ row.totalScore?.toFixed(1) || '0.0' }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="avgScore" label="平均得分率" width="120">
          <template #default="{ row }">
            {{ row.avgScore ? row.avgScore.toFixed(1) + '%' : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="weekCount" label="评分周数" width="100" />
        <el-table-column label="获奖情况" width="180">
          <template #default="{ row }">
            <template v-for="award in getClassAwards(row.classId)" :key="award.awardType">
              <el-tag :type="award.awardType === '双优班' ? 'danger' : 'success'" size="small" style="margin-right: 5px;">
                {{ award.awardType }}
              </el-tag>
            </template>
            <span v-if="getClassAwards(row.classId).length === 0" style="color: #909399;">-</span>
          </template>
        </el-table-column>
        <el-table-column label="得分率" width="180">
          <template #default="{ row }">
            <el-progress
              v-if="row.avgScore"
              :percentage="Math.min(Math.round(row.avgScore), 100)"
              :color="getProgressColor(row.avgScore)"
            />
            <span v-else>-</span>
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-if="!loading && stats.length === 0" description="暂无数据" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Trophy, DataAnalysis, Warning } from '@element-plus/icons-vue'
import { request } from '@/api'

interface Stat {
  rank: number
  classId: number
  className: string
  gradeName: string
  totalScore: number
  avgScore: number
  weekCount: number
  awardCount: number
}

interface Grade {
  id: number
  name: string
}

interface AwardResult {
  classId: number
  className: string
  gradeName: string
  gradeId: number
  awardType: string
  ruleName: string
  scoreRatio: number
  rank: number
  isAwarded: boolean
}

interface GradeStat {
  gradeId: number
  gradeName: string
  totalClasses: number
  civilizedCount: number
  doubleExcellentCount: number
}

const loading = ref(false)
const calculating = ref(false)
const stats = ref<Stat[]>([])
const grades = ref<Grade[]>([])
const awardedClasses = ref<AwardResult[]>([])
const notAwardedClasses = ref<AwardResult[]>([])
const gradeStats = ref<GradeStat[]>([])

const filters = reactive({
  semester: getCurrentSemester(),
  periodType: 'semester',
  weekNumber: '',
  month: '',
})

// 获取当前学期
function getCurrentSemester(): string {
  const now = new Date()
  const year = now.getFullYear()
  const month = now.getMonth() + 1

  if (month >= 9 && month <= 12) {
    return `${year}-${year + 1}-1`
  } else if (month >= 1 && month <= 2) {
    return `${year - 1}-${year}-1`
  } else {
    return `${year - 1}-${year}-2`
  }
}

const getRankType = (rank: number) => {
  if (rank === 1) return 'danger'
  if (rank === 2) return 'warning'
  return 'success'
}

const getProgressColor = (percentage: number) => {
  if (percentage >= 90) return '#67c23a'
  if (percentage >= 70) return '#e6a23c'
  return '#f56c6c'
}

const getAwardPercentage = (stat: GradeStat) => {
  if (stat.totalClasses === 0) return 0
  return Math.round((stat.civilizedCount + stat.doubleExcellentCount) / stat.totalClasses * 100)
}

const getClassAwards = (classId: number) => {
  return awardedClasses.value.filter(a => a.classId === classId)
}

const fetchGrades = async () => {
  try {
    const res = await request.get<{ data: Grade[] }>('/classes/grades')
    grades.value = res.data
  } catch (error) {
    // 错误已处理
  }
}

const fetchStats = async () => {
  if (!filters.semester) {
    ElMessage.warning('请选择学期')
    return
  }

  loading.value = true
  try {
    const params = new URLSearchParams()
    params.append('semester', filters.semester)

    const res = await request.get<{ data: Stat[] }>(`/stats/semester?${params}`)
    stats.value = res.data || []
  } catch (error) {
    stats.value = []
  } finally {
    loading.value = false
  }
}

const calculateAwards = async () => {
  if (!filters.semester) {
    ElMessage.warning('请选择学期')
    return
  }

  if (filters.periodType === 'week' && !filters.weekNumber) {
    ElMessage.warning('请选择周次')
    return
  }

  if (filters.periodType === 'month' && !filters.month) {
    ElMessage.warning('请选择月份')
    return
  }

  calculating.value = true
  try {
    const params = new URLSearchParams()
    params.append('semester', filters.semester)
    params.append('period_type', filters.periodType)

    if (filters.periodType === 'week') {
      params.append('period_value', filters.weekNumber)
    } else if (filters.periodType === 'month') {
      params.append('period_value', filters.month)
    }

    const res = await request.get<{ data: {
      awarded: AwardResult[]
      notAwarded: AwardResult[]
      gradeStats: GradeStat[]
    } }>(`/awards/calculate?${params}`)

    awardedClasses.value = res.data.awarded || []
    notAwardedClasses.value = res.data.notAwarded || []
    gradeStats.value = res.data.gradeStats || []

    const totalAwarded = awardedClasses.value.length
    const civilized = awardedClasses.value.filter(a => a.awardType === '文明班').length
    const excellent = awardedClasses.value.filter(a => a.awardType === '双优班').length

    ElMessage.success(`评选完成！文明班 ${civilized} 个，双优班 ${excellent} 个，共 ${totalAwarded} 个班级获奖`)
  } catch (error: any) {
    ElMessage.error(error.message || '评选失败')
    awardedClasses.value = []
    notAwardedClasses.value = []
    gradeStats.value = []
  } finally {
    calculating.value = false
  }
}

const exportData = () => {
  if (stats.value.length === 0) {
    ElMessage.warning('暂无数据可导出')
    return
  }

  const headers = ['排名', '年级', '班级', '总得分', '平均得分率', '评分周数', '获奖情况']
  const rows = stats.value.map(item => {
    const classAwards = getClassAwards(item.classId).map(a => a.awardType).join('/')
    return [
      item.rank,
      item.gradeName,
      item.className,
      item.totalScore?.toFixed(1) || '0',
      item.avgScore ? item.avgScore.toFixed(1) + '%' : '-',
      item.weekCount || 0,
      classAwards || '无'
    ]
  })

  const csv = [headers.join(','), ...rows.map(r => r.join(','))].join('\n')
  const blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `学期统计_${filters.semester}.csv`
  a.click()
  URL.revokeObjectURL(url)

  ElMessage.success('导出成功')
}

onMounted(() => {
  fetchGrades()
  fetchStats()
})
</script>

<style scoped lang="scss">
.card-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 15px;
  display: flex;
  align-items: center;
  gap: 8px;
}

.score {
  font-weight: bold;
  color: #409eff;
}

.award-section {
  background: linear-gradient(135deg, #fff9e6 0%, #fff 100%);
}

.chart-container {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 15px;
}

.grade-stat-card {
  background: #f5f7fa;
  border-radius: 8px;
  padding: 15px;

  .grade-name {
    font-size: 16px;
    font-weight: bold;
    color: #303133;
    margin-bottom: 10px;
    text-align: center;
  }

  .stat-row {
    display: flex;
    justify-content: space-around;
    margin-bottom: 10px;

    .stat-item {
      text-align: center;

      .stat-value {
        font-size: 24px;
        font-weight: bold;
      }

      .stat-label {
        font-size: 12px;
        color: #909399;
      }

      &.civilized .stat-value {
        color: #67c23a;
      }

      &.excellent .stat-value {
        color: #e6a23c;
      }

      &.total .stat-value {
        color: #409eff;
      }
    }
  }
}

.award-card {
  display: flex;
  align-items: center;
  padding: 12px;
  border-radius: 10px;
  margin-bottom: 15px;
  transition: transform 0.2s;

  &:hover {
    transform: translateY(-2px);
  }

  &.civilized {
    background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
    border: 1px solid #a5d6a7;
  }

  &.double-excellent {
    background: linear-gradient(135deg, #fff3e0 0%, #ffe0b2 100%);
    border: 1px solid #ffcc80;
  }

  .award-badge {
    width: 45px;
    height: 45px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 50%;
    margin-right: 12px;
    color: white;

    .civilized & {
      background: #4caf50;
    }

    .double-excellent & {
      background: #ff9800;
    }
  }

  .award-info {
    flex: 1;

    .award-type {
      font-size: 12px;
      font-weight: bold;
      color: #303133;
    }

    .class-name {
      font-size: 14px;
      font-weight: bold;
      color: #303133;
      margin: 2px 0;
    }

    .award-score {
      font-size: 11px;
      color: #606266;
      display: flex;
      align-items: center;
      gap: 5px;
    }
  }
}
</style>
