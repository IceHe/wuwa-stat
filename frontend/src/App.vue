<template>
  <el-container class="container">
    <el-header>
      <div class="header-content">
        <h1>鸣潮产出统计</h1>
        <div v-if="isLoggedIn" class="header-actions">
          <span class="current-user">{{ currentUserName }}</span>
          <el-button @click="handleLogout">退出登录</el-button>
        </div>
      </div>
    </el-header>

    <el-main>
      <el-card v-if="!isLoggedIn" class="login-card">
        <template #header>
          <span>Token 登录</span>
        </template>
        <el-form @submit.prevent>
          <el-form-item label="Token">
            <el-input
              v-model="tokenInput"
              type="password"
              show-password
              placeholder="请输入 token"
              @keyup.enter="handleLogin"
            />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :loading="authLoading" @click="handleLogin">登录</el-button>
          </el-form-item>
        </el-form>
      </el-card>

      <el-result
        v-else-if="!canView"
        icon="warning"
        title="无查看权限"
        sub-title="当前账号没有 view 权限"
      />

      <el-tabs v-else v-model="activeTab">
        <el-tab-pane label="无音区" name="tacet" lazy>
          <TacetRecordInput
            v-if="canEdit"
            v-model:player-id="sharedPlayerId"
            @success="handleInputSuccess"
          />
          <TacetRecordList
            :refresh="refreshTrigger"
            :can-edit="canEdit"
            :can-manage="canManage"
            :current-user-id="currentUserId"
            class="mt-16"
          />
          <TacetStatsView :refresh="refreshTrigger" class="mt-16" />
        </el-tab-pane>

        <el-tab-pane label="凝素领域" name="resonance" lazy>
          <ResonanceRecordInput
            v-if="canEdit"
            v-model:player-id="sharedPlayerId"
            @success="handleResonanceInputSuccess"
          />
          <ResonanceRecordList
            :refresh="resonanceRefreshTrigger"
            :can-edit="canEdit"
            :can-manage="canManage"
            :current-user-id="currentUserId"
            class="mt-16"
          />
          <ResonanceStatsView :refresh="resonanceRefreshTrigger" class="mt-16" />
        </el-tab-pane>

        <el-tab-pane label="角色突破材料" name="ascension" lazy>
          <AscensionRecordInput
            v-if="canEdit"
            v-model:player-id="sharedPlayerId"
            @success="handleAscensionInputSuccess"
          />
          <AscensionRecordList
            :refresh="ascensionRefreshTrigger"
            :can-edit="canEdit"
            :can-manage="canManage"
            :current-user-id="currentUserId"
            class="mt-16"
          />
          <AscensionStatsView :refresh="ascensionRefreshTrigger" class="mt-16" />
        </el-tab-pane>

        <el-tab-pane label="活动奖励" name="event-rewards" lazy>
          <EventRewardsTab
            v-model:player-id="sharedPlayerId"
            :can-edit="canEdit"
            :can-manage="canManage"
            :current-user-id="currentUserId"
          />
        </el-tab-pane>

        <el-tab-pane label="无音区声骸主词条" name="echo-main" lazy>
          <EchoMainRecordInput
            v-if="canEdit"
            v-model:player-id="sharedPlayerId"
            @success="handleEchoMainInputSuccess"
          />
          <EchoMainRecordList
            :refresh="echoMainRefreshTrigger"
            :can-edit="canEdit"
            :can-manage="canManage"
            :current-user-id="currentUserId"
            class="mt-16"
          />
          <EchoMainStatsView :refresh="echoMainRefreshTrigger" class="mt-16" />
        </el-tab-pane>
      </el-tabs>
    </el-main>
  </el-container>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  authApi,
  authEvents,
  accountsApi,
  clearStoredAuthToken,
  getStoredAuthToken,
  setStoredAuthToken,
  type AuthMeResponse,
  type Permission,
  type ActiveAccount
} from './api'

const TacetRecordInput = defineAsyncComponent(() => import('./components/TacetRecordInput.vue'))
const TacetRecordList = defineAsyncComponent(() => import('./components/TacetRecordList.vue'))
const TacetStatsView = defineAsyncComponent(() => import('./components/TacetStatsView.vue'))
const EventRewardsTab = defineAsyncComponent(() => import('./components/EventRewardsTab.vue'))
const EchoMainRecordInput = defineAsyncComponent(() => import('./components/EchoMainRecordInput.vue'))
const EchoMainRecordList = defineAsyncComponent(() => import('./components/EchoMainRecordList.vue'))
const EchoMainStatsView = defineAsyncComponent(() => import('./components/EchoMainStatsView.vue'))
const AscensionRecordInput = defineAsyncComponent(() => import('./components/AscensionRecordInput.vue'))
const AscensionRecordList = defineAsyncComponent(() => import('./components/AscensionRecordList.vue'))
const AscensionStatsView = defineAsyncComponent(() => import('./components/AscensionStatsView.vue'))
const ResonanceRecordInput = defineAsyncComponent(() => import('./components/ResonanceRecordInput.vue'))
const ResonanceRecordList = defineAsyncComponent(() => import('./components/ResonanceRecordList.vue'))
const ResonanceStatsView = defineAsyncComponent(() => import('./components/ResonanceStatsView.vue'))

const activeTab = ref('tacet')
const refreshTrigger = ref(0)
const echoMainRefreshTrigger = ref(0)
const ascensionRefreshTrigger = ref(0)
const resonanceRefreshTrigger = ref(0)
const PLAYER_ID_STORAGE_KEY = 'wuwa_last_player_id'
const LEGACY_PLAYER_ID_STORAGE_KEYS = [
  'wuwa_last_ascension_player_id',
  'wuwa_last_resonance_player_id'
]
const tokenInput = ref('')
const authLoading = ref(false)
const isLoggedIn = ref(false)
const authMe = ref<AuthMeResponse | null>(null)

