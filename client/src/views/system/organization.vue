<template>
  <div class="page-container">
    <h2 class="page-title">单位信息管理</h2>

    <div class="card">
      <el-form :model="orgForm" :rules="orgRules" ref="orgFormRef" label-width="100px" style="max-width: 600px;">
        <el-form-item label="学校名称" prop="schoolName">
          <el-input v-model="orgForm.schoolName" placeholder="请输入学校名称" />
        </el-form-item>
        <el-form-item label="学校地址" prop="address">
          <el-input v-model="orgForm.address" placeholder="请输入学校地址" />
        </el-form-item>
        <el-form-item label="联系电话" prop="phone">
          <el-input v-model="orgForm.phone" placeholder="请输入联系电话" />
        </el-form-item>
        <el-form-item label="学校Logo" prop="logo">
          <div class="logo-upload">
            <div class="logo-preview" v-if="orgForm.logo">
              <img :src="orgForm.logo" alt="Logo" />
              <el-button type="danger" size="small" @click="orgForm.logo = ''">删除</el-button>
            </div>
            <el-upload
              v-else
              :show-file-list="false"
              :before-upload="beforeLogoUpload"
              :http-request="uploadLogo"
              accept="image/*"
            >
              <el-button type="primary">上传Logo</el-button>
              <template #tip>
                <div class="el-upload__tip">支持 jpg/png 格式，建议尺寸 200x200</div>
              </template>
            </el-upload>
          </div>
        </el-form-item>
        <el-form-item label="平台描述" prop="description">
          <el-input
            v-model="orgForm.description"
            type="textarea"
            :rows="3"
            placeholder="请输入平台描述（显示在登录页）"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="saveOrg" :loading="saving">保存设置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <div class="card" style="margin-top: 20px;">
      <h3>系统信息</h3>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="系统版本">v1.0.0</el-descriptions-item>
        <el-descriptions-item label="作者">zsq</el-descriptions-item>
        <el-descriptions-item label="技术栈" :span="2">
          后端: Go + Gin + GORM + SQLite<br />
          前端: Vue 3 + TypeScript + Element Plus
        </el-descriptions-item>
      </el-descriptions>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules, UploadRequestOptions } from 'element-plus'
import { request } from '@/api'

interface Organization {
  schoolName: string
  address: string
  phone: string
  logo: string
  description: string
}

const saving = ref(false)
const orgFormRef = ref<FormInstance>()

const orgForm = reactive({
  schoolName: '',
  address: '',
  phone: '',
  logo: '',
  description: '',
})

const orgRules: FormRules = {
  schoolName: [{ required: true, message: '请输入学校名称', trigger: 'blur' }],
}

const fetchOrganization = async () => {
  try {
    const res = await request.get<{ data: Organization }>('/organization')
    Object.assign(orgForm, {
      schoolName: res.data.schoolName || '',
      address: res.data.address || '',
      phone: res.data.phone || '',
      logo: res.data.logo || '',
      description: res.data.description || '',
    })
  } catch (error) {
    // 错误已处理
  }
}

const beforeLogoUpload = (file: File) => {
  const isImage = file.type.startsWith('image/')
  const isLt2M = file.size / 1024 / 1024 < 2

  if (!isImage) {
    ElMessage.error('只能上传图片文件!')
    return false
  }
  if (!isLt2M) {
    ElMessage.error('图片大小不能超过 2MB!')
    return false
  }
  return true
}

const uploadLogo = async (options: UploadRequestOptions) => {
  const formData = new FormData()
  formData.append('photo', options.file)

  try {
    const res = await request.post<{ data: { url: string } }>('/scores/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
    orgForm.logo = res.data.url
    ElMessage.success('上传成功')
  } catch (error) {
    // 错误已处理
  }
}

const saveOrg = async () => {
  await orgFormRef.value?.validate()

  saving.value = true
  try {
    await request.put('/organization', {
      school_name: orgForm.schoolName,
      address: orgForm.address,
      phone: orgForm.phone,
      logo: orgForm.logo,
      description: orgForm.description,
    })
    ElMessage.success('保存成功')
  } catch (error) {
    // 错误已处理
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  fetchOrganization()
})
</script>

<style scoped lang="scss">
.card {
  background: #fff;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);

  h3 {
    margin-bottom: 15px;
    font-size: 16px;
    font-weight: 500;
  }
}

.logo-upload {
  .logo-preview {
    display: flex;
    align-items: center;
    gap: 15px;

    img {
      width: 100px;
      height: 100px;
      border-radius: 50%;
      object-fit: cover;
      border: 1px solid #dcdfe6;
    }
  }
}
</style>
