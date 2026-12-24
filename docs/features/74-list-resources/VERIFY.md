# VERIFY — #74 list_images·list_networks·list_volumes

## 실행
```sh
verify/74_check.sh          # 통과하면 0. Docker를 부르지 않는다
test -z "$(gofmt -l .)" && go vet ./... && go test ./...   # 전체 확인
```

## 살펴볼 조건 (SRS AC)
- AC-1·2: `TestHandleListImages`(결과 전체 비교).
- AC-3: `TestHandleListNetworks`, `TestHandleListVolumes`(`(exited)`, `(no containers)`).
- AC-4: `TestHandleListImages`의 `name` 경우들, `TestHandleListNetworks`의 `shop`, `*_NoMatch`(`ps`를 부르지 않음).
- AC-5: `TestHandleListVolumes`. 시험 자료에 든 호스트 경로·실행 명령·라벨이 결과 전체 비교에서 나오지 않는다.
- AC-6: `TestCallTool_HandlerErrorIsError`의 세 줄, `TestHandleListVolumes_PsError`.
- AC-7: `TestToolsList_Required`, `TestProtocolVersions_ListTools`(21개), README·`CLAUDE.md`는 LLD §8 문구 그대로.

## 실제 확인 (검증팀)
1. 임시 폴더에 빌드해 세 도구를 부르고 `docker images -a`, `docker network ls`, `docker volume ls`와 견준다. 실제 이름은 보고서에 옮기지 않는다.
2. 실행 중이 아닌 컨테이너(QUESTIONS Q1에서 PM이 승인한 방법. 만들기와 지우기는 검증팀만 한다):
   ```sh
   tar -cf - -T /dev/null | docker import - omcp-verify-74:1
   docker create --pull never --name omcp-verify-74-1 -v /data omcp-verify-74:1 true
   # 세 도구로 확인
   docker rm -v omcp-verify-74-1
   docker rmi omcp-verify-74:1
   ```
   네트워크 `bridge` 줄과 익명 볼륨 줄에 `omcp-verify-74-1 (created)`, 이미지 `omcp-verify-74:1` 줄에 `containers: 1`이 나와야 한다. 컨테이너는 시작하지 않는다.

## 개발팀이 한 실제 확인 (한 번, 읽기 명령만)
임시 폴더에 빌드한 바이너리를 stdio로 불렀다. 도구 21개. 이미지 29줄의 ID·태그 묶음이 `docker images -a`와 같고, 네트워크 11줄·볼륨 5줄의 쓰는 컨테이너가 `docker inspect`와 같다. 이미지의 크기·만든 때·컨테이너 수와 실행 중이 아닌 컨테이너는 실제로 견주지 않았다.

## 설계와 다르게 한 곳
- 동작이 다른 곳은 없다. "보일 것이 없을 때" 문구(LLD §5)를 두 핸들러가 함께 쓰도록, LLD §3에 없는 작은 함수 `noneFound(kind, name)`를 두었다.
