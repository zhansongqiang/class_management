<template>
  <div class="page-container">
    <h2 class="page-title">评比标准管理</h2>

    <!-- 当前规则展示 -->
    <div class="card">
      <div class="card-header">
        <span>当前学期评选标准（2025-2026学年第二学期）</span>
        <el-button type="primary" size="small" @click="openAddRule">添加规则</el-button>
      </div>

      <el-alert type="info" :closable="false" style="margin-bottom: 20px;">
        <template #title>
          <strong>评选说明</strong>
        </template>
        <ul style="margin: 5px 0; padding-left: 20px;">
          <li><strong>文明班</strong>：得分率达到最低标准的班级即可获得</li>
          <li><strong>双优班</strong>：得分率达到最低标准且年级排名在前N名的班级可获得</li>
          <li>得分率 = 班级总得分 / 班级满分 × 100%</li>
        </ul>
      </el-alert>

      <el-row :gutter="20">
        <el-col :span="12" v-for="rule in activeRules" :key="rule.id">
          <div class="rule-card" :class="rule.awardType === '双优班' ? 'excellent' : 'civilized'">
            <div class="rule-header">
              <el-tag :type="rule.awardType === '双优班' ? 'danger' : 'success'" size="large">
                {{ rule.awardType }}
              </el-tag>
              <el-switch v-model="rule.isActive" @change="toggleRuleStatus(rule)" />
            </div>
            <div class="rule-content">
              <div class="rule-item">
                <span class="label">最低得分率:</span>
                <span class="value highlight">{{ rule.minScore }}%</span>
              </div>
              <div class="rule-item" v-if="rule.maxRank > 0">
                <span class="label">年级排名要求:</span>
                <span class="value">前 {{ rule.maxRank }} 名</span>
              </div>
              <div class="rule-item" v-else>
                <span class="label">年级排名要求:</span>
                <span class="value">不限制</span>
              </div>
              <div class="rule-item">
                <span class="label">适用年级:</span>
                <span class="value">{{ rule.gradeLevel || '全部年级' }}</span>
              </div>
            </div>
            <div class="rule-footer">
              <el-button type="primary" link size="small" @click="editRule(rule)">编辑</el-button>
              <el-button type="danger" link size="small" @click="deleteRule(rule)">删除</el-button>
            </div>
          </div>
        </el-col>
      </el-row>

      <el-empty v-if="activeRules.length === 0" description="暂无评选规则，请添加" />
    </div>

    <!-- 添加/编辑规则对话框 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑规则' : '添加规则'" width="500px">
      <el-form :model="ruleForm" :rules="ruleRules" ref="ruleFormRef" label-width="120px">
        <el-form-item label="规则名称" prop="name">
          <el-input v-model="ruleForm.name" placeholder="如：文明班评选标准" />
        </el-form-item>
        <el-form-item label="评奖类型" prop="awardType">
          <el-select v-model="ruleForm.awardType" placeholder="选择类型" style="width: 100%">
            <el-option label="文明班" value="文明班" />
            <el-option label="双优班" value="双优班" />
          </el-select>
        </el-form-item>
        <el-form-item label="最低得分率" prop="minScore">
          <el-input-number
            v-model="ruleForm.minScore"
            :min="0"
            :max="100"
            :precision="0"
            style="width: 100%"
          />
          <div class="form-tip">班级得分率达到此标准才有资格获奖</div>
        </el-form-item>
        <el-form-item label="年级排名要求" prop="maxRank">
          <el-input-number
            v-model="ruleForm.maxRank"
            :min="0"
            :max="50"
            :precision="0"
            style="width: 100%"
          />
          <div class="form-tip">0表示不限制排名，大于0表示年级排名需在前N名</div>
        </el-form-item>
        <el-form-item label="适用年级">
          <el-select v-model="ruleForm.gradeLevel" placeholder="全部年级" clearable style="width: 100%">
            <el-option v-for="grade in grades" :key="grade.id" :label="grade.name" :value="grade.name" />
          </el-select>
        </el-form-item>
        <el-form-item label="适用学期" prop="semester">
          <el-select v-model="ruleForm.semester" placeholder="选择学期" style="width: 100%">
            <el-option label="2025-2026学年第二学期" value="2025-2026-2" />
            <el-option label="2025-2026学年第一学期" value="2025-2026-1" />
          </el-select>
        </el-form-item>
        <el-form-item label="说明">
          <el-input v-model="ruleForm.description" type="textarea" :rows="2" placeholder="规则说明（可选）" />
        </el-form-item>
        <el-form-item label="启用状态">
          <el-switch v-model="ruleForm.isActive" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveRule" :loading="saving">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { request } from '@/api'

interface AwardRule {
  id: number
  name: string
  awardType: string
  gradeLevel: string
  minScore: number
  maxRank: number
  scoreRatio: number
  semester: string
  description: string
  isActive: boolean
}

interface Grade {
  id: number
  name: string
}

