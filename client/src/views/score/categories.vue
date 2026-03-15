<template>
  <div class="page-container">
    <h2 class="page-title">评分项目管理</h2>

    <!-- 评分类别列表 -->
    <div class="card">
      <div class="card-header">
        <span>评分类别</span>
        <el-button type="primary" size="small" @click="openAddCategory">添加类别</el-button>
      </div>
      <el-table :data="categories" stripe v-loading="loading">
        <el-table-column prop="name" label="类别名称" width="150" />
        <el-table-column prop="code" label="编码" width="120" />
        <el-table-column prop="isFixed" label="类型" width="100">
          <template #default="{ row }">
            <el-tag :type="row.isFixed ? 'info' : 'success'">
              {{ row.isFixed ? '固定项目' : '自定义' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="maxScore" label="满分" width="80" />
        <el-table-column prop="description" label="描述" />
        <el-table-column prop="isActive" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.isActive ? 'success' : 'danger'">
              {{ row.isActive ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="editCategory(row)">编辑</el-button>
            <el-button type="success" link size="small" @click="openAddItemWithCategory(row)">添加细项</el-button>
            <el-button
              type="danger"
              link
              size="small"
              @click="deleteCategory(row)"
              :disabled="row.isFixed"
            >删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 评分细项管理 -->
    <div class="card" style="margin-top: 20px;">
      <div class="card-header">
        <span>评分细项管理</span>
        <div class="header-actions">
          <el-select v-model="selectedCategoryId" placeholder="选择类别筛选" clearable style="width: 200px; margin-right: 10px;">
            <el-option v-for="cat in categories" :key="cat.id" :label="cat.name" :value="cat.id" />
          </el-select>
          <el-button type="primary" size="small" @click="openAddItem">添加细项</el-button>
        </div>
      </div>
      <el-table :data="filteredItems" stripe v-loading="loadingItems">
        <el-table-column prop="name" label="细项名称" width="200" />
        <el-table-column label="所属类别" width="150">
          <template #default="{ row }">
            {{ getCategoryName(row.categoryId) }}
          </template>
        </el-table-column>
        <el-table-column prop="maxScore" label="满分" width="100" />
        <el-table-column prop="sortOrder" label="排序" width="80" />
        <el-table-column prop="isActive" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.isActive ? 'success' : 'danger'">
              {{ row.isActive ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="editItem(row)">编辑</el-button>
            <el-button
              type="danger"
              link
              size="small"
              @click="deleteItem(row)"
              :disabled="isFixedItem(row)"
            >删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 添加/编辑类别对话框 -->
    <el-dialog v-model="categoryDialogVisible" :title="isEditCategory ? '编辑类别' : '添加类别'" width="500px">
      <el-form :model="categoryForm" :rules="categoryRules" ref="categoryFormRef" label-width="80px">
        <el-form-item label="名称" prop="name">
          <el-input v-model="categoryForm.name" placeholder="类别名称" />
        </el-form-item>
        <el-form-item label="编码" prop="code" v-if="!isEditCategory">
          <el-input v-model="categoryForm.code" placeholder="唯一编码（如：exam）" />
        </el-form-item>
        <el-form-item label="满分" prop="maxScore">
          <el-input-number v-model="categoryForm.maxScore" :min="0" :max="1000" style="width: 100%" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="categoryForm.description" type="textarea" placeholder="类别描述" />
        </el-form-item>
        <el-form-item label="排序" prop="sortOrder">
          <el-input-number v-model="categoryForm.sortOrder" :min="0" style="width: 100%" />
        </el-form-item>
        <el-form-item label="状态" prop="isActive">
          <el-switch v-model="categoryForm.isActive" active-text="启用" inactive-text="禁用" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="categoryDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveCategory" :loading="saving">保存</el-button>
      </template>
    </el-dialog>

    <!-- 添加/编辑细项对话框 -->
    <el-dialog v-model="itemDialogVisible" :title="isEditItem ? '编辑细项' : '添加细项'" width="500px">
      <el-form :model="itemForm" :rules="itemRules" ref="itemFormRef" label-width="80px">
        <el-form-item label="所属类别" prop="categoryId">
          <el-select v-model="itemForm.categoryId" placeholder="选择类别" style="width: 100%" :disabled="isEditItem">
            <el-option v-for="cat in categories" :key="cat.id" :label="cat.name" :value="cat.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="名称" prop="name">
          <el-input v-model="itemForm.name" placeholder="细项名称" />
        </el-form-item>
        <el-form-item label="满分" prop="maxScore">
          <el-input-number v-model="itemForm.maxScore" :min="0" :max="100" :precision="1" style="width: 100%" />
        </el-form-item>
        <el-form-item label="排序" prop="sortOrder">
          <el-input-number v-model="itemForm.sortOrder" :min="0" style="width: 100%" />
        </el-form-item>
        <el-form-item label="状态" prop="isActive">
          <el-switch v-model="itemForm.isActive" active-text="启用" inactive-text="禁用" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="itemDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveItem" :loading="savingItem">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { request } from '@/api'

interface ScoreItem {
  id: number
  categoryId: number
  name: string
  maxScore: number
  sortOrder: number
  isActive: boolean
}

interface ScoreCategory {
  id: number
  name: string
  code: string
  isFixed: boolean
  maxScore: number
  description: string
  sortOrder: number
  isActive: boolean
  items: ScoreItem[]
}

const loading = ref(false)
const saving = ref(false)
const savingItem = ref(false)
const categories = ref<ScoreCategory[]>([])
const selectedCategoryId = ref<number | null>(null)
const categoryDialogVisible = ref(false)
const itemDialogVisible = ref(false)
const isEditCategory = ref(false)
const isEditItem = ref(false)
const categoryFormRef = ref<FormInstance>()
const itemFormRef = ref<FormInstance>()

const categoryForm = reactive({
  id: 0,
  name: '',
  code: '',
  maxScore: 100,
  description: '',
  sortOrder: 0,
  isActive: true,
})

const itemForm = reactive({
  id: 0,
  categoryId: null as number | null,
  name: '',
  maxScore: 10,
  sortOrder: 0,
  isActive: true,
})

const categoryRules: FormRules = {
  name: [{ required: true, message: '请输入名称', trigger: 'blur' }],
  code: [{ required: true, message: '请输入编码', trigger: 'blur' }],
  maxScore: [{ required: true, message: '请输入满分', trigger: 'blur' }],
}

const itemRules: FormRules = {
  categoryId: [{ required: true, message: '请选择类别', trigger: 'change' }],
  name: [{ required: true, message: '请输入名称', trigger: 'blur' }],
  maxScore: [{ required: true, message: '请输入满分', trigger: 'blur' }],
}

// 获取所有细项（扁平化）
const filteredItems = computed(() => {
  const allItems: (ScoreItem & { categoryId: number })[] = []
  categories.value.forEach(cat => {
    cat.items?.forEach(item => {
      allItems.push({ ...item, categoryId: cat.id })
    })
  })
  if (selectedCategoryId.value) {
    return allItems.filter(item => item.categoryId === selectedCategoryId.value)
  }
  return allItems
})

const getCategoryName = (categoryId: number) => {
  const cat = categories.value.find(c => c.id === categoryId)
  return cat?.name || ''
}

const isFixedItem = (item: ScoreItem & { categoryId: number }) => {
  const cat = categories.value.find(c => c.id === item.categoryId)
  return cat?.isFixed || false
}

const fetchCategories = async () => {
  loading.value = true
  try {
    // 管理页面获取所有类别（包括禁用的）
    const res = await request.get<{ data: ScoreCategory[] }>('/scores/categories?all=true')
    categories.value = res.data || []
  } catch (error) {
    categories.value = []
  } finally {
    loading.value = false
  }
}

// ============ 类别管理 ============

const openAddCategory = () => {
  isEditCategory.value = false
  Object.assign(categoryForm, {
    id: 0,
    name: '',
    code: '',
    maxScore: 100,
    description: '',
    sortOrder: 0,
    isActive: true,
  })
  categoryDialogVisible.value = true
}

const editCategory = (row: ScoreCategory) => {
  isEditCategory.value = true
  Object.assign(categoryForm, {
    id: row.id,
    name: row.name,
    code: row.code,
    maxScore: row.maxScore,
    description: row.description,
    sortOrder: row.sortOrder,
    isActive: row.isActive,
  })
  categoryDialogVisible.value = true
}

const saveCategory = async () => {
  if (!categoryFormRef.value) return

  try {
    await categoryFormRef.value.validate()
  } catch {
    return
  }

  saving.value = true
  try {
    if (isEditCategory.value) {
      await request.put(`/scores/categories/${categoryForm.id}`, {
        name: categoryForm.name,
        description: categoryForm.description,
        max_score: categoryForm.maxScore,
        sort_order: categoryForm.sortOrder,
        is_active: categoryForm.isActive,
      })
      ElMessage.success('修改成功')
    } else {
      await request.post('/scores/categories', {
        name: categoryForm.name,
        code: categoryForm.code,
        description: categoryForm.description,
        max_score: categoryForm.maxScore,
        sort_order: categoryForm.sortOrder,
        is_fixed: false,
        is_active: categoryForm.isActive,
      })
      ElMessage.success('添加成功')
    }
    categoryDialogVisible.value = false
    fetchCategories()
  } catch (error) {
    // 错误已处理
  } finally {
    saving.value = false
  }
}

const deleteCategory = async (row: ScoreCategory) => {
  if (row.isFixed) {
    ElMessage.warning('固定项目不允许删除')
    return
  }

  try {
    await ElMessageBox.confirm(`确定删除类别 ${row.name} 及其所有细项吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }

  try {
    await request.delete(`/scores/categories/${row.id}`)
    ElMessage.success('删除成功')
    fetchCategories()
  } catch (error) {
    // 错误已处理
  }
}

// ============ 细项管理 ============

const openAddItem = () => {
  isEditItem.value = false
  Object.assign(itemForm, {
    id: 0,
    categoryId: selectedCategoryId.value || null,
    name: '',
    maxScore: 10,
    sortOrder: 0,
    isActive: true,
  })
  itemDialogVisible.value = true
}

const openAddItemWithCategory = (row: ScoreCategory) => {
  isEditItem.value = false
  Object.assign(itemForm, {
    id: 0,
    categoryId: row.id,
    name: '',
    maxScore: 10,
    sortOrder: 0,
    isActive: true,
  })
  itemDialogVisible.value = true
}

const editItem = (row: ScoreItem & { categoryId: number }) => {
  isEditItem.value = true
  Object.assign(itemForm, {
    id: row.id,
    categoryId: row.categoryId,
    name: row.name,
    maxScore: row.maxScore,
    sortOrder: row.sortOrder,
    isActive: row.isActive,
  })
  itemDialogVisible.value = true
}

const saveItem = async () => {
  if (!itemFormRef.value) return

  try {
    await itemFormRef.value.validate()
  } catch {
    return
  }

  savingItem.value = true
  try {
    if (isEditItem.value) {
      await request.put(`/scores/items/${itemForm.id}`, {
        name: itemForm.name,
        max_score: itemForm.maxScore,
        sort_order: itemForm.sortOrder,
        is_active: itemForm.isActive,
      })
      ElMessage.success('修改成功')
    } else {
      await request.post('/scores/items', {
        category_id: itemForm.categoryId,
        name: itemForm.name,
        max_score: itemForm.maxScore,
        sort_order: itemForm.sortOrder,
        is_active: itemForm.isActive,
      })
      ElMessage.success('添加成功')
    }
    itemDialogVisible.value = false
    fetchCategories()
  } catch (error) {
    // 错误已处理
  } finally {
    savingItem.value = false
  }
}

const deleteItem = async (row: ScoreItem & { categoryId: number }) => {
  if (isFixedItem(row)) {
    ElMessage.warning('固定项目的细项不允许删除')
    return
  }

  try {
    await ElMessageBox.confirm(`确定删除细项 ${row.name} 吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }

  try {
    await request.delete(`/scores/items/${row.id}`)
    ElMessage.success('删除成功')
    fetchCategories()
  } catch (error) {
    // 错误已处理
  }
}

onMounted(() => {
  fetchCategories()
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

.header-actions {
  display: flex;
  align-items: center;
}
</style>
