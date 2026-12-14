# QUESTIONS — #37

## Q1 (설계팀 → PM, 2026-12-14) 컨테이너 명령의 출력을 그대로 LLM에 돌려줘도 되는가 — 사용자 결정 필요(확인만)
- 내용: 기다리는 방식의 결과에는 컨테이너 명령의 stdout·stderr가 담긴다(스트림마다 16384바이트까지). 명령이 `env`를 찍거나 마운트한 파일을 읽으면 env 값과 파일 내용이 LLM과 그 제공사로 간다. env 값은 원래 클라이언트가 인자로 넘긴 것이고, 파일은 `ORBSTACK_MCP_MOUNT_ROOTS` 아래에 있는 것이다. 도구 자신이 만드는 문장(머리말·오류)에는 env 값을 싣지 않는다(SRS FR-9).
- 추천안: 그대로(길이만 잘라) 돌려준다. 파일 내용을 읽는 것이 이 도구의 쓰임이고, 거르기는 원칙상 넣지 않는다. 비밀은 env에 넣지 않고 허용 루트에 두지 않는 것으로 지킨다(README에 적음).
- 다른 안: stdout·stderr에서 env 값과 같은 문자열을 `***`로 바꾼다(거르기가 생기고, 짧은 값은 다른 출력까지 가린다).
- 답 (PM, 2026-12-14): 추천안으로 정한다. 길이만 잘라 그대로 돌려준다. 근거: 마운트한 파일을 읽어 보는 것이 이 도구의 쓰임이고, #38 Q1(빌드 출력 그대로)과 로그 도구들과 같은 방식이다. 거르기는 원칙상 넣지 않는다. 사용자에게 보고하고, 사용자가 다르게 정하면 바꾼다.

## 설계팀이 정한 것 (PM 확인용, 질문 아님)
1. 도구 이름 `container_run`, 인자와 기본값은 LLD §1. 근거: 기존 `container_exec`·`container_start` 이름 규칙.
2. `timeout`은 기다리는 방식의 실행 제한(기본 60초, 0 이하는 기본값). 넘거나 취소되면 이름으로 `docker kill`(`--rm`으로 지워짐). 띄워 두기는 쓰지 않음. 근거: HLD.
3. 출력 제한은 스트림마다 앞 16384바이트, 표시 `... [truncated: showed N of M bytes]`. 이 도구에만.
4. `--pull missing` 기본(늘 명시). 검증은 `pull: never`.
5. 이름 `<name_prefix>-<8자리 16진수>`(기본 `omcp-run`). 이름 전체를 받지 않는 것은 시간 초과 때 사용자 컨테이너를 죽이지 않기 위해서다. 검증은 `name_prefix: omcp-verify-37-…`.
6. 허용 목록은 환경 변수 `ORBSTACK_MCP_MOUNT_ROOTS`(`:` 구분, 절대 경로), 비면 마운트 전부 거절. 검사는 `filepath.EvalSymlinks`로 푼 실제 경로 기준이고 docker에도 실제 경로를 넘긴다. `.secrets`·`run/secrets`·`docker.sock`이 든 경로, 쉼표가 든 경로는 거절.
7. `network`는 `none`(기본)·`bridge`만. privileged·cap-add·포트·host 네트워크 인자는 없다.
8. 종료 코드 125(docker 자신의 실패)만 `IsError`, 그 밖의 코드는 결과.
9. `docker.Executor`에 `ExecResult`를 더한다(종료 코드·stdout·stderr를 따로). 기존 메서드는 그대로.
10. 기존 `container_exec`·`container_stop`은 고치지 않는다(SRS "현재 상태"에서 흐름을 코드로 확인).

PM 확인 (2026-12-14): 1~10 모두 받아들인다.