const loading = ref(false)
const saving = ref(false)
const rules = ref<AwardRule[]>([])
const grades = ref<Grade[]>([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const ruleFormRef = ref<FormInstance>()

const activeRules = computed(() => rules.value.filter(r => r.isActive))

const ruleForm = reactive({
  id: 0,
  name: '',
  awardType: '',
  gradeLevel: '',
  minScore: 90,
  maxRank: 0,
  scoreRatio: 1,
  semester: '2025-2026-2',
  description: '',
  isActive: true,
})

const ruleRules: FormRules = {
  name: [{ required: true, message: '请输入规则名称', trigger: 'blur' }],
  awardType: [{ required: true, message: '请选择评奖类型', trigger: 'change' }],
  minScore: [{ required: true, message: '请输入最低得分率', trigger: 'blur' }],
  semester: [{ required: true, message: '请选择适用学期', trigger: 'change' }],
}

const fetchRules = async () => {
  loading.value = true
  try {
    const res = await request.get<{ data: AwardRule[] }>('/awards/rules')
    rules.value = res.data || []
  } catch (error) {
    rules.value = []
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

const openAddRule = () => {
  isEdit.value = false
  Object.assign(ruleForm, {
    id: 0,
    name: '',
    awardType: '',
    gradeLevel: '',
    minScore: 90,
    maxRank: 0,
    scoreRatio: 1,
    semester: '2025-2026-2',
    description: '',
    isActive: true,
  })
  dialogVisible.value = true
}

const editRule = (row: AwardRule) => {
  isEdit.value = true
  Object.assign(ruleForm, {
    id: row.id,
    name: row.name,
    awardType: row.awardType,
    gradeLevel: row.gradeLevel,
    minScore: row.minScore,
    maxRank: row.maxRank,
    scoreRatio: row.scoreRatio || 1,
    semester: row.semester,
    description: row.description,
    isActive: row.isActive,
  })
  dialogVisible.value = true
}

const saveRule = async () => {
  if (!ruleFormRef.value) return

  try {
    await ruleFormRef.value.validate()
  } catch {
    return
  }

  saving.value = true
  try {
    if (isEdit.value) {
      await request.put(`/awards/rules/${ruleForm.id}`, {
        name: ruleForm.name,
        award_type: ruleForm.awardType,
        grade_level: ruleForm.gradeLevel,
        min_score: ruleForm.minScore,
        max_rank: ruleForm.maxRank,
        score_ratio: ruleForm.scoreRatio,
        semester: ruleForm.semester,
        description: ruleForm.description,
        is_active: ruleForm.isActive,
      })
      ElMessage.success('修改成功')
    } else {
      await request.post('/awards/rules', {
        name: ruleForm.name,
        award_type: ruleForm.awardType,
        grade_level: ruleForm.gradeLevel,
        min_score: ruleForm.minScore,
        max_rank: ruleForm.maxRank,
        score_ratio: ruleForm.scoreRatio,
        semester: ruleForm.semester,
        description: ruleForm.description,
      })
      ElMessage.success('添加成功')
    }
    dialogVisible.value = false
    fetchRules()
  } catch (error) {
    // 错误已处理
  } finally {
    saving.value = false
  }
}

const deleteRule = async (row: AwardRule) => {
  await ElMessageBox.confirm(`确定删除规则「${row.name}」吗？`, '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  })

  try {
    await request.delete(`/awards/rules/${row.id}`)
    ElMessage.success('删除成功')
    fetchRules()
  } catch (error) {
    // 错误已处理
  }
}

const toggleRuleStatus = async (rule: AwardRule) => {
  try {
    await request.put(`/awards/rules/${rule.id}`, {
      name: rule.name,
      award_type: rule.awardType,
      grade_level: rule.gradeLevel,
      min_score: rule.minScore,
      max_rank: rule.maxRank,
      score_ratio: rule.scoreRatio || 1,
      semester: rule.semester,
      description: rule.description,
      is_active: rule.isActive,
    })
    ElMessage.success(rule.isActive ? '已启用' : '已禁用')
  } catch (error) {
    rule.isActive = !rule.isActive
  }
}

onMounted(() => {
  fetchRules()
  fetchGrades()
})
</script>

<style scoped lang="scss">
.card {
  background: #fff;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
  font-size: 16px;
  font-weight: 500;
}

.rule-card {
  border-radius: 12px;
  padding: 20px;
  margin-bottom: 15px;
  transition: all 0.3s;

  &.civilized {
    background: linear-gradient(135deg, #e8f5e9 0%, #f1f8e9 100%);
    border: 2px solid #a5d6a7;
  }

  &.excellent {
    background: linear-gradient(135deg, #fff3e0 0%, #fff8e1 100%);
    border: 2px solid #ffcc80;
  }

  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  }

  .rule-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 15px;
  }

  .rule-content {
    margin-bottom: 15px;

    .rule-item {
      display: flex;
      align-items: center;
      margin-bottom: 8px;

      .label {
        color: #606266;
        width: 120px;
      }

      .value {
        font-weight: 500;
        color: #303133;

        &.highlight {
          font-size: 20px;
          color: #409eff;
        }
      }
    }
  }

  .rule-footer {
    display: flex;
    justify-content: flex-end;
    border-top: 1px solid #eee;
    padding-top: 10px;
  }
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 5px;
}
</style>
