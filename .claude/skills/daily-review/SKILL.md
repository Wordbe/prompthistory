---
description: 오늘(또는 지정 날짜)의 AI 대화 기록을 기반으로 일일 리뷰를 생성합니다.
argument-hint: [날짜 YYYY-MM-DD] [--en]
disable-model-invocation: true
---

# /daily-review

오늘(또는 지정 날짜)의 AI 대화 세션을 분석하여 일일 리뷰를 생성한다.

## 인자 처리

- `$ARGUMENTS`가 비어 있으면: 오늘 날짜 사용
- `$ARGUMENTS`에 날짜가 있으면 (예: `2026-02-19`): 해당 날짜 사용
- `$ARGUMENTS`에 `--en` 또는 `english`가 포함되면: 영어로 출력

## 데이터 수집 절차

1. **세션 목록 수집**: `prompthistory list --all -f json` 실행하여 전체 세션 목록 가져오기
2. **통계 수집**: `prompthistory stats --days 1 -f json` 실행하여 오늘 통계 가져오기
3. JSON 결과에서 대상 날짜(UpdatedAt 또는 CreatedAt 기준)에 해당하는 세션만 필터링
4. 필요시 개별 세션 상세 조회: `prompthistory show <session-id> -f json`

## 출력 형식

다음 구조로 리뷰를 생성한다:

```markdown
## 📋 일일 리뷰 - {날짜}

### 요약
- 총 세션: N개 | 총 메시지: N개
- 활동 시간대: HH:MM ~ HH:MM
- 사용 프로바이더: Claude Code / OpenCode

### 프로젝트별 작업 내역

#### {프로젝트명}
- 세션 수: N개
- 주요 작업:
  - {세션 제목 또는 요약 1}
  - {세션 제목 또는 요약 2}

### 주요 성과
- {완료된 작업이나 해결한 문제 요약}

### 내일 할 일 / 미결 사항
- {진행 중이거나 후속 작업이 필요한 항목}
```

## 참고
- `.claude/skills/_common/style-guide.md`의 포맷/톤 규칙을 따른다
- 세션 제목이 비어 있으면 첫 번째 사용자 메시지에서 요약을 추출한다
- 데이터가 없으면 "해당 날짜에 기록된 세션이 없습니다"라고 안내한다
