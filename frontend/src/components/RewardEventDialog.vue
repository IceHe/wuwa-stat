<template>
  <el-dialog
    v-model="visible"
    :title="event ? '修改活动' : '新增活动'"
    width="min(540px, 94vw)"
    append-to-body
    :close-on-click-modal="!saving"
    :close-on-press-escape="!saving"
    :show-close="!saving"
    @open="populateForm"
  >
    <el-form label-position="top" :disabled="saving" @submit.prevent="save">
      <el-form-item label="版本" required>
        <el-input v-model.trim="form.version" placeholder="例如 3.8" />
      </el-form-item>
      <el-form-item label="活动名称" required>
        <el-input v-model.trim="form.name" />
      </el-form-item>
      <div class="reward-grid">
        <el-form-item label="星声">
          <el-input-number v-model="form.astrites" :min="0" :max="2147483647" :precision="0" controls-position="right" />
        </el-form-item>
        <el-form-item label="调谐器">
          <el-input-number v-model="form.tuners" :min="0" :max="2147483647" :precision="0" controls-position="right" />
        </el-form-item>
      </div>
      <fieldset>
        <legend>技能与武器材料</legend>
        <div class="reward-grid">
          <el-form-item v-for="grade in grades" :key="grade.key" :label="grade.label">
            <el-input-number v-model="form[grade.key]" :min="0" :max="2147483647" :precision="0" controls-position="right" />
          </el-form-item>
        </div>
      </fieldset>
    </el-form>
    <template #footer>
      <el-button :disabled="saving" @click="visible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="save">保存活动</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { eventRewardsApi, type RewardEvent, type RewardEventInput } from '../api'

const props = defineProps<{ modelValue: boolean; event?: RewardEvent }>()
const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'saved', event: RewardEvent): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (value: boolean) => emit('update:modelValue', value)
})
const initialForm = (): RewardEventInput => ({
  version: '', name: '', astrites: 0, tuners: 0, green: 0, blue: 0, purple: 0, gold: 0
})
const form = reactive(initialForm())
const saving = ref(false)
const grades = [
  { key: 'green', label: '绿色' },
  { key: 'blue', label: '蓝色' },
  { key: 'purple', label: '紫色' },
  { key: 'gold', label: '金色' }
] as const

const populateForm = () => {
  if (!props.event) {
    Object.assign(form, initialForm())
    return
  }
  const { id, ...input } = props.event
  Object.assign(form, input)
}

const save = async () => {
  if (saving.value) return
  if (!form.version || !form.name) {
    ElMessage.warning('请填写版本和活动名称')
    return
  }

  const eventId = props.event?.id
  saving.value = true
  try {
    const input: RewardEventInput = {
      version: form.version,
      name: form.name,
      astrites: form.astrites ?? 0,
      tuners: form.tuners ?? 0,
      green: form.green ?? 0,
      blue: form.blue ?? 0,
      purple: form.purple ?? 0,
      gold: form.gold ?? 0
    }
    const { data } = eventId
      ? await eventRewardsApi.updateEvent(eventId, input)
      : await eventRewardsApi.createEvent(input)
    visible.value = false
    ElMessage.success(eventId ? '已更新活动' : '已新增活动')
    emit('saved', data)
  } catch (error) {
    const detail = (error as { response?: { data?: { detail?: string } } }).response?.data?.detail
    ElMessage.error(detail || (eventId ? '修改活动失败' : '新增活动失败'))
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.reward-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 12px;
}

.el-input-number { width: 100%; }

fieldset {
  margin: 0;
  padding: 10px 12px 0;
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
}
</style>
