#!/bin/sh
# 배포 전 개인정보·보안 확인 (docs/process/TEAMS.md "배포" 1단계). 하나라도 걸리면 1, 검사 자체가 안 되면 2로 끝낸다.
#   scripts/release_check.sh <릴리스 커밋> [<이전 태그>]
# - 릴리스 커밋의 모든 파일(바뀐 부분만이 아니라 전체)과, 이전 태그가 있으면 그 뒤 커밋 메시지를 본다.
# - 개인 표지 목록은 git 밖의 .git/info/personal-patterns (한 줄에 정규식 하나). 없으면 실패한다.
# - 걸린 곳은 파일:줄만 보여 준다(비밀 자체는 출력하지 않는다).
set -u
cd "$(git rev-parse --show-toplevel)" || exit 2
ref=${1:-HEAD}; base=${2:-}
git rev-parse -q --verify "$ref^{commit}" >/dev/null || { echo "release_check: 커밋이 아님: $ref" >&2; exit 2; }
[ -z "$base" ] || git rev-parse -q --verify "$base^{commit}" >/dev/null || { echo "release_check: 커밋이 아님: $base" >&2; exit 2; }
personal="$(git rev-parse --path-format=absolute --git-common-dir)/info/personal-patterns"
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
fail=0
report() { echo "✗ $1"; sed 's/^/    /' "$2"; fail=1; }
# git grep: 0 = 찾음, 1 = 없음, 그 밖 = 검사 실패(잘못된 정규식 등) → 통과로 넘기지 않는다
ggrep() { # <패턴 파일> <출력>
  git grep -l -n -I -E -f "$1" "$ref" -- ':/' >/dev/null 2>"$tmp/err"; rc=$?
  if [ $rc -gt 1 ]; then echo "release_check: 검사 실패: $(cat "$tmp/err")" >&2; exit 2; fi
  [ $rc -eq 1 ] && { : > "$2"; return; }
  git grep -n -I -E -f "$1" "$ref" -- ':/' | cut -d: -f2,3 > "$2"   # ref:파일:줄:내용 → 파일:줄
}

# 1) 올리면 안 되는 파일
git ls-tree -r --name-only "$ref" \
  | grep -E '(^|/)\.env($|\.)|\.pem$|\.key$|\.p12$|\.pfx$|(^|/)id_(rsa|ed25519|ecdsa)|^logs/|^\.superpowers/|\.bak(-[^/]*)?$|(^|/)orbstack-mcp$|\.test$|(^|/)coverage\.|\.out$' \
  | grep -v '\.env\.example$' > "$tmp/files" || true
[ -s "$tmp/files" ] && report "올리면 안 되는 파일" "$tmp/files"

# 2) 비밀 패턴 (파일 전체)
cat > "$tmp/secret" <<'PAT'
sk-ant-[A-Za-z0-9_-]{10,}
sk-[A-Za-z0-9]{20,}
AKIA[0-9A-Z]{16}
ghp_[A-Za-z0-9]{20,}
github_pat_[A-Za-z0-9_]{20,}
xox[bp]-[A-Za-z0-9-]+
BEGIN [A-Z ]*PRIVATE KEY
(API_KEY|SECRET|TOKEN|PASSWORD)[A-Z_]*[ ]*[:=][ ]*["']?[A-Za-z0-9_/+-]{12,}
PAT
ggrep "$tmp/secret" "$tmp/secrets"
[ -s "$tmp/secrets" ] && report "비밀로 보이는 줄" "$tmp/secrets"

# 3) 개인 표지 (파일 전체 + 커밋 메시지)
grep -v '^[[:space:]]*\(#\|$\)' "$personal" > "$tmp/personal" 2>/dev/null || true
if [ ! -s "$tmp/personal" ]; then
  echo "✗ 개인 표지 목록이 없거나 비어 있음: $personal"; fail=1
else
  ggrep "$tmp/personal" "$tmp/phits"
  [ -s "$tmp/phits" ] && report "개인 정보로 보이는 줄" "$tmp/phits"
  if [ -n "$base" ]; then
    for c in $(git rev-list "$base..$ref"); do
      git log -1 --format=%B "$c" | grep -q -E -f "$tmp/personal" && git rev-parse --short "$c" >> "$tmp/msgs"
    done
    [ -s "$tmp/msgs" ] && report "개인 정보가 든 커밋 메시지" "$tmp/msgs"
  fi
fi

if [ $fail -eq 0 ]; then echo "✓ 개인정보·보안 확인 통과 ($(git rev-parse --short "$ref"))"; else echo "배포를 멈추고 PM에게 보고하세요."; fi
exit $fail
