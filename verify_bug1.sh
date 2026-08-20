#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-1-$$"

tmpdir=""
gate=""
cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
  [ -n "$tmpdir" ] && rm -rf "$tmpdir" 2>/dev/null || true
  [ -n "$gate" ] && rm -f "$gate" 2>/dev/null || true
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

SEED='{"subject":"compat.subject","schema":"field id int required"}'
CAND='{"subject":"compat.subject","schema":"field id long required\nfield name string optional"}'

# 预登记一次，使最新模式体进入内存缓存，兼容检查走命中路径，放大并发取锁窗口。
curl -fsS -m 5 -X POST "$BASE/v1/subjects" -d "$SEED" >/dev/null 2>&1 || true

# 段2 走容器对外入口复现：用客户端栅栏同时释放一批「登记 + 兼容」并发请求。
# 缺陷存在时，登记路径与兼容路径以相反顺序取锁，并发交错会把两类请求互相卡死，
# 卡住的请求一直不返回，直到 curl 的 -m 上限才超时（exit 28）。
PAIRS=30
CURL_MAX=10
tmpdir="$(mktemp -d)"
gate="$(mktemp -u)"   # 栅栏文件：发布前不存在，所有等待者轮询它出现
for i in $(seq 1 "$PAIRS"); do
  ( until [ -f "$gate" ]; do sleep 0.02; done
    curl -s -m "$CURL_MAX" -o /dev/null -X POST "$BASE/v1/subjects" -d "$CAND" >/dev/null 2>&1
    echo "$?" >"$tmpdir/reg_$i" ) &
  ( until [ -f "$gate" ]; do sleep 0.02; done
    curl -s -m "$CURL_MAX" -o /dev/null -X POST "$BASE/v1/compat"   -d "$CAND" >/dev/null 2>&1
    echo "$?" >"$tmpdir/cmp_$i" ) &
done

# 让所有栅栏等待者就位，再同时释放，最大化并发交错窗口。
sleep 0.8
wait_start=$SECONDS
: >"$gate"

# 等所有并发请求收口。正常（已修复）时远早于 CURL_MAX 完成；
# 缺陷存在时卡住的请求会一直等到 -m 才返回，总耗时接近 CURL_MAX。
wait 2>/dev/null || true
wait_elapsed=$((SECONDS - wait_start))

# 统计有多少请求打满了 -m（非 0 退出）。
hung=0; done_count=0
for f in "$tmpdir"/reg_* "$tmpdir"/cmp_*; do
  [ -f "$f" ] || continue
  code="$(cat "$f" 2>/dev/null || echo "?")"
  done_count=$((done_count + 1))
  if [ "$code" != "0" ]; then hung=$((hung + 1)); fi
done

# 段3 对外部可观测量断言。
# 缺陷存在：并发请求相互卡住，大量请求打满超时、总等待耗时接近 CURL_MAX。
# 缺陷不存在（已修复 / main 干净）：请求快速串行推进，无超时、总等待耗时远短于 CURL_MAX。
if [ "$hung" -ge 8 ] && [ "$wait_elapsed" -ge 6 ]; then
  echo "[EXPECT] concurrent register + compat complete well under ${CURL_MAX}s"
  echo "[ACTUAL] requests hung: hung=$hung/$done_count, total wait ${wait_elapsed}s (deadlock)"
  exit 1
fi

echo "[EXPECT] concurrent register + compat complete well under ${CURL_MAX}s"
echo "[ACTUAL] completed $done_count requests, hung=$hung, total wait ${wait_elapsed}s (no deadlock)"
exit 0
