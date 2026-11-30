-- New API batch 05. MySQL 8 alternative manual provisioning.
-- Run in the LOG database after backup. When logs use a separate database,
-- run the usage-log script there. Startup AutoMigrate is an alternative.
-- Existing data remains unassigned. No usage or monetary values are rewritten.
-- The target tables must already exist. All operations are idempotent.

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'actual_channel_id'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `actual_channel_id` bigint NOT NULL DEFAULT 0 COMMENT ''实际执行渠道ID快照，独立于原计费渠道字段''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'attribution_version'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `attribution_version` bigint NOT NULL DEFAULT 0 COMMENT ''归属快照版本，0历史未采集，1已采集''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'project_id'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `project_id` bigint NOT NULL DEFAULT 0 COMMENT ''请求开始时项目ID，0未归属''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'project_code'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `project_code` varchar(32) NOT NULL DEFAULT '''' COMMENT ''请求开始时项目编码快照''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'project_name'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `project_name` varchar(64) NOT NULL DEFAULT '''' COMMENT ''请求开始时项目名称快照''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'department_id'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `department_id` bigint NOT NULL DEFAULT 0 COMMENT ''请求开始时费用承担部门ID''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'department_code'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `department_code` varchar(32) NOT NULL DEFAULT '''' COMMENT ''请求开始时部门编码快照''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'department_name'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `department_name` varchar(64) NOT NULL DEFAULT '''' COMMENT ''请求开始时部门名称快照''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'supplier_account_id'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `supplier_account_id` bigint NOT NULL DEFAULT 0 COMMENT ''实际所选渠道采购账户ID，0未关联''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'supplier_account_name'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `supplier_account_name` varchar(128) NOT NULL DEFAULT '''' COMMENT ''实际所选渠道采购账户展示名快照''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'procurement_currency'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `procurement_currency` varchar(3) NOT NULL DEFAULT '''' COMMENT ''实际所选渠道采购币种，不代表采购成本''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'usage_source'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `usage_source` varchar(32) NOT NULL DEFAULT '''' COMMENT ''用量来源，空为历史未采集，unknown为来源未知''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'logs' AND index_name = 'idx_logs_project_id'), 'SELECT 1', 'CREATE INDEX `idx_logs_project_id` ON `logs` (`project_id`)');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'logs' AND index_name = 'idx_logs_department_id'), 'SELECT 1', 'CREATE INDEX `idx_logs_department_id` ON `logs` (`department_id`)');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'logs' AND index_name = 'idx_logs_supplier_account_id'), 'SELECT 1', 'CREATE INDEX `idx_logs_supplier_account_id` ON `logs` (`supplier_account_id`)');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;
