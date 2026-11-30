-- New API 批次 07：MySQL 8 额度池表说明及部署校验。
-- 先备份主库，再启动本批版本，由 GORM AutoMigrate 创建以下五张表及索引。
-- 主键生成策略交给 GORM，不要提前手工创建缺少生成策略的 id 列。
-- 本脚本仅在启动迁移成功之后执行，可重复执行；不操作日志库或用户钱包。
-- 每个字段的中文注释由 model/credit_pool.go 的 GORM comment 标签生成。
-- 本批没有金额字段，期初、充值和变动流水属于批次 08。

ALTER TABLE `credit_pools` COMMENT = '外部额度池身份台账，不是用户钱包，无余额金额';
ALTER TABLE `credit_pool_projects` COMMENT = '共享额度池项目可见范围，不授予修改共享池权限';
ALTER TABLE `credit_pool_models` COMMENT = '额度池当前模型关联，历史配置另存';
ALTER TABLE `credit_pool_channels` COMMENT = '额度池当前采购账户渠道关联，禁止存储密钥';
ALTER TABLE `credit_pool_revisions` COMMENT = '追加保存的额度池配置历史，供后续核对使用';

-- 查看完整建表语句、字段注释、索引及由 GORM 配置的主键生成策略：
SHOW CREATE TABLE `credit_pools`;
SHOW CREATE TABLE `credit_pool_projects`;
SHOW CREATE TABLE `credit_pool_models`;
SHOW CREATE TABLE `credit_pool_channels`;
SHOW CREATE TABLE `credit_pool_revisions`;
