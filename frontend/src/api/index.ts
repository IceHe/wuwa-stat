import axios from 'axios'
import { ElMessage } from 'element-plus'

const AUTH_TOKEN_KEY = 'wuwa_auth_token'
const AUTH_UNAUTHORIZED_EVENT = 'wuwa-auth-unauthorized'

let authMeCache: AuthMeResponse | null = null
let authMeCacheToken = ''
let authMePendingRequest: Promise<AuthMeResponse> | null = null
let authMePendingToken = ''

const api = axios.create({
  baseURL: '/api',
  timeout: 10000
})

export type Permission = 'manage' | 'view' | 'edit'

export interface TacetRecord {
  id?: number
  date: string
  player_id: string
  gold_tubes: number
  purple_tubes: number
  claim_count: 1 | 2
  sola_level: number
  created_by_user_id?: number | null
  created_at?: string
}

export interface TacetRecordsResponse {
  data: TacetRecord[]
  total: number
  page_size: number
  current_page: number
}

export interface TacetStats {
  total_records: number
  total_claim_count: number
  total_gold_tubes: number
  total_purple_tubes: number
  avg_gold_tubes: number
  avg_purple_tubes: number
  player_count: number
}

export interface TacetDropCombination {
  gold_tubes: number
  purple_tubes: number
  claim_count: number
  experience: number
  count: number
  percentage: number
}

export interface TacetSolaLevelStats {
  sola_level: number
  combinations: TacetDropCombination[]
  total_count: number
  avg_experience: number
}

export interface TacetDetailedStats {
  level_stats: TacetSolaLevelStats[]
}

export interface AscensionRecord {
  id?: number
  date: string
  player_id: string
  sola_level: number
  drop_count: number
  created_by_user_id?: number | null
  created_at?: string
}

export interface AscensionRecordsResponse {
  data: AscensionRecord[]
  total: number
  page_size: number
  current_page: number
}

export interface AscensionDropCombination {
  drop_count: number
  count: number
  percentage: number
}

export interface AscensionSolaLevelStats {
  sola_level: number
  combinations: AscensionDropCombination[]
  total_count: number
  avg_drop_count: number
}

export interface AscensionDetailedStats {
  level_stats: AscensionSolaLevelStats[]
}

export interface ResonanceRecord {
  id?: number
  date: string
  player_id: string
  sola_level: number
  claim_count: 1 | 2
  gold: number
  purple: number
  blue: number
  green: number
  created_by_user_id?: number | null
  created_at?: string
}

export interface ResonanceRecordsResponse {
  data: ResonanceRecord[]
  total: number
  page_size: number
  current_page: number
}

export interface ResonanceDropCombination {
  claim_count: number
  gold: number
  purple: number
  blue: number
  green: number
  count: number
  percentage: number
}

export interface ResonanceSolaLevelStats {
  sola_level: number
  combinations: ResonanceDropCombination[]
  total_count: number
  total_claim_count: number
  total_gold: number
  total_purple: number
  total_blue: number
  total_green: number
  avg_gold: number
  avg_purple: number
  avg_blue: number
  avg_green: number
}

export interface ResonanceDetailedStats {
  level_stats: ResonanceSolaLevelStats[]
}

export interface EchoMainRecord {
  id?: number
  date: string
  player_id: string
  sola_level: number
  c3_main_stat: string
  c1_main_stat: string
  tacet_domain: string
  echo_set: string
  created_by_user_id?: number | null
  created_at?: string
}

export interface EchoMainRecordsResponse {
  data: EchoMainRecord[]
  total: number
  page_size: number
  current_page: number
}

export interface EchoMainDetailStat {
  date: string
  player_id: string
  sola_level: number
  c3_main_stat: string
  c1_main_stat: string
  tacet_domain: string
  echo_set: string
  count: number
}

export interface EchoMainSummaryStat {
  dimension: string
  value: string
  count: number
  percentage: number
}

export interface EchoMainStats {
  details: EchoMainDetailStat[]
  summary: EchoMainSummaryStat[]
}

export interface AuthMeResponse {
  user_id: number
  name: string
  permissions: Permission[]
}

