# SonarQube Setup

## Развертывание

1. Создать VM в YC
2. Установить Docker и Docker Compose
3. Скопировать файлы из этой папки на VM
4. Запустить:

```bash
docker-compose up -d
```

5. Дождаться запуска (может занять несколько минут)
6. Открыть http://<VM_IP>:9000
7. Логин по умолчанию: `admin` / `admin`
8. При первом входе потребуется сменить пароль

## Настройка проектов

### Backend (Go)

1. Создать проект: `backend-go`
2. Generate token: My Account → Security → Generate Token
3. Сохранить токен в GitHub Secrets как `SONAR_TOKEN`
4. Добавить в GitHub Secrets `SONAR_HOST_URL`: `http://<VM_IP>:9000`

### Frontend (JavaScript)

1. Создать проект: `frontend-js`
2. Использовать тот же токен или создать отдельный
3. Настроить те же secrets

## Quality Gate

Настроить Quality Gate для требования coverage >= 80%:

1. Quality Gates → Create
2. Название: `Coverage 80%`
3. Добавить условие:
   - Metric: `Coverage`
   - Operator: `is less than`
   - Error: `80`
4. Применить к проектам `backend-go` и `frontend-js`

Или использовать встроенный Sonar way и добавить условие на coverage.

## Проверка

После настройки CI будет:
- Сканировать код при каждом коммите
- Проверять Quality Gate
- Фейлить если coverage < 80% или есть критические проблемы

