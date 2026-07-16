const DEFAULT_API_BASE_URL = '';

export const demoSnapshot = Object.freeze({
  dashboard: Object.freeze({ todayClasses: 2, learningProgress: 72, pendingTasks: 3, currentStreak: 12, completedCourses: 4 }),
  courses: Object.freeze([{ id: 'course-english', name: '自然拼读进阶', category: '英语启蒙', teacher: '林老师', lessons: 24, enrolled: 18, capacity: 20, level: '进阶', color: '#6D4AFF' }, { id: 'course-code', name: '少儿编程启蒙', category: '编程启蒙', teacher: '周老师', lessons: 16, enrolled: 12, capacity: 16, level: '基础', color: '#18A889' }, { id: 'course-art', name: '创意美术小课堂', category: '艺术素养', teacher: '顾老师', lessons: 12, enrolled: 9, capacity: 12, level: '兴趣', color: '#FF7A59' }, { id: 'course-math', name: '思维数学挑战营', category: '数学思维', teacher: '陈老师', lessons: 20, enrolled: 15, capacity: 18, level: '进阶', color: '#E7A72B' }]),
  schedules: Object.freeze([{ id: 'schedule-1', courseName: '自然拼读进阶', date: '今天', time: '09:30 - 10:30', room: 'A-203', teacher: '林老师', status: '待签到' }, { id: 'schedule-2', courseName: '少儿编程启蒙', date: '今天', time: '15:00 - 16:00', room: '创客教室', teacher: '周老师', status: '待签到' }, { id: 'schedule-3', courseName: '创意美术小课堂', date: '明天', time: '14:00 - 15:00', room: '艺术教室', teacher: '顾老师', status: '已完成' }]),
  students: Object.freeze([{ id: 'student-001', name: '许小满', grade: '三年级', phone: '138****2201', progress: 86, courses: 3, status: '在读' }, { id: 'student-002', name: '周知行', grade: '二年级', phone: '138****4438', progress: 72, courses: 2, status: '在读' }, { id: 'student-003', name: '顾星河', grade: '四年级', phone: '139****1028', progress: 64, courses: 4, status: '待续费' }, { id: 'student-004', name: '林语安', grade: '一年级', phone: '137****8840', progress: 100, courses: 1, status: '已结课' }]),
  attendance: Object.freeze([{ id: 'attendance-1', scheduleId: 'schedule-3', courseName: '创意美术小课堂', date: '明天', time: '14:00 - 15:00', student: '许小满', status: '已签到' }]),
  tasks: Object.freeze([{ id: 'task-1', title: '完成自然拼读第 6 课', course: '自然拼读进阶', due: '今天 20:00', status: '进行中', progress: 60 }, { id: 'task-2', title: '提交 Scratch 小作品', course: '少儿编程启蒙', due: '明天 18:00', status: '待完成', progress: 0 }, { id: 'task-3', title: '复习单元词卡', course: '自然拼读进阶', due: '已完成', status: '已完成', progress: 100 }]),
});

function envApiBaseUrl() { return typeof import.meta !== 'undefined' && import.meta.env ? import.meta.env.VITE_API_BASE_URL || DEFAULT_API_BASE_URL : DEFAULT_API_BASE_URL; }
export function resolveAuthState({ baseUrl = '', token = '' } = {}) { return String(token).trim() ? 'authenticated' : String(baseUrl).trim() ? 'login' : 'offline-ready'; }
function joinUrl(baseUrl, path) { return `${baseUrl.replace(/\/$/, '')}${path}`; }
function readEnvelope(body, response) { if (!response.ok || !body || body.code !== 0) throw new Error(body?.message || `API 请求失败（${response.status}）`); return body.data; }
function page(value) { return Array.isArray(value) ? { list: value, total: value.length } : value; }

export function createApiClient({ baseUrl = envApiBaseUrl(), token: initialToken = '', storage = typeof globalThis.localStorage !== 'undefined' ? globalThis.localStorage : null, fetchImpl = globalThis.fetch } = {}) {
  let token = initialToken || storage?.getItem?.('eduflow_access_token') || '';
  async function request(path, options = {}) { if (!baseUrl || typeof fetchImpl !== 'function') throw new Error('API 未配置'); const headers = { Accept: 'application/json', ...(options.body ? { 'Content-Type': 'application/json' } : {}), ...(token ? { Authorization: `Bearer ${token}` } : {}), ...(options.headers || {}) }; const response = await fetchImpl(joinUrl(baseUrl, `/api/v1${path}`), { ...options, headers }); let body; try { body = await response.json(); } catch { throw new Error('API 返回格式错误'); } return readEnvelope(body, response); }
  async function fallback(name, value, action) { try { return { source: 'api', data: await action() }; } catch (error) { console.warn(`[EduFlow] ${name} 回退演示数据`, error); return { source: 'demo', data: value }; } }
  async function login(credentials) { const data = await request('/auth/login', { method: 'POST', body: JSON.stringify(credentials) }); if (!data?.accessToken) throw new Error('登录响应缺少访问令牌'); token = data.accessToken; storage?.setItem?.('eduflow_access_token', token); return data; }
  async function logout() { if (baseUrl && token) { try { await request('/auth/logout', { method: 'POST' }); } catch (error) { console.warn('[EduFlow] 退出接口失败', error); } } token = ''; storage?.removeItem?.('eduflow_access_token'); }
  async function dashboard() { return fallback('dashboard', demoSnapshot.dashboard, () => request('/dashboard')); }
  async function courses() { return fallback('courses', { list: demoSnapshot.courses, total: demoSnapshot.courses.length }, async () => page(await request('/courses?page=1&pageSize=50'))); }
  async function schedules() { return fallback('schedules', { list: demoSnapshot.schedules, total: demoSnapshot.schedules.length }, async () => page(await request('/schedules?page=1&pageSize=50'))); }
  async function students() { return fallback('students', { list: demoSnapshot.students, total: demoSnapshot.students.length }, async () => page(await request('/students?page=1&pageSize=50'))); }
  async function attendance() { return fallback('attendance', { list: demoSnapshot.attendance, total: demoSnapshot.attendance.length }, async () => page(await request('/attendance?page=1&pageSize=50'))); }
  async function tasks() { return fallback('tasks', { list: demoSnapshot.tasks, total: demoSnapshot.tasks.length }, async () => page(await request('/tasks?page=1&pageSize=50'))); }
  async function enrollCourse(courseId) { const value = { id: `enroll-${courseId}`, courseId, status: '已报名' }; return fallback('enroll-course', value, () => request('/enrollments', { method: 'POST', headers: { 'Idempotency-Key': `eduflow-enroll-${courseId}` }, body: JSON.stringify({ courseId }) })); }
  async function markAttendance(scheduleId) { const value = { ...(demoSnapshot.schedules.find((item) => item.id === scheduleId) || demoSnapshot.schedules[0]), status: '已签到' }; return fallback('mark-attendance', value, () => request(`/attendance/${scheduleId}/mark`, { method: 'POST', headers: { 'Idempotency-Key': `eduflow-attendance-${scheduleId}` }, body: JSON.stringify({ status: '已签到' }) })); }
  return { login, logout, dashboard, courses, schedules, students, attendance, tasks, enrollCourse, markAttendance, getToken: () => token, isConfigured: () => Boolean(baseUrl) };
}
