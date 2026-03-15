<template>
  <div class="page-container">
    <h2 class="page-title">数据备份与恢复</h2>

    <!-- 数据导出 -->
    <div class="card">
      <h3 class="card-title">
        <el-icon><Download /></el-icon>
        数据导出
      </h3>
      <div class="section-content">
        <p class="description">导出当前系统数据库文件，可用于备份或迁移到其他服务器。</p>
        <el-button type="primary" @click="exportDatabase" :loading="exporting">
          <el-icon><Download /></el-icon>
          导出数据库
        </el-button>
      </div>
    </div>

    <!-- 数据恢复 -->
    <div class="card" style="margin-top: 20px;">
      <h3 class="card-title">
        <el-icon><Upload /></el-icon>
        数据恢复
      </h3>
      <div class="section-content">
        <el-alert
          title="警告"
          type="warning"
          :closable="false"
          style="margin-bottom: 20px;"
        >
          <template #default>
            <p>恢复数据库将<strong>覆盖当前所有数据</strong>，此操作不可逆！</p>
            <p>建议在恢复前先导出当前数据库作为备份。</p>
          </template>
        </el-alert>

        <el-upload
          ref="uploadRef"
          :auto-upload="false"
          :limit="1"
          accept=".db"
          :on-change="handleFileChange"
          :on-exceed="handleExceed"
          :file-list="fileList"
        >
          <template #trigger>
            <el-button type="primary">选择数据库文件</el-button>
          </template>
          <template #tip>
            <div class="el-upload__tip">只能上传 .db 格式的数据库文件</div>
          </template>
        </el-upload>

        <div style="margin-top: 20px;" v-if="selectedFile">
          <p>已选择文件: <strong>{{ selectedFile.name }}</strong></p>
          <el-button
            type="danger"
            @click="confirmImport"
            :loading="importing"
          >
            <el-icon><Upload /></el-icon>
            确认恢复数据库
          </el-button>
        </div>
      </div>
    </div>

    <!-- 操作说明 -->
    <div class="card" style="margin-top: 20px;">
      <h3 class="card-title">
        <el-icon><InfoFilled /></el-icon>
        操作说明
      </h3>
      <div class="help-content">
        <el-collapse>
          <el-collapse-item title="如何备份数据？" name="backup">
            <p>1. 点击"导出数据库"按钮</p>
            <p>2. 浏览器会自动下载一个 .db 文件</p>
            <p>3. 将文件保存到安全位置</p>
          </el-collapse-item>
          <el-collapse-item title="如何恢复数据？" name="restore">
            <p>1. 点击"选择数据库文件"按钮</p>
            <p>2. 选择之前导出的 .db 备份文件</p>
            <p>3. 点击"确认恢复数据库"按钮</p>
            <p>4. 恢复成功后需要重新登录系统</p>
          </el-collapse-item>
          <el-collapse-item title="注意事项" name="notice">
            <p>- 恢复操作会覆盖当前所有数据</p>
            <p>- 建议定期备份，每次重大操作前备份</p>
            <p>- 备份文件请妥善保管，避免数据泄露</p>
          </el-collapse-item>
        </el-collapse>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage, ElMessageBox, UploadFile, UploadInstance, UploadRawFile, genFileId } from 'element-plus'
import { Download, Upload, InfoFilled } from '@element-plus/icons-vue'
import { request } from '@/api'

const exporting = ref(false)
const importing = ref(false)
const fileList = ref<UploadFile[]>([])
const selectedFile = ref<File | null>(null)
const uploadRef = ref<UploadInstance>()

// 导出数据库
const exportDatabase = async () => {
  exporting.value = true
  try {
    const response = await fetch('/api/backup/export', {
      headers: {
        'Authorization': `Bearer ${localStorage.getItem('token')}`
      }
    })

    if (!response.ok) {
      throw new Error('导出失败')
    }

    // 从响应头获取文件名
    const disposition = response.headers.get('Content-Disposition')
    let filename = 'backup.db'
    if (disposition) {
      const match = disposition.match(/filename=(.+)/)
      if (match) {
        filename = match[1]
      }
    }

    // 下载文件
    const blob = await response.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    a.click()
    URL.revokeObjectURL(url)

    ElMessage.success('数据库导出成功')
  } catch (error: any) {
    ElMessage.error(error.message || '导出失败')
  } finally {
    exporting.value = false
  }
}

// 文件选择变化
const handleFileChange = (file: UploadFile) => {
  if (file.raw) {
    selectedFile.value = file.raw
  }
}

// 超出文件数量限制
const handleExceed = (files: File[]) => {
  uploadRef.value?.clearFiles()
  const file = files[0] as UploadRawFile
  file.uid = genFileId()
  uploadRef.value?.handleStart(file)
  selectedFile.value = file
}

// 确认导入
const confirmImport = async () => {
  if (!selectedFile.value) {
    ElMessage.warning('请先选择数据库文件')
    return
  }

  try {
    await ElMessageBox.confirm(
      '确定要恢复数据库吗？此操作将覆盖当前所有数据，且不可恢复！',
      '危险操作确认',
      {
        confirmButtonText: '确定恢复',
        cancelButtonText: '取消',
        type: 'warning',
        confirmButtonClass: 'el-button--danger',
      }
    )

    await doImport()
  } catch {
    // 用户取消
  }
}

// 执行导入
const doImport = async () => {
  importing.value = true
  try {
    const formData = new FormData()
    formData.append('file', selectedFile.value!)

    const response = await fetch('/api/backup/import', {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${localStorage.getItem('token')}`
      },
      body: formData
    })

    const result = await response.json()

    if (result.code !== 200) {
      throw new Error(result.message || '恢复失败')
    }

    ElMessage.success('数据库恢复成功，即将跳转到登录页面...')

    // 清除登录状态
    localStorage.removeItem('token')
    localStorage.removeItem('role')
    localStorage.removeItem('userInfo')

    // 延迟跳转到登录页
    setTimeout(() => {
      window.location.href = '/login'
    }, 1500)
  } catch (error: any) {
    ElMessage.error(error.message || '恢复失败')
  } finally {
    importing.value = false
  }
}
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

.section-content {
  padding: 10px 0;
}

.description {
  color: #606266;
  margin-bottom: 15px;
  line-height: 1.6;
}

.help-content {
  :deep(.el-collapse-item__header) {
    font-weight: 500;
  }

  p {
    margin: 8px 0;
    padding-left: 10px;
    color: #606266;
    line-height: 1.8;
  }
}
</style>
