# Telegram Basketball Bot

Telegram бот для взаимодействия с Basketball Players API через YC Cloud Functions.

## Команды

- `/start` - Начать работу с ботом
- `/help` - Показать справку
- `/list` - Получить список всех игроков
- `/player <id>` - Получить информацию об игроке по ID

## Переменные окружения

- `BACKEND_URL` - URL бекенда (по умолчанию: http://backend:8080)
- `TELEGRAM_BOT_TOKEN` - Токен Telegram бота (обязательно)
- `PORT` - Порт для webhook (по умолчанию: 8080)

## Деплой в YC Cloud Functions

1. Создать функцию в YC Cloud Functions
2. Настроить HTTP-триггер
3. Указать переменные окружения
4. Установить webhook в Telegram: `https://functions.yandexcloud.net/<function-id>/webhook`
