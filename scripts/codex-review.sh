#!/bin/bash
# 외부 검수: 두 커밋의 차이를 Codex(ChatGPT)로 읽기 전용 검수한다. 규칙은 docs/process/TEAMS.md "배포" 3단계.
#   codex-review.sh <저장소> <기준 ref> <검수할 ref> <결과 파일>      예: scripts/codex-review.sh . v0.8.0 release/0.9.0 out.md
# 저장소는 읽기만 한다. 기록 없는 임시 복제본에서 돌리고 끝나면 지운다.
# 코드와 문서는 OpenAI로 전송된다. CODEX_EFFORT(기본 high), CODEX_MODEL(기본 ~/.codex/config.toml의 model).
# CODEX_DRY_RUN=1이면 비밀 검사와 차단 확인까지만 하고 전송하지 않는다.
set -euo pipefail
work=; told=
die() { told=1; echo "중단: $1" >&2; exit 1; }
finish() { rc=$?; if [ -n "$work" ]; then rm -rf "${work:?}"; fi; [ $rc -eq 0 ] || [ -n "$told" ] || echo "중단: 예상 못 한 실패(종료 코드 $rc)" >&2; }
trap finish EXIT
[ $# -eq 4 ] || { sed -n '2,6p' "$0" >&2; told=1; exit 2; }
repo=$(cd "$1" && pwd); out=$(cd "$(dirname "$4")" && pwd)/$(basename "$4")
base=$(git -C "$repo" rev-parse --verify "$2^{commit}"); head=$(git -C "$repo" rev-parse --verify "$3^{commit}")
# 갈라진 지점부터 비교한다. main에만 있는 것(릴리스 노트 등)이 "지워진 것"으로 보이지 않게
base=$(git -C "$repo" merge-base "$base" "$head")
link=$(command -v codex) || die "codex를 찾지 못함"
hooks=$HOME/.config/git/hooks; [ -x "$hooks/pre-commit" ] || die "비밀 검사 훅이 없음: $hooks/pre-commit"
bin=$(readlink -f "$link")
model=${CODEX_MODEL:-$(sed -n 's/^model *= *"\([^"]*\)".*/\1/p' "$HOME/.codex/config.toml" 2>/dev/null | head -1 || true)}
work=$(mktemp -d)
copy=$work/repo; removed=$work/removed; flagged=$work/flagged; mkdir "$copy"; : > "$removed"; : > "$flagged"

g() { git -C "$copy" -c core.hooksPath="$hooks" -c user.name=review -c user.email=review@example.invalid "$@"; }
snapshot() {
  find "${copy:?}" -mindepth 1 -maxdepth 1 ! -name .git -exec rm -rf {} +
  git -C "$repo" archive "$1" | tar -x -C "$copy"
  # 비밀 파일과, 앞선 검증 결과(독립된 의견을 위해)를 뺀다
  (cd "$copy" && find . -path ./.git -prune -o -type f \( \
      \( -name '.env*' ! -name '.env.example' \) -o -name '*.pem' -o -name '*.key' -o -path '*/.secrets/*' \
      -o -path './docs/reviews/*' -o -path './docs/*/reviews/*' -o -path './docs/*' -name 'VERIFY*.md' -o -name 'HANDOFF*.md' \) -print -delete) >> "$removed"
  drop_flagged
  # 전역 pre-commit 훅이 전송할 내용을 검사한다(기준 커밋은 전체, 검수할 커밋은 바뀐 줄). 값은 출력하지 않는다
  g add -A -f; g commit -q --allow-empty -m "$2" 2> "$work/scan" && return
  if [ "$2" = base ]; then
    # 이번 변경 전부터 있던 파일이 걸리면 그 파일만 양쪽에서 빼고 다시 검사한다
    sed -n -e 's/^  - \(.*\):[0-9][0-9]*: .*/\1/p' -e 's/^  - \(.*\): 보안 파일은.*/\1/p' "$work/scan" | sort -u > "$flagged"
    drop_flagged; g add -A -f; g commit -q --allow-empty -m "$2" 2> "$work/scan" && return
  fi
  grep '^  - ' "$work/scan" >&2 || cat "$work/scan" >&2
  die "$2 커밋이 비밀·개인정보 검사를 통과하지 못함(아무것도 전송하지 않음)"
}
drop_flagged() { while IFS= read -r f; do rm -f "${copy:?}/${f:?}"; done < "$flagged"; }
git init -q -b base "$copy"
git -C "$repo" config --get-all secretscan.allowFormats | while read -r f; do git -C "$copy" config --add secretscan.allowFormats "$f"; done || true
snapshot "$base" base; g checkout -q -b change; snapshot "$head" change
cat "$flagged" >> "$removed"; sort -u -o "$removed" "$removed"
if [ -s "$flagged" ]; then echo "비밀·개인정보 검사에 걸려 뺀 파일(이 파일의 변경은 검수되지 않음):" >&2; sed 's/^/  - /' "$flagged" >&2; fi
g diff --quiet base change && die "차이가 없음"

# 허용 목록: 복제본·개발 도구·Codex 실행 파일만 읽기. 쓰기·네트워크·홈 폴더는 막힘
perm='permissions.review.filesystem={":minimal"="read","/Library/Developer"="read","/Applications/Xcode.app"="read","/opt/homebrew"="read","'$link'"="read","'$HOME'/.codex/packages"="read",":workspace_roots"={"."="read"}}'
export GIT_CONFIG_GLOBAL=/dev/null
box() { "$bin" sandbox -P review -c "$perm" -C "$copy" -- /bin/sh -c "$1" >/dev/null 2>&1; }
# 차단이 실제로 되는지 먼저 본다. 안 되면 검수하지 않는다
box 'git log -1' || die "샌드박스에서 복제본을 읽지 못함"
if box "ls '$HOME'" || box "ls '$repo'" || box "ls '$HOME/.codex'" || box 'touch .probe'; then
  die "샌드박스가 홈·원본 저장소 읽기나 쓰기를 막지 못함"
fi
# 네트워크: 밖에서는 되고 샌드박스 안에서는 안 되어야 한다(인터넷이 끊긴 것을 차단으로 오해하지 않게)
net='/usr/bin/nc -z -G 5 api.openai.com 443'
$net >/dev/null 2>&1 || die "api.openai.com에 연결되지 않아 네트워크 차단을 확인하지 못함"
if box "$net"; then die "샌드박스가 네트워크를 막지 못함"; fi
if [ -n "${CODEX_DRY_RUN:-}" ]; then echo "확인만 함: 비밀 검사와 차단 확인 통과, 전송 안 함 (모델 ${model:-Codex 기본값})"; exit 0; fi

cd "$copy"
"$bin" exec --ignore-user-config --ephemeral -c default_permissions='"review"' -c "$perm" -c 'web_search="disabled"' \
  ${model:+-m "$model"} -c "model_reasoning_effort=\"${CODEX_EFFORT:-high}\"" -o "$out" - > "$work/log" 2>&1 <<PROMPT || { tail -20 "$work/log" >&2; die "Codex 실행 실패"; }
You are an independent second reviewer. The change is \`git diff base change\` (branch \`change\` is checked out).
Use the specs the change touches (SRS, HLD, LLD, work orders), if the repository has them.
You are read-only: modify nothing and do not run the test suite. Read the diff, then the surrounding code needed to be certain.

Report only defects introduced by this change that you can demonstrate from the code:
1. Wrong, duplicate or lost results; bypassed confirmation or permission checks.
2. Races, crash/restart gaps, timeout, retry and expiry errors, state persisted in the wrong order.
3. Secrets or personal data leaking to logs, messages or responses.
4. Code that contradicts the specs, or a requirement not implemented.
5. Contradictions or gaps in the specs that could cause any of the above.

No style, naming or missing-test remarks. No speculation: check for a guard elsewhere first, and drop the finding if there is one.
Rate severity by the real outcome, after the remaining safeguards (such as a human confirmation).
These files were removed on purpose before this review. Never report them as missing:
$(cat "$removed")

For each finding, in Korean: 심각도(높음/중간/낮음), 확신도(0-100), 파일:줄(저장소 기준 상대 경로), 실패 시나리오(입력과 상태 -> 잘못된 결과), 근거 코드, 확인한 다른 방어 코드.
Sort by severity. If nothing qualifies, say so. Do not give a pass/reject verdict.
PROMPT
echo "결과: $out (토큰 $(grep -A1 'tokens used' "$work/log" | tail -1))"
