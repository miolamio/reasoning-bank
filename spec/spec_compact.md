# ReasoningBank: Universal Memory Component for LLM Agents

> **Версия:** 1.0  
> **Дата:** 2025-01-08  
> **Статус:** Концепция

---

## Оглавление

1. [Executive Summary](#1-executive-summary)
2. [Архитектура верхнего уровня](#2-архитектура-верхнего-уровня)
3. [Core Layer — Memory Engine](#3-core-layer--memory-engine)
4. [Core Layer — Learning Engine](#4-core-layer--learning-engine)
5. [Core Layer — Scaling Engine](#5-core-layer--scaling-engine)
6. [Core Layer — Provider Layer](#6-core-layer--provider-layer)
7. [Core Layer — Transport Layer](#7-core-layer--transport-layer)
8. [Application Layer — IntentParser Adapter](#8-application-layer--intentparser-adapter)
9. [Этапы реализации](#9-этапы-реализации)
10. [Приложения](#10-приложения)

---

## 1. Executive Summary

### 1.1 Проблема

LLM-агенты повторяют одни и те же ошибки, не учатся на опыте и не накапливают знания между сессиями. Каждый запрос обрабатывается "с нуля", без учёта предыдущих успехов и неудач.

### 1.2 Решение

**ReasoningBank** — универсальный компонент памяти для LLM-агентов, реализующий closed-loop обучение:

```
┌─────────────────────────────────────────────────────────────────┐
│                    ReasoningBank Closed Loop                     │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│     ┌──────────────┐                    ┌──────────────┐        │
│     │  RETRIEVAL   │                    │  EXECUTION   │        │
│     │              │                    │              │        │
│     │ Find relevant│───── inject ─────▶│ LLM generates│        │
│     │ patterns     │                    │ response     │        │
│     └──────────────┘                    └──────┬───────┘        │
│            ▲                                   │                │
│            │                                   ▼                │
│     ┌──────┴───────┐                    ┌──────────────┐        │
│     │CONSOLIDATION │                    │  EXTRACTION  │        │
│     │              │                    │              │        │
│     │ Store/merge  │◀──── feedback ────│ Distill      │        │
│     │ patterns     │                    │ strategies   │        │
│     └──────────────┘                    └──────────────┘        │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### 1.3 Ключевые возможности

| Возможность | Описание |
|-------------|----------|
| **Memory Retrieval** | Семантический поиск релевантных паттернов |
| **Learning from Experience** | Извлечение паттернов из успехов И неудач |
| **Feedback Integration** | Агрегация сигналов из разных источников |
| **MaTTS** | Memory-Aware Test-Time Scaling (parallel + sequential) |
| **SCEC Verification** | A/B тестирование паттернов перед записью |
| **Cross-Domain Transfer** | Перенос знаний между доменами |

### 1.4 Двухслойная архитектура

```
┌─────────────────────────────────────────────────────────────────┐
│                     APPLICATION LAYER                            │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐              │
│  │ IntentParser│  │ Coding Agent│  │  Web Agent  │  ...         │
│  │   Adapter   │  │   Adapter   │  │   Adapter   │              │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘              │
├─────────┴────────────────┴───────────────┴──────────────────────┤
│                        CORE LAYER                                │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐              │
│  │   Memory    │  │  Learning   │  │   Scaling   │              │
│  │   Engine    │  │   Engine    │  │   Engine    │              │
│  └─────────────┘  └─────────────┘  └─────────────┘              │
│  ┌─────────────┐  ┌─────────────┐                               │
│  │  Provider   │  │  Transport  │                               │
│  │   Layer     │  │   Layer     │                               │
│  └─────────────┘  └─────────────┘                               │
└─────────────────────────────────────────────────────────────────┘
```

- **Core Layer** — универсальный движок, работает с абстрактными Pattern и Trajectory
- **Application Layer** — доменные адаптеры, знают о специфике конкретного use-case

### 1.5 Первый Use-Case: IntentParser для DPI Network Analytics

Парсинг естественного языка в JSON-команды для управления сетевыми политиками, аналитикой и мониторингом.

**Целевые метрики:**
- ≥ 95% точность с первой попытки
- < 2 секунды время ответа
- Автоматическое обучение на feedback

---

## 2. Архитектура верхнего уровня

### 2.1 Компоненты системы

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        ReasoningBank Architecture                            │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                          CORE LAYER                                  │    │
│  │                                                                       │    │
│  │  ┌───────────────────────────────────────────────────────────────┐   │    │
│  │  │ Memory Engine                                                  │   │    │
│  │  │  • Retriever (vector search + ranking)                        │   │    │
│  │  │  • Consolidator (store, merge, update)                        │   │    │
│  │  │  • LinkManager (pattern relationships)                        │   │    │
│  │  │  • DecayManager (confidence decay)                            │   │    │
│  │  └───────────────────────────────────────────────────────────────┘   │    │
│  │                                                                       │    │
│  │  ┌───────────────────────────────────────────────────────────────┐   │    │
│  │  │ Learning Engine                                                │   │    │
│  │  │  • FeedbackCollector (aggregate signals)                      │   │    │
│  │  │  • Judge (evaluate outcomes)                                  │   │    │
│  │  │  • Extractor (distill patterns from trajectories)             │   │    │
│  │  │  • Merger (combine similar patterns)                          │   │    │
│  │  └───────────────────────────────────────────────────────────────┘   │    │
│  │                                                                       │    │
│  │  ┌───────────────────────────────────────────────────────────────┐   │    │
│  │  │ Scaling Engine                                                 │   │    │
│  │  │  • ParallelScaler (Best-of-N generation)                      │   │    │
│  │  │  • SequentialRefiner (iterative improvement)                  │   │    │
│  │  │  • SelfContraster (learn from success/failure pairs)          │   │    │
│  │  │  • SCECVerifier (A/B test before admission)                   │   │    │
│  │  └───────────────────────────────────────────────────────────────┘   │    │
│  │                                                                       │    │
│  │  ┌───────────────────────────────────────────────────────────────┐   │    │
│  │  │ Provider Layer                                                 │   │    │
│  │  │  • EmbeddingProvider (OpenAI, Ollama, vLLM, Vertex)           │   │    │
│  │  │  • LLMProvider (OpenAI, Anthropic, Ollama, vLLM)              │   │    │
│  │  │  • ProviderManager (failover, rate limiting, cost tracking)   │   │    │
│  │  └───────────────────────────────────────────────────────────────┘   │    │
│  │                                                                       │    │
│  │  ┌───────────────────────────────────────────────────────────────┐   │    │
│  │  │ Transport Layer                                                │   │    │
│  │  │  • Go SDK (embedded library)                                  │   │    │
│  │  │  • gRPC Server + REST Gateway                                 │   │    │
│  │  │  • MCP Server (for Claude, Cursor, etc.)                      │   │    │
│  │  └───────────────────────────────────────────────────────────────┘   │    │
│  │                                                                       │    │
│  │  ┌───────────────────────────────────────────────────────────────┐   │    │
│  │  │ Storage Layer                                                  │   │    │
│  │  │  • Qdrant (vector storage + filtering)                        │   │    │
│  │  └───────────────────────────────────────────────────────────────┘   │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                       APPLICATION LAYER                              │    │
│  │                                                                       │    │
│  │  ┌───────────────────────────────────────────────────────────────┐   │    │
│  │  │ IntentParser Adapter                                           │   │    │
│  │  │  • DomainRegistry (policy, clickhouse, prometheus, meta)      │   │    │
│  │  │  • PatternFormatter (format patterns for prompt injection)    │   │    │
│  │  │  • FeedbackBinder (route signals from UI, execution, etc.)    │   │    │
│  │  │  • SeedLoader (load initial patterns from YAML)               │   │    │
│  │  └───────────────────────────────────────────────────────────────┘   │    │
│  │                                                                       │    │
│  │  ┌───────────────────────────────────────────────────────────────┐   │    │
│  │  │ Future Adapters                                                │   │    │
│  │  │  • CodingAgentAdapter                                         │   │    │
│  │  │  • WebAgentAdapter                                            │   │    │
│  │  │  • RAGAgentAdapter                                            │   │    │
│  │  │  • CustomDomainAdapter                                        │   │    │
│  │  └───────────────────────────────────────────────────────────────┘   │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 2.2 Поток данных

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Data Flow Overview                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  User Query                                                                  │
│      │                                                                       │
│      ▼                                                                       │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐                      │
│  │  Retrieve   │───▶│   Format    │───▶│   Inject    │                      │
│  │  Patterns   │    │  for Prompt │    │  to LLM     │                      │
│  └─────────────┘    └─────────────┘    └──────┬──────┘                      │
│                                               │                              │
│                                               ▼                              │
│                                        ┌─────────────┐                      │
│                                        │  Generate   │                      │
│                                        │  Response   │                      │
│                                        └──────┬──────┘                      │
│                                               │                              │
│      ┌────────────────────────────────────────┼────────────────────────┐    │
│      │                                        │                        │    │
│      ▼                                        ▼                        ▼    │
│  ┌─────────────┐                      ┌─────────────┐          ┌──────────┐ │
│  │  Record     │                      │   Execute   │          │  Return  │ │
│  │ Trajectory  │                      │   Action    │          │  to User │ │
│  └──────┬──────┘                      └──────┬──────┘          └──────────┘ │
│         │                                    │                              │
│         │         ┌──────────────────────────┘                              │
│         │         │                                                         │
│         ▼         ▼                                                         │
│  ┌─────────────────────┐                                                    │
│  │   Collect Feedback  │  ◀── Schema Validation                            │
│  │                     │  ◀── Execution Result                             │
│  │                     │  ◀── User 👍/👎                                    │
│  │                     │  ◀── Implicit Behavior                            │
│  └──────────┬──────────┘                                                    │
│             │                                                               │
│             ▼                                                               │
│  ┌─────────────────────┐                                                    │
│  │   Learning Pipeline │  (async)                                          │
│  │                     │                                                    │
│  │   Judge → Extract   │                                                    │
│  │   → Merge → Store   │                                                    │
│  └─────────────────────┘                                                    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 2.3 Принятые решения

| Аспект | Решение | Обоснование |
|--------|---------|-------------|
| **Интеграция** | Go SDK + gRPC/REST + MCP | Максимальная гибкость |
| **Хранилище** | Qdrant | Простота, производительность |
| **Embedding** | OpenAI + Ollama + vLLM | Pluggable, можно менять |
| **LLM** | OpenAI + Anthropic + Ollama + vLLM | Unified interface |
| **Функции** | Всё (MaTTS, SCEC, Self-Contrast) | Поэтапная реализация |

---

## 3. Core Layer — Memory Engine

Memory Engine отвечает за хранение, поиск и организацию паттернов.

### 3.1 Pattern Schema

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Pattern Schema                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Identity                                                             │    │
│  │  • id: UUID                                                          │    │
│  │  • version: int                                                      │    │
│  │  • created_at, updated_at: timestamp                                 │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Classification                                                       │    │
│  │  • pattern_type: positive | negative | default                       │    │
│  │  • domain: string (application layer defines values)                 │    │
│  │  • tags: []string (flexible categorization)                          │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Content                                                              │    │
│  │  • title: string (краткий идентификатор)                             │    │
│  │  • description: string (когда применять)                             │    │
│  │  • reasoning: string (почему это работает)                           │    │
│  │  • content: string (детальная стратегия)                             │    │
│  │  • examples: []Example (опциональные примеры)                        │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Trigger (когда активировать паттерн)                                 │    │
│  │  • keywords: []string                                                │    │
│  │  • context_hints: []string                                           │    │
│  │  • conditions: map[string]any (extensible)                           │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Metrics                                                              │    │
│  │  • confidence: float64 (0.0 - 1.0)                                   │    │
│  │  • success_count: int                                                │    │
│  │  • failure_count: int                                                │    │
│  │  • last_used_at: timestamp                                           │    │
│  │  • usage_count: int                                                  │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Vector                                                               │    │
│  │  • embedding: []float32 (размерность зависит от провайдера)          │    │
│  │  • embedding_model: string (какой моделью сгенерирован)              │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Source                                                               │    │
│  │  • source_type: seed | learned | manual | merged                     │    │
│  │  • source_trajectory_id: UUID? (если learned)                        │    │
│  │  • parent_ids: []UUID (если merged)                                  │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 3.2 Pattern Links

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                             PatternLink Schema                               │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  • id: UUID                                                                  │
│  • source_pattern_id: UUID                                                   │
│  • target_pattern_id: UUID                                                   │
│  • link_type: LinkType                                                       │
│  • strength: float64 (0.0 - 1.0)                                            │
│  • metadata: map[string]any                                                  │
│                                                                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                               Link Types                                     │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  CAUSES      │ A приводит к B        │ "Если A, то вероятно B"              │
│  REQUIRES    │ A требует B           │ "A не работает без B"                │
│  CONFLICTS   │ A несовместим с B     │ "Не применяй A и B вместе"           │
│  ENHANCES    │ A усиливает B         │ "A + B лучше, чем отдельно"          │
│  ALTERNATIVE │ A заменяет B          │ "Если A не сработал, попробуй B"     │
│  SUPERSEDES  │ A устарел, используй B│ "A deprecated, use B"                │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 3.3 Retrieval Pipeline

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                          Retrieval Pipeline                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Input: Query (text + optional filters)                                      │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 1: Embedding                                                    │    │
│  │  • Generate query embedding via EmbeddingProvider                    │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 2: Vector Search                                                │    │
│  │  • Search Qdrant with filters (domain, tags, pattern_type)           │    │
│  │  • Retrieve top-K × 2 candidates (over-fetch for re-ranking)         │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 3: Multi-Factor Ranking                                         │    │
│  │                                                                       │    │
│  │  score = w1 × similarity      (semantic relevance)                   │    │
│  │        + w2 × confidence      (proven effectiveness)                 │    │
│  │        + w3 × recency         (freshness)                            │    │
│  │        + w4 × success_rate    (success / (success + failure))        │    │
│  │                                                                       │    │
│  │  Default weights: w1=0.4, w2=0.3, w3=0.1, w4=0.2                     │    │
│  │  Weights configurable per-domain                                     │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 4: Link Expansion (optional)                                    │    │
│  │  • For each retrieved pattern, check REQUIRES links                  │    │
│  │  • Add required patterns to result set                               │    │
│  │  • Check CONFLICTS links, warn if conflicting patterns retrieved     │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 5: Diversity Filter                                             │    │
│  │  • Ensure mix of pattern_types (positive, negative, default)         │    │
│  │  • Deduplicate near-identical patterns                               │    │
│  │  • Return final top-K                                                │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  Output: []Pattern (sorted by final score, annotated with retrieval meta)   │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 3.4 Memory Engine Components

| Компонент | Ответственность |
|-----------|-----------------|
| **Retriever** | Поиск релевантных паттернов по запросу |
| **Ranker** | Ранжирование найденных паттернов |
| **Consolidator** | Добавление, обновление, merge, удаление паттернов |
| **LinkManager** | CRUD операции над связями между паттернами |
| **DecayManager** | Снижение confidence неиспользуемых паттернов |

---

## 4. Core Layer — Learning Engine

Learning Engine отвечает за извлечение новых паттернов из опыта, оценку результатов и улучшение существующих паттернов.

### 4.1 Trajectory Schema

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                             Trajectory Schema                                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Identity                                                             │    │
│  │  • id: UUID                                                          │    │
│  │  • session_id: string (группировка связанных траекторий)             │    │
│  │  • created_at: timestamp                                             │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Input                                                                │    │
│  │  • query: string (исходный запрос)                                   │    │
│  │  • context: map[string]any (контекст на момент запроса)              │    │
│  │  • retrieved_patterns: []UUID (какие паттерны были использованы)     │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Output                                                               │    │
│  │  • response: string (ответ LLM / сгенерированный результат)          │    │
│  │  • structured_output: map[string]any (если есть JSON/structured)     │    │
│  │  • intermediate_steps: []Step (шаги рассуждения, если доступны)      │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Outcome                                                              │    │
│  │  • status: success | failure | partial | unknown                     │    │
│  │  • outcome_source: judge | execution | user | validation | implicit  │    │
│  │  • error_type: string? (категория ошибки, если failure)              │    │
│  │  • error_details: string? (детали ошибки)                            │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Feedback Signals (накапливаются асинхронно)                          │    │
│  │  • signals: []FeedbackSignal                                         │    │
│  │    - source: validation | execution | user_explicit | user_implicit  │    │
│  │    - sentiment: positive | negative | neutral                        │    │
│  │    - weight: float64 (сила сигнала)                                  │    │
│  │    - timestamp: timestamp                                            │    │
│  │    - details: map[string]any                                         │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Processing State                                                     │    │
│  │  • distillation_status: pending | processing | completed | skipped   │    │
│  │  • extracted_patterns: []UUID (созданные из этой траектории)         │    │
│  │  • updated_patterns: []UUID (обновлённые на основе траектории)       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 4.2 Feedback Signal Sources

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        Feedback Signal Sources                               │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Priority │ Source              │ Signal                │ Weight            │
│  ─────────┼─────────────────────┼───────────────────────┼─────────────────  │
│     1     │ User Explicit       │ 👍/👎 buttons         │ 1.0               │
│     2     │ Execution Result    │ success/error         │ 0.8               │
│     3     │ Schema Validation   │ valid/invalid JSON    │ 0.6               │
│     4     │ User Implicit       │ continued/rephrased   │ 0.4               │
│                                                                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                       Signal Aggregation Formula                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  final_outcome = aggregate(signals)                                          │
│                                                                              │
│  Aggregation rules:                                                          │
│  • User explicit overrides all other signals                                 │
│  • Execution failure + valid schema = partial success                        │
│  • Multiple signals: weighted average with recency bonus                     │
│  • Conflicting signals: flag for manual review                               │
│                                                                              │
│  Confidence calculation:                                                     │
│  signal_confidence = Σ(signal.weight × signal.sentiment) / Σ(signal.weight) │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 4.3 Judge Component

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Judge Component                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Назначение: Оценка траектории когда нет явного feedback                    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Judge Modes                                                          │    │
│  │                                                                       │    │
│  │  1. Rule-Based Judge (быстрый, детерминированный)                    │    │
│  │     • Schema validation                                              │    │
│  │     • Format checking                                                │    │
│  │     • Constraint verification                                        │    │
│  │                                                                       │    │
│  │  2. LLM Judge (глубокий, для сложных случаев)                        │    │
│  │     • Semantic correctness                                           │    │
│  │     • Intent alignment                                               │    │
│  │     • Quality assessment                                             │    │
│  │                                                                       │    │
│  │  3. Hybrid Judge (default)                                           │    │
│  │     • Rule-based first (fail-fast)                                   │    │
│  │     • LLM for ambiguous cases                                        │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Output: JudgeVerdict                                                 │    │
│  │  • outcome: success | failure | partial | uncertain                  │    │
│  │  • confidence: float64                                               │    │
│  │  • reasoning: string (объяснение вердикта)                           │    │
│  │  • failure_category: string? (тип ошибки если failure)               │    │
│  │  • suggestions: []string (как улучшить)                              │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 4.4 Extraction Pipeline

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Extraction Pipeline                                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Input: Trajectory (with outcome determined)                                 │
│                                                                              │
│  Step 1: Eligibility Check                                                   │
│  • Skip if outcome = uncertain                                               │
│  • Skip if trajectory too short/trivial                                      │
│  • Skip if similar trajectory recently processed                             │
│                                                                              │
│  Step 2: Strategy Extraction (via LLM)                                       │
│                                                                              │
│  For SUCCESS trajectories:                                                   │
│  → "What strategy made this work? Abstract to reusable pattern"              │
│  → Extract: title, reasoning, content, keywords                              │
│  → Pattern type: positive                                                    │
│                                                                              │
│  For FAILURE trajectories:                                                   │
│  → "What went wrong? How to prevent this in future?"                         │
│  → Extract: anti-pattern description, warning, avoidance strategy            │
│  → Pattern type: negative                                                    │
│                                                                              │
│  Guidelines for LLM:                                                         │
│  • Remove specific values (URLs, IDs, names)                                 │
│  • Keep generalizable structure                                              │
│  • Max 3 patterns per trajectory                                             │
│  • No duplicate/overlapping patterns                                         │
│                                                                              │
│  Step 3: Embedding Generation                                                │
│  • Generate embedding for each extracted pattern                             │
│  • Use concatenation: title + description + reasoning                        │
│                                                                              │
│  Step 4: Similarity Check                                                    │
│  • Search existing patterns with threshold (e.g., 0.85)                      │
│  • If similar found → route to Merger                                        │
│  • If no similar → route to SCEC Verification or direct to Consolidator      │
│                                                                              │
│  Output: []ExtractedPattern (candidates for storage)                         │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 4.5 Bayesian Confidence Update

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                       Bayesian Confidence Update                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  On SUCCESS:                                                                 │
│    new_confidence = min(0.95, old_confidence × 1.15)                         │
│                                                                              │
│  On FAILURE:                                                                 │
│    new_confidence = max(0.05, old_confidence × 0.85)                         │
│                                                                              │
│  On PARTIAL:                                                                 │
│    new_confidence = old_confidence × 0.95                                    │
│                                                                              │
│  Bounds: [0.05, 0.95] — никогда не 0% и не 100%                              │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 4.6 Learning Engine Components

| Компонент | Input | Output | Триггер |
|-----------|-------|--------|---------|
| **FeedbackCollector** | External signals | Trajectory.signals | Async events |
| **Judge** | Trajectory | JudgeVerdict | Когда нет explicit feedback |
| **Extractor** | Trajectory + Verdict | []ExtractedPattern | После определения outcome |
| **Merger** | Existing + New pattern | Updated pattern | При similarity > threshold |
| **Distiller** | Batch of trajectories | Refined patterns | Периодически (cron) |

---

## 5. Core Layer — Scaling Engine

Scaling Engine реализует продвинутые механизмы улучшения качества через дополнительные вычисления.

### 5.1 MaTTS Overview

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              MaTTS Overview                                  │
│                    Memory-Aware Test-Time Scaling                            │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Идея: Использовать больше вычислений во время inference для повышения      │
│        качества результата И качества извлекаемых паттернов                 │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                      Двунаправленная синергия                        │    │
│  │                                                                       │    │
│  │    Memory → Scaling                    Scaling → Memory               │    │
│  │    ─────────────────                   ─────────────────              │    │
│  │    Паттерны направляют                 Разнообразные траектории       │    │
│  │    генерацию, делая её                 дают богатый материал          │    │
│  │    более качественной                  для извлечения паттернов       │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 5.2 Parallel Scaling (Best-of-N)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                          Parallel Scaling Pipeline                           │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Input: Query + Retrieved Patterns                                           │
│                                                                              │
│  Step 1: Parallel Generation                                                 │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐       ┌──────────┐                │
│  │ LLM Call │  │ LLM Call │  │ LLM Call │  ...  │ LLM Call │                │
│  │    #1    │  │    #2    │  │    #3    │       │    #N    │                │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘       └────┬─────┘                │
│       │             │             │                  │                      │
│       ▼             ▼             ▼                  ▼                      │
│  Response_1    Response_2    Response_3    ...  Response_N                  │
│                                                                              │
│  Variation strategies:                                                       │
│  • Temperature variation (0.3, 0.5, 0.7, 0.9)                                │
│  • Different pattern subsets injected                                        │
│  • Prompt variations (rephrased instructions)                                │
│                                                                              │
│  Step 2: Validation Filter                                                   │
│  • Schema validation → pass/fail                                             │
│  • Format check → pass/fail                                                  │
│  • Constraint check → pass/fail                                              │
│  Output: []ValidResponse (m ≤ N)                                             │
│                                                                              │
│  Step 3: Best-of-N Selection                                                 │
│                                                                              │
│  Selection methods (configurable):                                           │
│  A) LLM-as-Judge: Present all valid responses, rank by quality               │
│  B) Majority Voting: Cluster similar responses, select from largest          │
│  C) Reward Model: Score each response, select highest                        │
│  D) Hybrid: Majority voting + LLM-as-Judge for final selection               │
│                                                                              │
│  Output: BestResponse + AllResponses (for Self-Contrast learning)            │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 5.3 Sequential Scaling (Self-Refinement)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         Sequential Scaling Pipeline                          │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Input: Query + Initial Response                                             │
│                                                                              │
│  Refinement Loop:                                                            │
│                                                                              │
│  Iteration 1:                                                                │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐                   │
│  │   Initial    │───▶│   Critique   │───▶│   Refine     │                   │
│  │   Response   │    │   (LLM)      │    │   (LLM)      │                   │
│  └──────────────┘    └──────────────┘    └──────┬───────┘                   │
│                                                  │                           │
│                                                  ▼                           │
│  Iteration 2:                              Refined_v1                        │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐                   │
│  │  Refined_v1  │───▶│   Critique   │───▶│   Refine     │                   │
│  └──────────────┘    └──────────────┘    └──────┬───────┘                   │
│                                                  │                           │
│                                                  ▼                           │
│                                            Refined_v2                        │
│  ...                                                                         │
│                                                                              │
│  Stop conditions:                                                            │
│  • Max iterations reached (default: 3)                                       │
│  • Critique returns "no improvements needed"                                 │
│  • Confidence threshold met                                                  │
│  • Response unchanged from previous iteration                                │
│                                                                              │
│  Output:                                                                     │
│  • FinalResponse (best version)                                              │
│  • RefinementChain (все версии + critiques для обучения)                     │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 5.4 Self-Contrast Learning

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Self-Contrast Learning                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Идея: Сравнить успешные и неудачные попытки для ОДНОЙ задачи,              │
│        чтобы выявить ключевые различия и извлечь более точные паттерны      │
│                                                                              │
│  Input: Multiple trajectories for same query                                 │
│                                                                              │
│  Query: "Заблокируй звонки в WhatsApp"                                       │
│                                                                              │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐                           │
│  │ Response_1  │  │ Response_2  │  │ Response_3  │                           │
│  │ ✅ SUCCESS  │  │ ❌ FAILURE  │  │ ✅ SUCCESS  │                           │
│  │ SUB_PROTOCOL│  │ APPLICATION │  │ SUB_PROTOCOL│                           │
│  └─────────────┘  └─────────────┘  └─────────────┘                           │
│                                                                              │
│  Step 1: Cluster by Outcome                                                  │
│  Success cluster: [Response_1, Response_3]                                   │
│  Failure cluster: [Response_2]                                               │
│                                                                              │
│  Step 2: Contrastive Analysis (via LLM)                                      │
│  "Compare these responses. What patterns appear in successful ones?          │
│   What mistakes in failed ones caused failure?                               │
│   What is the KEY DIFFERENCE that determined success vs failure?"            │
│                                                                              │
│  Step 3: High-Confidence Pattern Extraction                                  │
│  Паттерны из Self-Contrast получают:                                         │
│  • initial_confidence: 0.75 (выше чем single-trajectory extraction)          │
│  • source_type: "contrast"                                                   │
│  • evidence_count: количество подтверждающих траекторий                      │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 5.5 SCEC Verification

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    SCEC: Self-Contained Execution Context                    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Идея: Перед записью паттерна в память — доказать его полезность            │
│        через воспроизводимый A/B эксперимент                                │
│                                                                              │
│  SCEC Container Structure:                                                   │
│  {                                                                           │
│    "id": "uuid",                                                             │
│    "query": "original query",                                                │
│    "context": { ... },                                                       │
│    "expected_outcome": "success criteria",                                   │
│    "cached_responses": {                                                     │
│      "llm_calls": [...],                                                     │
│      "tool_calls": [...],                                                    │
│      "external_data": [...]                                                  │
│    },                                                                        │
│    "random_seed": 12345,                                                     │
│    "config_hash": "abc123"                                                   │
│  }                                                                           │
│                                                                              │
│  A/B Verification Pipeline:                                                  │
│                                                                              │
│  Step 1: Create SCEC from candidate pattern's source trajectory              │
│                                                                              │
│  Step 2: Run Control (A) — without candidate pattern                         │
│  • Replay query using SCEC                                                   │
│  • Inject only existing patterns (exclude candidate)                         │
│  • Measure: success, latency, token_count                                    │
│                                                                              │
│  Step 3: Run Treatment (B) — with candidate pattern                          │
│  • Replay same query using same SCEC                                         │
│  • Inject existing patterns + candidate pattern                              │
│  • Measure: success, latency, token_count                                    │
│                                                                              │
│  Step 4: Compare Results                                                     │
│  Δ_success  = B.success_rate - A.success_rate                                │
│  Δ_latency  = A.latency - B.latency (positive = improvement)                 │
│  Δ_tokens   = A.tokens - B.tokens (positive = improvement)                   │
│                                                                              │
│  Admission criteria (configurable):                                          │
│  • Δ_success > 0 OR                                                          │
│  • (Δ_success >= 0 AND Δ_latency > 0) OR                                     │
│  • (Δ_success >= 0 AND Δ_tokens > threshold)                                 │
│                                                                              │
│  Result: ADMIT (store pattern) or REJECT (discard pattern)                   │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 5.6 Scaling Configuration

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        Scaling Engine Configuration                          │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ScalingConfig {                                                             │
│                                                                              │
│    matts_enabled: bool                                                       │
│    matts_mode: "parallel" | "sequential" | "hybrid" | "disabled"            │
│                                                                              │
│    parallel: {                                                               │
│      num_candidates: int          // N in Best-of-N (default: 5)            │
│      temperature_range: [float]   // [0.3, 0.5, 0.7, 0.9]                   │
│      selection_method: "llm_judge" | "majority" | "reward" | "hybrid"       │
│      max_parallel_calls: int      // concurrency limit                      │
│    }                                                                         │
│                                                                              │
│    sequential: {                                                             │
│      max_iterations: int          // default: 3                             │
│      stop_on_no_improvement: bool // default: true                          │
│      critique_model: string       // can differ from main model             │
│    }                                                                         │
│                                                                              │
│    self_contrast: {                                                          │
│      enabled: bool                                                           │
│      min_trajectories: int        // minimum to trigger (default: 3)        │
│      contrast_confidence_boost: float // default: 0.15                      │
│    }                                                                         │
│                                                                              │
│    scec: {                                                                   │
│      enabled: bool                                                           │
│      min_improvement_threshold: float                                        │
│      require_multiple_scec: int                                              │
│      cache_ttl: duration                                                     │
│    }                                                                         │
│                                                                              │
│  }                                                                           │
│                                                                              │
│  Presets:                                                                    │
│  ─────────────────────────────────────────────────────────────────────────  │
│  "fast"     : MaTTS disabled, SCEC disabled     — минимум latency           │
│  "balanced" : Parallel N=3, SCEC enabled        — хороший баланс            │
│  "quality"  : Parallel N=5 + Sequential, SCEC   — максимум качества         │
│  "learning" : All enabled, Self-Contrast on     — максимум обучения         │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 5.7 Scaling Engine Components

| Компонент | Назначение | Когда использовать |
|-----------|------------|-------------------|
| **ParallelScaler** | Генерация N вариантов и выбор лучшего | Критичные запросы, низкая уверенность |
| **SequentialRefiner** | Итеративное улучшение ответа | Сложные задачи, есть время |
| **SelfContraster** | Сравнение успехов/неудач | После накопления траекторий |
| **SCECVerifier** | A/B тест перед записью | Защита от мусорных паттернов |
| **SCECStore** | Хранение контекстов | Отложенная верификация |

---

## 6. Core Layer — Provider Layer

Provider Layer обеспечивает абстракцию над внешними сервисами.

### 6.1 Provider Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Provider Layer Architecture                        │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                         Provider Manager                             │    │
│  │                                                                       │    │
│  │  • Registry of available providers                                   │    │
│  │  • Health checking & failover                                        │    │
│  │  • Load balancing (round-robin, least-latency)                       │    │
│  │  • Rate limiting & quota management                                  │    │
│  │  • Cost tracking                                                     │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│           ┌──────────────────────┴──────────────────────┐                   │
│           │                                              │                   │
│           ▼                                              ▼                   │
│  ┌─────────────────────────────┐      ┌─────────────────────────────────┐   │
│  │   EmbeddingProvider         │      │      LLMProvider                │   │
│  │   Interface                 │      │      Interface                  │   │
│  ├─────────────────────────────┤      ├─────────────────────────────────┤   │
│  │                             │      │                                 │   │
│  │  Embed(text) → []float32    │      │  Complete(prompt) → string      │   │
│  │  EmbedBatch([]text)         │      │  CompleteChat(messages)         │   │
│  │    → [][]float32            │      │  CompleteWithSchema(prompt,     │   │
│  │  Dimensions() → int         │      │    schema) → structured         │   │
│  │  ModelName() → string       │      │  Stream(prompt) → chan chunk    │   │
│  │                             │      │  ModelName() → string           │   │
│  └──────────────┬──────────────┘      └───────────────┬─────────────────┘   │
│                 │                                      │                     │
│     ┌───────────┼───────────┬────────────┐ ┌──────────┼──────────┬───────┐  │
│     │           │           │            │ │          │          │       │  │
│     ▼           ▼           ▼            ▼ ▼          ▼          ▼       ▼  │
│  ┌──────┐  ┌────────┐  ┌────────┐  ┌──────┐ ┌──────┐ ┌──────┐ ┌──────┐     │
│  │OpenAI│  │ Ollama │  │  vLLM  │  │Vertex│ │OpenAI│ │Claude│ │Ollama│ ... │
│  │Embed │  │ Embed  │  │  Embed │  │ AI   │ │ GPT  │ │      │ │      │     │
│  └──────┘  └────────┘  └────────┘  └──────┘ └──────┘ └──────┘ └──────┘     │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 6.2 EmbeddingProvider Implementations

| Provider | Models | Dimensions | Notes |
|----------|--------|------------|-------|
| **OpenAI** | text-embedding-3-small, text-embedding-3-large | 1536, 3072 | Best quality |
| **Ollama** | nomic-embed-text, all-minilm, mxbai-embed-large | 768, 384, 1024 | Local, free |
| **vLLM** | Any HuggingFace model | Variable | Self-hosted |
| **Vertex AI** | textembedding-gecko, text-embedding-004 | 768 | Google Cloud |

### 6.3 LLMProvider Implementations

| Provider | Models | Features |
|----------|--------|----------|
| **OpenAI** | gpt-4o, gpt-4o-mini, o1, o1-mini | Streaming ✓, Structured ✓ |
| **Anthropic** | claude-3-5-sonnet, claude-3-opus | Streaming ✓, Structured ✓ |
| **Ollama** | llama3.1, mistral, qwen2.5, deepseek | Streaming ✓, Structured ✓ |
| **vLLM** | Any compatible model | Streaming ✓, Structured ✓ |
| **OpenAI-Compatible** | Together.ai, Groq, Fireworks | Variable |

### 6.4 Provider Configuration

```yaml
providers:
  embedding:
    primary: "openai"
    fallback: ["ollama", "vertex"]
    strategy: "failover"

  llm:
    judge:
      primary: "openai/gpt-4o-mini"
      fallback: ["ollama/llama3.1"]
    
    extractor:
      primary: "anthropic/claude-3-5-sonnet"
      fallback: ["openai/gpt-4o"]
    
    distiller:
      primary: "openai/gpt-4o"
      fallback: ["vllm/qwen2.5-72b"]

  rate_limits:
    openai:
      requests_per_minute: 500
      tokens_per_minute: 150000
    anthropic:
      requests_per_minute: 100
```

---

## 7. Core Layer — Transport Layer

Transport Layer предоставляет три способа интеграции.

### 7.1 Transport Overview

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         Transport Layer Overview                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│          ┌───────────────┐        ┌─────────────────┐        ┌────────────┐ │
│          │  Go SDK       │        │   gRPC Server   │        │ MCP Server │ │
│          │  (Embedded)   │        │                 │        │            │ │
│          ├───────────────┤        ├─────────────────┤        ├────────────┤ │
│          │               │        │                 │        │            │ │
│          │ Direct func   │        │ • gRPC API      │        │ • tools/*  │ │
│          │ calls in Go   │        │ • REST Gateway  │        │ • resources│ │
│          │               │        │ • WebSocket     │        │ • prompts  │ │
│          │ Zero network  │        │                 │        │            │ │
│          │ overhead      │        │ Language-       │        │ Claude,    │ │
│          │               │        │ agnostic        │        │ Cursor     │ │
│          └───────┬───────┘        └────────┬────────┘        └─────┬──────┘ │
│                  │                         │                       │        │
│                  └─────────────────────────┴───────────────────────┘        │
│                                    │                                        │
│                                    ▼                                        │
│                          ┌─────────────────┐                                │
│                          │   Core Engine   │                                │
│                          └─────────────────┘                                │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 7.2 Go SDK Interface

```go
type ReasoningBank interface {
    // Memory Operations
    Retrieve(ctx, query RetrieveQuery) ([]Pattern, error)
    Store(ctx, pattern Pattern) (PatternID, error)
    Update(ctx, id PatternID, updates PatternUpdate) error
    Delete(ctx, id PatternID) error
    Get(ctx, id PatternID) (Pattern, error)
    List(ctx, filter ListFilter) ([]Pattern, Cursor, error)

    // Learning Operations
    RecordTrajectory(ctx, trajectory Trajectory) (TrajectoryID, error)
    AddFeedback(ctx, trajID TrajectoryID, signal FeedbackSignal) error
    Extract(ctx, trajID TrajectoryID) ([]Pattern, error)
    Judge(ctx, trajectory Trajectory) (JudgeVerdict, error)

    // Scaling Operations
    ScaleParallel(ctx, query string, opts ParallelOpts) (BestResponse, []Trajectory, error)
    ScaleSequential(ctx, query string, initial string, opts SeqOpts) (RefinedResponse, RefinementChain, error)
    SelfContrast(ctx, trajectories []Trajectory) ([]Pattern, ContrastReport, error)
    VerifySCEC(ctx, pattern Pattern, scec SCEC) (SCECVerdict, error)

    // Pattern Links
    CreateLink(ctx, link PatternLink) (LinkID, error)
    GetLinks(ctx, patternID PatternID, linkType *LinkType) ([]PatternLink, error)
    DeleteLink(ctx, linkID LinkID) error

    // Admin
    Health(ctx) (HealthStatus, error)
    Stats(ctx) (BankStats, error)
    Export(ctx, filter ExportFilter) (io.Reader, error)
    Import(ctx, reader io.Reader, opts ImportOpts) (ImportResult, error)
    Close() error
}
```

### 7.3 REST API Endpoints

```
POST   /v1/patterns/retrieve     → Retrieve patterns
POST   /v1/patterns              → Store pattern
PUT    /v1/patterns/{id}         → Update pattern
DELETE /v1/patterns/{id}         → Delete pattern
GET    /v1/patterns/{id}         → Get pattern
GET    /v1/patterns              → List patterns

POST   /v1/trajectories          → Record trajectory
POST   /v1/trajectories/{id}/feedback → Add feedback
POST   /v1/trajectories/{id}/extract  → Extract patterns
POST   /v1/judge                 → Judge trajectory

POST   /v1/scale/parallel        → Parallel scaling
POST   /v1/scale/sequential      → Sequential scaling
POST   /v1/contrast              → Self-contrast
POST   /v1/verify                → SCEC verification

POST   /v1/links                 → Create link
GET    /v1/patterns/{id}/links   → Get links
DELETE /v1/links/{id}            → Delete link

GET    /v1/health                → Health check
GET    /v1/stats                 → Statistics
GET    /v1/export                → Export patterns
POST   /v1/import                → Import patterns
```

### 7.4 MCP Server Tools

```
reasoning_bank_retrieve
  description: "Retrieve relevant patterns for a query"
  parameters: query, domain, top_k, include_negative

reasoning_bank_store
  description: "Store a new pattern in the bank"
  parameters: title, description, reasoning, content, pattern_type, domain, keywords

reasoning_bank_feedback
  description: "Record feedback for a trajectory"
  parameters: trajectory_id, sentiment, source, details

reasoning_bank_judge
  description: "Judge if a response is correct for a query"
  parameters: query, response, domain_rules

reasoning_bank_extract
  description: "Extract patterns from a trajectory"
  parameters: query, response, outcome, domain

reasoning_bank_stats
  description: "Get statistics about the reasoning bank"
```

---

## 8. Application Layer — IntentParser Adapter

IntentParser Adapter — доменная надстройка для DPI Network Analytics.

### 8.1 Domain Registry

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Domain Registry                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  policy                                                                      │
│  ────────                                                                    │
│  description: "Firewall/traffic policy rules"                                │
│  intent_types: policy_create, policy_update, policy_delete, policy_list      │
│  key_fields: APPLICATION, SUB_PROTOCOL, SRC_IP, DST_IP, action               │
│                                                                              │
│  clickhouse                                                                  │
│  ───────────                                                                 │
│  description: "Analytics queries to ClickHouse"                              │
│  intent_types: analytics_query, top_n_query, aggregation_query               │
│  key_fields: metrics, dimensions, filters, time_range, group_by              │
│                                                                              │
│  prometheus                                                                  │
│  ───────────                                                                 │
│  description: "Monitoring metrics queries"                                   │
│  intent_types: metric_query, alert_check                                     │
│  key_fields: metric_name, labels, range, step                                │
│                                                                              │
│  meta                                                                        │
│  ─────                                                                       │
│  description: "Cross-domain parsing strategies"                              │
│  intent_types: clarification, multi_step, follow_up                          │
│  key_fields: dependencies, disambiguation, context_refs                      │
│                                                                              │
│  combined                                                                    │
│  ─────────                                                                   │
│  description: "Multi-domain requests"                                        │
│  intent_types: combined_query                                                │
│  key_fields: sub_queries, execution_order, dependencies                      │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 8.2 Pattern Formatter

Преобразует Core Patterns в секцию промпта:

```markdown
## LEARNED STRATEGIES

The following strategies are based on past experience.
Apply them when relevant to the current request.

### ✓ APPLICATION vs SUB_PROTOCOL для звонков

**When:** User asks to block "calls" for an app
**Strategy:** Calls are a feature inside an app. Use SUB_PROTOCOL 
for precise blocking while keeping other features accessible.

**Action:** Use `SUB_PROTOCOL` with `EQ` → `{APP_NAME} Call`

**Avoid:** Don't use APPLICATION — it blocks the entire app

**Example:**
Input: "заблокируй звонки в WhatsApp"
Output: `{"field": "SUB_PROTOCOL", "op": "EQ", "value": "WhatsApp Call"}`

---

### ⚙ Дефолтный limit для top-N запросов

**When:** User asks for "top apps" without specifying count
**Strategy:** Default to 10 items when count not specified

---
```

### 8.3 Feedback Binder

Маршрутизация сигналов из внешних источников:

| Source | Event | Signal | Weight |
|--------|-------|--------|--------|
| **UI Buttons** | 👍/👎 click | FeedbackUserExplicit | 1.0 |
| **Schema Validation** | valid/invalid JSON | FeedbackValidation | 0.6 |
| **Execution Result** | success/error | FeedbackExecution | 0.8 |
| **Implicit Behavior** | continued/rephrased | FeedbackUserImplicit | 0.4 |

### 8.4 Seed Patterns Example

```yaml
# config/seeds/policy.yaml

- pattern_type: positive
  domain: policy
  intent_types: [policy_create, policy_update]
  title: "APPLICATION vs SUB_PROTOCOL для звонков"
  trigger_condition:
    description: "Блокировка звонков конкретного приложения"
    keywords: [звонки, calls, voip, голосовые]
    context_hints: [block, заблокировать, запретить]
  reasoning: |
    Звонки — функция внутри приложения. SUB_PROTOCOL
    позволяет заблокировать только звонки, сохранив
    доступ к сообщениям и другим функциям.
  action_template:
    field: SUB_PROTOCOL
    operation: EQ
    value_pattern: "{APP_NAME} Call"
  anti_pattern:
    description: "Не используй APPLICATION для блокировки звонков"
    wrong_example:
      input: "заблокируй звонки в WhatsApp"
      wrong_output: {"field": "APPLICATION", "value": "WhatsApp"}
    why_wrong: "Заблокирует ВСЁ приложение, включая сообщения"
  examples:
    - input: "заблокируй звонки в WhatsApp"
      correct_output:
        field: SUB_PROTOCOL
        op: EQ
        value: "WhatsApp Call"
  confidence: 0.9
  source_type: seed
```

### 8.5 Integration Flow

```
User: "Заблокируй звонки в телеграме для подсети 192.168.1.0/24"

STEP 1: Orchestrator receives request

STEP 2: Adapter retrieves patterns
  → [positive] APPLICATION vs SUB_PROTOCOL для звонков (0.91)
  → [positive] Структура AND для разных атрибутов (0.84)
  → [default] Дефолтные значения для нового правила (0.79)

STEP 3: Format patterns for prompt
  → "## LEARNED STRATEGIES\n\n### ✓ APPLICATION vs ..."

STEP 4: Build final prompt and call LLM
  → Parsed JSON: { "domain": "policy", "data_queries": [...] }

STEP 5: Record trajectory

STEP 6: Validate schema → Add feedback (valid)

STEP 7: Execute → Add feedback (success)

STEP 8: User clicks 👍 → Add feedback (positive)

STEP 9: Learning Pipeline (async)
  → Aggregates feedback → Determines outcome: SUCCESS
  → Updates confidence of used patterns (0.91 → 0.93)
  → Optionally extracts new patterns if trajectory is novel
```

---

## 9. Этапы реализации

### 9.1 Overview

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                          Implementation Roadmap                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│   PHASE 1              PHASE 2                PHASE 3                        │
│   Foundation           Learning Loop          Advanced Scaling               │
│   (3-4 недели)         (3-4 недели)           (4-5 недель)                   │
│                                                                              │
│   ┌─────────┐          ┌─────────┐            ┌─────────┐                    │
│   │ Storage │          │ Feedback│            │  MaTTS  │                    │
│   │ + CRUD  │    →     │ + Judge │      →     │ + SCEC  │                    │
│   │+Retrieve│          │+Extract │            │+Contrast│                    │
│   └─────────┘          └─────────┘            └─────────┘                    │
│                                                                              │
│   Результат:           Результат:             Результат:                     │
│   Работающий           Самообучающаяся        Максимальное                   │
│   retrieval            система                качество                       │
│                                                                              │
│  Total: 10-13 weeks                                                          │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 9.2 PHASE 1: Foundation (3-4 недели)

**Цель:** Работающий retrieval с seed-паттернами

**Scope:**
- ✓ Pattern schema (full structure)
- ✓ Qdrant storage integration
- ✓ CRUD operations
- ✓ Retriever (embedding search + basic ranking)
- ✓ EmbeddingProvider (OpenAI, Ollama)
- ✓ Go SDK, gRPC server, REST gateway
- ✓ IntentParser Adapter (retrieve + format)
- ✓ Seed Loader

**Deliverables:**
- Go module: `github.com/yourorg/reasoningbank`
- Docker image: `reasoningbank:phase1`
- 50+ seed patterns
- API documentation

**Success Criteria:**
- Retrieval latency < 50ms (p95)
- Integration with Orchestrator works
- Unit test coverage > 70%

### 9.3 PHASE 2: Learning Loop (3-4 недели)

**Цель:** Самообучающаяся система

**Scope:**
- ✓ Trajectory schema and storage
- ✓ FeedbackSignal aggregation
- ✓ Judge (Rule-based + LLM hybrid)
- ✓ Extractor
- ✓ Merger (Bayesian confidence)
- ✓ Pattern Links
- ✓ LLMProvider (OpenAI, Anthropic, Ollama)
- ✓ Provider Manager (failover, rate limiting)
- ✓ MCP Server
- ✓ Feedback Binder (all 4 sources)

**Deliverables:**
- Learning pipeline
- UI integration (👍/👎 buttons)
- Background workers
- Monitoring (Prometheus + Grafana)

**Success Criteria:**
- New patterns extracted automatically
- Pattern confidence updates on feedback
- MCP server works with Claude Desktop
- Measurable improvement over 1 week

### 9.4 PHASE 3: Advanced Scaling (4-5 недель)

**Цель:** Максимальное качество и надёжность

**Scope:**
- ✓ MaTTS Parallel Scaling (Best-of-N)
- ✓ MaTTS Sequential Scaling (Self-Refinement)
- ✓ Self-Contrast
- ✓ SCEC Verification
- ✓ Cross-domain transfer
- ✓ vLLM provider
- ✓ Cost optimization
- ✓ Admin API

**Deliverables:**
- Complete Go module (production-ready)
- CLI tool (`rb-cli`)
- Admin dashboard
- Helm chart for Kubernetes

**Success Criteria:**
- Quality modes show measurable improvement
- SCEC prevents bad patterns (< 5% false positives)
- System handles 100+ patterns
- Target KPI: ≥ 95% accuracy on first attempt

### 9.5 Feature Matrix by Phase

| Feature | Phase 1 | Phase 2 | Phase 3 |
|---------|---------|---------|---------|
| Memory Engine | ✓ Full | + Links | + Cross-domain |
| Learning Engine | ✗ | ✓ Judge, Extractor, Merger | + Self-Contrast |
| Scaling Engine | ✗ | ✗ | ✓ MaTTS, SCEC |
| Providers | Embedding only | + LLM, Failover | + vLLM, Cost opt |
| Transport | SDK, gRPC/REST | + MCP, WebSocket | + Streaming, Admin |
| Adapter | Retrieve, Format, Seeds | + Feedback, Trajectory | + Scaling, Quality modes |

---

## 10. Приложения

### 10.1 Ссылки

- **ReasoningBank Paper:** arXiv:2509.25140
- **Qdrant Documentation:** https://qdrant.tech/documentation/
- **MCP Specification:** https://modelcontextprotocol.io/

### 10.2 Конфигурация (пример)

```yaml
# config/reasoningbank.yaml

storage:
  qdrant:
    address: "localhost:6334"
    collection: "reasoning_bank"
    vector_size: 1536

providers:
  embedding:
    primary: openai
    config:
      api_key: ${OPENAI_API_KEY}
      model: text-embedding-3-small

  llm:
    judge:
      provider: openai
      model: gpt-4o-mini
    extractor:
      provider: anthropic
      model: claude-3-5-sonnet

transport:
  grpc:
    enabled: true
    address: ":50051"
  rest:
    enabled: true
    address: ":8080"
  mcp:
    enabled: true
    transport: stdio

scaling:
  matts_enabled: true
  matts_mode: balanced
  parallel:
    num_candidates: 3
  scec:
    enabled: true

retrieval:
  default_top_k: 5
  weights:
    similarity: 0.4
    confidence: 0.3
    recency: 0.1
    success_rate: 0.2

learning:
  extraction:
    min_trajectory_length: 50
    similarity_threshold: 0.85
  decay:
    enabled: true
    interval: 24h
    factor: 0.99
```

### 10.3 Структура проекта

```
reasoningbank/
├── cmd/
│   ├── server/          # Standalone server
│   └── rb-cli/          # CLI tool
├── pkg/
│   ├── core/            # Core interfaces and types
│   ├── storage/         # Qdrant implementation
│   ├── providers/
│   │   ├── embedding/   # Embedding providers
│   │   └── llm/         # LLM providers
│   ├── retriever/       # Retrieval logic
│   ├── learning/        # Judge, Extractor, Merger
│   ├── scaling/         # MaTTS, SCEC, Self-Contrast
│   ├── links/           # Pattern Links
│   ├── transport/
│   │   ├── grpc/        # gRPC server
│   │   ├── rest/        # REST gateway
│   │   └── mcp/         # MCP server
│   └── adapters/
│       └── intentparser/ # IntentParser adapter
├── config/
│   ├── seeds/           # Seed pattern files
│   └── reasoningbank.yaml
├── api/
│   └── proto/           # Protobuf definitions
├── deployments/
│   ├── docker/
│   └── helm/
└── .internal/
    └── docs/
```

---

## Changelog

| Версия | Дата | Изменения |
|--------|------|-----------|
| 1.0 | 2025-01-08 | Начальная версия концепции |

---

*Документ создан на основе исследования ReasoningBank (arXiv:2509.25140) и адаптирован для DPI Network Analytics Assistant.*
