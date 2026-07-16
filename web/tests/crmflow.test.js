import test from 'node:test';
import assert from 'node:assert/strict';
import { demoSnapshot, resolveAuthState } from '../src/api/client.js';

test('CRMFlow 演示数据覆盖商机、客户与活动闭环', () => {
  assert.equal(demoSnapshot.dashboard.todayClasses, 18);
  assert.equal(demoSnapshot.courses[1].category, '智能制造');
  assert.equal(demoSnapshot.students.length, 4);
  assert.equal(demoSnapshot.attendance[0].status, '已完成');
});

test('认证状态在未配置 API 时仍允许离线演示', () => {
  assert.equal(resolveAuthState({}), 'offline-ready');
  assert.equal(resolveAuthState({ baseUrl: 'https://api.example.com' }), 'login');
  assert.equal(resolveAuthState({ baseUrl: 'https://api.example.com', token: 'demo' }), 'authenticated');
});

