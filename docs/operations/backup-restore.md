# 备份与恢复

## 需要备份的内容
1. **MySQL**：业务表、权限/菜单、调度任务、审计日志与文件元数据。
2. **对象存储（MinIO / RustFS）**：`sys_file` 指向的附件、头像、导入图片、导出文件等对象。

## MySQL 备份
```bash
DATABASE_URL="mysql://user:pass@host:3306/stack_tpl_go" ./scripts/backup.sh
```
备份产物在 `backups/<时间戳>/mysql-<库名>.sql.gz`（使用 `--single-transaction`，不锁业务表）。

## 对象存储备份
- 本机开发：设置 `MINIO_DATA_DIR` 后重新运行备份脚本，会额外生成 `minio-data.tar.gz`。
- Docker Compose：备份 `minio-data` 卷，或直接备份映射到宿主机的数据目录。
- 生产环境建议使用对象存储自带的版本控制 / 跨地域复制，并定期校验恢复。

## 恢复
```bash
DATABASE_URL="mysql://user:pass@host:3306/stack_tpl_go" ./scripts/restore.sh backups/<时间戳>/mysql-stack_tpl_go.sql.gz
```
恢复前先停应用或切到维护窗口。对象存储恢复需要把备份目录解回原路径/卷后再启动应用。

## 建议策略
- 数据库：每日全量 + binlog 增量（按业务恢复点目标调整）。
- 对象存储：每日增量，重要附件定期做恢复演练。
- 每次升级/迁移前手动打一次备份并保存 `schema_migrations` 版本。
