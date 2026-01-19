-- 企业微信通讯录回调服务 - 数据库初始化脚本
-- 创建时间: 2024-01-19
-- 说明: 本脚本用于初始化数据库表结构，可重复执行

-- 设置字符集
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ============================================
-- 表: users (用户表)
-- ============================================
DROP TABLE IF EXISTS `users`;
CREATE TABLE `users` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `userid` VARCHAR(64) NOT NULL COMMENT '企业微信用户ID',
  `name` VARCHAR(100) NOT NULL COMMENT '姓名',
  `department` VARCHAR(500) DEFAULT NULL COMMENT '部门ID列表，逗号分隔',
  `position` VARCHAR(100) DEFAULT NULL COMMENT '职位',
  `mobile` VARCHAR(20) DEFAULT NULL COMMENT '手机号',
  `gender` VARCHAR(10) DEFAULT NULL COMMENT '性别（1男2女）',
  `email` VARCHAR(100) DEFAULT NULL COMMENT '邮箱',
  `avatar` VARCHAR(500) DEFAULT NULL COMMENT '头像URL',
  `status` TINYINT DEFAULT NULL COMMENT '激活状态（1已激活2已禁用4未激活）',
  `enable` TINYINT DEFAULT NULL COMMENT '启用状态（1启用0禁用）',
  `isleader` TINYINT DEFAULT NULL COMMENT '是否部门负责人（0否1是）',
  `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_userid` (`userid`),
  KEY `idx_department` (`department`(100)),
  KEY `idx_mobile` (`mobile`),
  KEY `idx_email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- ============================================
-- 表: departments (部门表)
-- ============================================
DROP TABLE IF EXISTS `departments`;
CREATE TABLE `departments` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `dept_id` VARCHAR(64) NOT NULL COMMENT '企业微信部门ID',
  `name` VARCHAR(100) NOT NULL COMMENT '部门名称',
  `parentid` VARCHAR(64) DEFAULT NULL COMMENT '父部门ID',
  `order_val` INT DEFAULT NULL COMMENT '排序值',
  `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_dept_id` (`dept_id`),
  KEY `idx_parentid` (`parentid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='部门表';

-- ============================================
-- 表: user_history (用户变更历史表)
-- ============================================
DROP TABLE IF EXISTS `user_history`;
CREATE TABLE `user_history` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `userid` VARCHAR(64) NOT NULL COMMENT '企业微信用户ID',
  `action` VARCHAR(20) NOT NULL COMMENT '操作类型（create/update/delete）',
  `change_time` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '变更时间',
  `old_data` JSON DEFAULT NULL COMMENT '变更前的数据（update/delete）',
  `new_data` JSON DEFAULT NULL COMMENT '变更后的数据（create/update）',
  PRIMARY KEY (`id`),
  KEY `idx_userid` (`userid`),
  KEY `idx_change_time` (`change_time`),
  KEY `idx_action` (`action`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户变更历史表';

-- ============================================
-- 表: department_history (部门变更历史表)
-- ============================================
DROP TABLE IF EXISTS `department_history`;
CREATE TABLE `department_history` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `dept_id` VARCHAR(64) NOT NULL COMMENT '企业微信部门ID',
  `action` VARCHAR(20) NOT NULL COMMENT '操作类型（create/update/delete）',
  `change_time` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '变更时间',
  `old_data` JSON DEFAULT NULL COMMENT '变更前的数据（update/delete）',
  `new_data` JSON DEFAULT NULL COMMENT '变更后的数据（create/update）',
  PRIMARY KEY (`id`),
  KEY `idx_dept_id` (`dept_id`),
  KEY `idx_change_time` (`change_time`),
  KEY `idx_action` (`action`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='部门变更历史表';

SET FOREIGN_KEY_CHECKS = 1;

-- ============================================
-- 初始化完成提示
-- ============================================
SELECT 'Database initialized successfully!' AS message;