const getInitialPlayerId = () => {
  const keys = [PLAYER_ID_STORAGE_KEY, ...LEGACY_PLAYER_ID_STORAGE_KEYS]
  for (const key of keys) {
    const playerId = localStorage.getItem(key)?.trim()
    if (playerId) {
      localStorage.setItem(PLAYER_ID_STORAGE_KEY, playerId)
      return playerId
    }
  }
  return ''
}

const sharedPlayerId = ref(getInitialPlayerId())
const sharedMatchedAccount = ref<ActiveAccount | null>(null)
let accountLookupSequence = 0
provide('sharedMatchedAccount', sharedMatchedAccount)

const permissions = computed<Permission[]>(() => authMe.value?.permissions || [])
const currentUserId = computed<number | null>(() => authMe.value?.user_id ?? null)
const currentUserName = computed(() => authMe.value?.name || '')

const canView = computed(() => permissions.value.includes('view') || permissions.value.includes('manage'))
const canEdit = computed(() => permissions.value.includes('edit') || permissions.value.includes('manage'))
const canManage = computed(() => permissions.value.includes('manage'))

watch(sharedPlayerId, (playerId) => {
  const normalizedPlayerId = playerId.trim()
  if (normalizedPlayerId) {
    localStorage.setItem(PLAYER_ID_STORAGE_KEY, normalizedPlayerId)
  } else {
    localStorage.removeItem(PLAYER_ID_STORAGE_KEY)
  }

  const sequence = ++accountLookupSequence
  sharedMatchedAccount.value = null
  if (!normalizedPlayerId) return

  void accountsApi.getAccountById(normalizedPlayerId).then((response) => {
    if (sequence === accountLookupSequence && sharedPlayerId.value.trim() === normalizedPlayerId) {
      sharedMatchedAccount.value = response.data
    }
  }).catch(() => {
    if (sequence === accountLookupSequence) sharedMatchedAccount.value = null
  })
}, { immediate: true })

const handleInputSuccess = () => {
  refreshTrigger.value++
}

const handleEchoMainInputSuccess = () => {
  echoMainRefreshTrigger.value++
}

const handleAscensionInputSuccess = () => {
  ascensionRefreshTrigger.value++
}

const handleResonanceInputSuccess = () => {
  resonanceRefreshTrigger.value++
}

const resetAuthState = () => {
  isLoggedIn.value = false
  authMe.value = null
  tokenInput.value = ''
}

const isInvalidTokenResponse = (error: unknown) => {
  const response = (error as { response?: { status?: number } } | null)?.response
  return response?.status === 401
}

const keepTokenAfterConnectionFailure = () => {
  isLoggedIn.value = false
  authMe.value = null
  tokenInput.value = getStoredAuthToken()
}

const handleLogout = () => {
  clearStoredAuthToken()
  resetAuthState()
}

const restoreSession = async () => {
  const token = getStoredAuthToken()
  if (!token) {
    return
  }

  authLoading.value = true
  try {
    tokenInput.value = token
    const auth = await authApi.me()
    authMe.value = auth
    isLoggedIn.value = true
  } catch (error) {
    if (isInvalidTokenResponse(error)) {
      clearStoredAuthToken()
      resetAuthState()
    } else {
      keepTokenAfterConnectionFailure()
      ElMessage.warning('网络暂时不可用，token 已保留，网络恢复后可继续登录')
    }
  } finally {
    authLoading.value = false
  }
}

const handleLogin = async () => {
  const token = tokenInput.value.trim()
  if (!token) {
    ElMessage.warning('请输入 token')
    return
  }

  authLoading.value = true
  try {
    setStoredAuthToken(token)
    const auth = await authApi.me()
    authMe.value = auth
    isLoggedIn.value = true
    ElMessage.success('登录成功')
  } catch (error) {
    if (isInvalidTokenResponse(error)) {
      clearStoredAuthToken()
      resetAuthState()
      ElMessage.error('token 无效或已过期')
    } else {
      keepTokenAfterConnectionFailure()
      ElMessage.warning('网络暂时不可用，token 已保留，请在网络恢复后重试')
    }
  } finally {
    authLoading.value = false
  }
}

const handleUnauthorized = () => {
  const wasLoggedIn = isLoggedIn.value
  resetAuthState()
  if (wasLoggedIn) {
    ElMessage.warning('登录已失效，请重新登录')
  }
}

const handleOnline = () => {
  if (!isLoggedIn.value && getStoredAuthToken() && !authLoading.value) {
    void restoreSession()
  }
}

onMounted(async () => {
  window.addEventListener(authEvents.unauthorized, handleUnauthorized)
  window.addEventListener('online', handleOnline)
  await restoreSession()
})

onBeforeUnmount(() => {
  window.removeEventListener(authEvents.unauthorized, handleUnauthorized)
  window.removeEventListener('online', handleOnline)
})
</script>

<style scoped>
.container {
  min-height: 100vh;
  background: #f5f7fa;
}

.el-header {
  background: #409eff;
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0;
}

.header-content {
  width: min(1200px, 95vw);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

h1 {
  margin: 0;
  font-size: 20px;
}

.current-user {
  font-size: 14px;
  opacity: 0.92;
}

.login-card {
  max-width: 560px;
  margin: 0 auto;
}

.mt-16 {
  margin-top: 12px;
}
</style>
