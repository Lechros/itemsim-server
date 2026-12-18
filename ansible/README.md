# Ansible 배포

GitHub Actions에서 Docker 이미지를 빌드하고 Ansible을 통해 모든 백엔드 서버에 배포한다.

## 서버 준비

- [Docker Role이 지원하는 Linux 배포판](https://github.com/geerlingguy/ansible-role-docker/blob/8.0.1/meta/main.yml) 준비 (systemd, Python 3.9~3.15 포함)
- SSH 계정 생성 및 공개 키 등록
- 비밀번호 없이 `sudo` 실행할 수 있도록 설정
- SSH(22), HTTP(80) 포트 접근 허용
- 배포판 패키지 저장소, `download.docker.com`, `ghcr.io` 접근 허용

모든 백엔드 서버는 동일한 SSH 계정과 키를 사용해야 한다.

## GitHub Actions 설정

**Settings** -> **Secrets and variables** -> **Actions**에서 다음 Secrets를 등록한다.

이름 | 설명 | 예시
---|---|---
`DEPLOY_HOSTS` | 쉼표로 구분한 서버 주소 | `192.0.2.1,192.0.2.2`
`DEPLOY_USER` | SSH 접속 계정 | `ubuntu`
`DEPLOY_KEY` | SSH 개인 키 전문 | `-----BEGIN OPENSSH PRIVATE KEY-----`
`METRICS_PASSWORD` | 메트릭 API 인증 토큰 | 임의의 안전한 문자열

## 초기 배포

1. **Actions** -> **Build and Deploy with Ansible** -> **Run workflow**를 선택한다.
2. **Include initial server setup**을 체크한다.
3. **Run workflow**를 실행한다.

초기 설정 시 Ansible이 Docker가 없는 서버에 Docker CE를 설치하고, 각 서버에서 Docker 서비스를 시작한 뒤 Swarm이 비활성 상태일 때만 초기화한다.

백엔드 서버 추가 시 서버 준비를 마친 후 `DEPLOY_HOSTS`에 주소를 추가하고 초기 배포를 다시 실행한다.

## 자동 배포

`main` 브랜치에 푸시하면 서버 초기 설정을 생략하고 자동으로 배포한다.
