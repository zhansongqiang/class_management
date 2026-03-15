<template>
  <div class="page-container">
    <h2 class="page-title">评分录入</h2>

    <div class="card">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="评分日期" prop="scoreDate">
              <el-date-picker
                v-model="form.scoreDate"
                type="date"
                placeholder="选择日期"
                format="YYYY-MM-DD"
                value-format="YYYY-MM-DD"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="评分项目" prop="categoryId">
              <el-select v-model="form.categoryId" placeholder="选择评分项目" style="width: 100%" @change="handleCategoryChange">
                <el-option
                  v-for="cat in categories"
                  :key="cat.id"
                  :label="cat.name"
                  :value="cat.id"
                />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="选择班级" prop="classId">
          <el-select v-model="form.classId" placeholder="选择班级" filterable style="width: 100%">
            <el-option-group v-for="grade in grades" :key="grade.id" :label="grade.name">
              <el-option
                v-for="cls in grade.classes"
                :key="cls.id"
                :label="cls.name"
                :value="cls.id"
              />
            </el-option-group>
          </el-select>
        </el-form-item>

        <!-- 评分细项 -->
        <div v-if="currentCategory?.items?.length" class="score-items">
          <h4>评分细项</h4>

          <!-- 考勤特殊输入：迟到人数 -->
          <div v-if="currentCategory?.code === 'attendance'" class="attendance-input">
            <el-alert type="info" :closable="false" style="margin-bottom: 15px;">
              满分20分，迟到一人扣0.2分
            </el-alert>
            <el-form-item label="迟到人数">
              <el-input-number
                v-model="lateCount"
                :min="0"
                :max="100"
                :step="1"
                @change="calculateAttendanceScore"
              />
              <span style="margin-left: 15px; color: #606266;">
                扣分: <strong style="color: #f56c6c;">{{ (lateCount * 0.2).toFixed(1) }}</strong> 分
                | 得分: <strong style="color: #67c23a;">{{ Math.max(0, 20 - lateCount * 0.2).toFixed(1) }}</strong> 分
              </span>
            </el-form-item>
          </div>

          <!-- 其他类别常规输入 -->
          <el-row :gutter="20" v-if="currentCategory?.code !== 'attendance'">
            <el-col :span="8" v-for="item in currentCategory.items" :key="item.id">
              <div class="score-item">
                <span class="item-name">{{ item.name }}</span>
                <el-input-number
                  v-model="itemScores[item.id]"
                  :min="0"
                  :max="item.maxScore"
                  :precision="1"
                  size="small"
                />
                <span class="max-score">/ {{ item.maxScore }}</span>
              </div>
            </el-col>
          </el-row>
        </div>

        <!-- 加分项目特殊输入 -->
        <div v-if="currentCategory?.code === 'bonus'" class="bonus-input">
          <el-alert type="success" :closable="false" style="margin-bottom: 15px;">
            加分项目：输入本次加分值
          </el-alert>
          <el-form-item label="加分分值">
            <el-input-number
              v-model="bonusScore"
              :min="0"
              :max="50"
              :precision="1"
              :step="1"
            />
            <span style="margin-left: 15px; color: #67c23a;">
              加分: <strong>+{{ bonusScore }}</strong> 分
            </span>
          </el-form-item>
          <el-form-item label="加分原因" required>
            <el-input v-model="form.reason" type="textarea" :rows="2" placeholder="请说明加分原因（如：好人好事、竞赛获奖等）" />
          </el-form-item>
        </div>

        <el-form-item label="评分说明">
          <el-input v-model="form.reason" type="textarea" :rows="3" placeholder="请输入评分说明（可选）" />
        </el-form-item>

        <el-form-item label="拍照上传">
          <div class="photo-upload-area">
            <div v-if="form.photoUrl" class="photo-preview">
              <img :src="form.photoUrl" alt="评分照片" />
              <div class="photo-actions">
                <el-icon @click="form.photoUrl = ''"><Delete /></el-icon>
              </div>
            </div>
            <div v-else class="photo-buttons">
              <el-button type="primary" plain @click="openCamera">
                <el-icon><Camera /></el-icon>
                拍照
              </el-button>
              <el-upload
                :action="uploadUrl"
                :headers="uploadHeaders"
                :show-file-list="false"
                :on-success="handleUploadSuccess"
                :before-upload="beforeUpload"
                accept="image/*"
              >
                <el-button type="success" plain>
                  <el-icon><Upload /></el-icon>
                  选择文件
                </el-button>
              </el-upload>
            </div>
          </div>
        </el-form-item>

        <el-form-item>
          <el-button type="primary" :loading="loading" @click="handleSubmit">
            提交评分
          </el-button>
          <el-button @click="resetForm">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- 摄像头拍照对话框 -->
    <el-dialog v-model="cameraDialogVisible" title="拍照" width="640px" :before-close="closeCamera">
      <div class="camera-container">
        <video ref="videoRef" autoplay playsinline class="camera-video"></video>
        <canvas ref="canvasRef" style="display: none;"></canvas>
      </div>
      <template #footer>
        <el-button @click="closeCamera">取消</el-button>
        <el-button type="primary" @click="takePhoto" :loading="capturing">拍照</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { request } from '@/api'

