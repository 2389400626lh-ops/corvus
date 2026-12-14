---
description: "Corvus 뒤에 n8n을 두는 방법입니다. 5678 포트 프록시 호스트 설정, N8N_PROXY_HOPS와 N8N_WEBHOOK_URL(또는 WEBHOOK_URL), WebSocket 타임아웃, 로그인 페이지로 편집기를 보호하면서 웹훅만 열어 두는 방법, CVE-2026-21858 가상 패치를 설명합니다."
keywords: [n8n, 리버스 프록시, N8N_PROXY_HOPS, N8N_WEBHOOK_URL, WEBHOOK_URL, WebSocket, 로그인 페이지, 웹훅, CVE-2026-21858]
---

# Corvus 뒤의 n8n

n8n 워크플로는 외부에서 호출하는 웹훅이나 공개 폼이 필요하지만, 편집기 자체는 그대로
노출하지 않는 편이 안전합니다. Corvus에서는 편집기 앞에 **로그인 페이지**를 두고,
**로그인 없이 열 경로**로 웹훅과 폼 경로만 열어 둘 수 있습니다. 열어 둔 경로에도 차단,
보안 규칙, 가상 패치는 그대로 적용됩니다.

## 1. 프록시 호스트 추가하기 { #add-the-proxy-host }

