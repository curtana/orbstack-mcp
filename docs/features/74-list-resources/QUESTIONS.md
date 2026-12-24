# QUESTIONS — #74

## Q1 (설계팀 → PM, 2026-12-24) 멈춘 컨테이너를 실제로 확인하는 방법
- 내용: 지금 이 Mac에는 멈춘 컨테이너가 없어, 멈춘 컨테이너도 `ps -a`의 `Networks`·`Mounts`에 채워지는지 읽기 명령만으로는 보지 못했다. TEAMS.md "검증"은 실제 확인을 `docker run --rm`으로만 하라고 하는데, 그렇게 띄운 컨테이너는 멈추면 바로 지워져 멈춘 상태를 볼 수 없다.
- 추천안: 검증팀이 시작하지 않은 일회용 컨테이너 하나를 만들어 본 뒤 지운다. 익명 볼륨도 `rm -v`로 함께 지워진다.
  ```
  docker create --pull never --name omcp-verify-74-1 -v /data <이미 있는 이미지 ID> true
  docker rm -v omcp-verify-74-1
  ```
  상태는 `created`로 나온다. 시작하지 않으므로 이미지의 프로그램은 돌지 않는다. `alpine:3.20`은 지금 이 Mac에 없어, 새로 받지 않고 있는 이미지를 쓴다. 사용자의 컨테이너·네트워크·볼륨은 건드리지 않는다.
- 다른 안: 실제 확인을 빼고 단위 테스트로만 본다.
- 답 (PM, 2026-12-24): 시작하지 않은 컨테이너로 보는 방식은 받아들인다. 다만 사용자의 이미지는 시험에 쓰지 않는다(HANDOFF "주의"). 새로 받지도 않고, 빈 일회용 이미지를 만들어 쓴 뒤 지운다.
  ```
  tar -cf - -T /dev/null | docker import - omcp-verify-74:1
  docker create --pull never --name omcp-verify-74-1 -v /data omcp-verify-74:1 true
  # 세 도구로 확인: 네트워크 bridge와 익명 볼륨 줄에 "omcp-verify-74-1 (created)", 이미지 줄에 "containers: 1"
  docker rm -v omcp-verify-74-1
  docker rmi omcp-verify-74:1
  ```
  컨테이너는 시작하지 않는다. TEAMS.md의 `docker run --rm` 규칙에서 이 이슈의 이 확인만 예외로 둔다. `exited` 표시는 단위 테스트로 본다.
