-- CRMFlow MySQL 8.4 schema. 业务写入默认走可替换的 service/repository 层，以下表是生产持久化契约。
CREATE TABLE IF NOT EXISTS users (
  id CHAR(36) PRIMARY KEY,
  phone VARCHAR(32) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  name VARCHAR(80) NOT NULL,
  role VARCHAR(32) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS leads (
  id CHAR(36) PRIMARY KEY,
  name VARCHAR(160) NOT NULL,
  category VARCHAR(80) NOT NULL,
  owner VARCHAR(80) NOT NULL,
  amount DECIMAL(12,2) NOT NULL DEFAULT 0,
  stage VARCHAR(40) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_leads_stage (stage)
);
CREATE TABLE IF NOT EXISTS contacts (
  id CHAR(36) PRIMARY KEY,
  name VARCHAR(80) NOT NULL,
  title VARCHAR(80) NOT NULL,
  phone VARCHAR(32) NOT NULL,
  health_score INT NOT NULL DEFAULT 0,
  status VARCHAR(32) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_contacts_status (status)
);
CREATE TABLE IF NOT EXISTS activities (
  id CHAR(36) PRIMARY KEY,
  lead_id CHAR(36) NOT NULL,
  subject VARCHAR(160) NOT NULL,
  activity_date DATE NOT NULL,
  start_time TIME NOT NULL,
  end_time TIME NOT NULL,
  channel VARCHAR(80) NOT NULL,
  status VARCHAR(32) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_activities_lead_date (lead_id, activity_date)
);
CREATE TABLE IF NOT EXISTS deals (
  id CHAR(36) PRIMARY KEY,
  lead_id CHAR(36) NOT NULL,
  owner_id CHAR(36) NOT NULL,
  status VARCHAR(32) NOT NULL,
  idempotency_key VARCHAR(128) NULL UNIQUE,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_deals_lead_owner (lead_id, owner_id)
);
CREATE TABLE IF NOT EXISTS touchpoints (
  id CHAR(36) PRIMARY KEY,
  activity_id CHAR(36) NOT NULL,
  actor_id CHAR(36) NOT NULL,
  status VARCHAR(32) NOT NULL,
  note VARCHAR(500) NULL,
  idempotency_key VARCHAR(128) NULL UNIQUE,
  completed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_touchpoints_activity_actor (activity_id, actor_id)
);
CREATE TABLE IF NOT EXISTS followups (
  id CHAR(36) PRIMARY KEY,
  contact_id CHAR(36) NOT NULL,
  title VARCHAR(160) NOT NULL,
  due_at DATETIME NULL,
  status VARCHAR(32) NOT NULL,
  progress INT NOT NULL DEFAULT 0,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_followups_contact_status (contact_id, status)
);
CREATE TABLE IF NOT EXISTS crm_events (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  aggregate_type VARCHAR(40) NOT NULL,
  aggregate_id CHAR(36) NOT NULL,
  from_status VARCHAR(40) NULL,
  to_status VARCHAR(40) NOT NULL,
  actor VARCHAR(80) NOT NULL,
  note VARCHAR(500) NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_crm_events_aggregate (aggregate_type, aggregate_id, created_at)
);
INSERT IGNORE INTO users (id, phone, password_hash, name, role) VALUES ('user-demo','13900000000','demo-only','许汝林','admin');
INSERT IGNORE INTO leads (id,name,category,owner,amount,stage) VALUES
('lead-001','星河餐饮集团数字化升级','连锁餐饮','林琳 · 华东销售',680,'方案沟通'),
('lead-002','远山制造 MES 项目','智能制造','周启 · 企业销售',420,'需求确认'),
('lead-003','澄海医药 CRM 采购','医疗健康','顾言 · 大客户',260,'商务报价'),
('lead-004','北辰教育续约项目','教育服务','陈默 · 客户成功',150,'合同审批');
INSERT IGNORE INTO contacts (id,name,title,phone,health_score,status) VALUES
('contact-001','赵思远','采购负责人','13800002201',86,'在跟进'),
('contact-002','程晓雯','运营总监','13800004438',72,'在跟进'),
('contact-003','韩子墨','信息中心','13900001028',64,'待续约'),
('contact-004','林语安','创始人','13700008840',100,'已成交');
INSERT IGNORE INTO activities (id,lead_id,subject,activity_date,start_time,end_time,channel,status) VALUES
('activity-1','lead-001','方案演示 · 星河餐饮','2026-07-16','09:30:00','10:30:00','视频会议','待完成'),
('activity-2','lead-002','采购需求确认','2026-07-16','15:00:00','16:00:00','客户现场','待完成'),
('activity-3','lead-003','报价复盘','2026-07-17','14:00:00','15:00:00','销售会议室','已完成');
INSERT IGNORE INTO followups (id,contact_id,title,due_at,status,progress) VALUES
('followup-1','contact-001','发送餐饮 SaaS 方案与报价','2026-07-16 20:00:00','进行中',60),
('followup-2','contact-002','确认 MES 项目采购窗口','2026-07-17 18:00:00','待完成',0),
('followup-3','contact-003','完成医药客户合同评审','2026-07-15 18:00:00','已完成',100);
