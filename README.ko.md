# herdr-cron

*[English](README.md) · 한국어*

자동화된 작업을 위한 스케줄러입니다. `herdr-cron`은 셸 명령과 코딩 에이전트 프롬프트를 정해진 일정에 따라 [Herdr](https://herdr.dev) pane 안에서 실행합니다. Go 바이너리 하나, 코딩 에이전트가 다루는 JSON 우선 CLI, 사람이 읽는 마우스 기반 TUI로 구성됩니다. Linux·macOS·Windows를 지원하며, 순수 Go(cgo 없음)로 서버도 데이터베이스도 필요하지 않습니다.

![herdr-cron TUI에서 실패한 job을 열어 출력까지 확인한 뒤, 평일마다 실행할 새 job을 추가하는 화면](docs/media/demo.gif)

지켜보는 사람이 없는 작업을 위해 만들었습니다. 에이전트 job은 클라이언트가 붙어 있지 않아도 Herdr pane에서 실행되고, 실패했거나 건너뛰었거나 승인 대화상자 앞에서 멈춘 run은 모두 기록으로 남습니다. 그래서 "왜 03시에 실행되지 않았는가"에 답할 수 있습니다.

워크플로 엔진은 아닙니다. job은 명령 하나이거나 프롬프트 하나이며, DAG도 단계도 의존 관계도 없습니다. 그 이유와 기존 스케줄러와의 비교는 [`docs/spec/01-overview.md`](docs/spec/01-overview.md)에 있습니다.

## 설치

**Herdr 플러그인으로 설치하기.** 플러그인은 소스에서 빌드되므로 Herdr 0.8.2 이상과 Go가 필요합니다. 설치하면 Herdr 서버가 뜰 때마다 스케줄러도 함께 시작됩니다. 두 번째 명령은 바이너리를 `PATH`에 놓습니다:

```sh
herdr plugin install huketo/herdr-cron
herdr plugin action invoke huketo.herdr-cron.install-cli
```

**Go로 설치하기.** 에이전트 job을 제외한 모든 기능이 Herdr 없이 동작합니다:

```sh
go install github.com/huketo/herdr-cron/cmd/herdr-cron@latest
```

**아카이브로 설치하기.** [Releases 페이지](https://github.com/huketo/herdr-cron/releases)에 Linux·macOS·Windows의 amd64·arm64용 아카이브와, 이를 검증할 `checksums.txt`가 있습니다.

**코딩 에이전트가 쓸 수 있게 하기.** 바이너리를 `PATH`에 있는 디렉터리에 연결하고, 언제 어떻게 작업을 예약하는지 에이전트에게 알려 주는 내장 [Agent Skill](skills/herdr-cron/SKILL.md)을 설치합니다:

```sh
herdr-cron install-cli --with-skill
```

## 빠른 시작

일정을 사용하기 전에 그 일정이 무엇을 뜻하는지 확인합니다:

```sh
herdr-cron validate --schedule "17 3 * * 1-5" --timezone Asia/Seoul --next 5
```

셸 job을 추가하고, 제대로 동작하는지 한 번 실행해 봅니다:

```sh
herdr-cron job add --id build-smoke --schedule 30m --command 'go build ./... && go test ./...' --cwd ~/src/app
herdr-cron run-once build-smoke
```

명령 대신 프롬프트를 주면 에이전트 job이 추가됩니다:

```sh
herdr-cron job add --id nightly-deps --schedule "17 3 * * 1-5" --prompt 'Audit the dependencies in this repo.' --cwd ~/src/app
```

스케줄러를 시작합니다. Herdr 플러그인으로 설치했다면 자동으로 시작됩니다:

```sh
herdr-cron daemon --detach
```

이제 TUI를 열어 앞으로 실행될 job과 지난 실행 결과를 확인합니다:

```sh
herdr-cron
```

그 밖의 명령은 JSON을 출력하며, 로그를 그대로 보여 주는 `run logs`만 예외입니다. `herdr-cron schema`가 전체 명령을 설명하며, 각 명령에 `--help`를 붙일 수도 있습니다.

## 무인으로 실행하기 전에

에이전트 실행에는 비용이 듭니다. 그래서 기본값은 지켜보는 사람이 없는 job이 쓸 수 있는 비용을 제한합니다:

- 실패, 시간 초과, `blocked`가 세 번 연속되면 job이 비활성화됩니다. `herdr-cron job resume`으로 다시 켭니다.
- 에이전트 job은 하루에 24번까지만 실행됩니다. 셸 job에는 제한이 없습니다.
- 실패한 run은 재시도하지 않으며, 이전 run이 끝나지 않았으면 job을 새로 시작하지 않습니다.
- 에이전트 job을 예약하기 전에 그 디렉터리에서 에이전트를 직접 한 번 실행하여 신뢰하도록 설정하십시오. 그러지 않으면 에이전트가 신뢰 확인 대화상자에서 멈추고 run이 `blocked`로 끝납니다.

전체 목록과 이를 바꾸는 설정은 [안전 기본값](docs/guide.ko.md#안전-기본값)에 있습니다.

## 문서

- [가이드](docs/guide.ko.md): [일회성 job](docs/guide.ko.md#한-번만-실행할-job-예약), [스케줄러를 실행하는 방법](docs/guide.ko.md#job은-어떻게-실행됩니까), [`jobs.yaml`](docs/guide.ko.md#job-정의), [JSON과 종료 코드](docs/guide.ko.md#에이전트를-위한-안내), [명령](docs/guide.ko.md#명령-레퍼런스), [TUI](docs/guide.ko.md#tui)
- [문제 해결](skills/herdr-cron/references/troubleshooting.md)
- [명세](docs/spec/README.md), [설계 결정](docs/adr/), [조사 자료](docs/research/)
- [기여 방법](CONTRIBUTING.md)과 [용어집](CONTEXT.md)

## 한계

- **직접 실행하여 검증한 플랫폼은 Linux뿐입니다.** macOS와 Windows에서는 CI로 테스트를 실행하지만, 서비스 등록, 마우스 입력, 에이전트 시작, 절전 전후의 동작은 실제 사용이 아니라 문서를 근거로 합니다.
- **`claude` 이외의 에이전트는 무인으로 시작해 본 적이 없으므로**, 시작할 때 어떤 대화상자가 나오는지 알려져 있지 않습니다.
- **Herdr pane 안에서의 마우스 입력은 검증되지 않았습니다.** Herdr의 마우스 처리와 충돌하면 `m`을 누르고 키보드를 사용하십시오.
- **아직 구현되지 않은 기능:** 재시도(`max_attempts`를 1보다 크게 지정해도 효과가 없음), worktree 격리(`agent.worktree`는 무시됨), TUI의 `/` 필터입니다.

## 라이선스

MIT. [LICENSE](LICENSE)를 보십시오.
