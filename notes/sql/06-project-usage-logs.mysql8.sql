-- New API batch 06; run in the LOG MySQL 8 database after backup.
-- Use the separately configured log database when present.
-- Old logs remain untouched; only new records with a payload can be replayed.

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'quota_data_event_id'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `quota_data_event_id` varchar(64) NOT NULL DEFAULT '''' COMMENT ''幂等聚合事件ID，历史为空''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'logs' AND column_name = 'quota_data_payload'), 'SELECT 1', 'ALTER TABLE `logs` ADD COLUMN `quota_data_payload` text NULL COMMENT ''可重放聚合参数JSON，不含密钥，仅开启聚合时采集''');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;

SET @usage_ddl = IF(EXISTS(SELECT 1 FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'logs' AND index_name = 'idx_logs_quota_data_event_id'), 'SELECT 1', 'CREATE INDEX `idx_logs_quota_data_event_id` ON `logs` (`quota_data_event_id`)');
PREPARE usage_stmt FROM @usage_ddl;
EXECUTE usage_stmt;
DEALLOCATE PREPARE usage_stmt;
