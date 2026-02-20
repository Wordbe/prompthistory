---
description: Bubble Tea TUI 디자인 가이드. 아름답고 세련된 터미널 UI를 만들기 위한 패턴과 모범 사례를 제공합니다.
---

# Bubble Tea TUI Design Guide

Go Bubble Tea / Lip Gloss / Bubbles를 사용한 고품질 터미널 UI 설계 가이드.

## 핵심 원칙

1. **시각적 위계**: 제목 > 활성 요소 > 일반 콘텐츠 > 보조 텍스트 > 비활성 요소
2. **일관된 간격**: 패딩/마진을 체계적으로 사용하여 시각적 리듬 유지
3. **색상 절제**: 3-4개 핵심 색상 + 회색 계열. 과도한 색상 사용 금지
4. **반응형 레이아웃**: `tea.WindowSizeMsg`를 항상 처리하고 자식 컴포넌트에 전파
5. **AdaptiveColor 사용**: 밝은/어두운 터미널 모두에서 작동하도록 설계

## 색상 팔레트 패턴

```go
// AdaptiveColor로 라이트/다크 테마 모두 지원
var (
    subtle    = lipgloss.AdaptiveColor{Light: "#D9DCCF", Dark: "#383838"}
    highlight = lipgloss.AdaptiveColor{Light: "#874BFD", Dark: "#7D56F4"}
    special   = lipgloss.AdaptiveColor{Light: "#43BF6D", Dark: "#73F59F"}
)

// 시맨틱 색상 체계
Primary   = "#7D56F4"  // 보라 - 강조, 활성 상태, 브랜드
Secondary = "#73F59F"  // 초록 - 성공, 보조 강조
Accent    = "#FF75B7"  // 핑크 - 액션 버튼, 특별 강조
Muted     = "#626262"  // 회색 - 보조 텍스트, 비활성
Subtle    = "#383838"  // 어두운 회색 - 테두리, 구분선
Text      = "#EEEEEE"  // 밝은 회색 - 기본 텍스트
Dim       = "#4A4A4A"  // 딤 - 배경 요소
```

## 테두리 스타일 가이드

```go
// 주요 컨테이너: 라운드 테두리
lipgloss.RoundedBorder()  // ╭─╮ ╰─╯

// 섹션 구분: 하단 라인만
lipgloss.NewStyle().
    BorderStyle(lipgloss.NormalBorder()).
    BorderBottom(true).
    BorderForeground(subtle)

// 활성/포커스 상태: 색상 있는 라운드 테두리
lipgloss.NewStyle().
    Border(lipgloss.RoundedBorder()).
    BorderForeground(highlight)

// 비활성: 숨김 테두리 (공간 유지)
lipgloss.HiddenBorder()
```

## 레이아웃 컴포지션

### 수직/수평 조합

```go
// 전체 레이아웃: 헤더 / 콘텐츠 / 풋터
layout := lipgloss.JoinVertical(lipgloss.Left,
    headerView,
    contentView,
    footerView,
)

// 사이드바 레이아웃: 사이드바 | 메인
layout := lipgloss.JoinHorizontal(lipgloss.Top,
    sidebarView,
    mainView,
)
```

### 동적 크기 계산

```go
// 렌더링된 콘텐츠의 실제 크기로 계산
header := renderHeader()
footer := renderFooter()
contentHeight := totalHeight - lipgloss.Height(header) - lipgloss.Height(footer)

// GetFrameSize로 패딩/테두리 고려
h, v := style.GetFrameSize()
innerWidth := totalWidth - h
innerHeight := totalHeight - v
```

## 상태 바 패턴 (Charm 스타일)

```go
// 세그먼트 방식 상태 바
statusKey := statusStyle.Render("MODE")           // 색상 배경 배지
statusVal := statusText.                           // 중간 채우기
    Width(width - w(statusKey) - w(encoding)).
    Render("Session List")
encoding := encodingStyle.Render("142 sessions")  // 우측 배지

bar := lipgloss.JoinHorizontal(lipgloss.Top,
    statusKey, statusVal, encoding,
)
```

## 리스트 아이템 시각적 위계

```go
// 선택됨: 굵게 + 색상 + 커서
"▸ " + bold(primaryColor(title))

// 미선택: 들여쓰기
"  " + normal(title)

// 보조 텍스트: 회색 + 이탤릭
"    " + muted(italic(description))

// 그룹 헤더: 악센트 색상 + 구분선
"━━ Today (3) ━━━━━━━━"
```

## 메시지/채팅 뷰 패턴

```go
// 역할별 색상 블록
roleStyle := lipgloss.NewStyle().
    Bold(true).
    Padding(0, 1).
    Background(roleColor).
    Foreground(lipgloss.Color("#FFFFFF"))

// 메시지 카드
msgCard := lipgloss.NewStyle().
    Padding(0, 2).
    MarginBottom(1)

// 사용자 vs 어시스턴트 시각 구분
// 사용자: 밝은 배경 없이 일반 텍스트
// 어시스턴트: 왼쪽 테두리로 인용 스타일
assistStyle := lipgloss.NewStyle().
    BorderStyle(lipgloss.NormalBorder()).
    BorderLeft(true).
    BorderForeground(secondaryColor).
    PaddingLeft(1)
```

## 바 차트 패턴

```go
// 블록 문자: █ ▓ ░ ▏▎▍▌▋▊▉
// 보통 █ 사용, 배경에 ░ 사용

filled := strings.Repeat("█", barLen)
empty  := strings.Repeat("░", maxWidth - barLen)
bar    := barColor.Render(filled) + dimColor.Render(empty)
```

## 반응형 처리 체크리스트

1. `tea.WindowSizeMsg` 핸들링
2. 모든 자식 모델에 크기 전파
3. `style.GetFrameSize()`로 프레임 크기 고려
4. 최소 너비/높이 보장
5. 텍스트 줄바꿈 적용
6. 바 차트 너비 동적 계산

## 성능 규칙

- `Update()`와 `View()`는 빠르게 유지
- 비용이 큰 작업은 `tea.Cmd`로 분리
- `tea.WithAltScreen()` 사용 (전체 화면 앱)
- `tea.Batch()`로 여러 커맨드 결합

## 폰트/타이포그래피

```
제목:     Bold + Primary Color
부제목:   Bold + 일반 색상
본문:     일반
보조 텍스트: Faint 또는 Muted Color
배지:     Background Color + Bold + Padding(0,1)
키:       Bold + Accent Color
값:       일반 또는 Bold
```

## Unicode 문자 참고

```
구분선:  ─ ━ ═ ╌ ╍
모서리:  ╭ ╮ ╰ ╯ ┌ ┐ └ ┘
커서:    ▸ ▹ ▶ ▷ ● ○
체크:    ✓ ✗ ● ○
바:      █ ▓ ░ ▏▎▍▌▋▊▉
점:      • · ⋅
화살표:  → ← ↑ ↓ ⇒ ⇐
기타:    ⚡ ★ ☆ ◆ ◇
```
