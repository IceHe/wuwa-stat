<template>
  <el-card v-if="canEdit">
    <template #header>
      <div class="card-heading">
        <span>录入活动奖励</span>
        <el-button @click="openEventDialog()">新增活动</el-button>
      </div>
    </template>
    <el-form label-position="top" :disabled="saving" @submit.prevent="submitRecord">
      <el-form-item label="录入日期" required>
        <el-date-picker v-model="date" type="date" value-format="YYYY-MM-DD" @change="dateEdited = true" />
      </el-form-item>
      <el-form-item label="玩家 ID" required>
        <PlayerIdField v-model="playerId" :player-ids="recentPlayerIds" />
      </el-form-item>
      <el-form-item label="活动" required>
        <div class="event-field">
          <el-select v-model="eventId" :loading="eventsLoading" filterable placeholder="选择活动">
            <el-option v-for="event in events" :key="event.id" :value="event.id" :label="eventLabel(event)" />
          </el-select>
          <el-button :disabled="!selectedEvent" @click="openEventDialog(selectedEvent)">修改活动</el-button>
        </div>
        <span v-if="selectedEvent" class="field-note">活动奖励 {{ rewardSummary(selectedEvent) }}</span>
      </el-form-item>
      <div class="record-fields">
        <el-form-item label="花费时间（时:分）" :error="durationError" class="duration-field" required>
          <el-input v-model.trim="duration" placeholder="例如 1:20 或 0:05" @input="durationError = ''" />
        </el-form-item>
        <el-form-item label="获得星声" required>
          <el-input-number
            :key="`${selectedEvent?.id}-${selectedEvent?.astrites}`"
            v-model="astrites"
            :disabled="!selectedEvent"
            :min="0"
            :max="selectedEvent?.astrites"
            :precision="0"
            controls-position="right"
          />
        </el-form-item>
      </div>
      <el-button type="primary" native-type="submit" :loading="saving">录入</el-button>
    </el-form>
    <RewardEventDialog v-model="dialogVisible" :event="editingEvent" @saved="handleEventSaved" />
  </el-card>

  <el-card :class="{ 'spaced-card': canEdit }">
    <template #header><span>活动奖励录入详情</span></template>
    <el-form inline @submit.prevent="applyFilters">
      <el-form-item label="活动">
        <el-select v-model="filterEventId" clearable filterable placeholder="全部活动">
          <el-option v-for="event in events" :key="event.id" :value="event.id" :label="eventLabel(event)" />
        </el-select>
      </el-form-item>
      <el-form-item label="玩家 ID">
        <el-input v-model.trim="filterPlayerId" clearable placeholder="全部玩家" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" native-type="submit">查询</el-button>
        <el-button @click="refresh">刷新</el-button>
      </el-form-item>
    </el-form>
    <el-table v-loading="recordsLoading" :data="records" stripe empty-text="暂无活动记录">
      <el-table-column prop="date" label="录入日期" width="120" />
      <el-table-column prop="player_id" label="玩家 ID" min-width="130" />
      <el-table-column label="活动" min-width="195">
        <template #default="{ row }">{{ eventsById.has(row.event_id) ? eventLabel(eventsById.get(row.event_id)!) : '—' }}</template>
      </el-table-column>
      <el-table-column prop="duration_minutes" label="花费时间（分钟）" width="140" />
      <el-table-column label="获得星声" width="115">
        <template #default="{ row }">
          {{ row.astrites }}<span v-if="eventsById.has(row.event_id)"> / {{ eventsById.get(row.event_id)?.astrites }}</span>
        </template>
      </el-table-column>
      <el-table-column v-if="canEdit" label="操作" width="85">
        <template #default="{ row }">
          <el-popconfirm
            v-if="canDelete(row)"
            title="确定删除这条记录？"
            confirm-button-text="确定"
            cancel-button-text="取消"
            @confirm="deleteRecord(row.id)"
          >
            <template #reference>
              <el-button type="danger" link :loading="deleting.has(row.id)">删除</el-button>
            </template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination
      v-if="total > pageSize"
      v-model:current-page="page"
      class="pagination"
      :page-size="pageSize"
      :total="total"
      :pager-count="5"
      layout="total, prev, pager, next"
      @current-change="loadRecords"
    />
  </el-card>

  <el-card class="spaced-card" v-loading="statsLoading || eventsLoading">
    <template #header><span>按活动统计</span></template>
    <p class="field-note">
      每抽耗时按总用时 ÷（实际获得的总星声 ÷ {{ astritesPerPull }}）计算。
      素材耗时按拿满星声的记录的平均耗时 ÷ 活动奖励数量估算。无星声奖励的活动使用全部记录。
    </p>
    <el-table :data="summaryRows" stripe>
      <el-table-column label="活动" min-width="190">
        <template #default="{ row }">
          <strong>{{ row.label }}</strong>
          <div class="field-note">{{ row.reward }}</div>
        </template>
      </el-table-column>
      <el-table-column label="样本" width="75">
        <template #default="{ row }">{{ row.sampleCount }}</template>
      </el-table-column>
      <el-table-column label="平均时长（分）" width="130">
        <template #default="{ row }">
          <el-input-number
            v-if="row.baseline"
            v-model="dailyTaskMinutes"
            aria-label="每日日常任务平均时长（分钟）"
            title="日常时长设置保存在当前浏览器"
            inputmode="decimal"
            size="small"
            :controls="false"
            :min="0.01"
            :value-on-clear="defaultDailyTaskMinutes"
            class="daily-task-duration"
          />
          <span v-else>{{ formatNumber(row.minutes) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="众数时长（分）" width="130">
        <template #default="{ row }">{{ row.stats?.mode_minutes || '—' }}</template>
      </el-table-column>
      <el-table-column label="最短时长（分）" width="130">
        <template #default="{ row }">{{ row.stats?.shortest_minutes ?? '—' }}</template>
      </el-table-column>
      <el-table-column label="最长时长（分）" width="130">
        <template #default="{ row }">{{ row.stats?.longest_minutes ?? '—' }}</template>
      </el-table-column>
      <el-table-column label="每抽耗时" width="115">
        <template #default="{ row }">{{ formatTimePerPull(row.secondsPerAstrite) }}</template>
      </el-table-column>
      <el-table-column label="其他素材（估算秒/件）" min-width="185">
        <template #default="{ row }">
          <template v-if="row.materials.length && row.stats?.material_average_minutes != null">
            <div v-for="material in row.materials" :key="material.label">
              {{ material.label }} {{ formatNumber(row.stats.material_average_minutes * 60 / material.quantity) }}
            </div>
            <div class="field-note">{{ row.stats.material_sample_count }} 条估算样本</div>
          </template>
          <span v-else>—</span>
        </template>
      </el-table-column>
    </el-table>
  </el-card>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { eventRewardsApi, type EventRewardRecord, type EventRewardStats, type RewardEvent } from '../api'
import PlayerIdField from './PlayerIdField.vue'
import RewardEventDialog from './RewardEventDialog.vue'

const props = defineProps<{
  playerId: string
  canEdit: boolean
  canManage: boolean
  currentUserId: number | null
}>()
const emit = defineEmits<{ (e: 'update:playerId', value: string): void }>()

const playerId = computed({
  get: () => props.playerId,
  set: (value: string) => emit('update:playerId', value)
})
const currentGameDate = () => {
  const local = new Date()
  if (local.getHours() < 4) local.setDate(local.getDate() - 1)
  return `${local.getFullYear()}-${String(local.getMonth() + 1).padStart(2, '0')}-${String(local.getDate()).padStart(2, '0')}`
}

const events = ref<RewardEvent[]>([])
const eventId = ref<number>()
const date = ref(currentGameDate())
const duration = ref('')
const durationError = ref('')
const astrites = ref<number>()
const dialogVisible = ref(false)
const editingEvent = ref<RewardEvent>()
const saving = ref(false)
const deleting = reactive(new Set<number>())
const eventsLoading = ref(false)
const recordsLoading = ref(false)
const statsLoading = ref(false)
const records = ref<EventRewardRecord[]>([])
const stats = ref<EventRewardStats[]>([])
const pageSize = 20
const page = ref(1)
const total = ref(0)
const filterEventId = ref<number>()
const filterPlayerId = ref('')
const filters = ref<{ event_id?: number; player_id?: string }>({})
const recentPlayerIds = ref<string[]>([])
let recordsRequest = 0
let statsRequest = 0
let eventsRequest = 0
let dateEdited = false
let dateTimer: ReturnType<typeof setTimeout> | undefined

const eventsById = computed(() => new Map(events.value.map(event => [event.id, event])))
const selectedEvent = computed(() => eventId.value === undefined ? undefined : eventsById.value.get(eventId.value))
const materials = [
  { key: 'tuners', label: '调谐器' },
  { key: 'green', label: '绿材料' },
  { key: 'blue', label: '蓝材料' },
  { key: 'purple', label: '紫材料' },
  { key: 'gold', label: '金材料' }
] as const

const eventLabel = (event: RewardEvent) => `${event.version} · ${event.name}`
const eventMaterials = (event: RewardEvent) => materials
  .map(({ key, label }) => ({ label, quantity: event[key] }))
  .filter(({ quantity }) => quantity > 0)
const rewardSummary = (event: RewardEvent) => [
  { label: '星声', quantity: event.astrites },
  ...eventMaterials(event)
].filter(({ quantity }) => quantity > 0).map(({ label, quantity }) => `${label} ×${quantity}`).join('，') || '0'

const numberFormatter = new Intl.NumberFormat('zh-CN', { maximumSignificantDigits: 4 })
const formatNumber = (value?: number | null) => value == null ? '—' : numberFormatter.format(value)
const astritesPerPull = 160
const formatTimePerPull = (secondsPerAstrite?: number | null) => {
  if (secondsPerAstrite == null) return '—'

  const totalSeconds = Math.round(secondsPerAstrite * astritesPerPull)
  const hours = Math.floor(totalSeconds / 3600)
  const minutes = Math.floor(totalSeconds / 60) % 60
  const seconds = totalSeconds % 60
  const minuteSecond = `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
  return hours > 0 ? `${hours}:${minuteSecond}` : minuteSecond
}

const dailyTaskAstrites = 60
const defaultDailyTaskMinutes = 5
const dailyTaskMinutesStorageKey = 'wuwa_stat_daily_task_minutes'
const savedDailyTaskMinutes = Number(localStorage.getItem(dailyTaskMinutesStorageKey))
const dailyTaskMinutes = ref<number | null>(
  Number.isFinite(savedDailyTaskMinutes) && savedDailyTaskMinutes >= 0.01 ? savedDailyTaskMinutes : defaultDailyTaskMinutes
)
const dailyTaskRow = computed(() => ({
  baseline: true,
  label: '每日日常任务',
  reward: `对比基准 · 星声 ×${dailyTaskAstrites}`,
  sampleCount: '—',
  secondsPerAstrite: (dailyTaskMinutes.value ?? defaultDailyTaskMinutes) * 60 / dailyTaskAstrites,
  materials: [],
  stats: undefined
}))

watch(dailyTaskMinutes, minutes => {
  if (minutes != null) localStorage.setItem(dailyTaskMinutesStorageKey, String(minutes))
})

const summaryRows = computed(() => {
  const statsById = new Map(stats.value.map(stat => [stat.event_id, stat]))
  const activityRows = events.value
    .filter(event => !filters.value.event_id || filters.value.event_id === event.id)
    .map(event => {
      const stat = statsById.get(event.id)
      return {
        label: eventLabel(event),
        reward: rewardSummary(event),
        sampleCount: stat?.record_count ?? 0,
        minutes: stat?.average_minutes,
        secondsPerAstrite: stat?.seconds_per_astrite,
        materials: eventMaterials(event),
        stats: stat
      }
    })
  return [dailyTaskRow.value, ...activityRows]
})
const versionOrder = new Intl.Collator('en', { numeric: true })
const mergeEvents = (items: RewardEvent[]) => {
  const catalog = new Map(eventsById.value)
  for (const event of items) catalog.set(event.id, event)
  events.value = [...catalog.values()].sort((a, b) => versionOrder.compare(b.version, a.version) || b.id - a.id)
}
const showError = (error: unknown, fallback: string) => {
  const detail = (error as { response?: { data?: { detail?: string } } }).response?.data?.detail
  ElMessage.error(detail || fallback)
}

const loadEvents = async () => {
  const request = ++eventsRequest
  eventsLoading.value = true
  try {
    const { data } = await eventRewardsApi.getEvents()
    if (request === eventsRequest) mergeEvents(data)
  } catch (error) {
    if (request === eventsRequest) showError(error, '加载活动列表失败')
  } finally {
    if (request === eventsRequest) eventsLoading.value = false
  }
}

const loadRecords = async () => {
  const request = ++recordsRequest
  recordsLoading.value = true
  try {
    const { data } = await eventRewardsApi.getRecords({
      ...filters.value, skip: (page.value - 1) * pageSize, limit: pageSize
    })
    if (request !== recordsRequest) return

    const lastPage = Math.max(1, Math.ceil(data.total / pageSize))
    if (page.value > lastPage) {
      page.value = lastPage
      await loadRecords()
      return
    }
    records.value = data.data
    total.value = data.total
    recentPlayerIds.value = [...new Set([...recentPlayerIds.value, ...data.data.map(record => record.player_id)])]
  } catch (error) {
    if (request === recordsRequest) showError(error, '加载活动记录失败')
  } finally {
    if (request === recordsRequest) recordsLoading.value = false
  }
}

const loadStats = async () => {
  const request = ++statsRequest
  statsLoading.value = true
  try {
    const { data } = await eventRewardsApi.getStats(filters.value)
    if (request === statsRequest) stats.value = data
  } catch (error) {
    if (request === statsRequest) showError(error, '加载活动统计失败')
  } finally {
    if (request === statsRequest) statsLoading.value = false
  }
}

const loadResults = () => {
  void loadRecords()
  void loadStats()
}

const refresh = () => {
  if (!eventsLoading.value) void loadEvents()
  loadResults()
}

const applyFilters = () => {
  filters.value = { event_id: filterEventId.value || undefined, player_id: filterPlayerId.value || undefined }
  page.value = 1
  records.value = []
  stats.value = []
  loadResults()
}

const openEventDialog = (event?: RewardEvent) => {
  editingEvent.value = event
  dialogVisible.value = true
}

const handleEventSaved = (event: RewardEvent) => {
  mergeEvents([event])
  eventId.value = event.id
  void loadEvents()
  if (editingEvent.value) void loadStats()
}

const submitRecord = async () => {
  if (saving.value) return
  if (!date.value || !playerId.value.trim() || !eventId.value || astrites.value == null) {
    ElMessage.warning('请填写日期、玩家 ID、活动和实际获得的星声')
    return
  }

  const match = /^(\d+)[:：]([0-5]?\d)$/.exec(duration.value)
  if (!match) {
    durationError.value = '请输入时:分，分钟为 0–59'
    return
  }
  const durationMinutes = Number(match[1]) * 60 + Number(match[2])
  if (durationMinutes < 1 || durationMinutes > 2147483647) {
    durationError.value = durationMinutes < 1 ? '用时至少 1 分钟' : '用时超出可录入范围'
    return
  }

  saving.value = true
  try {
    await eventRewardsApi.createRecord({
      event_id: eventId.value, date: date.value, player_id: playerId.value,
      duration_minutes: durationMinutes, astrites: astrites.value
    })
    ElMessage.success('录入成功')
    dateEdited = false
    date.value = currentGameDate()
    duration.value = ''
    astrites.value = selectedEvent.value?.astrites === 0 ? 0 : undefined
    page.value = 1
    loadResults()
  } catch (error) {
    showError(error, '录入失败')
  } finally {
    saving.value = false
  }
}

const canDelete = (record: EventRewardRecord) => props.canManage || record.created_by_user_id === props.currentUserId
const deleteRecord = async (id: number) => {
  if (deleting.has(id)) return
  deleting.add(id)
  try {
    await eventRewardsApi.deleteRecord(id)
    ElMessage.success('已删除记录')
    loadResults()
  } catch (error) {
    showError(error, '删除失败')
  } finally {
    deleting.delete(id)
  }
}

const scheduleDateChange = () => {
  const next = new Date()
  next.setHours(4, 0, 0, 0)
  if (next.getTime() <= Date.now()) next.setDate(next.getDate() + 1)
  dateTimer = setTimeout(() => {
    if (!dateEdited) date.value = currentGameDate()
    scheduleDateChange()
  }, next.getTime() - Date.now() + 1000)
}

watch([eventId, () => selectedEvent.value?.astrites], ([id, maximum], [previousId]) => {
  if (maximum === 0) {
    astrites.value = 0
  } else if (id !== previousId || (maximum != null && astrites.value != null && astrites.value > maximum)) {
    astrites.value = undefined
  }
})
onMounted(() => {
  refresh()
  scheduleDateChange()
})
onBeforeUnmount(() => clearTimeout(dateTimer))
</script>

<style scoped>
.spaced-card { margin-top: 12px; }

.card-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.event-field {
  display: flex;
  width: 100%;
  gap: 8px;
}

.event-field .el-select {
  flex: 1;
  min-width: 0;
}

.el-form--inline .el-select { width: 230px; }

.record-fields {
  display: flex;
  flex-wrap: wrap;
  gap: 0 16px;
}

.duration-field { width: 160px; }
.daily-task-duration { width: 90px; }

.field-note {
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

p.field-note { margin: 0 0 12px; }

.pagination {
  justify-content: flex-end;
  margin-top: 12px;
}
</style>
