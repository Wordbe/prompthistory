# prompthistory Skills 공통 스타일 가이드

## 데이터 수집 패턴

prompthistory CLI 명령어로 데이터를 수집할 때 다음 패턴을 사용한다.

### 오늘 세션 목록 (JSON)
```bash
prompthistory list --all -f json
```

### 통계 (최근 N일)
```bash
prompthistory stats --days 7 -f json
```

### 세션 상세 조회
```bash
prompthistory show <session-id> -f json
```

### 검색
```bash
prompthistory search "키워드" -f json
```

### 내보내기
```bash
prompthistory export <session-id> --format markdown
prompthistory export <session-id> --format json
```

## 출력 언어 규칙

- **기본 언어**: 한국어
- 사용자가 영어로 요청하면 영어로 출력
- `$ARGUMENTS`에 `--en` 또는 `english`가 포함되면 영어로 전환

## 마크다운 포맷 규칙

- 제목: `##` 레벨부터 시작 (H1은 문서 제목 전용)
- 목록: `-` 사용 (순서 있으면 `1.` 사용)
- 코드 블록: 언어 태그 포함 (```go, ```bash 등)
- 날짜 형식: `YYYY-MM-DD` (예: 2026-02-20)
- 시간 형식: `HH:MM` 24시간제

## 톤 가이드

### 한국어
- 간결하고 명확한 서술체 (`~했습니다`, `~입니다`)
- 기술 용어는 원문 유지 (예: commit, PR, deploy)
- 불필요한 존칭 생략, 핵심만 전달

### 영어
- Professional, concise tone
- Active voice preferred
- Technical terms as-is
