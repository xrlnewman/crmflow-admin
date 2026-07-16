import test from 'node:test';
import assert from 'node:assert/strict';
import { demoSnapshot, resolveAuthState } from '../src/api/client.js';

test('EduFlow 演示数据覆盖课程、学员与考勤闭环', () => {
  assert.equal(demoSnapshot.dashboard.todayClasses, 2);
  assert.equal(demoSnapshot.courses[1].category, '编程启蒙');
  assert.equal(demoSnapshot.students.length, 4);
  assert.equal(demoSnapshot.attendance[0].status, '已签到');
});

test('认证状态在未配置 API 时仍允许离线演示', () => {
  assert.equal(resolveAuthState({}), 'offline-ready');
  assert.equal(resolveAuthState({ baseUrl: 'https://api.example.com' }), 'login');
  assert.equal(resolveAuthState({ baseUrl: 'https://api.example.com', token: 'demo' }), 'authenticated');
});
