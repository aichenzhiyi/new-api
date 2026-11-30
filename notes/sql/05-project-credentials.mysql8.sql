-- New API batch 05. MySQL 8 alternative manual provisioning.
-- Run in the PRIMARY database after backup. When logs use a separate database,
-- run the usage-log script there. Startup AutoMigrate is an alternative.
-- Existing data remains unassigned. No usage or monetary values are rewritten.
-- The target tables must already exist. All operations are idempotent.

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'tokens' AND column_name = 'project_id'), 'SELECT 1', 'ALTER TABLE `tokens` ADD COLUMN `project_id` bigint NOT NULL DEFAULT 0 COMMENT ''凭证项目ID，0为历史或个人未归属，不根据用户关系回填''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'midjourneys' AND column_name = 'attribution_data'), 'SELECT 1', 'ALTER TABLE `midjourneys` ADD COLUMN `attribution_data` text NULL COMMENT ''提交请求的项目及采购账户归属快照JSON，历史为空''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'midjourneys' AND column_name = 'request_id'), 'SELECT 1', 'ALTER TABLE `midjourneys` ADD COLUMN `request_id` varchar(64) NOT NULL DEFAULT '''' COMMENT ''提交请求标识，用于异步结算关联''');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;

SET @project_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'tokens' AND index_name = 'idx_tokens_project_id'), 'SELECT 1', 'CREATE INDEX `idx_tokens_project_id` ON `tokens` (`project_id`)');
PREPARE project_stmt FROM @project_ddl;
EXECUTE project_stmt;
DEALLOCATE PREPARE project_stmt;
