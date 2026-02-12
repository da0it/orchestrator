# Orchestrator Service

Главный сервис-оркестратор для обработки телефонных звонков через все модули системы.

## Архитектура
```
Audio File → Orchestrator → [Transcription → Routing → Entity Extraction → Ticket Creation] → Ticket
```

## API

### POST /api/v1/process-call

Обрабатывает аудио файл звонка и создает тикет.

**Request:**
```bash
curl -X POST http://localhost:8000/api/v1/process-call \
  -F "audio=@call.mp3"
```

**Response:**
```json
{
  "call_id": "call_1234567890",
  "transcript": {
    "segments": [...],
    "role_mapping": {...}
  },
  "routing": {
    "intent_id": "billing.payment_question",
    "intent_confidence": 0.92,
    "priority": "high"
  },
  "entities": {
    "persons": [...],
    "phones": [...],
    "emails": [...]
  },
  "ticket": {
    "ticket_id": "uuid-...",
    "external_id": "MOCK-123",
    "url": "http://mock-system/tickets/MOCK-123",
    "system": "mock",
    "created_at": "2026-02-12T20:00:00Z"
  },
  "processing_time": {
    "transcription": 12.5,
    "routing": 2.3,
    "entity_extraction": 1.8,
    "ticket_creation": 0.9
  },
  "total_time": 17.5
}
```

## Запуск

### Локально
```bash
# Установка зависимостей
go mod download

# Запуск
go run cmd/server/main.go
```

### Docker
```bash
docker build -t orchestrator .
docker run -p 8000:8000 --env-file .env orchestrator
```

## Конфигурация

См. `.env.example`

## Зависимости

Требуются запущенные сервисы:
- Transcription Service (port 5000)
- Routing Service (port 5002)
- Entity Extraction Service (port 5001)
- Ticket Service (port 8080)