interface ScoreItem {
  id: number
  name: string
  maxScore: number
}

interface Category {
  id: number
  name: string
  code: string
  maxScore: number
  items: ScoreItem[]
}

interface Grade {
  id: number
  name: string
  classes: { id: number; name: string }[]
}

const formRef = ref<FormInstance>()
const loading = ref(false)
const categories = ref<Category[]>([])
const grades = ref<Grade[]>([])
const itemScores = ref<Record<number, number>>({})
const lateCount = ref(0) // 迟到人数
const bonusScore = ref(0) // 加分值

// 摄像头相关
const cameraDialogVisible = ref(false)
const videoRef = ref<HTMLVideoElement | null>(null)
const canvasRef = ref<HTMLCanvasElement | null>(null)
const mediaStream = ref<MediaStream | null>(null)
const capturing = ref(false)

const form = reactive({
  scoreDate: new Date().toISOString().split('T')[0],
  categoryId: null as number | null,
  classId: null as number | null,
  reason: '',
  photoUrl: '',
})

const rules: FormRules = {
  scoreDate: [{ required: true, message: '请选择评分日期', trigger: 'change' }],
  categoryId: [{ required: true, message: '请选择评分项目', trigger: 'change' }],
  classId: [{ required: true, message: '请选择班级', trigger: 'change' }],
}

const currentCategory = computed(() => {
  return categories.value.find(c => c.id === form.categoryId)
})

const uploadUrl = '/api/scores/upload'
const uploadHeaders = computed(() => ({
  Authorization: `Bearer ${localStorage.getItem('token')}`,
}))

const beforeUpload = (file: File) => {
  const isImage = file.type.startsWith('image/')
  const isLt10M = file.size / 1024 / 1024 < 10

  if (!isImage) {
    ElMessage.error('只能上传图片文件')
    return false
  }
  if (!isLt10M) {
    ElMessage.error('图片大小不能超过10MB')
    return false
  }
  return true
}

const handleUploadSuccess = (response: { data: { url: string } }) => {
  if (response.data?.url) {
    form.photoUrl = response.data.url
    ElMessage.success('上传成功')
  }
}

const handleCategoryChange = () => {
  itemScores.value = {}
  lateCount.value = 0
  bonusScore.value = 0
  if (currentCategory.value?.items && currentCategory.value?.code !== 'attendance') {
    currentCategory.value.items.forEach(item => {
      itemScores.value[item.id] = item.maxScore
    })
  }
}

// 计算考勤分数
const calculateAttendanceScore = () => {
  // 满分20分，迟到一人扣0.2分
  const deduction = lateCount.value * 0.2
  const score = Math.max(0, 20 - deduction)
  if (currentCategory.value?.items?.length) {
    itemScores.value[currentCategory.value.items[0].id] = score
  }
}

// 摄像头相关方法
const openCamera = async () => {
  try {
    mediaStream.value = await navigator.mediaDevices.getUserMedia({
      video: { facingMode: 'environment', width: 640, height: 480 },
      audio: false,
    })
    cameraDialogVisible.value = true
    // 等待对话框渲染完成
    setTimeout(() => {
      if (videoRef.value && mediaStream.value) {
        videoRef.value.srcObject = mediaStream.value
      }
    }, 100)
  } catch (error) {
    ElMessage.error('无法访问摄像头，请检查权限设置')
    console.error('Camera error:', error)
  }
}

const closeCamera = () => {
  if (mediaStream.value) {
    mediaStream.value.getTracks().forEach(track => track.stop())
    mediaStream.value = null
  }
  cameraDialogVisible.value = false
}

