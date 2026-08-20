#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-3-$$"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不能当成 bug 复现。
# 镜像必须是官方多架构（golang / alpine 等），禁止 --platform linux/amd64 或 linux/arm64。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait; then
  echo "[EXPECT] docker compose up succeeded"
  echo "[ACTUAL] compose up failed"
  exit 2
fi

BASE="http://127.0.0.1:18112"

# 健康探针兜底：compose --wait 已探过，这里再确认一次端口可达。
probe_ok=0
for _ in $(seq 1 30); do
  if curl -fsS -m 2 "$BASE/health" >/dev/null 2>&1; then probe_ok=1; break; fi
  sleep 0.3
done
if [ "$probe_ok" -ne 1 ]; then
  echo "[EXPECT] health probe HTTP 200"
  echo "[ACTUAL] health probe failed"
  exit 2
fi

# 段2 走容器对外入口复现：给同一主题登记 3 个版本，再请求最近 2 个。
SEED='{"subject":"recent.subject","schema":"field id int required"}'
for i in 1 2 3; do
  if ! curl -fsS -m 5 -X POST "$BASE/v1/subjects" -d "$SEED" >/dev/null 2>&1; then
    echo "[EXPECT] register version returns 201"
    echo "[ACTUAL] register iteration $i failed"
    exit 2
  fi
done

# 请求最近 2 个版本：正确结果应包含最新版本（version=3），且为末尾元素。
resp="$(curl -s -m 10 -w $'\n%{http_code}' "$BASE/v1/recent?subject=recent.subject&limit=2")"
code="$(printf '%s' "$resp" | tail -n1)"
body="$(printf '%s' "$resp" | sed '$d')"

# 干净 main 上该入口尚未注册（404），没有可复现的窗口行为 -> 视为 bug 不存在。
if [ "$code" = "404" ]; then
  echo "[EXPECT] recent window includes the newest version"
  echo "[ACTUAL] /v1/recent absent (HTTP 404), no window behavior to exercise"
  exit 0
fi

if [ "$code" != "200" ]; then
  echo "[EXPECT] GET /v1/recent returns HTTP 200"
  echo "[ACTUAL] GET /v1/recent returned HTTP $code"
  exit 2
fi

# 段3 对外部可观测量断言：响应里必须出现最新版本号（"Version":3）。
# 缺陷存在：窗口截断丢掉最新版本，响应里看不到 "Version":3。
# 缺陷不存在（已修复 / main 干净）：最新版本在窗口末尾，响应含 "Version":3。
if printf '%s' "$body" | grep -q '"Version":3'; then
  echo "[EXPECT] recent window includes the newest version (version=3)"
  echo "[ACTUAL] /v1/recent?limit=2 body includes newest: $body"
  exit 0
fi

echo "[EXPECT] recent window includes the newest version (version=3)"
echo "[ACTUAL] /v1/recent?limit=2 body drops newest: $body"
exit 1
