#!/usr/bin/env bash
# 备份 MySQL（以及可选 MinIO 数据目录）。
# 用法: DATABASE_URL="mysql://user:pass@host:3306/db" ./scripts/backup.sh
set -euo pipefail

DB_URL="${DATABASE_URL:-}"
if [[ -z "$DB_URL" ]]; then
  echo "缺少 DATABASE_URL" >&2
  exit 1
fi

eval "$(python3 - "$DB_URL" <<'PY'
import shlex, sys, urllib.parse
u = urllib.parse.urlparse(sys.argv[1])
print("DB_USER=" + shlex.quote(u.username or 'root'))
print("DB_PASS=" + shlex.quote(u.password or ''))
print("DB_HOST=" + shlex.quote(u.hostname or '127.0.0.1'))
print("DB_PORT=" + shlex.quote(str(u.port or 3306)))
print("DB_NAME=" + shlex.quote((u.path or '').lstrip('/')))
PY
)"

STAMP="$(date +%Y%m%d-%H%M%S)"
BACKUP_DIR="${BACKUP_DIR:-./backups/$STAMP}"
mkdir -p "$BACKUP_DIR"

MYSQL_PWD="$DB_PASS" mysqldump \
  --host="$DB_HOST" --port="$DB_PORT" --user="$DB_USER" \
  --single-transaction --routines --triggers --no-tablespaces \
  "$DB_NAME" | gzip > "$BACKUP_DIR/mysql-$DB_NAME.sql.gz"
echo "MySQL 已备份: $BACKUP_DIR/mysql-$DB_NAME.sql.gz"

if [[ -n "${MINIO_DATA_DIR:-}" && -d "$MINIO_DATA_DIR" ]]; then
  tar -czf "$BACKUP_DIR/minio-data.tar.gz" -C "$MINIO_DATA_DIR" .
  echo "MinIO 数据目录已备份: $BACKUP_DIR/minio-data.tar.gz"
else
  echo "跳过 MinIO 目录备份（可设置 MINIO_DATA_DIR 或备份 docker volume）"
fi

cat > "$BACKUP_DIR/MANIFEST.txt" <<MANIFEST
created_at=$STAMP
database=$DB_NAME
source=$DB_HOST:$DB_PORT
MANIFEST
echo "备份完成: $BACKUP_DIR"
