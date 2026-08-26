SET NAMES utf8mb4;
CREATE DATABASE IF NOT EXISTS gridpermit_db DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE gridpermit_db;

CREATE TABLE IF NOT EXISTS users (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  phone VARCHAR(20) NOT NULL,
  password_hash VARCHAR(100) NOT NULL,
  name VARCHAR(50) NOT NULL DEFAULT '',
  avatar VARCHAR(255) NOT NULL DEFAULT '',
	role VARCHAR(30) NOT NULL DEFAULT 'worker',
	active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id), UNIQUE KEY uk_users_phone (phone)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS substations (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  code VARCHAR(40) NOT NULL,
  name VARCHAR(120) NOT NULL,
  voltage_level VARCHAR(30) NOT NULL,
  bay VARCHAR(80) NOT NULL,
  operational_state VARCHAR(30) NOT NULL DEFAULT 'available',
  topic VARCHAR(200) NOT NULL DEFAULT '',
  substation_type VARCHAR(30) NOT NULL DEFAULT 'regular',
  substation_date DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  duration_hours INT NOT NULL DEFAULT 1,
  trainer VARCHAR(50) NOT NULL DEFAULT '',
  location VARCHAR(255) NOT NULL DEFAULT '',
  content_summary TEXT,
  participant_ids JSON,
  assessment_method VARCHAR(30) NOT NULL DEFAULT '',
  pass_rate DECIMAL(5,2) NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id), UNIQUE KEY uk_substations_code (code), KEY idx_substation_state (operational_state)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS switching_plans (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  substation_id BIGINT UNSIGNED NOT NULL,
  version INT NOT NULL DEFAULT 1,
  risk_level VARCHAR(20) NOT NULL DEFAULT 'medium',
  reviewer_ids JSON,
  request_id VARCHAR(64) NOT NULL DEFAULT '',
  created_by BIGINT UNSIGNED NOT NULL,
  submitted_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
  reviewed_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
  review_comment VARCHAR(500) NOT NULL DEFAULT '',
  submitted_at DATETIME(3) NULL,
  approved_at DATETIME(3) NULL,
  name VARCHAR(200) NOT NULL,
  plan_type VARCHAR(30) NOT NULL DEFAULT 'routine',
  area VARCHAR(100) NOT NULL DEFAULT '',
  plan_date DATETIME NOT NULL,
  inspector_id BIGINT UNSIGNED NOT NULL,
  total_score INT NOT NULL DEFAULT 0,
  status VARCHAR(30) NOT NULL DEFAULT 'draft',
  issue_count INT NOT NULL DEFAULT 0,
  passed_count INT NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id), KEY idx_plans_status (status), KEY idx_plans_request_id (request_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS permit_steps (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  plan_id BIGINT UNSIGNED NOT NULL,
  sequence INT NOT NULL DEFAULT 1,
  item_name VARCHAR(200) NOT NULL,
  prerequisite_step_id BIGINT UNSIGNED NULL,
  status VARCHAR(30) NOT NULL DEFAULT 'blocked',
  passed TINYINT(1) NOT NULL DEFAULT 0,
  remark VARCHAR(255) NOT NULL DEFAULT '',
  photo_url VARCHAR(255) NOT NULL DEFAULT '',
  acknowledged_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
  acknowledged_at DATETIME(3) NULL,
  PRIMARY KEY (id), KEY idx_steps_plan (plan_id), KEY idx_steps_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS execution_acks (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  plan_id BIGINT UNSIGNED NOT NULL,
  step_id BIGINT UNSIGNED NOT NULL,
  operator_id BIGINT UNSIGNED NOT NULL,
  result VARCHAR(30) NOT NULL,
  abnormal_detail TEXT,
  request_id VARCHAR(64) NOT NULL,
  title VARCHAR(200) NOT NULL DEFAULT '',
  description TEXT,
  occurred_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  site_id VARCHAR(50) NOT NULL DEFAULT '',
  area VARCHAR(100) NOT NULL DEFAULT '',
  severity_level VARCHAR(30) NOT NULL DEFAULT 'minor',
  category VARCHAR(50) NOT NULL DEFAULT '倒闸回执',
  involved_user_ids JSON,
  photo_urls JSON,
  status VARCHAR(30) NOT NULL DEFAULT 'acknowledged',
  rectification_measures TEXT,
  rectification_deadline DATETIME NULL,
  reporter_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id), UNIQUE KEY uk_ack_plan_step (plan_id, step_id), KEY idx_ack_request (request_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS step_transitions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  plan_id BIGINT UNSIGNED NOT NULL,
  step_id BIGINT UNSIGNED NOT NULL,
  from_status VARCHAR(30) NOT NULL,
  to_status VARCHAR(30) NOT NULL,
  actor_id BIGINT UNSIGNED NOT NULL,
  request_id VARCHAR(64) NOT NULL,
  detail VARCHAR(500) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id), KEY idx_transition_plan (plan_id), KEY idx_transition_request (request_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS operator_certifications (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  cert_type VARCHAR(50) NOT NULL DEFAULT '', cert_no VARCHAR(50) NOT NULL DEFAULT '',
	issue_org VARCHAR(100) NOT NULL DEFAULT '', issue_date DATE, valid_until DATE,
	cert_photo_url VARCHAR(255) NOT NULL DEFAULT '', status VARCHAR(30) NOT NULL DEFAULT 'pending',
	reviewed_by BIGINT UNSIGNED NOT NULL DEFAULT 0, reviewed_at DATETIME(3) NULL,
	created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
	PRIMARY KEY (id), UNIQUE KEY uk_certs_cert_no (cert_no), KEY idx_certs_user (user_id), KEY idx_certs_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS audit_logs (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  operator_id BIGINT UNSIGNED NOT NULL DEFAULT 0, operator_name VARCHAR(50) NOT NULL DEFAULT '',
  action VARCHAR(50) NOT NULL, entity_type VARCHAR(50) NOT NULL, entity_id VARCHAR(50) NOT NULL DEFAULT '',
  detail TEXT, ip VARCHAR(50) NOT NULL DEFAULT '', request_id VARCHAR(64) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id), KEY idx_audit_request (request_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO users (id, phone, password_hash, name, avatar, role, active) VALUES
(1, '13800000001', '$2a$10$bFfMuQAuKWflKxpuDYdFpeGJPVgD83q/.278LHYLL5S0DDmEfChX2', '系统管理员', '', 'admin', 1),
(2, '13800000002', '$2a$10$TMTpnDbEwRbtcbF9VJxAxe5IswQjmo7pboKI9zVtU.BYnhzdJpX9a', '王安全', '', 'safety_manager', 1),
(3, '13800000003', '$2a$10$TMTpnDbEwRbtcbF9VJxAxe5IswQjmo7pboKI9zVtU.BYnhzdJpX9a', '李监理', '', 'inspector', 1),
(4, '13800000004', '$2a$10$TMTpnDbEwRbtcbF9VJxAxe5IswQjmo7pboKI9zVtU.BYnhzdJpX9a', '赵工', '', 'worker', 1);

INSERT INTO substations (id, code, name, voltage_level, bay, operational_state, topic) VALUES
(1, 'SUB-A-110', '城北变电站', '110kV', '母联间隔', 'available', '城北变电站'),
(2, 'SUB-B-220', '临江变电站', '220kV', '1号主变间隔', 'maintenance', '临江变电站');

INSERT INTO operator_certifications (id, user_id, cert_type, cert_no, issue_org, issue_date, valid_until, status, reviewed_by, reviewed_at) VALUES
(1, 4, '高压电工作业证', 'HV20260001', '电力调度中心', DATE_SUB(CURDATE(), INTERVAL 30 DAY), DATE_ADD(CURDATE(), INTERVAL 300 DAY), 'approved', 1, NOW(3)),
(2, 3, '倒闸操作证', 'SW20260002', '电力调度中心', DATE_SUB(CURDATE(), INTERVAL 30 DAY), DATE_ADD(CURDATE(), INTERVAL 300 DAY), 'approved', 1, NOW(3)),
(3, 2, '安全复核证', 'RV20260003', '电力调度中心', DATE_SUB(CURDATE(), INTERVAL 30 DAY), DATE_ADD(CURDATE(), INTERVAL 300 DAY), 'approved', 1, NOW(3));

INSERT INTO switching_plans (id, substation_id, version, risk_level, reviewer_ids, request_id, created_by, submitted_by, reviewed_by, review_comment, submitted_at, approved_at, name, plan_type, area, plan_date, inspector_id, total_score, status, issue_count, passed_count) VALUES
(1, 1, 1, 'high', '["2"]', 'seed-completed', 4, 4, 2, '历史计划已复核', DATE_SUB(NOW(3), INTERVAL 2 DAY), DATE_SUB(NOW(3), INTERVAL 2 DAY), '110kV 母联转检修计划', 'routine', '母联间隔', DATE_SUB(NOW(), INTERVAL 1 DAY), 4, 100, 'completed', 0, 3),
(2, 2, 1, 'critical', '[]', 'seed-review', 4, 4, 0, '', NOW(3), NULL, '1号主变转冷备用计划', 'special', '主变间隔', DATE_ADD(NOW(), INTERVAL 1 DAY), 4, 0, 'review', 0, 0),
(3, 1, 1, 'medium', '["2"]', 'seed-approved', 4, 4, 2, '许可条件已核对', NOW(3), NOW(3), '10kV 馈线停电操作计划', 'routine', '馈线间隔', DATE_ADD(NOW(), INTERVAL 2 DAY), 4, 0, 'approved', 0, 0);

INSERT INTO permit_steps (id, plan_id, sequence, item_name, prerequisite_step_id, status, passed, acknowledged_by, acknowledged_at) VALUES
(1, 1, 1, '核对调度令编号', NULL, 'acknowledged', 1, 4, NOW(3)),
(2, 1, 2, '确认母联开关分位', 1, 'acknowledged', 1, 4, NOW(3)),
(3, 1, 3, '投入检修接地措施', 2, 'acknowledged', 1, 4, NOW(3)),
(4, 2, 1, '核对主变负荷转移完成', NULL, 'ready', 0, 0, NULL),
(5, 2, 2, '断开主变低压侧开关', 4, 'blocked', 0, 0, NULL),
(6, 3, 1, '核对馈线停电范围', NULL, 'ready', 0, 0, NULL),
(7, 3, 2, '验明无电后装设接地线', 6, 'blocked', 0, 0, NULL);

INSERT INTO audit_logs (id, operator_id, operator_name, action, entity_type, entity_id, detail, ip, request_id)
VALUES (1, 1, 'system', 'seed', 'system', '', '{"source":"init"}', '127.0.0.1', 'seed-init');
