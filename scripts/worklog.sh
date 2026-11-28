#!/bin/sh
# 작업 로그에 한 줄 덧붙인다 (docs/process/TEAMS.md "작업 로그").
#   scripts/worklog.sh <이슈> <팀> <상태> "<내용>"
#   이슈: 숫자(15) 또는 버전(v1.2.0)   팀: pm | designer | developer | verifier | deployer
#   상태: START STEP ASK ANSWER REJECT PASS BLOCKED ESCALATE DONE
# 한 줄 형식: 2026-11-23T14:05:00+0900 | designer | #15 | STEP | 내용
# 로그는 본 checkout의 logs/work/ 아래(git 밖)에 쌓여 워크트리를 지워도 남는다.
set -eu
[ $# -ge 4 ] || { echo "usage: $0 <issue> <team> <status> <message>" >&2; exit 2; }
issue=${1#\#}; team=$2; status=$3; shift 3
echo "$issue" | grep -qE '^([0-9]+|v[0-9]+(\.[0-9]+)*)$' || { echo "bad issue: $issue" >&2; exit 2; }
case $team in pm|designer|developer|verifier|deployer) ;; *) echo "unknown team: $team" >&2; exit 2;; esac
case $status in START|STEP|ASK|ANSWER|REJECT|PASS|BLOCKED|ESCALATE|DONE) ;; *) echo "unknown status: $status" >&2; exit 2;; esac
root=$(dirname "$(git rev-parse --path-format=absolute --git-common-dir)")
if [ "$team" = pm ]; then file="$root/logs/work/PM.log"; else file="$root/logs/work/$issue/$team.log"; fi
mkdir -p "$(dirname "$file")"
printf '%s | %s | #%s | %s | %s\n' "$(date +%Y-%m-%dT%H:%M:%S%z)" "$team" "$issue" "$status" "$*" >> "$file"
echo "$file"
