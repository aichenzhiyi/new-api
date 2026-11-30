-- New API batch 06; run in the PRIMARY MySQL 8 database after backup.
-- Requires the existing quota_data table. Startup AutoMigrate is an alternative.
-- Historical totals remain unassigned. No usage, wallet or price is rewritten.

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'attribution_version'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `attribution_version` bigint NOT NULL DEFAULT 0 COMMENT ''归属快照版本，0历史未采集''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'project_id'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `project_id` bigint NOT NULL DEFAULT 0 COMMENT ''调用时项目ID，0未归属''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'project_code'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `project_code` varchar(32) NOT NULL DEFAULT '''' COMMENT ''调用时项目编码快照''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'project_name'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `project_name` varchar(64) NOT NULL DEFAULT '''' COMMENT ''调用时项目名称快照''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'department_id'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `department_id` bigint NOT NULL DEFAULT 0 COMMENT ''调用时费用承担部门ID''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'department_code'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `department_code` varchar(32) NOT NULL DEFAULT '''' COMMENT ''调用时部门编码快照''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'department_name'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `department_name` varchar(64) NOT NULL DEFAULT '''' COMMENT ''调用时部门名称快照''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'actual_channel_id'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `actual_channel_id` bigint NOT NULL DEFAULT 0 COMMENT ''实际执行渠道ID，原channel_id计费含义保留''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'supplier_account_id'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `supplier_account_id` bigint NOT NULL DEFAULT 0 COMMENT ''实际采购账户ID，0未关联''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'supplier_account_name'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `supplier_account_name` varchar(128) NOT NULL DEFAULT '''' COMMENT ''采购账户名称快照''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'procurement_currency'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `procurement_currency` varchar(3) NOT NULL DEFAULT '''' COMMENT ''采购币种快照，不代表成本''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'prompt_tokens'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `prompt_tokens` bigint NOT NULL DEFAULT 0 COMMENT ''输入Token汇总''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'completion_tokens'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `completion_tokens` bigint NOT NULL DEFAULT 0 COMMENT ''输出Token汇总''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND column_name = 'breakdown_known_count'), 'SELECT 1', 'ALTER TABLE `quota_data` ADD COLUMN `breakdown_known_count` bigint NOT NULL DEFAULT 0 COMMENT ''采集输入输出分类的消费记录数，历史为0''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND index_name = 'idx_quota_data_project_id'), 'SELECT 1', 'CREATE INDEX `idx_quota_data_project_id` ON `quota_data` (`project_id`)');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND index_name = 'idx_quota_data_department_id'), 'SELECT 1', 'CREATE INDEX `idx_quota_data_department_id` ON `quota_data` (`department_id`)');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'quota_data' AND index_name = 'idx_quota_data_supplier_account_id'), 'SELECT 1', 'CREATE INDEX `idx_quota_data_supplier_account_id` ON `quota_data` (`supplier_account_id`)');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

CREATE TABLE IF NOT EXISTS `quota_data_events` (
  `event_id` varchar(64) NOT NULL COMMENT '唯一聚合事件标识，已处理标识必须保留以防重放重复累计',
  `project_id` bigint NOT NULL DEFAULT 0 COMMENT '事件发生时项目ID，0未归属',
  `department_id` bigint NOT NULL DEFAULT 0 COMMENT '事件发生时费用承担部门ID',
  `supplier_account_id` bigint NOT NULL DEFAULT 0 COMMENT '事件发生时采购账户ID',
  `model_name` varchar(64) NOT NULL DEFAULT '' COMMENT '原模型统计名称',
  `created_at` bigint NOT NULL COMMENT '消费记录时间戳',
  `payload` text NOT NULL COMMENT '不含密钥的原始聚合参数JSON',
  `applied` boolean NOT NULL COMMENT '是否已与聚合增量一并提交',
  `applied_at` bigint NOT NULL DEFAULT 0 COMMENT '聚合提交时间，0待处理',
  PRIMARY KEY (`event_id`),
  KEY `idx_quota_data_events_project_id` (`project_id`),
  KEY `idx_quota_data_events_department_id` (`department_id`),
  KEY `idx_quota_data_events_supplier_account_id` (`supplier_account_id`),
  KEY `idx_quota_data_events_created_at` (`created_at`),
  KEY `idx_quota_data_events_applied` (`applied`)
) COMMENT='可重试的聚合投递及幂等台账，不是另一份Token统计';
