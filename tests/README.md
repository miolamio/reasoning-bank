# ReasoningBank Test Suite

Набор тестов для проверки работоспособности ReasoningBank и IntentParser.

## Структура

```
tests/
├── reasoning_bank/           # Базовые тесты ReasoningBank
│   ├── test_storage.yaml    # CRUD операции (12 тестов)
│   ├── test_retrieval.yaml  # Семантический поиск (10 тестов)
│   ├── test_ranking.yaml    # Ранжирование (8 тестов)
│   ├── test_metrics.yaml    # Метрики и confidence (6 тестов)
│   ├── test_integration.yaml # E2E smoke tests (4 теста)
│   └── fixtures/
│       ├── patterns.yaml    # Тестовые паттерны
│       └── embeddings.json  # Pre-computed embeddings
│
├── intent_parser/            # Golden tests для IntentParser
│   ├── golden_policy.yaml   # Policy domain (25 тестов)
│   ├── golden_clickhouse.yaml # ClickHouse domain (20 тестов)
│   ├── golden_edge_cases.yaml # Edge cases (15 тестов)
│   └── fixtures/
│       └── seed_patterns.yaml
│
├── config.yaml               # Конфигурация тестов
├── runner.py                 # Test runner
└── reports/                  # Директория для отчётов
```

## Запуск тестов

### Все тесты

```bash
python runner.py
```

### Конкретный suite

```bash
# Базовые тесты ReasoningBank (быстрые, mock)
python runner.py --suite reasoning_bank_base

# Golden tests IntentParser (с real LLM)
python runner.py --suite intent_parser_golden --real-llm
```

### Smoke test

```bash
python runner.py --suite smoke
```

### С генерацией отчёта

```bash
# Console отчёт
python runner.py --report console

# JSON отчёт
python runner.py --report json --output reports/report.json

# HTML отчёт
python runner.py --report html --output reports/report.html
```

## Test Suites

### 1. ReasoningBank Base Tests (~40 тестов)

Проверка базовой функциональности Memory Engine:

| Группа | Тестов | Описание |
|--------|--------|----------|
| Storage | 12 | CRUD операции с паттернами |
| Retrieval | 10 | Семантический поиск |
| Ranking | 8 | Многофакторное ранжирование |
| Metrics | 6 | Обновление confidence |
| Integration | 4 | E2E smoke tests |

**Режим:** Mock embeddings, mock LLM  
**Время:** ~10 сек  
**Для:** CI/CD, регрессионное тестирование

### 2. IntentParser Golden Tests (~60 тестов)

Проверка качества парсинга на реальных примерах:

| Домен | Тестов | Описание |
|-------|--------|----------|
| Policy | 25 | Управление политиками |
| ClickHouse | 20 | Аналитические запросы |
| Edge Cases | 15 | Граничные случаи |

**Режим:** Real LLM (OpenAI)  
**Время:** ~5-10 мин  
**Для:** Оценка качества, перед релизом

## Приоритеты тестов

| Priority | Описание | Pass Rate Threshold |
|----------|----------|---------------------|
| Critical | Критичная функциональность | 100% |
| High | Важная функциональность | 95% |
| Medium | Обычная функциональность | 90% |
| Low | Второстепенная функциональность | 80% |

## Конфигурация

### Environments

```yaml
# config.yaml
environments:
  local:      # Локальная разработка (mock)
  ci:         # CI/CD pipeline (mock)
  eval:       # Evaluation (real LLM)
```

### Mock vs Real LLM

| Режим | Когда использовать |
|-------|-------------------|
| Mock | Unit tests, CI/CD, быстрый feedback |
| Real LLM | Golden tests, оценка качества, перед релизом |

## Формат тестов

### ReasoningBank Test

```yaml
- id: "store_001"
  name: "store_pattern_success"
  description: "Успешное сохранение паттерна"
  priority: critical
  
  action:
    type: store
    pattern:
      title: "Test Pattern"
      ...
  
  expected:
    status: success
  
  assertions:
    - type: exists
      field: result.id
    - type: equals
      field: result.version
      value: 1
```

### IntentParser Golden Test

```yaml
- id: "policy_001"
  name: "block_app_simple"
  description: "Простая блокировка приложения"
  priority: critical
  
  input:
    query: "Заблокируй WhatsApp"
    context: {}
  
  expected:
    domain: "policy"
    output:
      action: "block"
      filters:
        - field: "APPLICATION"
          value: "WhatsApp"
  
  validation:
    required_fields: ["action", "filters"]
```

## Добавление новых тестов

1. Добавьте test case в соответствующий YAML файл
2. Следуйте существующему формату
3. Укажите приоритет (critical/high/medium/low)
4. Добавьте assertions или validation rules
5. Запустите тест локально

## Отчёты

После запуска тестов генерируется отчёт:

- **Console:** Текстовый вывод в терминал
- **JSON:** Машиночитаемый формат для CI/CD
- **HTML:** Визуальный отчёт для просмотра

## CI/CD Integration

```yaml
# GitHub Actions example
- name: Run ReasoningBank Tests
  run: |
    cd tests
    python runner.py --suite reasoning_bank_base --report json --output reports/rb.json
    
- name: Run IntentParser Tests (nightly)
  if: github.event_name == 'schedule'
  run: |
    cd tests
    python runner.py --suite intent_parser_golden --real-llm --report html --output reports/ip.html
```
