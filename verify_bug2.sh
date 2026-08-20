#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-2-$$"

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

# 段2 走容器对外入口复现：登记一个版本，再把该主题唯一版本标记为废弃，
# 使该主题下「全部版本已废弃」。随后列出所有主题概要，应安全返回 200。
SEED='{"subject":"preview.subject","schema":"field id int required"}'
if ! curl -fsS -m 5 -X POST "$BASE/v1/subjects" -d "$SEED" >/dev/null 2>&1; then
  echo "[EXPECT] register seed returns 201"
  echo "[ACTUAL] register seed failed"
  exit 2
fi

if ! curl -fsS -m 5 -X DELETE "$BASE/v1/subjects?subject=preview.subject&version=1" >/dev/null 2>&1; then
  echo "[EXPECT] deprecate returns 200"
  echo "[ACTUAL] deprecate failed"
  exit 2
fi

# 段3 对外部可观测量断言：列出所有主题概要应返回 HTTP 200。
# 缺陷存在：列出概要时取「最新未废弃版本」预览，主题全部版本已废弃时取到空指针，
# 服务 panic 被兜底捕获后返回 500。
# 缺陷不存在（已修复 / main 干净）：预览回退为空字符串，列表正常返回 200。
code="$(curl -s -o /dev/null -w '%{http_code}' -m 10 "$BASE/v1/subjects")"
echo "[EXPECT] GET /v1/subjects returns HTTP 200"
echo "[ACTUAL] GET /v1/subjects returned HTTP $code"
if [ "$code" = "200" ]; then
  exit 0
fi
exit 1
