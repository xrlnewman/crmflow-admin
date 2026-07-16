const DEFAULT_API_BASE_URL = ''

export const demoSnapshot = Object.freeze({
  dashboard: Object.freeze({ todayClasses: 18, learningProgress: 64, pendingTasks: 7, currentStreak: 12, completedCourses: 42 }),
  courses: Object.freeze([
    { id: 'lead-001', name: '星河餐饮集团数字化升级', category: '连锁餐饮', teacher: '林琳 · 华东销售', lessons: 680, enrolled: 4, capacity: 5, level: '方案沟通', color: '#0E8A78' },
    { id: 'lead-002', name: '远山制造 MES 项目', category: '智能制造', teacher: '周启 · 企业销售', lessons: 420, enrolled: 3, capacity: 4, level: '需求确认', color: '#3D6BFF' },
    { id: 'lead-003', name: '澄海医药 CRM 采购', category: '医疗健康', teacher: '顾言 · 大客户', lessons: 260, enrolled: 2, capacity: 3, level: '商务报价', color: '#E7764B' },
    { id: 'lead-004', name: '北辰教育续约项目', category: '教育服务', teacher: '陈默 · 客户成功', lessons: 150, enrolled: 8, capacity: 10, level: '合同审批', color: '#D09A2E' },
  ]),
  schedules: Object.freeze([
    { id: 'activity-1', courseName: '方案演示 · 星河餐饮', date: '今天', time: '09:30 - 10:30', room: '视频会议', teacher: '林琳', status: '待完成' },
    { id: 'activity-2', courseName: '采购需求确认', date: '今天', time: '15:00 - 16:00', room: '客户现场', teacher: '周启', status: '待完成' },
    { id: 'activity-3', courseName: '报价复盘', date: '明天', time: '14:00 - 15:00', room: '销售会议室', teacher: '顾言', status: '已完成' },
  ]),
  students: Object.freeze([
    { id: 'contact-001', name: '赵思远', grade: '采购负责人', phone: '138****2201', progress: 86, courses: 3, status: '在跟进' },
    { id: 'contact-002', name: '程晓雯', grade: '运营总监', phone: '138****4438', progress: 72, courses: 2, status: '在跟进' },
    { id: 'contact-003', name: '韩子墨', grade: '信息中心', phone: '139****1028', progress: 64, courses: 4, status: '待续约' },
    { id: 'contact-004', name: '林语安', grade: '创始人', phone: '137****8840', progress: 100, courses: 1, status: '已成交' },
  ]),
  attendance: Object.freeze([{ id: 'touchpoint-1', scheduleId: 'activity-3', courseName: '报价复盘', date: '明天', time: '14:00 - 15:00', student: '顾言', status: '已完成' }]),
  tasks: Object.freeze([
    { id: 'followup-1', title: '发送餐饮 SaaS 方案与报价', course: '星河餐饮集团', due: '今天 20:00', status: '进行中', progress: 60 },
    { id: 'followup-2', title: '确认 MES 项目采购窗口', course: '远山制造', due: '明天 18:00', status: '待完成', progress: 0 },
    { id: 'followup-3', title: '完成医药客户合同评审', course: '澄海医药', due: '已完成', status: '已完成', progress: 100 },
  ]),
})

function envApiBaseUrl() { return typeof import.meta !== 'undefined' && import.meta.env ? import.meta.env.VITE_API_BASE_URL || DEFAULT_API_BASE_URL : DEFAULT_API_BASE_URL }
export function resolveAuthState({ baseUrl = '', token = '' } = {}) { return String(token).trim() ? 'authenticated' : String(baseUrl).trim() ? 'login' : 'offline-ready' }
function joinUrl(baseUrl, path) { return `${baseUrl.replace(/\/$/, '')}${path}` }
function readEnvelope(body, response) { if (!response.ok || !body || body.code !== 0) throw new Error(body?.message || `API 请求失败（${response.status}）`); return body.data }
function page(value) { return Array.isArray(value) ? { list: value, total: value.length } : value }

export function createApiClient({ baseUrl = envApiBaseUrl(), token: initialToken = '', storage = typeof globalThis.localStorage !== 'undefined' ? globalThis.localStorage : null, fetchImpl = globalThis.fetch } = {}) {
  let token = initialToken || storage?.getItem?.('crmflow_access_token') || ''
  async function request(path, options = {}) {
    if (!baseUrl || typeof fetchImpl !== 'function') throw new Error('API 未配置')
    const headers = { Accept: 'application/json', ...(options.body ? { 'Content-Type': 'application/json' } : {}), ...(token ? { Authorization: `Bearer ${token}` } : {}), ...(options.headers || {}) }
    const response = await fetchImpl(joinUrl(baseUrl, `/api/v1${path}`), { ...options, headers })
    let body; try { body = await response.json() } catch { throw new Error('API 返回格式错误') }
    return readEnvelope(body, response)
  }
  async function fallback(name, value, action) { try { return { source: 'api', data: await action() } } catch (error) { console.warn(`[CRMFlow] ${name} 回退演示数据`, error); return { source: 'demo', data: value } } }
  async function login(credentials) { const data = await request('/auth/login', { method: 'POST', body: JSON.stringify(credentials) }); if (!data?.accessToken) throw new Error('登录响应缺少访问令牌'); token = data.accessToken; storage?.setItem?.('crmflow_access_token', token); return data }
  async function logout() { if (baseUrl && token) { try { await request('/auth/logout', { method: 'POST' }) } catch {} } token = ''; storage?.removeItem?.('crmflow_access_token') }
  async function dashboard() { return fallback('dashboard', demoSnapshot.dashboard, () => request('/dashboard')) }
  async function courses() { return fallback('leads', { list: demoSnapshot.courses, total: demoSnapshot.courses.length }, async () => page(await request('/leads?page=1&pageSize=50'))) }
  async function schedules() { return fallback('activities', { list: demoSnapshot.schedules, total: demoSnapshot.schedules.length }, async () => page(await request('/activities?page=1&pageSize=50'))) }
  async function students() { return fallback('contacts', { list: demoSnapshot.students, total: demoSnapshot.students.length }, async () => page(await request('/contacts?page=1&pageSize=50'))) }
  async function attendance() { return fallback('touchpoints', { list: demoSnapshot.attendance, total: demoSnapshot.attendance.length }, async () => page(await request('/touchpoints?page=1&pageSize=50'))) }
  async function tasks() { return fallback('followups', { list: demoSnapshot.tasks, total: demoSnapshot.tasks.length }, async () => page(await request('/followups?page=1&pageSize=50'))) }
  async function enrollCourse(courseId) { const value = { id: `deal-${courseId}`, courseId, status: '已成交' }; return fallback('deal', value, () => request('/deals', { method: 'POST', headers: { 'Idempotency-Key': `crmflow-deal-${courseId}` }, body: JSON.stringify({ courseId }) })) }
  async function markAttendance(activityId) { const value = { ...(demoSnapshot.schedules.find((item) => item.id === activityId) || demoSnapshot.schedules[0]), status: '已完成' }; return fallback('activity-complete', value, () => request(`/activities/${activityId}/complete`, { method: 'POST', headers: { 'Idempotency-Key': `crmflow-activity-${activityId}` }, body: JSON.stringify({ status: '已签到' }) })) }
  return { login, logout, dashboard, courses, schedules, students, attendance, tasks, enrollCourse, markAttendance, getToken: () => token, isConfigured: () => Boolean(baseUrl) }
}
