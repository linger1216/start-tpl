#!/usr/bin/env bash
# 恢复 MySQL 备份。
# 用法: DATABASE_URL="mysql://user:pass@host:3306/db" ./scripts/restore.sh backups/<stamp>/mysql-<db>.sql.gz
set -euo pipefail
DUMP_FILE="${1:-}"
if [[ -z "$DUMP_FILE" || ! -f "$DUMP_FILE" ]]; then
  echo "用法: DATABASE_URL=... $0 <mysql-*.sql.gz>" >&2
  exit 1
fi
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
echo "即将恢复 $DUMP_FILE 到 $DB_HOST:$DB_PORT/$DB_NAME（会覆盖同名数据）"
read -r -p "输入 yes 继续: " CONFIRM
[[ "$CONFIRM" == "yes" ]] || { echo "已取消"; exit 1; }
gunzip -c "$DUMP_FILE" | MYSQL_PWD="$DB_PASS" mysql --host="$DB_HOST" --port="$DB_PORT" --user="$DB_USER" "$DB_NAME"
echo "恢复完成"
