# prompthistory

[English](README.md) | [한국어](README.ko.md)

> AI 코딩 어시스턴트 대화 기록을 조회하고 검색하세요

Claude Code, OpenCode 등 AI 코딩 어시스턴트의 대화 기록을 탐색할 수 있는 아름다운 TUI(터미널 사용자 인터페이스)입니다.

<p align="center">
  <img src="./assets/demo.gif" alt="데모" width="700">
</p>

## ✨ 기능

- 🖥️ **인터랙티브 TUI** - vim 스타일 키바인딩으로 탐색
- 🔍 **전문 검색** - 키워드로 대화 즉시 검색
- 📊 **통계** - 시각적 차트로 사용 통계 확인
- 📁 **스마트 그룹핑** - 날짜별 세션 그룹화 (오늘, 어제, 이번 주...)
- 🎨 **아름다운 UI** - 역할별 색상 구분
- 🔌 **멀티 프로바이더** - 여러 AI 어시스턴트 지원

## 🤖 지원 프로바이더

| 프로바이더 | 상태 |
|----------|--------|
| [Claude Code](https://claude.ai/code) | ✅ 지원 |
| [OpenCode](https://github.com/opencode-ai/opencode) | ✅ 지원 |

## 📦 설치

### 빠른 설치 (권장)

```bash
curl -fsSL https://raw.githubusercontent.com/anthropics/prompthistory/main/install.sh | bash
```

### 소스에서 설치

```bash
git clone https://github.com/anthropics/prompthistory
cd prompthistory
./install.sh
```

### Go 사용

```bash
go install github.com/anthropics/prompthistory/cmd/prompthistory@latest
```

### Make 사용

```bash
git clone https://github.com/anthropics/prompthistory
cd prompthistory
make install
```

## 🚀 사용법

### TUI 모드 (기본)

그냥 실행하세요:

```bash
prompthistory
```

### CLI 모드

```bash
prompthistory list                  # 세션 목록
prompthistory show <session-id>     # 세션 상세 보기
prompthistory search "키워드"        # 검색
prompthistory stats                 # 통계
prompthistory export <id> -o file   # 마크다운으로 내보내기
```

## ⌨️ 단축키

### 세션 목록

| 키 | 동작 |
|-----|--------|
| `↑` `k` | 위로 이동 |
| `↓` `j` | 아래로 이동 |
| `Enter` | 세션 열기 |
| `/` | 검색 |
| `s` | 통계 |
| `g` | 그룹핑 토글 |
| `r` | 새로고침 |
| `?` | 도움말 |
| `q` | 종료 |

### 세션 보기

| 키 | 동작 |
|-----|--------|
| `j` `k` | 아래/위로 스크롤 |
| `Ctrl+d` `Ctrl+u` | 페이지 아래/위 |
| `Esc` | 목록으로 돌아가기 |

### 검색 모드

| 키 | 동작 |
|-----|--------|
| `Enter` | 제출 / 선택 |
| `Tab` | 포커스 전환 |
| `Ctrl+u` | 입력 지우기 |
| `Esc` | 취소 |

## 📸 스크린샷

<details>
<summary>세션 목록</summary>

```
Sessions
────────────────────────────────────────

▸ Today (3 sessions)
  ────────────────────────────────────────
    CC prompthistory TUI 구현
       45 messages • 2 hours ago

    CC 인증 버그 수정
       12 messages • 5 hours ago

  Yesterday (2 sessions)
  ────────────────────────────────────────
    OC 검색 기능 추가
       28 messages • yesterday
```

</details>

<details>
<summary>통계</summary>

```
Statistics Overview
═══════════════════════════════════════

Overview
Total Sessions:    142
Total Messages:    3,847

Sessions by Provider
Claude Code    ████████████████████████  138
OpenCode       ████                        4

Activity (Last 7 Days)
Mon 01/27      ▓▓▓▓▓▓▓▓▓▓  12
Tue 01/28      ▓▓▓▓▓▓▓     8
Wed 01/29      ▓▓▓▓▓▓▓▓▓▓▓▓▓▓  18
```

</details>

## ⚙️ 데이터 위치

prompthistory는 다음 위치에서 자동으로 데이터를 감지합니다:

| 프로바이더 | 위치 |
|----------|----------|
| Claude Code | `~/.claude/projects/` |
| OpenCode | `~/.opencode/sessions/` |

## 🛠️ 개발

```bash
# 빌드
make build

# 실행
./prompthistory

# 로컬 설치
make install

# 정리
make clean
```

## 🤝 기여하기

기여를 환영합니다!

1. 저장소를 포크하세요
2. 기능 브랜치를 만드세요 (`git checkout -b feature/amazing`)
3. 변경사항을 커밋하세요 (`git commit -m 'Add amazing feature'`)
4. 브랜치에 푸시하세요 (`git push origin feature/amazing`)
5. Pull Request를 열어주세요

### 새 프로바이더 추가하기

1. `internal/provider/yourprovider/`에 새 패키지 생성
2. `internal/model/types.go`의 `ProviderInterface` 구현
3. `cmd/prompthistory/main.go`에 등록

## 📄 라이선스

MIT 라이선스 - 자세한 내용은 [LICENSE](LICENSE)를 참조하세요.

## 🙏 감사의 말

다음 라이브러리로 만들었습니다:
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI 프레임워크
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI 컴포넌트
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - 스타일링
- [Cobra](https://github.com/spf13/cobra) - CLI 프레임워크
