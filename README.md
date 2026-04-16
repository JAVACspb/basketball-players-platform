# Basketball Players Platform

Веб-приложение для работы с данными баскетбольных игроков. Backend на Go предоставляет REST API, данные хранятся в PostgreSQL. В репозитории также находятся frontend на React и Telegram-бот.

## Стек

Go, Chi, PostgreSQL, React, Docker, Kubernetes, GitHub Actions, Prometheus, Grafana.

## Структура

- `backend` - API, работа с базой данных и тесты.
- `frontend` - веб-интерфейс.
- `telegram-bot` - Telegram-бот.
- `telegram-bot-function` - вариант бота для облачной функции.
- `k8s` - манифесты приложения, базы данных и мониторинга.
- `.github/workflows` - сборка и проверки компонентов.
- `sonarqube` - конфигурация SonarQube.

Описание HTTP API находится в [backend/api/api.yaml](backend/api/api.yaml).
