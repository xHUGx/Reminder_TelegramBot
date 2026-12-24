# Reminder Telegram Bot

Telegram-бот для создания и управления напоминаниями с интерактивным кнопочным интерфейсом, пошаговым созданием задач через FSM, фоновым планировщиком и автоматической очисткой старых уведомлений.

## Возможности

- **Удобный кнопочный UX:** постоянное нижнее меню (`➕ Новое напоминание`, `📋 Мои напоминания`) и Inline-кнопки `🗑 Удалить` сразу после создания задачи и в списке активных напоминаний.
- **Пошаговое создание (FSM):** машина состояний с потокобезопасным хранением сессий (`sync.RWMutex`), быстрыми пресетами времени (`15m`, `1h`, `3h`, завтра в `10:00`), ручным вводом интервала и кнопкой отмены.
- **Классические команды:** поддержка быстрого управления через `/start`, `/remind`, `/list` и `/delete`.
- **Фоновый планировщик:** опрос просроченных задач по `time.Ticker` (каждую секунду) с отправкой уведомлений в HTML-формате и автоматическим удалением отправленных записей старше 24 часов.
- **Безопасность и надёжность:** проверка прав доступа по `telegram_chat_id` при удалении задач, пул соединений `pgxpool`, UPSERT пользователей (`ON CONFLICT ... RETURNING`), `healthcheck` для базы данных.
- **Автономный запуск:** бот и PostgreSQL упакованы в лёгкие контейнеры и поднимаются одной командой в Docker Compose.

## Стек технологий

- **Backend:** Go (`go-telegram/bot`, `pgx/v5`)
- **Database:** PostgreSQL 16
- **Architecture:** Clean modular structure, FSM (Finite State Machine), Background Scheduler
- **DevOps:** Docker (Multi-stage build, Alpine Linux), Docker Compose

## Архитектура

```mermaid
flowchart LR
    User["Telegram User"] <-->|Updates / Callbacks| Bot["cmd/bot (Go)"]
    Bot <-->|FSM Sessions| Mem[("In-Memory\n(sync.RWMutex)")]
    Bot <-->|SQL / pgxpool| PG[("PostgreSQL 16")]
    Sched["Background Scheduler\n(time.Ticker)"] -->|Poll Due & Cleanup 24h| PG
    Sched -->|Send HTML Notification| User
```

## Скриншоты

> Положи скриншоты интерфейса в папку `docs/images/`

### Главное меню и создание напоминания
![Create Reminder](docs/images/create.png)

### Список активных напоминаний
![Reminders List](docs/images/list.png)

## Быстрый запуск (Docker Compose)

1. Клонируйте репозиторий:
   ```bash
   git clone [https://github.com/xHUGx/Reminder_TelegramBot.git](https://github.com/xHUGx/Reminder_TelegramBot.git)
   cd Reminder_TelegramBot
   ```

2. Создайте файл `.env` на основе `.env.example` и заполните переменные:
   ```bash
   cp .env.example .env
   ```

   Пример содержимого `.env`:
   ```env
   TELEGRAM_BOT_TOKEN=your_bot_token_from_botfather
   DATABASE_URL=postgres://reminder_user:reminder_password@postgres:5432/reminder_db?sslmode=disable
   ```

3. Соберите и запустите все сервисы:
   ```bash
   docker compose up -d --build
   ```
   Таблицы в PostgreSQL создадутся автоматически при первом старте через `./migrations/000001_init.up.sql`.

4. Проверьте логи запущенного бота:
   ```bash
   docker logs -f reminder_bot
   ```

5. Откройте бота в Telegram и нажмите **Start** (`/start`).

## Структура проекта

```text
cmd/
  bot/                # Точка входа приложения и сборка зависимостей
internal/
  domain/             # Сущности и доменные ошибки
  repository/         # Слой работы с PostgreSQL (pgx/v5) и In-Memory хранилище
  service/            # Бизнес-логика и фоновый планировщик с автоочисткой
  transport/telegram/ # Хендлеры команд, Inline-коллбэков, FSM-сессий и UI-хелперы
migrations/           # SQL-миграции (users, reminders)
Dockerfile            # Multi-stage сборка статического бинарника
docker-compose.yml    # Оркестрация бота и PostgreSQL
```

## Roadmap

- Голосовой ввод напоминаний (распознавание речи в текст и парсинг даты/времени).
- Покрытие бизнес-логики и планировщика юнит-тестами (`go test -race`).