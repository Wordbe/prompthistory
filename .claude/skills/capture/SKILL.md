---
description: 현재 대화의 핵심 내용을 마크다운 메모로 저장합니다.
argument-hint: <메모 내용> [#태그1 #태그2]
disable-model-invocation: true
---

# /capture

현재 대화의 핵심 내용을 `.prompthistory/captures/` 디렉토리에 마크다운 파일로 저장한다.

## 인자 처리

- `$ARGUMENTS`가 비어 있으면: 현재 대화를 요약하여 자동 메모 생성
- 메모 내용 지정: 해당 내용을 메모로 저장 (예: `/capture Go TUI에서 Bubble Tea 키 이벤트 처리 방법 정리`)
- `#태그` 형식: 태그로 분류 (예: `/capture 버그 해결 #debugging #go`)
- `--en` 또는 `english`: 영어로 메모 작성

## 저장 절차

1. **저장 디렉토리 확인**: `.prompthistory/captures/` 디렉토리 존재 여부 확인, 없으면 생성
2. **파일명 생성**: `{YYYY-MM-DD}_{HH-MM-SS}_{슬러그}.md` 형식
   - 슬러그: 메모 내용에서 핵심 키워드 추출 (영문, 하이픈 구분, 최대 50자)
   - 예: `2026-02-20_14-30-00_bubble-tea-key-events.md`
3. **메모 작성**: 아래 형식으로 마크다운 파일 생성
4. **파일 저장**: Write 도구로 파일 저장

## 메모 형식

```markdown
---
date: {YYYY-MM-DD HH:MM:SS}
tags: [{태그1}, {태그2}]
project: {현재 프로젝트 디렉토리명}
---

## {메모 제목}

{메모 본문}

### 관련 컨텍스트

- 프로젝트: {프로젝트명}
- 작업 내용: {현재 대화에서 진행 중인 작업 요약}

### 메모

{사용자가 지정한 메모 내용 또는 대화 요약}
```

## 자동 요약 모드 (인자 없을 때)

인자 없이 `/capture`만 실행하면:
1. 현재 대화에서 진행한 작업을 분석
2. 핵심 내용, 결정 사항, 해결한 문제를 추출
3. 자동으로 태그 생성
4. 구조화된 메모로 저장

## 출력

저장 완료 후 다음 정보를 출력한다:

```
✅ 메모가 저장되었습니다.
📁 파일: .prompthistory/captures/{파일명}
🏷️ 태그: {태그 목록}
```

## 참고
- `.claude/skills/_common/style-guide.md`의 포맷/톤 규칙을 따른다
- 저장 경로는 현재 프로젝트 루트의 `.prompthistory/captures/`
- `.prompthistory/` 디렉토리가 `.gitignore`에 없으면 추가 여부를 사용자에게 확인
- 민감 정보 (API 키, 비밀번호 등)는 메모에 포함하지 않음
- 기존 캡처 파일을 덮어쓰지 않음 (항상 새 파일 생성)