const takePhoto = async () => {
  if (!videoRef.value || !canvasRef.value) return

  capturing.value = true
  const video = videoRef.value
  const canvas = canvasRef.value
  const ctx = canvas.getContext('2d')

  if (!ctx) {
    capturing.value = false
    return
  }

  canvas.width = video.videoWidth
  canvas.height = video.videoHeight
  ctx.drawImage(video, 0, 0, canvas.width, canvas.height)

  // 转换为 base64
  const imageData = canvas.toDataURL('image/jpeg', 0.8)

  try {
    const res = await request.post<{ data: { url: string } }>('/scores/capture', {
      image: imageData,
    })
    form.photoUrl = res.data.url
    ElMessage.success('拍照成功')
    closeCamera()
  } catch (error) {
    // 错误已处理
  } finally {
    capturing.value = false
  }
}

const fetchCategories = async () => {
  try {
    const res = await request.get<{ data: Category[] }>('/scores/categories')
    categories.value = res.data
  } catch (error) {
    // 错误已处理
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

const handleSubmit = async () => {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
  } catch {
    ElMessage.warning('请完善表单信息')
    return
  }

  // 加分项目必须填写原因
  if (currentCategory.value?.code === 'bonus' && !form.reason.trim()) {
    ElMessage.warning('加分项目必须填写加分原因')
    return
  }

  loading.value = true
  try {
    let totalScore = 0
    let maxScore = currentCategory.value?.maxScore || 100

    // 根据类别计算分数
    if (currentCategory.value?.code === 'attendance') {
      // 考勤：满分20分，迟到一人扣0.2分
      const deduction = lateCount.value * 0.2
      totalScore = Math.max(0, 20 - deduction)
      if (form.reason) {
        form.reason = `迟到${lateCount.value}人，扣${deduction.toFixed(1)}分。${form.reason}`
      } else {
        form.reason = `迟到${lateCount.value}人，扣${deduction.toFixed(1)}分`
      }
    } else if (currentCategory.value?.code === 'bonus') {
      // 加分项目
      totalScore = bonusScore.value
      maxScore = 0 // 加分无上限
    } else {
      // 其他类别：细项求和
      const items = currentCategory.value?.items || []
      if (items.length > 0 && Object.keys(itemScores.value).length > 0) {
        Object.values(itemScores.value).forEach(score => {
          totalScore += score
        })
      } else {
        totalScore = maxScore
      }
    }

    await request.post('/scores/records', {
      class_id: form.classId,
      category_id: form.categoryId,
      score: totalScore,
      max_score: maxScore,
      reason: form.reason,
      photo_url: form.photoUrl,
      score_date: form.scoreDate,
    })

    ElMessage.success('评分提交成功')
    resetForm()
  } catch (error) {
    // 错误已处理
  } finally {
    loading.value = false
  }
}

const resetForm = () => {
  formRef.value?.resetFields()
  form.photoUrl = ''
  itemScores.value = {}
  lateCount.value = 0
  bonusScore.value = 0
  form.scoreDate = new Date().toISOString().split('T')[0]
  form.reason = ''
}

onMounted(() => {
  fetchCategories()
  fetchGrades()
})

onUnmounted(() => {
  if (mediaStream.value) {
    mediaStream.value.getTracks().forEach(track => track.stop())
  }
})
</script>

<style scoped lang="scss">
.score-items {
  margin-bottom: 20px;
  padding: 15px;
  background: #f5f7fa;
  border-radius: 8px;

  h4 {
    margin-bottom: 15px;
    color: #606266;
  }

  .score-item {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 10px;

    .item-name {
      flex: 1;
      font-size: 14px;
    }

    .max-score {
      color: #909399;
      font-size: 12px;
    }
  }
}

.attendance-input {
  padding: 15px;
  background: #fff3e0;
  border-radius: 8px;
  border: 1px solid #ffcc80;
}

.bonus-input {
  padding: 15px;
  background: #e8f5e9;
  border-radius: 8px;
  border: 1px solid #a5d6a7;
}

.photo-upload-area {
  .photo-buttons {
    display: flex;
    gap: 10px;
  }
}

.photo-preview {
  position: relative;
  width: 200px;
  height: 150px;
  border-radius: 8px;
  overflow: hidden;

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .photo-actions {
    position: absolute;
    top: 0;
    right: 0;
    padding: 5px;
    background: rgba(0, 0, 0, 0.5);
    color: #fff;
    cursor: pointer;
  }
}

.camera-container {
  display: flex;
  justify-content: center;

  .camera-video {
    width: 100%;
    max-width: 600px;
    border-radius: 8px;
    background: #000;
  }
}
</style>