n8n에는 하위 경로 대신 `n8n.example.com` 같은 전용 서브도메인을 쓰세요. n8n의
[배포 환경 변수 문서](https://docs.n8n.io/hosting/configuration/environment-variables/deployment/)는
리버스 프록시 뒤에서 `N8N_PATH`를 쓰면 폴더 탐색이 깨질 수 있다고 안내합니다.

n8n을 Corvus와 공유하는 Docker 네트워크에 두고(방법은
[Corvus를 다른 컨테이너와 연결하기](../getting-started/first-host.md#before-you-start) 참고),
프록시 호스트를 만듭니다.

| 항목 | 값 |
|---|---|
| 도메인 | `n8n.example.com` |
| 프로토콜 | `http` |
| 호스트 / IP | n8n 컨테이너 이름(예: `n8n`) |
| 포트 | `5678` |

**TLS** 섹션에서 Let's Encrypt 인증서를 요청(또는 기존 인증서 선택)하고 **HTTPS로 강제 이동**을
켭니다. 아직 인증서가 없다면 [인증서](../proxy/certificates.md)를 참고하세요.

## 2. 리버스 프록시용 n8n 설정하기 { #configure-n8n }

n8n이 Corvus가 보내는 전달 헤더를 신뢰하고 공개 HTTPS 주소를 만들 수 있도록 컨테이너에 다음
환경 변수를 설정합니다(n8n의
[웹훅 URL 설정 문서](https://docs.n8n.io/hosting/configuration/configuration-examples/webhook-url/)와
[배포 환경 변수 문서](https://docs.n8n.io/hosting/configuration/environment-variables/deployment/)
참고).

```yaml
services:
  n8n:
    image: docker.n8n.io/n8nio/n8n:latest
    environment:
      - N8N_HOST=n8n.example.com
      - N8N_PROTOCOL=https
      - N8N_EDITOR_BASE_URL=https://n8n.example.com/
      - N8N_WEBHOOK_URL=https://n8n.example.com/
      # n8n 2.35.0 미만 버전에서는 WEBHOOK_URL을 쓰세요(2.35.0부터 지원 중단):
      # - WEBHOOK_URL=https://n8n.example.com/
      - N8N_PROXY_HOPS=1
```

- **`N8N_PROXY_HOPS=1`**: 앞에 리버스 프록시(Corvus)가 하나 있다고 n8n에 알립니다. 이 값이
  없으면 n8n은 `X-Forwarded-For`를 신뢰하지 않고 n8n의 요청 제한 기능이 헤더 관련 오류를 로그에
  남깁니다. Corvus는 `X-Forwarded-For`를 검증된 단일 방문자 IP로 덮어씁니다
  ([서비스가 받는 헤더](../proxy/proxy-hosts.md#what-your-service-receives) 참고).
- **`N8N_HOST`**, **`N8N_PROTOCOL=https`**, **`N8N_EDITOR_BASE_URL`**: 편집기와 OAuth 콜백이
  공개 HTTPS 주소를 쓰게 합니다.
- **`N8N_WEBHOOK_URL`**(예전 이름 **`WEBHOOK_URL`**, n8n 2.35.0부터 지원 중단): 웹훅 노드에
  표시되는 기본 URL을 지정합니다. 이 값이 없으면 n8n은 `http://localhost:5678/webhook/...`을
  보여 줍니다.

환경 변수를 바꾼 뒤 n8n을 다시 시작합니다.

## 3. WebSocket 지원과 타임아웃 { #websocket-and-timeouts }

n8n 편집기는 `/rest/push`로 실시간 실행 상태를 받습니다(기본 `N8N_PUSH_BACKEND`는
`websocket`입니다).

- 새 프록시 호스트에는 **WebSocket 지원**이 기본으로 켜져 있습니다.
- Nginx Proxy Manager에서 가져온 호스트는 NPM에서 WebSocket이 꺼져 있었다면 가져온 뒤에도
  꺼져 있으며, 이때 n8n 편집기에 *"connection lost"*가 표시됩니다. 호스트를 편집해
  **WebSocket 지원**을 켜세요.
- **WebSocket 지원**이 켜져 있고 **업스트림 타임아웃**을 비워 두면 Corvus는 기본 업스트림
  읽기·쓰기 타임아웃을 60초에서 **1시간**으로 늘립니다. 덕분에 `/rest/push` 연결이 유지되고,
  오래 걸리는 워크플로가 끝날 때까지 기다렸다가 응답하는 웹훅도 안정적으로 동작합니다
  ([전달 대상](../proxy/proxy-hosts.md#forward-target) 참고).

## 4. 편집기는 로그인 페이지 뒤에, 웹훅은 열어 두기 { #login-page-open-webhooks }

호스트 앞에 Corvus **로그인 페이지**를 두면 n8n 편집기에 한 겹 더 인증을 씌우면서도, 외부
서비스가 세션 없이 웹훅을 호출할 수 있게 할 수 있습니다
([로그인 페이지](../security/login-page.md) 참고).

1. n8n 프록시 호스트를 편집해 **보호** 섹션으로 갑니다.
2. **로그인 요구**를 **로그인 페이지**로 정하고, **PIN·비밀번호 하나** 또는 **로그인 사용자**를
   고릅니다.
3. **로그인 없이 열 경로**에 외부 호출이 필요한 경로만 추가합니다.
   - 운영 웹훅과 대기 노드 콜백용 `/webhook/`, `/webhook-waiting/`
   - n8n 폼을 공개한다면 `/form/`, `/form-waiting/`
   - 편집기에서 외부 서비스로 웹훅을 테스트할 때만 `/webhook-test/`(테스트가 끝나면 다시 빼세요)
   - API 키로 n8n 공개 REST API를 호출할 때만 `/api/`
4. **저장 및 배포**를 누릅니다.

**로그인 없이 열 경로**의 각 항목은 경로 앞부분을 글자 그대로 비교하므로, 접두사는 항상 `/`로
끝내세요. `/webhook/`은 `/webhook/order`에만 맞지만, `/webhook`은 `/webhook-anything`에도
맞습니다. 퍼센트 인코딩이나 경로 우회 기법(`%2F`, `%5C`, `%2E`, `/../`, `/..;`)은 통과시키지
않습니다. 열어 둔 경로에도 자동 차단, 보안 규칙, 공격 패턴 차단은 그대로 적용됩니다
([로그인 없이 열 경로](../security/login-page.md#paths-without-sign-in) 참고).

예외가 아닌 경로에 세션 없이 요청하면 브라우저는 `/__corvus/login`으로 이동하고, 브라우저가 아닌
요청은 `{"error":"login_required"}`와 함께 `401`을 받습니다
([로그인 페이지](../security/login-page.md) 참고).

로그인 페이지 예외는 브라우저 챌린지에는 적용되지 않습니다. Stripe나 GitHub처럼 웹훅을 호출하는
서비스는 챌린지를 풀 수 없으므로, n8n 호스트에는 **공격 대응 모드**나 **접속 대기열**을 켜지 말고
`/webhook/`, `/webhook-waiting/`, `/form/`에 걸리는 챌린지 규칙도 추가하지 마세요. 모든 웹훅이
실패합니다. [챌린지와 공격 대응 모드](../security/challenge.md)를 참고하세요.

## 5. n8n 가상 패치 켜기 { #virtual-patch }

Corvus에는 **CVE-2026-21858**용 가상 패치 템플릿인 **n8n 폼 웹훅 Content-Type 혼동**이 들어
있습니다. 이 규칙은 `/form/`, `/form-test/`, `/form-waiting/`으로 들어오는 `POST` 요청 중
`Content-Type` 헤더에 `json`이 포함된 요청을 잡아냅니다(정상 n8n 폼은 JSON이 아니라 form
데이터로 전송됩니다).

1. **보안 규칙** 페이지를 열고 **템플릿에서 추가**를 누릅니다.
2. **n8n 폼 웹훅 Content-Type 혼동**(`CVE-2026-21858`)을 골라 n8n 호스트에 적용합니다.
3. 먼저 동작을 **로그**로 두어 자체 연동에서 오탐이 없는지 확인한 뒤 **차단**으로 바꿉니다.

자세한 내용은 [보호 동작 방식](../security/index.md)을 참고하세요.

## 6. 제대로 됐는지 확인하기 { #check-that-it-worked }

로컬 네트워크 밖(예: 모바일 데이터)에서 확인합니다.

- 브라우저에서 `https://n8n.example.com/`을 열면 n8n 편집기 전에 Corvus **로그인 페이지**가
  나옵니다.
- 운영 웹훅은 Corvus에 로그인하지 않아도 워크플로에 도달합니다.

  ```bash
  curl -X POST https://n8n.example.com/webhook/<웹훅-경로>
  ```

- 폼을 공개하고 있다면 `https://n8n.example.com/form/<폼-경로>`를 열었을 때 로그인 페이지 없이
  폼이 표시됩니다.
- Corvus의 **트래픽 관제**에서 편집기와 웹훅 요청 모두 실제 공인 IP로 기록됩니다.