export interface ActiveAccount {
  account_id: number
  id: string
  abbr: string
  phone_tail: string
  nickname: string
  is_active: boolean
  current_waveplate: number
  current_waveplate_crystal: number
  daily_task: boolean
  daily_task_status: string
}

export interface CreateRecordsOptions {
  skipEnergyDeduction?: boolean
}

export const getStoredAuthToken = (): string => localStorage.getItem(AUTH_TOKEN_KEY) || ''

export const setStoredAuthToken = (token: string) => {
  localStorage.setItem(AUTH_TOKEN_KEY, token)
}

export const clearStoredAuthToken = () => {
  localStorage.removeItem(AUTH_TOKEN_KEY)
  authMeCache = null
  authMeCacheToken = ''
  authMePendingRequest = null
  authMePendingToken = ''
}

api.interceptors.request.use((config) => {
  const token = getStoredAuthToken()
  if (token) {
    config.headers = config.headers || {}
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (response) => response,
  (error) => {
    const status = error?.response?.status
    if (status === 401) {
      clearStoredAuthToken()
      window.dispatchEvent(new Event(AUTH_UNAUTHORIZED_EVENT))
    } else if (status === 403) {
      ElMessage.error('无权限')
    } else if (status === 503) {
      ElMessage.error(error?.response?.data?.detail || '服务不可用')
    }
    return Promise.reject(error)
  }
)

export const authEvents = {
  unauthorized: AUTH_UNAUTHORIZED_EVENT
}

const fetchAuthMe = async (): Promise<AuthMeResponse> => {
  const response = await api.get<AuthMeResponse>('/auth/me')
  return response.data
}

export const getAuthMe = async (forceRefresh = false): Promise<AuthMeResponse | null> => {
  const token = getStoredAuthToken()
  if (!token) {
    authMeCache = null
    authMeCacheToken = ''
    authMePendingRequest = null
    return null
  }

  const shouldUseCache =
    !forceRefresh &&
    authMeCache !== null &&
    authMeCacheToken === token

  if (shouldUseCache) {
    return authMeCache
  }

  if (!forceRefresh && authMePendingRequest && authMePendingToken === token) {
    return authMePendingRequest
  }

  authMePendingToken = token
  authMePendingRequest = fetchAuthMe()
    .then((authMe) => {
      authMeCache = authMe
      authMeCacheToken = token
      return authMe
    })
    .finally(() => {
      authMePendingRequest = null
      authMePendingToken = ''
    })

  return authMePendingRequest
}

export const authApi = {
  me: () => getAuthMe()
}

export const accountsApi = {
  getActiveAccounts: () => api.get<ActiveAccount[]>('/accounts/active'),
  getAccountById: (playerId: string) =>
    api.get<ActiveAccount>(`/accounts/by-id/${encodeURIComponent(playerId)}`)
}

export const tacetApi = {
  createRecords: (records: TacetRecord[], options?: CreateRecordsOptions) =>
    api.post<TacetRecord[]>('/tacet_records', {
      tacet_records: records,
      skip_energy_deduction: !!options?.skipEnergyDeduction
    }),

  getRecords: (params?: {
    player_id?: string
    start_date?: string
    end_date?: string
    sola_level?: number
    skip?: number
    limit?: number
  }) => api.get<TacetRecordsResponse>('/tacet_records', { params }),

  getStats: (params?: {
    player_id?: string
    start_date?: string
    end_date?: string
  }) => api.get<TacetStats>('/stats', { params }),

  getDetailedStats: (params?: {
    player_id?: string
    start_date?: string
    end_date?: string
  }) => api.get<TacetDetailedStats>('/detailed-stats', { params }),

  getPlayerIds: () => api.get<string[]>('/player-ids'),

  deleteRecord: (id: number) => api.delete(`/tacet_records/${id}`)
}

export const ascensionApi = {
  createRecords: (records: AscensionRecord[], options?: CreateRecordsOptions) =>
    api.post<AscensionRecord[]>('/ascension-records', {
      ascension_records: records,
      skip_energy_deduction: !!options?.skipEnergyDeduction
    }),

  getRecords: (params?: {
    player_id?: string
    start_date?: string
    end_date?: string
    sola_level?: number
    skip?: number
    limit?: number
  }) => api.get<AscensionRecordsResponse>('/ascension-records', { params }),

  getDetailedStats: (params?: {
    player_id?: string
    start_date?: string
    end_date?: string
  }) => api.get<AscensionDetailedStats>('/ascension-detailed-stats', { params }),

  getPlayerIds: () => api.get<string[]>('/ascension-player-ids'),

  deleteRecord: (id: number) => api.delete(`/ascension-records/${id}`)
}

export const resonanceApi = {
  createRecords: (records: ResonanceRecord[], options?: CreateRecordsOptions) =>
    api.post<ResonanceRecord[]>('/resonance-records', {
      resonance_records: records,
      skip_energy_deduction: !!options?.skipEnergyDeduction
    }),

  getRecords: (params?: {
    player_id?: string
    start_date?: string
    end_date?: string
    sola_level?: number
    skip?: number
    limit?: number
  }) => api.get<ResonanceRecordsResponse>('/resonance-records', { params }),

  getDetailedStats: (params?: {
    player_id?: string
    start_date?: string
    end_date?: string
  }) => api.get<ResonanceDetailedStats>('/resonance-detailed-stats', { params }),

  getPlayerIds: () => api.get<string[]>('/resonance-player-ids'),

  deleteRecord: (id: number) => api.delete(`/resonance-records/${id}`)
}

export const echoMainApi = {
  createRecords: (records: Omit<EchoMainRecord, 'id' | 'created_by_user_id' | 'created_at'>[], options?: CreateRecordsOptions) =>
    api.post<EchoMainRecord[]>('/echo-main-records', {
      records,
      skip_energy_deduction: !!options?.skipEnergyDeduction
    }),

  getRecords: (params?: {
    player_id?: string
    start_date?: string
    end_date?: string
    sola_level?: number
    skip?: number
    limit?: number
  }) => api.get<EchoMainRecordsResponse>('/echo-main-records', { params }),

  getStats: (params?: {
    player_id?: string
    start_date?: string
    end_date?: string
    sola_level?: number
  }) => api.get<EchoMainStats>('/echo-main-stats', { params }),

  getPlayerIds: () => api.get<string[]>('/echo-main-player-ids'),

  deleteRecord: (id: number) => api.delete(`/echo-main-records/${id}`)
}

export interface RewardEventInput {
  version: string
  name: string
  astrites: number
  tuners: number
  green: number
  blue: number
  purple: number
  gold: number
}

export interface RewardEvent extends RewardEventInput {
  id: number
}

export interface EventRewardRecordInput {
  event_id: number
  date: string
  player_id: string
  duration_minutes: number
  astrites: number
}

export interface EventRewardRecord extends EventRewardRecordInput {
  id: number
  created_by_user_id: number
  created_at: string
}

export interface EventRewardStats {
  event_id: number
  record_count: number
  average_minutes: number
  shortest_minutes: number
  longest_minutes: number
  mode_minutes: string
  seconds_per_astrite: number | null
  material_average_minutes: number | null
  material_sample_count: number
}

interface EventRewardFilters {
  player_id?: string
  event_id?: number
}

export const eventRewardsApi = {
  getEvents: () => api.get<RewardEvent[]>('/reward-events'),
  createEvent: (event: RewardEventInput) => api.post<RewardEvent>('/reward-events', event),
  updateEvent: (id: number, event: RewardEventInput) => api.put<RewardEvent>(`/reward-events/${id}`, event),
  createRecord: (record: EventRewardRecordInput) => api.post<EventRewardRecord>('/event-reward-records', record),
  getRecords: (params: EventRewardFilters & { skip: number; limit: number }) =>
    api.get<{ data: EventRewardRecord[]; total: number }>('/event-reward-records', { params }),
  getStats: (params: EventRewardFilters) => api.get<EventRewardStats[]>('/event-reward-stats', { params }),
  deleteRecord: (id: number) => api.delete(`/event-reward-records/${id}`)
}
