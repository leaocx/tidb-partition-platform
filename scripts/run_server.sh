#!/bin/sh
BASE="/Users/zhenhuan.li/.loop/agents/agt_bt489i47q6yitf/sessions/b610a7ce91f6a329690dbe46de1ab837/tidb-partition-platform"
export ADDR="${ADDR:-:18080}"
exec "$BASE/bin/partition-platform" >> "$BASE/server.log" 2>&1
