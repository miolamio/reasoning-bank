## Секция 1: Executive Summary и High-Level Architecture

**ReasoningBank** — универсальный Go-компонент для накопления и применения стратегий рассуждения LLM-агентов без переобучения модели.

### Ключевые возможности

| Возможность | Описание |
|-------------|----------|
| **Self-Evolution** | Автоматическое обучение на успехах и ошибках |
| **Pattern Links** | Причинно-следственные связи между стратегиями |
| **MaTTS** | Test-Time Scaling с параллельной/последовательной генерацией |
| **SCEC Verification** | A/B тестирование перед записью в память |
| **Multi-Provider** | Поддержка OpenAI, Anthropic, Ollama, vLLM |
| **Triple Interface** | Embedded lib + gRPC/REST + MCP Server |

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           ReasoningBank Go Module                           │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐ │
│  │   Core      │  │  Providers  │  │  Transport  │  │     Extensions      │ │
│  │   Engine    │  │   Layer     │  │   Layer     │  │                     │ │
│  ├─────────────┤  ├─────────────┤  ├─────────────┤  ├─────────────────────┤ │
│  │ • Retriever │  │ • Embedding │  │ • gRPC API  │  │ • MaTTS Engine      │ │
│  │ • Extractor │  │   - OpenAI  │  │ • REST API  │  │ • SCEC Verifier     │ │
│  │ • Consolid. │  │   - Ollama  │  │ • MCP Server│  │ • Self-Contrast     │ │
│  │ • Judge     │  │   - vLLM    │  │             │  │ • Pattern Links     │ │
│  │ • Ranker    │  │ • LLM       │  │             │  │ • Cross-Domain      │ │
│  │             │  │   - OpenAI  │  │             │  │   Transfer          │ │
│  │             │  │   - Claude  │  │             │  │                     │ │
│  │             │  │   - Ollama  │  │             │  │                     │ │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘  └──────────┬──────────┘ │
│         │                │                │                    │            │
│         └────────────────┴────────────────┴────────────────────┘            │
│                                    │                                        │
│                          ┌─────────┴─────────┐                              │
│                          │   Storage Layer   │                              │
│                          │      (Qdrant)     │                              │
│                          └───────────────────┘                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Секция 2: Двухслойная архитектура

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    APPLICATION LAYER (Domain-Specific)                      │
│  ┌───────────────────────────────────────────────────────────────────────┐  │
│  │                 IntentParser Adapter (твой use-case)                  │  │
│  │  • Policy domain patterns    • Feedback from execution results        │  │
│  │  • ClickHouse patterns       • Integration with Orchestrator Agent    │  │
│  │  • Prometheus patterns       • UI feedback buttons binding            │  │
│  └───────────────────────────────────────────────────────────────────────┘  │
│                                                                             │
│  ┌───────────────────────────────────────────────────────────────────────┐  │
│  │                   Other Adapters (future use-cases)                   │  │
│  │  • Coding Agent Adapter      • Web Agent Adapter                      │  │
│  │  • RAG Agent Adapter         • Custom Domain Adapter                  │  │
│  └───────────────────────────────────────────────────────────────────────┘  │
├─────────────────────────────────────────────────────────────────────────────┤
│                      CORE LAYER (Universal ReasoningBank)                   │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐ │
│  │   Memory    │  │  Learning   │  │  Scaling    │  │     Transport       │ │
│  │   Engine    │  │   Engine    │  │   Engine    │  │                     │ │
│  ├─────────────┤  ├─────────────┤  ├─────────────┤  ├─────────────────────┤ │
│  │ Retriever   │  │ Extractor   │  │ MaTTS       │  │ gRPC Server         │ │
│  │ Consolidator│  │ Judge       │  │ SCEC        │  │ REST Server         │ │
│  │ PatternLinks│  │ Distiller   │  │ SelfContrast│  │ MCP Server          │ │
│  │ Ranker      │  │ Merger      │  │ Parallel    │  │ Go SDK (embedded)   │ │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────────────┘ │
│                                                                             │
│  ┌─────────────────────────────────┐  ┌─────────────────────────────────┐   │
│  │         Provider Layer          │  │         Storage Layer           │   │
│  │  • EmbeddingProvider interface  │  │  • Qdrant (primary)             │   │
│  │  • LLMProvider interface        │  │  • Configurable collections     │   │
│  │  • OpenAI, Anthropic, Ollama... │  │  • Backup/restore               │   │
│  └─────────────────────────────────┘  └─────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Принцип разделения

| Слой | Ответственность | Примеры |
|------|-----------------|---------|
| **Core** | Универсальная логика работы с памятью | Retrieval, Extraction, Consolidation, MaTTS, SCEC |
| **Application** | Доменная специфика и интеграция | Схемы паттернов, feedback bindings, seed patterns |

Core ничего не знает о policy/clickhouse/prometheus — он работает с абстрактными Pattern и Trajectory.

## Секция 3: Core Layer — Memory Engine

Memory Engine отвечает за хранение, поиск и организацию паттернов.

### 3.1 Универсальная структура Pattern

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

### 3.2 Pattern Links (причинно-следственные связи)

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

### 3.3 Компоненты Memory Engine

| Компонент | Ответственность |
|-----------|-----------------|
| **Retriever** | Поиск релевантных паттернов по запросу |
| **Ranker** | Ранжирование найденных паттернов (similarity × confidence × recency) |
| **Consolidator** | Добавление, обновление, merge, удаление паттернов |
| **LinkManager** | CRUD операции над связями между паттернами |
| **DecayManager** | Снижение confidence неиспользуемых паттернов |

### 3.4 Retriever — алгоритм поиска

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

---

## Секция 4: Core Layer — Learning Engine

Learning Engine отвечает за извлечение новых паттернов из опыта, оценку результатов и улучшение существующих паттернов.

### 4.1 Trajectory — единица опыта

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

### 4.2 Feedback Signal Pipeline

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

### 4.3 Judge — автоматическая оценка

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Judge Component                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Назначение: Оценка траектории когда нет явного feedback                    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Input                                                                │    │
│  │  • trajectory: Trajectory                                            │    │
│  │  • domain_context: DomainContext (схемы, правила домена)             │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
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
├─────────────────────────────────────────────────────────────────────────────┤
│                          LLM Judge Prompt Template                           │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Role: Expert evaluator for {domain} task completion                         │
│                                                                              │
│  Context:                                                                    │
│  - Original query: {query}                                                   │
│  - Generated response: {response}                                            │
│  - Domain rules: {domain_rules}                                              │
│                                                                              │
│  Task: Evaluate whether the response correctly fulfills the query.           │
│                                                                              │
│  Output format:                                                              │
│  {                                                                           │
│    "outcome": "success|failure|partial",                                     │
│    "confidence": 0.0-1.0,                                                    │
│    "reasoning": "explanation",                                               │
│    "failure_category": "category if failed",                                 │
│    "suggestions": ["improvement suggestions"]                                │
│  }                                                                           │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 4.4 Extractor — извлечение паттернов

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Extraction Pipeline                                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Input: Trajectory (with outcome determined)                                 │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 1: Eligibility Check                                            │    │
│  │  • Skip if outcome = uncertain                                       │    │
│  │  • Skip if trajectory too short/trivial                              │    │
│  │  • Skip if similar trajectory recently processed                     │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 2: Strategy Extraction (via LLM)                                │    │
│  │                                                                       │    │
│  │  For SUCCESS trajectories:                                           │    │
│  │  → "What strategy made this work? Abstract to reusable pattern"      │    │
│  │  → Extract: title, reasoning, content, keywords                      │    │
│  │  → Pattern type: positive                                            │    │
│  │                                                                       │    │
│  │  For FAILURE trajectories:                                           │    │
│  │  → "What went wrong? How to prevent this in future?"                 │    │
│  │  → Extract: anti-pattern description, warning, avoidance strategy    │    │
│  │  → Pattern type: negative                                            │    │
│  │                                                                       │    │
│  │  Guidelines for LLM:                                                 │    │
│  │  • Remove specific values (URLs, IDs, names)                         │    │
│  │  • Keep generalizable structure                                      │    │
│  │  • Max 3 patterns per trajectory                                     │    │
│  │  • No duplicate/overlapping patterns                                 │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 3: Embedding Generation                                         │    │
│  │  • Generate embedding for each extracted pattern                     │    │
│  │  • Use concatenation: title + description + reasoning                │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 4: Similarity Check                                             │    │
│  │  • Search existing patterns with threshold (e.g., 0.85)              │    │
│  │  • If similar found → route to Merger                                │    │
│  │  • If no similar → route to SCEC Verification (Stage 3)              │    │
│  │                    or direct to Consolidator (Stage 1-2)             │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  Output: []ExtractedPattern (candidates for storage)                        │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 4.5 Merger — объединение похожих паттернов

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Merge Strategy                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Input: existing_pattern + new_extracted_pattern (similarity > threshold)   │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Merge Rules                                                          │    │
│  │                                                                       │    │
│  │  Metrics update:                                                     │    │
│  │  • success_count += new.is_success ? 1 : 0                           │    │
│  │  • failure_count += new.is_failure ? 1 : 0                           │    │
│  │  • confidence = bayesian_update(old_conf, new_outcome)               │    │
│  │  • usage_count += 1                                                  │    │
│  │  • last_used_at = now()                                              │    │
│  │                                                                       │    │
│  │  Content update (optional, via LLM):                                 │    │
│  │  • If new example significantly different → add to examples          │    │
│  │  • If new keywords discovered → add to keywords                      │    │
│  │  • If reasoning improved → update reasoning (with review flag)       │    │
│  │                                                                       │    │
│  │  Version control:                                                    │    │
│  │  • version += 1                                                      │    │
│  │  • Keep history of changes (audit trail)                             │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Bayesian Confidence Update                                           │    │
│  │                                                                       │    │
│  │  On SUCCESS:                                                         │    │
│  │    new_confidence = min(0.95, old_confidence × 1.15)                 │    │
│  │                                                                       │    │
│  │  On FAILURE:                                                         │    │
│  │    new_confidence = max(0.05, old_confidence × 0.85)                 │    │
│  │                                                                       │    │
│  │  On PARTIAL:                                                         │    │
│  │    new_confidence = old_confidence × 0.95                            │    │
│  │                                                                       │    │
│  │  Bounds: [0.05, 0.95] — никогда не 0% и не 100%                      │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 4.6 Компоненты Learning Engine — сводка

| Компонент | Input | Output | Триггер |
|-----------|-------|--------|---------|
| **FeedbackCollector** | External signals | Trajectory.signals | Async events |
| **Judge** | Trajectory | JudgeVerdict | Когда нет explicit feedback |
| **Extractor** | Trajectory + Verdict | []ExtractedPattern | После определения outcome |
| **Merger** | Existing + New pattern | Updated pattern | При similarity > threshold |
| **Distiller** | Batch of trajectories | Refined patterns | Периодически (cron) |

---

## Секция 5: Core Layer — Scaling Engine

Scaling Engine реализует продвинутые механизмы улучшения качества через дополнительные вычисления: генерацию множества вариантов, их сравнение и верификацию перед записью.

### 5.1 MaTTS — Memory-Aware Test-Time Scaling

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              MaTTS Overview                                  │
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
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 1: Parallel Generation                                          │    │
│  │                                                                       │    │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐       ┌──────────┐        │    │
│  │  │ LLM Call │  │ LLM Call │  │ LLM Call │  ...  │ LLM Call │        │    │
│  │  │    #1    │  │    #2    │  │    #3    │       │    #N    │        │    │
│  │  └────┬─────┘  └────┬─────┘  └────┬─────┘       └────┬─────┘        │    │
│  │       │             │             │                  │              │    │
│  │       ▼             ▼             ▼                  ▼              │    │
│  │  Response_1    Response_2    Response_3    ...  Response_N          │    │
│  │                                                                       │    │
│  │  Variation strategies:                                               │    │
│  │  • Temperature variation (0.3, 0.5, 0.7, 0.9)                        │    │
│  │  • Different pattern subsets injected                                │    │
│  │  • Prompt variations (rephrased instructions)                        │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 2: Validation Filter                                            │    │
│  │                                                                       │    │
│  │  For each Response_i:                                                │    │
│  │  • Schema validation → pass/fail                                     │    │
│  │  • Format check → pass/fail                                          │    │
│  │  • Constraint check → pass/fail                                      │    │
│  │                                                                       │    │
│  │  Filter out: invalid responses                                       │    │
│  │  Output: []ValidResponse (m ≤ N)                                     │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 3: Best-of-N Selection                                          │    │
│  │                                                                       │    │
│  │  Selection methods (configurable):                                   │    │
│  │                                                                       │    │
│  │  A) LLM-as-Judge                                                     │    │
│  │     • Present all valid responses to LLM                             │    │
│  │     • Ask to rank by quality/correctness                             │    │
│  │     • Select top-ranked                                              │    │
│  │                                                                       │    │
│  │  B) Majority Voting                                                  │    │
│  │     • Cluster similar responses                                      │    │
│  │     • Select from largest cluster                                    │    │
│  │     • Good for deterministic outputs                                 │    │
│  │                                                                       │    │
│  │  C) Reward Model (если доступна)                                     │    │
│  │     • Score each response                                            │    │
│  │     • Select highest score                                           │    │
│  │                                                                       │    │
│  │  D) Hybrid                                                           │    │
│  │     • Majority voting for initial filter                             │    │
│  │     • LLM-as-Judge for final selection from top candidates           │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  Output: BestResponse + AllResponses (for Self-Contrast learning)           │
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
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                        Refinement Loop                               │    │
│  │                                                                       │    │
│  │  Iteration 1:                                                        │    │
│  │  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐           │    │
│  │  │   Initial    │───▶│   Critique   │───▶│   Refine     │           │    │
│  │  │   Response   │    │   (LLM)      │    │   (LLM)      │           │    │
│  │  └──────────────┘    └──────────────┘    └──────┬───────┘           │    │
│  │                                                  │                   │    │
│  │                                                  ▼                   │    │
│  │  Iteration 2:                              Refined_v1                │    │
│  │  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐           │    │
│  │  │  Refined_v1  │───▶│   Critique   │───▶│   Refine     │           │    │
│  │  │              │    │   (LLM)      │    │   (LLM)      │           │    │
│  │  └──────────────┘    └──────────────┘    └──────┬───────┘           │    │
│  │                                                  │                   │    │
│  │                                                  ▼                   │    │
│  │  ...                                       Refined_v2                │    │
│  │                                                  │                   │    │
│  │  Stop conditions:                                │                   │    │
│  │  • Max iterations reached (default: 3)           │                   │    │
│  │  • Critique returns "no improvements needed"     │                   │    │
│  │  • Confidence threshold met                      │                   │    │
│  │  • Response unchanged from previous iteration    │                   │    │
│  │                                                  ▼                   │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Critique Prompt Template                                             │    │
│  │                                                                       │    │
│  │  "Review this response for the given query:                          │    │
│  │   Query: {query}                                                     │    │
│  │   Response: {response}                                               │    │
│  │   Domain rules: {rules}                                              │    │
│  │                                                                       │    │
│  │   Identify:                                                          │    │
│  │   1. Errors or inaccuracies                                          │    │
│  │   2. Missing required elements                                       │    │
│  │   3. Potential improvements                                          │    │
│  │                                                                       │    │
│  │   If no issues found, respond: NO_IMPROVEMENTS_NEEDED"               │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  Output:                                                                     │
│  • FinalResponse (best version)                                             │
│  • RefinementChain (все версии + critiques для обучения)                    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 5.4 Self-Contrast — обучение на контрасте

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Self-Contrast Learning                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Идея: Сравнить успешные и неудачные попытки для ОДНОЙ задачи,              │
│        чтобы выявить ключевые различия и извлечь более точные паттерны      │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Input: Multiple trajectories for same query                          │    │
│  │                                                                       │    │
│  │  Query: "Заблокируй звонки в WhatsApp"                               │    │
│  │                                                                       │    │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐                   │    │
│  │  │ Response_1  │  │ Response_2  │  │ Response_3  │                   │    │
│  │  │ ✅ SUCCESS  │  │ ❌ FAILURE  │  │ ✅ SUCCESS  │                   │    │
│  │  │ SUB_PROTOCOL│  │ APPLICATION │  │ SUB_PROTOCOL│                   │    │
│  │  └─────────────┘  └─────────────┘  └─────────────┘                   │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 1: Cluster by Outcome                                           │    │
│  │                                                                       │    │
│  │  Success cluster: [Response_1, Response_3]                           │    │
│  │  Failure cluster: [Response_2]                                       │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 2: Contrastive Analysis (via LLM)                               │    │
│  │                                                                       │    │
│  │  Prompt:                                                             │    │
│  │  "Compare these responses to the same query.                         │    │
│  │   Successful: [Response_1, Response_3]                               │    │
│  │   Failed: [Response_2]                                               │    │
│  │                                                                       │    │
│  │   Identify:                                                          │    │
│  │   1. What consistent patterns appear in successful responses?        │    │
│  │   2. What mistakes in failed responses caused failure?               │    │
│  │   3. What is the KEY DIFFERENCE that determined success vs failure?" │    │
│  │                                                                       │    │
│  │  Output:                                                             │    │
│  │  • Success patterns (высокая уверенность — подтверждено контрастом)  │    │
│  │  • Failure patterns (с объяснением почему это ошибка)                │    │
│  │  • Key discriminator (главное различие)                              │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Step 3: High-Confidence Pattern Extraction                           │    │
│  │                                                                       │    │
│  │  Паттерны из Self-Contrast получают:                                 │    │
│  │  • initial_confidence: 0.75 (выше чем single-trajectory extraction)  │    │
│  │  • source_type: "contrast"                                           │    │
│  │  • evidence_count: количество подтверждающих траекторий              │    │
│  │                                                                       │    │
│  │  Это фильтрует случайные успехи — паттерн подтверждён несколькими    │    │
│  │  независимыми попытками                                              │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 5.5 SCEC — Verified Write Admission

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    SCEC: Self-Contained Execution Context                    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Идея: Перед записью паттерна в память — доказать его полезность            │
│        через воспроизводимый A/B эксперимент                                │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ SCEC Container Structure                                             │    │
│  │                                                                       │    │
│  │  {                                                                    │    │
│  │    "id": "uuid",                                                      │    │
│  │    "query": "original query",                                         │    │
│  │    "context": { ... },                                                │    │
│  │    "expected_outcome": "success criteria",                            │    │
│  │                                                                       │    │
│  │    // Cached external calls for reproducibility                       │    │
│  │    "cached_responses": {                                              │    │
│  │      "llm_calls": [...],                                              │    │
│  │      "tool_calls": [...],                                             │    │
│  │      "external_data": [...]                                           │    │
│  │    },                                                                 │    │
│  │                                                                       │    │
│  │    "random_seed": 12345,                                              │    │
│  │    "config_hash": "abc123"                                            │    │
│  │  }                                                                    │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ A/B Verification Pipeline                                            │    │
│  │                                                                       │    │
│  │  ┌──────────────────────────────────────────────────────────────┐   │    │
│  │  │ Step 1: Create SCEC from candidate pattern's source trajectory│   │    │
│  │  └──────────────────────────────────────────────────────────────┘   │    │
│  │                              │                                       │    │
│  │                              ▼                                       │    │
│  │  ┌──────────────────────────────────────────────────────────────┐   │    │
│  │  │ Step 2: Run Control (A) — without candidate pattern           │   │    │
│  │  │                                                                │   │    │
│  │  │  • Replay query using SCEC                                    │   │    │
│  │  │  • Inject only existing patterns (exclude candidate)          │   │    │
│  │  │  • Measure: success, latency, token_count                     │   │    │
│  │  └──────────────────────────────────────────────────────────────┘   │    │
│  │                              │                                       │    │
│  │                              ▼                                       │    │
│  │  ┌──────────────────────────────────────────────────────────────┐   │    │
│  │  │ Step 3: Run Treatment (B) — with candidate pattern            │   │    │
│  │  │                                                                │   │    │
│  │  │  • Replay same query using same SCEC                          │   │    │
│  │  │  • Inject existing patterns + candidate pattern               │   │    │
│  │  │  • Measure: success, latency, token_count                     │   │    │
│  │  └──────────────────────────────────────────────────────────────┘   │    │
│  │                              │                                       │    │
│  │                              ▼                                       │    │
│  │  ┌──────────────────────────────────────────────────────────────┐   │    │
│  │  │ Step 4: Compare Results                                       │   │    │
│  │  │                                                                │   │    │
│  │  │  Δ_success  = B.success_rate - A.success_rate                 │   │    │
│  │  │  Δ_latency  = A.latency - B.latency (positive = improvement)  │   │    │
│  │  │  Δ_tokens   = A.tokens - B.tokens (positive = improvement)    │   │    │
│  │  │                                                                │   │    │
│  │  │  Admission criteria (configurable):                           │   │    │
│  │  │  • Δ_success > 0 OR                                           │   │    │
│  │  │  • (Δ_success >= 0 AND Δ_latency > 0) OR                      │   │    │
│  │  │  • (Δ_success >= 0 AND Δ_tokens > threshold)                  │   │    │
│  │  └──────────────────────────────────────────────────────────────┘   │    │
│  │                              │                                       │    │
│  │              ┌───────────────┴───────────────┐                       │    │
│  │              ▼                               ▼                       │    │
│  │  ┌─────────────────────┐         ┌─────────────────────┐            │    │
│  │  │ ADMIT               │         │ REJECT              │            │    │
│  │  │                     │         │                     │            │    │
│  │  │ • Store pattern     │         │ • Discard pattern   │            │    │
│  │  │ • Set initial conf  │         │ • Log rejection     │            │    │
│  │  │   based on Δ metrics│         │ • Optional: flag    │            │    │
│  │  │ • Record evidence   │         │   for review        │            │    │
│  │  └─────────────────────┘         └─────────────────────┘            │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 5.6 Scaling Engine — Configuration

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        Scaling Engine Configuration                          │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ScalingConfig {                                                             │
│                                                                              │
│    // MaTTS settings                                                         │
│    matts_enabled: bool                                                       │
│    matts_mode: "parallel" | "sequential" | "hybrid" | "disabled"            │
│                                                                              │
│    // Parallel scaling                                                       │
│    parallel: {                                                               │
│      num_candidates: int          // N in Best-of-N (default: 5)            │
│      temperature_range: [float]   // [0.3, 0.5, 0.7, 0.9]                   │
│      selection_method: "llm_judge" | "majority" | "reward" | "hybrid"       │
│      max_parallel_calls: int      // concurrency limit                      │
│    }                                                                         │
│                                                                              │
│    // Sequential scaling                                                     │
│    sequential: {                                                             │
│      max_iterations: int          // default: 3                             │
│      stop_on_no_improvement: bool // default: true                          │
│      critique_model: string       // can differ from main model             │
│    }                                                                         │
│                                                                              │
│    // Self-Contrast                                                          │
│    self_contrast: {                                                          │
│      enabled: bool                                                           │
│      min_trajectories: int        // minimum to trigger (default: 3)        │
│      contrast_confidence_boost: float // default: 0.15                      │
│    }                                                                         │
│                                                                              │
│    // SCEC Verification                                                      │
│    scec: {                                                                   │
│      enabled: bool                                                           │
│      min_improvement_threshold: float  // Δ_success threshold               │
│      require_multiple_scec: int        // run N SCECs for confidence        │
│      cache_ttl: duration              // how long to keep SCECs             │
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

### 5.7 Компоненты Scaling Engine — сводка

| Компонент | Назначение | Когда использовать |
|-----------|------------|-------------------|
| **ParallelScaler** | Генерация N вариантов и выбор лучшего | Критичные запросы, низкая уверенность |
| **SequentialRefiner** | Итеративное улучшение ответа | Сложные задачи, есть время на обработку |
| **SelfContraster** | Сравнение успехов/неудач одной задачи | После накопления нескольких траекторий |
| **SCECVerifier** | A/B тест перед записью паттерна | Защита от "мусорных" паттернов |
| **SCECStore** | Хранение контекстов для воспроизведения | Отложенная верификация, аудит |

---

## Секция 6: Core Layer — Provider Layer

Provider Layer обеспечивает абстракцию над внешними сервисами (LLM и Embedding модели), позволяя легко переключаться между провайдерами.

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
│  │                             │      │  MaxTokens() → int              │   │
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

### 6.2 EmbeddingProvider Interface

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         EmbeddingProvider Interface                          │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  interface EmbeddingProvider {                                               │
│                                                                              │
│    // Core methods                                                           │
│    Embed(ctx, text string) → ([]float32, error)                             │
│    EmbedBatch(ctx, texts []string) → ([][]float32, error)                   │
│                                                                              │
│    // Metadata                                                               │
│    ModelName() → string                                                      │
│    Dimensions() → int                                                        │
│    MaxTokens() → int              // max input tokens                        │
│                                                                              │
│    // Health                                                                 │
│    Ping(ctx) → error                                                         │
│    IsAvailable() → bool                                                      │
│  }                                                                           │
│                                                                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                            Implementations                                   │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ OpenAIEmbedding                                                      │    │
│  │                                                                       │    │
│  │  Models:                                                             │    │
│  │  • text-embedding-3-small (1536 dims, cheap, fast)                   │    │
│  │  • text-embedding-3-large (3072 dims, best quality)                  │    │
│  │  • text-embedding-ada-002 (1536 dims, legacy)                        │    │
│  │                                                                       │    │
│  │  Config:                                                             │    │
│  │  • api_key: string                                                   │    │
│  │  • base_url: string (for Azure or proxies)                           │    │
│  │  • model: string                                                     │    │
│  │  • timeout: duration                                                 │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ OllamaEmbedding                                                      │    │
│  │                                                                       │    │
│  │  Models:                                                             │    │
│  │  • nomic-embed-text (768 dims, good quality)                         │    │
│  │  • all-minilm (384 dims, very fast)                                  │    │
│  │  • mxbai-embed-large (1024 dims)                                     │    │
│  │  • snowflake-arctic-embed (1024 dims)                                │    │
│  │                                                                       │    │
│  │  Config:                                                             │    │
│  │  • base_url: string (default: http://localhost:11434)                │    │
│  │  • model: string                                                     │    │
│  │  • keep_alive: duration                                              │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ VLLMEmbedding                                                        │    │
│  │                                                                       │    │
│  │  For self-hosted embedding models via vLLM/TEI                       │    │
│  │                                                                       │    │
│  │  Config:                                                             │    │
│  │  • base_url: string                                                  │    │
│  │  • model: string                                                     │    │
│  │  • api_key: string? (optional)                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ VertexAIEmbedding                                                    │    │
│  │                                                                       │    │
│  │  Models:                                                             │    │
│  │  • textembedding-gecko (768 dims)                                    │    │
│  │  • text-embedding-004 (768 dims)                                     │    │
│  │  • text-multilingual-embedding-002                                   │    │
│  │                                                                       │    │
│  │  Config:                                                             │    │
│  │  • project_id: string                                                │    │
│  │  • location: string                                                  │    │
│  │  • credentials_file: string?                                         │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 6.3 LLMProvider Interface

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                            LLMProvider Interface                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  interface LLMProvider {                                                     │
│                                                                              │
│    // Core completion                                                        │
│    Complete(ctx, request CompletionRequest) → (CompletionResponse, error)   │
│                                                                              │
│    // Structured output (JSON mode)                                          │
│    CompleteWithSchema(ctx, request, schema JSONSchema)                      │
│      → (StructuredResponse, error)                                          │
│                                                                              │
│    // Streaming                                                              │
│    Stream(ctx, request CompletionRequest) → (chan StreamChunk, error)       │
│                                                                              │
│    // Metadata                                                               │
│    ModelName() → string                                                      │
│    MaxContextTokens() → int                                                  │
│    SupportsStructuredOutput() → bool                                        │
│    SupportsStreaming() → bool                                               │
│                                                                              │
│    // Health                                                                 │
│    Ping(ctx) → error                                                         │
│    IsAvailable() → bool                                                      │
│  }                                                                           │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ CompletionRequest                                                    │    │
│  │                                                                       │    │
│  │  • messages: []Message                                               │    │
│  │    - role: "system" | "user" | "assistant"                           │    │
│  │    - content: string                                                 │    │
│  │  • temperature: float64 (0.0 - 2.0)                                  │    │
│  │  • max_tokens: int                                                   │    │
│  │  • top_p: float64?                                                   │    │
│  │  • stop_sequences: []string?                                         │    │
│  │  • metadata: map[string]any (for tracking)                           │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ CompletionResponse                                                   │    │
│  │                                                                       │    │
│  │  • content: string                                                   │    │
│  │  • finish_reason: "stop" | "length" | "content_filter"               │    │
│  │  • usage: TokenUsage                                                 │    │
│  │    - prompt_tokens: int                                              │    │
│  │    - completion_tokens: int                                          │    │
│  │    - total_tokens: int                                               │    │
│  │  • model: string (actual model used)                                 │    │
│  │  • latency_ms: int64                                                 │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                            Implementations                                   │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ OpenAIProvider                                                       │    │
│  │                                                                       │    │
│  │  Models: gpt-4o, gpt-4o-mini, gpt-4-turbo, o1, o1-mini               │    │
│  │  Features: streaming ✓, structured output ✓, function calling ✓      │    │
│  │                                                                       │    │
│  │  Config:                                                             │    │
│  │  • api_key: string                                                   │    │
│  │  • base_url: string? (Azure, proxies)                                │    │
│  │  • organization: string?                                             │    │
│  │  • default_model: string                                             │    │
│  │  • timeout: duration                                                 │    │
│  │  • retry_config: RetryConfig                                         │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ AnthropicProvider                                                    │    │
│  │                                                                       │    │
│  │  Models: claude-3-5-sonnet, claude-3-opus, claude-3-haiku            │    │
│  │  Features: streaming ✓, structured output ✓ (via prompting)          │    │
│  │                                                                       │    │
│  │  Config:                                                             │    │
│  │  • api_key: string                                                   │    │
│  │  • base_url: string?                                                 │    │
│  │  • default_model: string                                             │    │
│  │  • max_tokens: int (required for Anthropic)                          │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ OllamaProvider                                                       │    │
│  │                                                                       │    │
│  │  Models: llama3.1, mistral, mixtral, qwen2.5, deepseek-r1, etc.      │    │
│  │  Features: streaming ✓, structured output ✓ (format: json)           │    │
│  │                                                                       │    │
│  │  Config:                                                             │    │
│  │  • base_url: string (default: http://localhost:11434)                │    │
│  │  • model: string                                                     │    │
│  │  • keep_alive: duration                                              │    │
│  │  • num_ctx: int (context window)                                     │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ VLLMProvider                                                         │    │
│  │                                                                       │    │
│  │  For self-hosted models via vLLM OpenAI-compatible API               │    │
│  │  Features: streaming ✓, structured output ✓                          │    │
│  │                                                                       │    │
│  │  Config:                                                             │    │
│  │  • base_url: string                                                  │    │
│  │  • model: string                                                     │    │
│  │  • api_key: string? (if auth enabled)                                │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ OpenAICompatibleProvider                                             │    │
│  │                                                                       │    │
│  │  Generic provider for any OpenAI-compatible API:                     │    │
│  │  • Together.ai                                                       │    │
│  │  • Groq                                                              │    │
│  │  • Fireworks                                                         │    │
│  │  • Local LLM servers                                                 │    │
│  │                                                                       │    │
│  │  Config:                                                             │    │
│  │  • base_url: string (required)                                       │    │
│  │  • api_key: string?                                                  │    │
│  │  • model: string                                                     │    │
│  │  • features: FeatureFlags (what API supports)                        │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 6.4 Provider Manager — Failover & Load Balancing

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                            Provider Manager                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Configuration                                                        │    │
│  │                                                                       │    │
│  │  providers:                                                          │    │
│  │    embedding:                                                        │    │
│  │      primary: "openai"                                               │    │
│  │      fallback: ["ollama", "vertex"]                                  │    │
│  │      strategy: "failover"  # failover | round-robin | least-latency  │    │
│  │                                                                       │    │
│  │    llm:                                                              │    │
│  │      # Role-based assignment                                         │    │
│  │      judge:                                                          │    │
│  │        primary: "openai/gpt-4o-mini"      # fast, cheap              │    │
│  │        fallback: ["ollama/llama3.1"]                                 │    │
│  │                                                                       │    │
│  │      extractor:                                                      │    │
│  │        primary: "anthropic/claude-3-5-sonnet"  # high quality        │    │
│  │        fallback: ["openai/gpt-4o"]                                   │    │
│  │                                                                       │    │
│  │      distiller:                                                      │    │
│  │        primary: "openai/gpt-4o"                                      │    │
│  │        fallback: ["vllm/qwen2.5-72b"]                                │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Failover Logic                                                       │    │
│  │                                                                       │    │
│  │  1. Try primary provider                                             │    │
│  │  2. On failure (timeout, rate limit, error):                         │    │
│  │     • Log failure with details                                       │    │
│  │     • Mark provider as unhealthy (temporary)                         │    │
│  │     • Try next fallback                                              │    │
│  │  3. If all fail → return error with attempted providers              │    │
│  │  4. Background: health check unhealthy providers periodically        │    │
│  │                                                                       │    │
│  │  Health recovery:                                                    │    │
│  │  • Exponential backoff for retries                                   │    │
│  │  • Gradual traffic shift back to recovered provider                  │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Rate Limiting                                                        │    │
│  │                                                                       │    │
│  │  Per-provider limits:                                                │    │
│  │  • requests_per_minute: int                                          │    │
│  │  • tokens_per_minute: int                                            │    │
│  │  • concurrent_requests: int                                          │    │
│  │                                                                       │    │
│  │  Strategies when limit reached:                                      │    │
│  │  • "wait" — queue and wait for capacity                              │    │
│  │  • "fallback" — switch to fallback provider                          │    │
│  │  • "error" — return rate limit error immediately                     │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Cost Tracking                                                        │    │
│  │                                                                       │    │
│  │  Track per-request:                                                  │    │
│  │  • provider, model                                                   │    │
│  │  • input_tokens, output_tokens                                       │    │
│  │  • estimated_cost (based on pricing config)                          │    │
│  │  • purpose (judge, extractor, distiller, etc.)                       │    │
│  │                                                                       │    │
│  │  Aggregate:                                                          │    │
│  │  • hourly/daily/monthly totals                                       │    │
│  │  • per-purpose breakdown                                             │    │
│  │  • cost alerts when threshold exceeded                               │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 6.5 Provider Layer — сводка

| Компонент | Назначение | Примеры реализаций |
|-----------|------------|-------------------|
| **EmbeddingProvider** | Генерация векторных представлений | OpenAI, Ollama, vLLM, Vertex AI |
| **LLMProvider** | Генерация текста, structured output | OpenAI, Anthropic, Ollama, vLLM |
| **ProviderManager** | Failover, load balancing, rate limiting | — |
| **CostTracker** | Учёт расходов на API | — |
| **HealthChecker** | Мониторинг доступности провайдеров | — |

---

## Секция 7: Core Layer — Transport Layer

Transport Layer предоставляет три способа интеграции с ReasoningBank: встроенная Go библиотека, gRPC/REST API и MCP Server.

### 7.1 Transport Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         Transport Layer Overview                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│                            ┌─────────────────┐                              │
│                            │   Application   │                              │
│                            └────────┬────────┘                              │
│                                     │                                        │
│          ┌──────────────────────────┼──────────────────────────┐            │
│          │                          │                          │            │
│          ▼                          ▼                          ▼            │
│  ┌───────────────┐        ┌─────────────────┐        ┌─────────────────┐   │
│  │  Go SDK       │        │   gRPC Server   │        │   MCP Server    │   │
│  │  (Embedded)   │        │                 │        │                 │   │
│  ├───────────────┤        ├─────────────────┤        ├─────────────────┤   │
│  │               │        │                 │        │                 │   │
│  │ Direct func   │        │ • gRPC API      │        │ • tools/*       │   │
│  │ calls in Go   │        │ • REST Gateway  │        │ • resources/*   │   │
│  │               │        │ • WebSocket     │        │ • prompts/*     │   │
│  │ Zero network  │        │                 │        │                 │   │
│  │ overhead      │        │ Language-       │        │ Claude, Cursor  │   │
│  │               │        │ agnostic        │        │ and other MCP   │   │
│  │               │        │                 │        │ clients         │   │
│  └───────┬───────┘        └────────┬────────┘        └────────┬────────┘   │
│          │                         │                          │            │
│          └─────────────────────────┴──────────────────────────┘            │
│                                    │                                        │
│                                    ▼                                        │
│                          ┌─────────────────┐                                │
│                          │   Core Engine   │                                │
│                          │                 │                                │
│                          │ Memory Engine   │                                │
│                          │ Learning Engine │                                │
│                          │ Scaling Engine  │                                │
│                          └─────────────────┘                                │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 7.2 Go SDK (Embedded Library)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Go SDK Interface                                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  // Main entry point                                                         │
│  type ReasoningBank interface {                                              │
│                                                                              │
│    // ═══════════════════════════════════════════════════════════════════   │
│    // MEMORY OPERATIONS                                                      │
│    // ═══════════════════════════════════════════════════════════════════   │
│                                                                              │
│    // Retrieve relevant patterns for a query                                 │
│    Retrieve(ctx, query RetrieveQuery) → ([]Pattern, error)                  │
│                                                                              │
│    // Store a new pattern                                                    │
│    Store(ctx, pattern Pattern) → (PatternID, error)                         │
│                                                                              │
│    // Update existing pattern                                                │
│    Update(ctx, id PatternID, updates PatternUpdate) → error                 │
│                                                                              │
│    // Delete pattern                                                         │
│    Delete(ctx, id PatternID) → error                                        │
│                                                                              │
│    // Get pattern by ID                                                      │
│    Get(ctx, id PatternID) → (Pattern, error)                                │
│                                                                              │
│    // List patterns with filters                                             │
│    List(ctx, filter ListFilter) → ([]Pattern, Cursor, error)                │
│                                                                              │
│    // ═══════════════════════════════════════════════════════════════════   │
│    // LEARNING OPERATIONS                                                    │
│    // ═══════════════════════════════════════════════════════════════════   │
│                                                                              │
│    // Record a trajectory (query + response + outcome)                       │
│    RecordTrajectory(ctx, trajectory Trajectory) → (TrajectoryID, error)     │
│                                                                              │
│    // Add feedback signal to trajectory                                      │
│    AddFeedback(ctx, trajID TrajectoryID, signal FeedbackSignal) → error     │
│                                                                              │
│    // Trigger extraction for trajectory (usually async)                      │
│    Extract(ctx, trajID TrajectoryID) → ([]Pattern, error)                   │
│                                                                              │
│    // Judge a trajectory outcome                                             │
│    Judge(ctx, trajectory Trajectory) → (JudgeVerdict, error)                │
│                                                                              │
│    // ═══════════════════════════════════════════════════════════════════   │
│    // SCALING OPERATIONS                                                     │
│    // ═══════════════════════════════════════════════════════════════════   │
│                                                                              │
│    // Generate multiple responses and select best (MaTTS Parallel)           │
│    ScaleParallel(ctx, query string, opts ParallelOpts)                      │
│      → (BestResponse, []Trajectory, error)                                  │
│                                                                              │
│    // Iteratively refine response (MaTTS Sequential)                         │
│    ScaleSequential(ctx, query string, initial string, opts SeqOpts)         │
│      → (RefinedResponse, RefinementChain, error)                            │
│                                                                              │
│    // Run self-contrast on multiple trajectories                             │
│    SelfContrast(ctx, trajectories []Trajectory)                             │
│      → ([]Pattern, ContrastReport, error)                                   │
│                                                                              │
│    // Verify pattern via SCEC before admission                               │
│    VerifySCEC(ctx, pattern Pattern, scec SCEC) → (SCECVerdict, error)       │
│                                                                              │
│    // ═══════════════════════════════════════════════════════════════════   │
│    // PATTERN LINKS                                                          │
│    // ═══════════════════════════════════════════════════════════════════   │
│                                                                              │
│    // Create link between patterns                                           │
│    CreateLink(ctx, link PatternLink) → (LinkID, error)                      │
│                                                                              │
│    // Get links for pattern                                                  │
│    GetLinks(ctx, patternID PatternID, linkType *LinkType)                   │
│      → ([]PatternLink, error)                                               │
│                                                                              │
│    // Delete link                                                            │
│    DeleteLink(ctx, linkID LinkID) → error                                   │
│                                                                              │
│    // ═══════════════════════════════════════════════════════════════════   │
│    // ADMIN / LIFECYCLE                                                      │
│    // ═══════════════════════════════════════════════════════════════════   │
│                                                                              │
│    // Health check                                                           │
│    Health(ctx) → (HealthStatus, error)                                      │
│                                                                              │
│    // Get statistics                                                         │
│    Stats(ctx) → (BankStats, error)                                          │
│                                                                              │
│    // Export patterns (backup)                                               │
│    Export(ctx, filter ExportFilter) → (io.Reader, error)                    │
│                                                                              │
│    // Import patterns (restore)                                              │
│    Import(ctx, reader io.Reader, opts ImportOpts) → (ImportResult, error)   │
│                                                                              │
│    // Close and cleanup                                                      │
│    Close() → error                                                           │
│  }                                                                           │
│                                                                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                              Usage Example                                   │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  // Initialize                                                               │
│  bank, err := reasoningbank.New(reasoningbank.Config{                       │
│      Storage: qdrant.Config{                                                │
│          Address: "localhost:6334",                                         │
│          Collection: "reasoning_bank",                                      │
│      },                                                                      │
│      Embedding: openai.EmbeddingConfig{                                     │
│          APIKey: os.Getenv("OPENAI_API_KEY"),                               │
│          Model: "text-embedding-3-small",                                   │
│      },                                                                      │
│      LLM: openai.LLMConfig{                                                 │
│          APIKey: os.Getenv("OPENAI_API_KEY"),                               │
│          Model: "gpt-4o-mini",                                              │
│      },                                                                      │
│  })                                                                          │
│                                                                              │
│  // Retrieve patterns                                                        │
│  patterns, err := bank.Retrieve(ctx, reasoningbank.RetrieveQuery{           │
│      Text: "block WhatsApp calls",                                          │
│      Domain: "policy",                                                       │
│      TopK: 5,                                                                │
│  })                                                                          │
│                                                                              │
│  // Record outcome                                                           │
│  trajID, err := bank.RecordTrajectory(ctx, reasoningbank.Trajectory{        │
│      Query: "block WhatsApp calls",                                         │
│      Response: jsonResponse,                                                │
│      RetrievedPatterns: patternIDs,                                         │
│  })                                                                          │
│                                                                              │
│  // Add feedback                                                             │
│  err = bank.AddFeedback(ctx, trajID, reasoningbank.FeedbackSignal{          │
│      Source: reasoningbank.FeedbackUserExplicit,                            │
│      Sentiment: reasoningbank.SentimentPositive,                            │
│      Weight: 1.0,                                                            │
│  })                                                                          │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 7.3 gRPC API

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              gRPC Service Definition                         │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  service ReasoningBankService {                                              │
│                                                                              │
│    // ═══════════════════════════════════════════════════════════════════   │
│    // MEMORY                                                                 │
│    // ═══════════════════════════════════════════════════════════════════   │
│                                                                              │
│    rpc Retrieve(RetrieveRequest) returns (RetrieveResponse);                │
│    rpc Store(StoreRequest) returns (StoreResponse);                         │
│    rpc Update(UpdateRequest) returns (UpdateResponse);                      │
│    rpc Delete(DeleteRequest) returns (DeleteResponse);                      │
│    rpc Get(GetRequest) returns (GetResponse);                               │
│    rpc List(ListRequest) returns (ListResponse);                            │
│                                                                              │
│    // ═══════════════════════════════════════════════════════════════════   │
│    // LEARNING                                                               │
│    // ═══════════════════════════════════════════════════════════════════   │
│                                                                              │
│    rpc RecordTrajectory(RecordTrajectoryRequest)                            │
│      returns (RecordTrajectoryResponse);                                    │
│    rpc AddFeedback(AddFeedbackRequest) returns (AddFeedbackResponse);       │
│    rpc Extract(ExtractRequest) returns (ExtractResponse);                   │
│    rpc Judge(JudgeRequest) returns (JudgeResponse);                         │
│                                                                              │
│    // ═══════════════════════════════════════════════════════════════════   │
│    // SCALING                                                                │
│    // ═══════════════════════════════════════════════════════════════════   │
│                                                                              │
│    rpc ScaleParallel(ScaleParallelRequest)                                  │
│      returns (ScaleParallelResponse);                                       │
│    rpc ScaleSequential(ScaleSequentialRequest)                              │
│      returns (ScaleSequentialResponse);                                     │
│    rpc SelfContrast(SelfContrastRequest) returns (SelfContrastResponse);    │
│    rpc VerifySCEC(VerifySCECRequest) returns (VerifySCECResponse);          │
│                                                                              │
│    // ═══════════════════════════════════════════════════════════════════   │
│    // LINKS                                                                  │
│    // ═══════════════════════════════════════════════════════════════════   │
│                                                                              │
│    rpc CreateLink(CreateLinkRequest) returns (CreateLinkResponse);          │
│    rpc GetLinks(GetLinksRequest) returns (GetLinksResponse);                │
│    rpc DeleteLink(DeleteLinkRequest) returns (DeleteLinkResponse);          │
│                                                                              │
│    // ═══════════════════════════════════════════════════════════════════   │
│    // STREAMING                                                              │
│    // ═══════════════════════════════════════════════════════════════════   │
│                                                                              │
│    // Stream extraction progress                                             │
│    rpc ExtractStream(ExtractRequest) returns (stream ExtractProgress);      │
│                                                                              │
│    // Stream scaling progress                                                │
│    rpc ScaleParallelStream(ScaleParallelRequest)                            │
│      returns (stream ScaleProgress);                                        │
│                                                                              │
│    // ═══════════════════════════════════════════════════════════════════   │
│    // ADMIN                                                                  │
│    // ═══════════════════════════════════════════════════════════════════   │
│                                                                              │
│    rpc Health(HealthRequest) returns (HealthResponse);                      │
│    rpc Stats(StatsRequest) returns (StatsResponse);                         │
│    rpc Export(ExportRequest) returns (stream ExportChunk);                  │
│    rpc Import(stream ImportChunk) returns (ImportResponse);                 │
│  }                                                                           │
│                                                                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                              REST Gateway                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  gRPC-Gateway автоматически генерирует REST API:                            │
│                                                                              │
│  POST   /v1/patterns/retrieve     → Retrieve                                │
│  POST   /v1/patterns              → Store                                   │
│  PUT    /v1/patterns/{id}         → Update                                  │
│  DELETE /v1/patterns/{id}         → Delete                                  │
│  GET    /v1/patterns/{id}         → Get                                     │
│  GET    /v1/patterns              → List                                    │
│                                                                              │
│  POST   /v1/trajectories          → RecordTrajectory                        │
│  POST   /v1/trajectories/{id}/feedback → AddFeedback                        │
│  POST   /v1/trajectories/{id}/extract  → Extract                            │
│  POST   /v1/judge                 → Judge                                   │
│                                                                              │
│  POST   /v1/scale/parallel        → ScaleParallel                           │
│  POST   /v1/scale/sequential      → ScaleSequential                         │
│  POST   /v1/contrast              → SelfContrast                            │
│  POST   /v1/verify                → VerifySCEC                              │
│                                                                              │
│  POST   /v1/links                 → CreateLink                              │
│  GET    /v1/patterns/{id}/links   → GetLinks                                │
│  DELETE /v1/links/{id}            → DeleteLink                              │
│                                                                              │
│  GET    /v1/health                → Health                                  │
│  GET    /v1/stats                 → Stats                                   │
│  GET    /v1/export                → Export                                  │
│  POST   /v1/import                → Import                                  │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 7.4 MCP Server

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              MCP Server Interface                            │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  MCP (Model Context Protocol) Server для интеграции с Claude, Cursor и др.  │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Tools (вызываемые функции)                                           │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  reasoning_bank_retrieve                                             │    │
│  │  ─────────────────────────                                           │    │
│  │  description: "Retrieve relevant patterns for a query"               │    │
│  │  parameters:                                                         │    │
│  │    query: string (required) — search query                           │    │
│  │    domain: string — filter by domain                                 │    │
│  │    top_k: integer — number of results (default: 5)                   │    │
│  │    include_negative: boolean — include anti-patterns (default: true) │    │
│  │  returns: array of patterns with scores                              │    │
│  │                                                                       │    │
│  │  reasoning_bank_store                                                │    │
│  │  ─────────────────────                                               │    │
│  │  description: "Store a new pattern in the bank"                      │    │
│  │  parameters:                                                         │    │
│  │    title: string (required)                                          │    │
│  │    description: string (required)                                    │    │
│  │    reasoning: string (required)                                      │    │
│  │    content: string (required)                                        │    │
│  │    pattern_type: enum [positive, negative, default]                  │    │
│  │    domain: string                                                    │    │
│  │    keywords: array of strings                                        │    │
│  │  returns: pattern_id                                                 │    │
│  │                                                                       │    │
│  │  reasoning_bank_feedback                                             │    │
│  │  ───────────────────────                                             │    │
│  │  description: "Record feedback for a trajectory"                     │    │
│  │  parameters:                                                         │    │
│  │    trajectory_id: string (required)                                  │    │
│  │    sentiment: enum [positive, negative, neutral]                     │    │
│  │    source: enum [user, execution, validation]                        │    │
│  │    details: string                                                   │    │
│  │  returns: success boolean                                            │    │
│  │                                                                       │    │
│  │  reasoning_bank_judge                                                │    │
│  │  ────────────────────                                                │    │
│  │  description: "Judge if a response is correct for a query"           │    │
│  │  parameters:                                                         │    │
│  │    query: string (required)                                          │    │
│  │    response: string (required)                                       │    │
│  │    domain_rules: string — additional context                         │    │
│  │  returns: verdict with outcome, confidence, reasoning                │    │
│  │                                                                       │    │
│  │  reasoning_bank_extract                                              │    │
│  │  ──────────────────────                                              │    │
│  │  description: "Extract patterns from a trajectory"                   │    │
│  │  parameters:                                                         │    │
│  │    query: string (required)                                          │    │
│  │    response: string (required)                                       │    │
│  │    outcome: enum [success, failure] (required)                       │    │
│  │    domain: string                                                    │    │
│  │  returns: array of extracted patterns                                │    │
│  │                                                                       │    │
│  │  reasoning_bank_stats                                                │    │
│  │  ────────────────────                                                │    │
│  │  description: "Get statistics about the reasoning bank"              │    │
│  │  parameters: none                                                    │    │
│  │  returns: counts, confidence distribution, domain breakdown          │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Resources (read-only data)                                           │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  reasoning_bank://patterns                                           │    │
│  │  ─────────────────────────                                           │    │
│  │  description: "List all patterns"                                    │    │
│  │  uri_template: reasoning_bank://patterns?domain={domain}             │    │
│  │  returns: pattern list with metadata                                 │    │
│  │                                                                       │    │
│  │  reasoning_bank://patterns/{id}                                      │    │
│  │  ────────────────────────────                                        │    │
│  │  description: "Get specific pattern by ID"                           │    │
│  │  returns: full pattern details                                       │    │
│  │                                                                       │    │
│  │  reasoning_bank://trajectories                                       │    │
│  │  ─────────────────────────────                                       │    │
│  │  description: "List recent trajectories"                             │    │
│  │  uri_template: reasoning_bank://trajectories?limit={n}               │    │
│  │  returns: trajectory list                                            │    │
│  │                                                                       │    │
│  │  reasoning_bank://stats                                              │    │
│  │  ──────────────────────                                              │    │
│  │  description: "Current bank statistics"                              │    │
│  │  returns: aggregated stats                                           │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Prompts (reusable prompt templates)                                  │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  reasoning_bank_inject                                               │    │
│  │  ─────────────────────                                               │    │
│  │  description: "Generate prompt section with retrieved patterns"      │    │
│  │  arguments:                                                          │    │
│  │    query: string — the user query                                    │    │
│  │    domain: string — optional domain filter                           │    │
│  │  returns: formatted "LEARNED STRATEGIES" prompt section              │    │
│  │                                                                       │    │
│  │  reasoning_bank_extraction_prompt                                    │    │
│  │  ────────────────────────────────                                    │    │
│  │  description: "Generate extraction prompt for a trajectory"          │    │
│  │  arguments:                                                          │    │
│  │    query: string                                                     │    │
│  │    response: string                                                  │    │
│  │    outcome: string                                                   │    │
│  │  returns: full extraction prompt                                     │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 7.5 Transport Layer — Configuration

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        Transport Configuration                               │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  transport:                                                                  │
│                                                                              │
│    grpc:                                                                     │
│      enabled: true                                                           │
│      address: ":50051"                                                       │
│      max_message_size: 16MB                                                  │
│      keepalive:                                                              │
│        time: 30s                                                             │
│        timeout: 10s                                                          │
│      tls:                                                                    │
│        enabled: false                                                        │
│        cert_file: ""                                                         │
│        key_file: ""                                                          │
│                                                                              │
│    rest:                                                                     │
│      enabled: true                                                           │
│      address: ":8080"                                                        │
│      cors:                                                                   │
│        allowed_origins: ["*"]                                                │
│        allowed_methods: ["GET", "POST", "PUT", "DELETE"]                     │
│      rate_limit:                                                             │
│        requests_per_second: 100                                              │
│        burst: 200                                                            │
│                                                                              │
│    mcp:                                                                      │
│      enabled: true                                                           │
│      transport: "stdio"  # stdio | sse | websocket                          │
│      name: "reasoning-bank"                                                  │
│      version: "1.0.0"                                                        │
│                                                                              │
│    auth:                                                                     │
│      enabled: false                                                          │
│      type: "api_key"  # api_key | jwt | mtls                                │
│      api_keys: []                                                            │
│                                                                              │
│    observability:                                                            │
│      metrics:                                                                │
│        enabled: true                                                         │
│        endpoint: "/metrics"                                                  │
│      tracing:                                                                │
│        enabled: false                                                        │
│        exporter: "jaeger"                                                    │
│        endpoint: ""                                                          │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 7.6 Transport Layer — сводка

| Интерфейс | Use Case | Преимущества |
|-----------|----------|--------------|
| **Go SDK** | Go приложения, максимальная производительность | Zero network overhead, type safety |
| **gRPC** | Микросервисы, polyglot окружения | Streaming, codegen, высокая производительность |
| **REST** | Web интеграции, простые клиенты | Универсальность, простота отладки |
| **MCP** | Claude, Cursor, AI-агенты | Нативная интеграция с LLM-инструментами |

---

## Секция 8: Application Layer — IntentParser Adapter

Application Layer — это доменная надстройка над универсальным Core. Для твоего use-case это IntentParser Adapter для DPI Network Analytics Assistant.

### 8.1 Application Layer Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    IntentParser Adapter Architecture                         │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                      Orchestrator Agent                              │    │
│  │                    (existing component)                              │    │
│  └──────────────────────────────┬──────────────────────────────────────┘    │
│                                 │                                            │
│                                 ▼                                            │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                    IntentParser Adapter                              │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  │    │
│  │  │   Domain    │  │   Pattern   │  │  Feedback   │  │    Seed     │  │    │
│  │  │  Registry   │  │  Formatter  │  │   Binder    │  │   Loader    │  │    │
│  │  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘  │    │
│  │         │                │                │                │         │    │
│  │         │                │                │                │         │    │
│  │  ┌──────┴────────────────┴────────────────┴────────────────┴──────┐  │    │
│  │  │                    Adapter Core                                 │  │    │
│  │  │                                                                 │  │    │
│  │  │  • Maps domain concepts to Core Pattern schema                  │  │    │
│  │  │  • Translates IntentParser JSON to Trajectory                   │  │    │
│  │  │  • Formats retrieved patterns for prompt injection              │  │    │
│  │  │  • Routes feedback signals from various sources                 │  │    │
│  │  └─────────────────────────────────────────────────────────────────┘  │    │
│  │                                                                       │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                     Core ReasoningBank                               │    │
│  │              (universal, domain-agnostic)                            │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 8.2 Domain Registry — определение доменов

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Domain Registry                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Домены для IntentParser:                                                   │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ policy                                                               │    │
│  │ ────────                                                             │    │
│  │ description: "Firewall/traffic policy rules"                         │    │
│  │ intent_types:                                                        │    │
│  │   - policy_create                                                    │    │
│  │   - policy_update                                                    │    │
│  │   - policy_delete                                                    │    │
│  │   - policy_list                                                      │    │
│  │ key_fields: [APPLICATION, SUB_PROTOCOL, SRC_IP, DST_IP, action]      │    │
│  │ validation_schema: PolicyRuleSchema                                  │    │
│  │ executor: PolicyExecutor                                             │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ clickhouse                                                           │    │
│  │ ───────────                                                          │    │
│  │ description: "Analytics queries to ClickHouse"                       │    │
│  │ intent_types:                                                        │    │
│  │   - analytics_query                                                  │    │
│  │   - top_n_query                                                      │    │
│  │   - aggregation_query                                                │    │
│  │   - time_series_query                                                │    │
│  │ key_fields: [metrics, dimensions, filters, time_range, group_by]     │    │
│  │ validation_schema: ClickHouseQuerySchema                             │    │
│  │ executor: ClickHouseExecutor                                         │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ prometheus                                                           │    │
│  │ ───────────                                                          │    │
│  │ description: "Monitoring metrics queries"                            │    │
│  │ intent_types:                                                        │    │
│  │   - metric_query                                                     │    │
│  │   - alert_check                                                      │    │
│  │ key_fields: [metric_name, labels, range, step]                       │    │
│  │ validation_schema: PromQuerySchema                                   │    │
│  │ executor: PrometheusExecutor                                         │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ meta                                                                 │    │
│  │ ─────                                                                │    │
│  │ description: "Cross-domain parsing strategies"                       │    │
│  │ intent_types:                                                        │    │
│  │   - clarification                                                    │    │
│  │   - multi_step                                                       │    │
│  │   - follow_up                                                        │    │
│  │ key_fields: [dependencies, disambiguation, context_refs]             │    │
│  │ validation_schema: MetaSchema                                        │    │
│  │ executor: null (handled by orchestrator)                             │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ combined                                                             │    │
│  │ ─────────                                                            │    │
│  │ description: "Multi-domain requests"                                 │    │
│  │ intent_types:                                                        │    │
│  │   - combined_query                                                   │    │
│  │ key_fields: [sub_queries, execution_order, dependencies]             │    │
│  │ validation_schema: CombinedQuerySchema                               │    │
│  │ executor: CombinedExecutor                                           │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 8.3 IntentParser Pattern Schema (расширение Core)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    IntentParser Pattern Schema Extension                     │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Core Pattern (base)                                                         │
│       │                                                                      │
│       └──► IntentParserPattern (extension)                                  │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ IntentParserPattern extends Pattern                                  │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  // Inherited from Core Pattern:                                     │    │
│  │  // id, version, pattern_type, domain, tags, title, description,     │    │
│  │  // reasoning, content, keywords, confidence, etc.                   │    │
│  │                                                                       │    │
│  │  // Domain-specific extensions:                                      │    │
│  │                                                                       │    │
│  │  intent_types: []string                                              │    │
│  │  // Which intent types this pattern applies to                       │    │
│  │  // e.g., ["policy_create", "policy_update"]                         │    │
│  │                                                                       │    │
│  │  trigger_condition: TriggerCondition {                               │    │
│  │    description: string    // human-readable condition                │    │
│  │    keywords: []string     // trigger keywords                        │    │
│  │    context_hints: []string // contextual signals                     │    │
│  │    field_refs: []string   // referenced schema fields                │    │
│  │  }                                                                   │    │
│  │                                                                       │    │
│  │  action_template: ActionTemplate? {                                  │    │
│  │    field: string          // target field in output JSON             │    │
│  │    operation: string      // EQ, CONTAINS, SUBNET, etc.              │    │
│  │    value_pattern: string  // template like "{APP_NAME} Call"         │    │
│  │  }                                                                   │    │
│  │                                                                       │    │
│  │  anti_pattern: AntiPattern? {                                        │    │
│  │    description: string                                               │    │
│  │    wrong_example: Example                                            │    │
│  │    why_wrong: string                                                 │    │
│  │  }                                                                   │    │
│  │                                                                       │    │
│  │  examples: []Example {                                               │    │
│  │    input: string          // user query                              │    │
│  │    correct_output: JSON   // expected JSON fragment                  │    │
│  │    explanation: string?   // why this is correct                     │    │
│  │  }                                                                   │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Mapping to Core Pattern                                              │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  IntentParserPattern           →    Core Pattern                     │    │
│  │  ─────────────────────────────────────────────────────────────────   │    │
│  │  domain                        →    domain                           │    │
│  │  intent_types                  →    tags                             │    │
│  │  trigger_condition.keywords    →    keywords                         │    │
│  │  trigger_condition             →    conditions (serialized)          │    │
│  │  action_template               →    content (part of)                │    │
│  │  anti_pattern                  →    content (part of, if negative)   │    │
│  │  examples                      →    examples                         │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 8.4 Pattern Formatter — форматирование для промпта

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Pattern Formatter                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Назначение: Преобразовать Core Patterns в секцию промпта для LLM           │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Input: []Pattern (retrieved from Core)                               │    │
│  │ Output: Formatted string for prompt injection                        │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Formatting Template                                                  │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  ## LEARNED STRATEGIES                                               │    │
│  │                                                                       │    │
│  │  The following strategies are based on past experience.              │    │
│  │  Apply them when relevant to the current request.                    │    │
│  │                                                                       │    │
│  │  {{range .Patterns}}                                                 │    │
│  │  ### {{if eq .Type "positive"}}✓{{else if eq .Type "negative"}}✗     │    │
│  │      {{else}}⚙{{end}} {{.Title}}                                     │    │
│  │                                                                       │    │
│  │  **When:** {{.TriggerCondition.Description}}                         │    │
│  │  **Strategy:** {{.Reasoning}}                                        │    │
│  │                                                                       │    │
│  │  {{if .ActionTemplate}}                                              │    │
│  │  **Action:** Use `{{.ActionTemplate.Field}}` with                    │    │
│  │  `{{.ActionTemplate.Operation}}` → `{{.ActionTemplate.ValuePattern}}`│    │
│  │  {{end}}                                                             │    │
│  │                                                                       │    │
│  │  {{if .AntiPattern}}                                                 │    │
│  │  **Avoid:** {{.AntiPattern.Description}}                             │    │
│  │  {{end}}                                                             │    │
│  │                                                                       │    │
│  │  {{if .Examples}}                                                    │    │
│  │  **Example:**                                                        │    │
│  │  Input: "{{(index .Examples 0).Input}}"                              │    │
│  │  Output: `{{(index .Examples 0).CorrectOutput | json}}`              │    │
│  │  {{end}}                                                             │    │
│  │                                                                       │    │
│  │  ---                                                                 │    │
│  │  {{end}}                                                             │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Formatting Options                                                   │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  format: "full" | "compact" | "minimal"                              │    │
│  │                                                                       │    │
│  │  full:     Title + When + Strategy + Action + Avoid + Example        │    │
│  │  compact:  Title + Strategy + Example                                │    │
│  │  minimal:  Title + Strategy (one-liner)                              │    │
│  │                                                                       │    │
│  │  max_tokens: int  // truncate if exceeds                             │    │
│  │  max_patterns: int // limit number of patterns                       │    │
│  │                                                                       │    │
│  │  order:                                                              │    │
│  │    1. Positive patterns (how to do it right)                         │    │
│  │    2. Default patterns (what to assume)                              │    │
│  │    3. Negative patterns (what to avoid)                              │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Example Output                                                       │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  ## LEARNED STRATEGIES                                               │    │
│  │                                                                       │    │
│  │  ### ✓ APPLICATION vs SUB_PROTOCOL для звонков                       │    │
│  │                                                                       │    │
│  │  **When:** User asks to block "calls" or "звонки" for an app         │    │
│  │  **Strategy:** Calls are a feature inside an app, not the app        │    │
│  │  itself. Use SUB_PROTOCOL for precise blocking while keeping         │    │
│  │  other features accessible.                                          │    │
│  │                                                                       │    │
│  │  **Action:** Use `SUB_PROTOCOL` with `EQ` → `{APP_NAME} Call`        │    │
│  │                                                                       │    │
│  │  **Avoid:** Don't use APPLICATION — it blocks the entire app         │    │
│  │                                                                       │    │
│  │  **Example:**                                                        │    │
│  │  Input: "заблокируй звонки в WhatsApp"                               │    │
│  │  Output: `{"field": "SUB_PROTOCOL", "op": "EQ",                       │    │
│  │           "value": "WhatsApp Call"}`                                 │    │
│  │                                                                       │    │
│  │  ---                                                                 │    │
│  │                                                                       │    │
│  │  ### ⚙ Дефолтный limit для top-N запросов                            │    │
│  │                                                                       │    │
│  │  **When:** User asks for "top apps" without specifying count         │    │
│  │  **Strategy:** Default to 10 items when count not specified          │    │
│  │                                                                       │    │
│  │  ---                                                                 │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 8.5 Feedback Binder — маршрутизация сигналов

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                            Feedback Binder                                   │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Назначение: Связать внешние источники feedback с Core Learning Engine      │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Signal Sources                                                       │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  ┌─────────────────┐                                                 │    │
│  │  │ UI Buttons      │  User clicks 👍 or 👎 in chat interface         │    │
│  │  │                 │                                                 │    │
│  │  │ Event:          │  {                                              │    │
│  │  │   type: "user_  │    trajectory_id: "uuid",                       │    │
│  │  │         explicit│    sentiment: "positive" | "negative",          │    │
│  │  │   "              │    timestamp: "2025-01-08T..."                  │    │
│  │  │                 │  }                                              │    │
│  │  │                 │                                                 │    │
│  │  │ Binding:        │  FeedbackSignal {                               │    │
│  │  │                 │    Source: FeedbackUserExplicit,                │    │
│  │  │                 │    Sentiment: from event,                       │    │
│  │  │                 │    Weight: 1.0                                  │    │
│  │  │                 │  }                                              │    │
│  │  └─────────────────┘                                                 │    │
│  │                                                                       │    │
│  │  ┌─────────────────┐                                                 │    │
│  │  │ Schema          │  JSON validation result from parser output      │    │
│  │  │ Validation      │                                                 │    │
│  │  │                 │  Event:                                         │    │
│  │  │                 │  {                                              │    │
│  │  │   type: "valid- │    trajectory_id: "uuid",                       │    │
│  │  │         ation"  │    valid: true | false,                         │    │
│  │  │                 │    errors: ["field X missing", ...]             │    │
│  │  │                 │  }                                              │    │
│  │  │                 │                                                 │    │
│  │  │ Binding:        │  FeedbackSignal {                               │    │
│  │  │                 │    Source: FeedbackValidation,                  │    │
│  │  │                 │    Sentiment: valid ? Positive : Negative,      │    │
│  │  │                 │    Weight: 0.6,                                 │    │
│  │  │                 │    Details: { errors: [...] }                   │    │
│  │  │                 │  }                                              │    │
│  │  └─────────────────┘                                                 │    │
│  │                                                                       │    │
│  │  ┌─────────────────┐                                                 │    │
│  │  │ Execution       │  Result from PolicyExecutor, ClickHouse, etc.   │    │
│  │  │ Result          │                                                 │    │
│  │  │                 │  Event:                                         │    │
│  │  │                 │  {                                              │    │
│  │  │   type: "exec-  │    trajectory_id: "uuid",                       │    │
│  │  │         ution"  │    success: true | false,                       │    │
│  │  │                 │    error_type: "connection" | "syntax" | ...,   │    │
│  │  │                 │    error_message: "..."                         │    │
│  │  │                 │  }                                              │    │
│  │  │                 │                                                 │    │
│  │  │ Binding:        │  FeedbackSignal {                               │    │
│  │  │                 │    Source: FeedbackExecution,                   │    │
│  │  │                 │    Sentiment: success ? Positive : Negative,    │    │
│  │  │                 │    Weight: 0.8,                                 │    │
│  │  │                 │    Details: { error_type, error_message }       │    │
│  │  │                 │  }                                              │    │
│  │  └─────────────────┘                                                 │    │
│  │                                                                       │    │
│  │  ┌─────────────────┐                                                 │    │
│  │  │ Implicit        │  User behavior analysis                         │    │
│  │  │ Behavior        │                                                 │    │
│  │  │                 │  Signals:                                       │    │
│  │  │   type: "impli- │  • User continued conversation → positive      │    │
│  │  │         cit"    │  • User rephrased same request → negative      │    │
│  │  │                 │  • User asked for clarification → neutral       │    │
│  │  │                 │  • No follow-up (session ended) → weak positive │    │
│  │  │                 │                                                 │    │
│  │  │ Binding:        │  FeedbackSignal {                               │    │
│  │  │                 │    Source: FeedbackUserImplicit,                │    │
│  │  │                 │    Sentiment: inferred,                         │    │
│  │  │                 │    Weight: 0.4                                  │    │
│  │  │                 │  }                                              │    │
│  │  └─────────────────┘                                                 │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Event Flow                                                           │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  External Event                                                      │    │
│  │       │                                                              │    │
│  │       ▼                                                              │    │
│  │  ┌─────────────┐                                                     │    │
│  │  │ Event Queue │  Redis / Kafka / In-memory                          │    │
│  │  │ (optional)  │                                                     │    │
│  │  └──────┬──────┘                                                     │    │
│  │         │                                                            │    │
│  │         ▼                                                            │    │
│  │  ┌─────────────┐                                                     │    │
│  │  │ Feedback    │  Maps external event to FeedbackSignal              │    │
│  │  │ Binder      │                                                     │    │
│  │  └──────┬──────┘                                                     │    │
│  │         │                                                            │    │
│  │         ▼                                                            │    │
│  │  ┌─────────────┐                                                     │    │
│  │  │ Core        │  bank.AddFeedback(trajID, signal)                   │    │
│  │  │ Learning    │                                                     │    │
│  │  │ Engine      │                                                     │    │
│  │  └─────────────┘                                                     │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 8.6 Seed Loader — начальные паттерны

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                             Seed Loader                                      │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Назначение: Загрузка начальных паттернов при инициализации системы         │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Seed Pattern Categories                                              │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  1. From Documentation Examples                                      │    │
│  │     • Примеры из промпта IntentParser                                │    │
│  │     • Примеры из API документации                                    │    │
│  │     • Примеры из схем данных                                         │    │
│  │                                                                       │    │
│  │  2. From Manual Testing                                              │    │
│  │     • Паттерны из ручного QA                                         │    │
│  │     • Известные edge cases                                           │    │
│  │     • Типичные ошибки пользователей                                  │    │
│  │                                                                       │    │
│  │  3. Domain Knowledge                                                 │    │
│  │     • Бизнес-правила ("block = DROP, allow = PASS")                  │    │
│  │     • Терминология домена                                            │    │
│  │     • Соглашения именования                                          │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Example Seed Patterns (Policy Domain)                                │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  // Positive: How to do it right                                     │    │
│  │  {                                                                   │    │
│  │    pattern_type: "positive",                                         │    │
│  │    domain: "policy",                                                 │    │
│  │    intent_types: ["policy_create", "policy_update"],                 │    │
│  │    title: "APPLICATION vs SUB_PROTOCOL для звонков",                 │    │
│  │    trigger_condition: {                                              │    │
│  │      description: "Блокировка звонков конкретного приложения",       │    │
│  │      keywords: ["звонки", "calls", "voip", "голосовые"],             │    │
│  │      context_hints: ["block", "заблокировать", "запретить"]          │    │
│  │    },                                                                │    │
│  │    reasoning: "Звонки — функция внутри приложения. SUB_PROTOCOL      │    │
│  │               позволяет заблокировать только звонки, сохранив        │    │
│  │               доступ к сообщениям и другим функциям.",               │    │
│  │    action_template: {                                                │    │
│  │      field: "SUB_PROTOCOL",                                          │    │
│  │      operation: "EQ",                                                │    │
│  │      value_pattern: "{APP_NAME} Call"                                │    │
│  │    },                                                                │    │
│  │    anti_pattern: {                                                   │    │
│  │      description: "Не используй APPLICATION для блокировки звонков", │    │
│  │      wrong_example: {                                                │    │
│  │        input: "заблокируй звонки в WhatsApp",                        │    │
│  │        wrong_output: {"field": "APPLICATION", "value": "WhatsApp"}   │    │
│  │      },                                                              │    │
│  │      why_wrong: "Заблокирует ВСЁ приложение, включая сообщения"      │    │
│  │    },                                                                │    │
│  │    examples: [{                                                      │    │
│  │      input: "заблокируй звонки в WhatsApp",                          │    │
│  │      correct_output: {                                               │    │
│  │        "field": "SUB_PROTOCOL",                                      │    │
│  │        "op": "EQ",                                                   │    │
│  │        "value": "WhatsApp Call"                                      │    │
│  │      }                                                               │    │
│  │    }],                                                               │    │
│  │    confidence: 0.9,                                                  │    │
│  │    source_type: "seed"                                               │    │
│  │  }                                                                   │    │
│  │                                                                       │    │
│  │  // Negative: What to avoid                                          │    │
│  │  {                                                                   │    │
│  │    pattern_type: "negative",                                         │    │
│  │    domain: "policy",                                                 │    │
│  │    intent_types: ["policy_create"],                                  │    │
│  │    title: "Не использовать placeholders в filters",                  │    │
│  │    trigger_condition: {                                              │    │
│  │      description: "Запрос требует конкретного значения,              │    │
│  │                    которое неизвестно",                              │    │
│  │      keywords: ["top", "самый", "главный", "основной"]               │    │
│  │    },                                                                │    │
│  │    reasoning: "Система не может выполнить правило с placeholder'ом   │    │
│  │               типа TOP_USER или UNKNOWN. Если значение неизвестно,   │    │
│  │               нужно запросить clarification.",                       │    │
│  │    anti_pattern: {                                                   │    │
│  │      description: "Placeholder в значении фильтра",                  │    │
│  │      wrong_example: {                                                │    │
│  │        input: "заблокируй самого активного пользователя",            │    │
│  │        wrong_output: {"field": "USER", "value": "TOP_USER"}          │    │
│  │      },                                                              │    │
│  │      why_wrong: "TOP_USER — невалидное значение для фильтра"         │    │
│  │    },                                                                │    │
│  │    confidence: 0.95,                                                 │    │
│  │    source_type: "seed"                                               │    │
│  │  }                                                                   │    │
│  │                                                                       │    │
│  │  // Default: What to assume                                          │    │
│  │  {                                                                   │    │
│  │    pattern_type: "default",                                          │    │
│  │    domain: "clickhouse",                                             │    │
│  │    intent_types: ["top_n_query"],                                    │    │
│  │    title: "Дефолтный limit для top-N запросов",                      │    │
│  │    trigger_condition: {                                              │    │
│  │      description: "Top-N запрос без указания количества",            │    │
│  │      keywords: ["top", "топ", "лучшие", "первые"],                   │    │
│  │      context_hints: ["приложения", "пользователи", "apps", "users"]  │    │
│  │    },                                                                │    │
│  │    reasoning: "Если количество не указано, использовать limit: 10    │    │
│  │               как разумное значение по умолчанию.",                  │    │
│  │    action_template: {                                                │    │
│  │      field: "limit",                                                 │    │
│  │      operation: "SET",                                               │    │
│  │      value_pattern: "10"                                             │    │
│  │    },                                                                │    │
│  │    confidence: 0.85,                                                 │    │
│  │    source_type: "seed"                                               │    │
│  │  }                                                                   │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ Loading Strategy                                                     │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  1. Check if collection exists and has patterns                      │    │
│  │  2. If empty:                                                        │    │
│  │     • Load all seed patterns from config/embedded files              │    │
│  │     • Generate embeddings                                            │    │
│  │     • Store with source_type: "seed"                                 │    │
│  │  3. If not empty:                                                    │    │
│  │     • Compare seed versions                                          │    │
│  │     • Add new seeds (don't overwrite learned)                        │    │
│  │     • Update seed patterns if version changed                        │    │
│  │                                                                       │    │
│  │  Seed files location:                                                │    │
│  │  • /config/seeds/policy.yaml                                         │    │
│  │  • /config/seeds/clickhouse.yaml                                     │    │
│  │  • /config/seeds/prometheus.yaml                                     │    │
│  │  • /config/seeds/meta.yaml                                           │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 8.7 Integration Flow — полный цикл

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    Complete Integration Flow                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  User: "Заблокируй звонки в телеграме для подсети 192.168.1.0/24"           │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ STEP 1: Orchestrator receives request                                │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ STEP 2: IntentParser Adapter retrieves patterns                      │    │
│  │                                                                       │    │
│  │  adapter.RetrievePatterns(ctx, RetrieveRequest{                      │    │
│  │    Query: "Заблокируй звонки в телеграме для подсети 192.168.1.0/24",│    │
│  │    Domain: "policy",                                                 │    │
│  │    TopK: 5,                                                          │    │
│  │  })                                                                  │    │
│  │                                                                       │    │
│  │  Retrieved:                                                          │    │
│  │  • [positive] APPLICATION vs SUB_PROTOCOL для звонков (0.91)         │    │
│  │  • [positive] Структура AND для разных атрибутов (0.84)              │    │
│  │  • [default] Дефолтные значения для нового правила (0.79)            │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ STEP 3: Format patterns for prompt                                   │    │
│  │                                                                       │    │
│  │  formattedPatterns := adapter.FormatPatterns(patterns, FormatOpts{   │    │
│  │    Format: "full",                                                   │    │
│  │    MaxTokens: 1000,                                                  │    │
│  │  })                                                                  │    │
│  │                                                                       │    │
│  │  Output: "## LEARNED STRATEGIES\n\n### ✓ APPLICATION vs ..."         │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ STEP 4: Build final prompt and call LLM                              │    │
│  │                                                                       │    │
│  │  prompt := basePrompt + formattedPatterns + userQuery                │    │
│  │  response := llm.Complete(prompt)                                    │    │
│  │                                                                       │    │
│  │  Parsed JSON: { "domain": "policy", "data_queries": [...] }          │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ STEP 5: Record trajectory                                            │    │
│  │                                                                       │    │
│  │  trajectoryID := adapter.RecordTrajectory(ctx, Trajectory{           │    │
│  │    Query: userQuery,                                                 │    │
│  │    Response: jsonResponse,                                           │    │
│  │    RetrievedPatterns: patternIDs,                                    │    │
│  │    Context: dialogContext,                                           │    │
│  │  })                                                                  │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ STEP 6: Validate schema                                              │    │
│  │                                                                       │    │
│  │  validationResult := validator.Validate(jsonResponse, PolicySchema)  │    │
│  │  adapter.AddFeedback(trajectoryID, ValidationFeedback{               │    │
│  │    Valid: true,                                                      │    │
│  │    Errors: [],                                                       │    │
│  │  })                                                                  │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ STEP 7: Execute                                                      │    │
│  │                                                                       │    │
│  │  executionResult := executor.Execute(parsedQuery)                    │    │
│  │  adapter.AddFeedback(trajectoryID, ExecutionFeedback{                │    │
│  │    Success: true,                                                    │    │
│  │    Result: { ruleID: 47 },                                           │    │
│  │  })                                                                  │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ STEP 8: User feedback (async)                                        │    │
│  │                                                                       │    │
│  │  // User clicks 👍 in UI                                             │    │
│  │  adapter.AddFeedback(trajectoryID, UserFeedback{                     │    │
│  │    Sentiment: "positive",                                            │    │
│  │  })                                                                  │    │
│  └───────────────────────────────┬─────────────────────────────────────┘    │
│                                  │                                           │
│                                  ▼                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ STEP 9: Learning (async, background)                                 │    │
│  │                                                                       │    │
│  │  // Core automatically:                                              │    │
│  │  // • Aggregates feedback signals                                    │    │
│  │  // • Determines outcome: SUCCESS                                    │    │
│  │  // • Updates confidence of used patterns (0.91 → 0.93)              │    │
│  │  // • Optionally extracts new patterns if trajectory is novel        │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 8.8 Application Layer — сводка компонентов

| Компонент | Назначение | Зависимости |
|-----------|------------|-------------|
| **DomainRegistry** | Регистрация и конфигурация доменов | Config files |
| **PatternFormatter** | Форматирование паттернов для промпта | Core Patterns |
| **FeedbackBinder** | Маршрутизация внешних сигналов | Event sources |
| **SeedLoader** | Загрузка начальных паттернов | Seed files |
| **IntentParserAdapter** | Фасад для интеграции с Orchestrator | All above |

---

## Секция 9: Этапы реализации

Разработка разделена на три этапа: от минимального рабочего продукта до полной функциональности с продвинутыми возможностями.

### 9.1 Overview этапов

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                          Implementation Roadmap                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                                                                       │    │
│  │   PHASE 1              PHASE 2                PHASE 3                │    │
│  │   Foundation           Learning Loop          Advanced Scaling       │    │
│  │   (3-4 недели)         (3-4 недели)           (4-5 недель)           │    │
│  │                                                                       │    │
│  │   ┌─────────┐          ┌─────────┐            ┌─────────┐            │    │
│  │   │ Storage │          │ Feedback│            │  MaTTS  │            │    │
│  │   │ + CRUD  │    →     │ + Judge │      →     │ + SCEC  │            │    │
│  │   │+Retrieve│          │+Extract │            │+Contrast│            │    │
│  │   └─────────┘          └─────────┘            └─────────┘            │    │
│  │                                                                       │    │
│  │   Результат:           Результат:             Результат:             │    │
│  │   Работающий           Самообучающаяся        Максимальное           │    │
│  │   retrieval            система                качество               │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  Cumulative Features:                                                        │
│  ─────────────────────────────────────────────────────────────────────────  │
│                                                                              │
│  Phase 1: ████████░░░░░░░░░░░░░░░░░░░░  Core Memory + Retrieval             │
│  Phase 2: ████████████████░░░░░░░░░░░░  + Learning + Feedback               │
│  Phase 3: ████████████████████████████  + Scaling + Verification            │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

### 9.2 PHASE 1: Foundation (3-4 недели)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                     PHASE 1: Foundation                                      │
│                     Цель: Работающий retrieval с seed-паттернами            │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ SCOPE                                                                │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  Core Layer:                                                         │    │
│  │  ✓ Pattern schema (full structure)                                   │    │
│  │  ✓ Qdrant storage integration                                        │    │
│  │  ✓ CRUD operations (Store, Get, Update, Delete, List)                │    │
│  │  ✓ Retriever (embedding search + basic ranking)                      │    │
│  │  ✓ Basic consolidation (merge similar patterns)                      │    │
│  │  ✗ Pattern Links (deferred to Phase 2)                               │    │
│  │                                                                       │    │
│  │  Provider Layer:                                                     │    │
│  │  ✓ EmbeddingProvider interface                                       │    │
│  │  ✓ OpenAI embedding implementation                                   │    │
│  │  ✓ Ollama embedding implementation                                   │    │
│  │  ✗ LLMProvider (not needed yet)                                      │    │
│  │  ✗ Provider Manager failover (basic single-provider)                 │    │
│  │                                                                       │    │
│  │  Transport Layer:                                                    │    │
│  │  ✓ Go SDK (embedded library) — full interface                        │    │
│  │  ✓ gRPC server (core endpoints)                                      │    │
│  │  ✓ REST gateway (auto-generated)                                     │    │
│  │  ✗ MCP server (deferred to Phase 2)                                  │    │
│  │                                                                       │    │
│  │  Application Layer (IntentParser):                                   │    │
│  │  ✓ Domain Registry (policy, clickhouse, prometheus, meta)            │    │
│  │  ✓ Pattern Formatter (full, compact, minimal)                        │    │
│  │  ✓ Seed Loader (load from YAML files)                                │    │
│  │  ✓ IntentParserAdapter (retrieve + format)                           │    │
│  │  ✗ Feedback Binder (deferred to Phase 2)                             │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ DELIVERABLES                                                         │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  1. Go module: github.com/yourorg/reasoningbank                      │    │
│  │     ├── /pkg/core          # Core interfaces and types               │    │
│  │     ├── /pkg/storage       # Qdrant implementation                   │    │
│  │     ├── /pkg/providers     # Embedding providers                     │    │
│  │     ├── /pkg/retriever     # Retrieval logic                         │    │
│  │     ├── /pkg/transport     # gRPC + REST servers                     │    │
│  │     ├── /pkg/adapters      # IntentParser adapter                    │    │
│  │     └── /cmd/server        # Standalone server binary                │    │
│  │                                                                       │    │
│  │  2. Docker image: reasoningbank:phase1                               │    │
│  │                                                                       │    │
│  │  3. Seed patterns:                                                   │    │
│  │     • 20-30 policy patterns                                          │    │
│  │     • 10-15 clickhouse patterns                                      │    │
│  │     • 5-10 prometheus patterns                                       │    │
│  │     • 5-10 meta patterns                                             │    │
│  │                                                                       │    │
│  │  4. Documentation:                                                   │    │
│  │     • API reference (protobuf + OpenAPI)                             │    │
│  │     • Integration guide                                              │    │
│  │     • Seed pattern authoring guide                                   │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ ARCHITECTURE (Phase 1)                                               │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │                      ┌─────────────────┐                             │    │
│  │                      │  Orchestrator   │                             │    │
│  │                      │     Agent       │                             │    │
│  │                      └────────┬────────┘                             │    │
│  │                               │                                      │    │
│  │                               ▼                                      │    │
│  │                      ┌─────────────────┐                             │    │
│  │                      │  IntentParser   │                             │    │
│  │                      │    Adapter      │                             │    │
│  │                      └────────┬────────┘                             │    │
│  │                               │                                      │    │
│  │          ┌────────────────────┼────────────────────┐                 │    │
│  │          │                    │                    │                 │    │
│  │          ▼                    ▼                    ▼                 │    │
│  │   ┌────────────┐      ┌────────────┐      ┌────────────┐            │    │
│  │   │  Retrieve  │      │   Store    │      │   Format   │            │    │
│  │   │  Patterns  │      │  (manual)  │      │  Patterns  │            │    │
│  │   └─────┬──────┘      └─────┬──────┘      └────────────┘            │    │
│  │         │                   │                                        │    │
│  │         └─────────┬─────────┘                                        │    │
│  │                   │                                                  │    │
│  │                   ▼                                                  │    │
│  │           ┌─────────────┐        ┌─────────────┐                    │    │
│  │           │  Retriever  │───────▶│   Qdrant    │                    │    │
│  │           │  + Ranker   │        │             │                    │    │
│  │           └──────┬──────┘        └─────────────┘                    │    │
│  │                  │                                                   │    │
│  │                  ▼                                                   │    │
│  │           ┌─────────────┐                                           │    │
│  │           │  Embedding  │                                           │    │
│  │           │  Provider   │                                           │    │
│  │           │(OpenAI/Ollama)                                          │    │
│  │           └─────────────┘                                           │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ MILESTONES                                                           │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  Week 1:                                                             │    │
│  │  ├── Project setup (Go modules, CI/CD, linting)                      │    │
│  │  ├── Core types and interfaces definition                            │    │
│  │  ├── Qdrant storage implementation                                   │    │
│  │  └── Basic CRUD operations                                           │    │
│  │                                                                       │    │
│  │  Week 2:                                                             │    │
│  │  ├── EmbeddingProvider interface                                     │    │
│  │  ├── OpenAI + Ollama implementations                                 │    │
│  │  ├── Retriever with vector search                                    │    │
│  │  └── Multi-factor ranking                                            │    │
│  │                                                                       │    │
│  │  Week 3:                                                             │    │
│  │  ├── gRPC service definition                                         │    │
│  │  ├── gRPC server implementation                                      │    │
│  │  ├── REST gateway setup                                              │    │
│  │  └── IntentParser Adapter (retrieve + format)                        │    │
│  │                                                                       │    │
│  │  Week 4:                                                             │    │
│  │  ├── Seed Loader implementation                                      │    │
│  │  ├── Create 50+ seed patterns                                        │    │
│  │  ├── Integration testing                                             │    │
│  │  ├── Documentation                                                   │    │
│  │  └── Docker packaging                                                │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ SUCCESS CRITERIA                                                     │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  ✓ Retrieval latency < 50ms (p95)                                    │    │
│  │  ✓ Seed patterns loaded successfully on startup                      │    │
│  │  ✓ Integration with existing Orchestrator works                      │    │
│  │  ✓ Manual A/B test shows improvement vs no-patterns baseline         │    │
│  │  ✓ All gRPC/REST endpoints functional                                │    │
│  │  ✓ Unit test coverage > 70%                                          │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

### 9.3 PHASE 2: Learning Loop (3-4 недели)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                     PHASE 2: Learning Loop                                   │
│                     Цель: Самообучающаяся система                           │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ SCOPE                                                                │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  Core Layer — Learning Engine:                                       │    │
│  │  ✓ Trajectory schema and storage                                     │    │
│  │  ✓ FeedbackSignal aggregation                                        │    │
│  │  ✓ Judge (Rule-based + LLM hybrid)                                   │    │
│  │  ✓ Extractor (extract patterns from trajectories)                    │    │
│  │  ✓ Merger (merge similar patterns, Bayesian confidence)              │    │
│  │  ✓ Pattern Links (CRUD + link expansion in retrieval)                │    │
│  │  ✓ Decay Manager (reduce confidence of unused patterns)              │    │
│  │                                                                       │    │
│  │  Provider Layer:                                                     │    │
│  │  ✓ LLMProvider interface                                             │    │
│  │  ✓ OpenAI, Anthropic, Ollama implementations                         │    │
│  │  ✓ Provider Manager (failover, rate limiting)                        │    │
│  │  ✓ Cost tracking                                                     │    │
│  │                                                                       │    │
│  │  Transport Layer:                                                    │    │
│  │  ✓ MCP Server (tools, resources, prompts)                            │    │
│  │  ✓ Streaming endpoints for extraction progress                       │    │
│  │  ✓ WebSocket support (optional)                                      │    │
│  │                                                                       │    │
│  │  Application Layer (IntentParser):                                   │    │
│  │  ✓ Feedback Binder (all 4 signal sources)                            │    │
│  │  ✓ Trajectory recording integration                                  │    │
│  │  ✓ Async learning pipeline                                           │    │
│  │  ✓ Domain-specific extraction prompts                                │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ DELIVERABLES                                                         │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  1. Extended Go module:                                              │    │
│  │     ├── /pkg/learning      # Judge, Extractor, Merger                │    │
│  │     ├── /pkg/links         # Pattern Links management                │    │
│  │     ├── /pkg/providers/llm # LLM providers                           │    │
│  │     └── /pkg/transport/mcp # MCP server                              │    │
│  │                                                                       │    │
│  │  2. UI Integration:                                                  │    │
│  │     • 👍/👎 button event handler                                     │    │
│  │     • Feedback API endpoint                                          │    │
│  │                                                                       │    │
│  │  3. Background workers:                                              │    │
│  │     • Extraction worker (process pending trajectories)               │    │
│  │     • Decay worker (periodic confidence decay)                       │    │
│  │     • Consolidation worker (merge duplicates)                        │    │
│  │                                                                       │    │
│  │  4. Monitoring:                                                      │    │
│  │     • Prometheus metrics                                             │    │
│  │     • Grafana dashboard                                              │    │
│  │     • Learning rate tracking                                         │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ ARCHITECTURE (Phase 2)                                               │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │       User Request                                                   │    │
│  │            │                                                         │    │
│  │            ▼                                                         │    │
│  │   ┌─────────────────┐         ┌─────────────────┐                   │    │
│  │   │  IntentParser   │────────▶│    Retriever    │                   │    │
│  │   │    Adapter      │         │                 │                   │    │
│  │   └────────┬────────┘         └─────────────────┘                   │    │
│  │            │                                                         │    │
│  │            ▼                                                         │    │
│  │   ┌─────────────────┐                                               │    │
│  │   │  LLM Generate   │                                               │    │
│  │   │    Response     │                                               │    │
│  │   └────────┬────────┘                                               │    │
│  │            │                                                         │    │
│  │            ▼                                                         │    │
│  │   ┌─────────────────┐                                               │    │
│  │   │    Record       │                                               │    │
│  │   │   Trajectory    │◀──────────────────────────────┐               │    │
│  │   └────────┬────────┘                               │               │    │
│  │            │                                        │               │    │
│  │    ┌───────┴───────┬────────────────┬──────────────┐│               │    │
│  │    ▼               ▼                ▼              ▼│               │    │
│  │ ┌──────┐      ┌──────┐        ┌──────┐      ┌──────┐│               │    │
│  │ │Schema│      │Execu-│        │ User │      │Impli-││               │    │
│  │ │Valid.│      │tion  │        │  👍👎 │      │ cit  ││               │    │
│  │ └──┬───┘      └──┬───┘        └──┬───┘      └──┬───┘│               │    │
│  │    │             │               │             │    │               │    │
│  │    └──────┬──────┴───────┬───────┴─────────────┘    │               │    │
│  │           │              │                          │               │    │
│  │           ▼              ▼                          │               │    │
│  │   ┌─────────────┐ ┌─────────────┐                   │               │    │
│  │   │  Feedback   │ │  Feedback   │                   │               │    │
│  │   │   Binder    │ │ Aggregator  │                   │               │    │
│  │   └──────┬──────┘ └──────┬──────┘                   │               │    │
│  │          │               │                          │               │    │
│  │          └───────┬───────┘                          │               │    │
│  │                  │                                  │               │    │
│  │                  ▼                                  │               │    │
│  │   ┌──────────────────────────────────────────────┐ │               │    │
│  │   │            LEARNING PIPELINE (async)         │ │               │    │
│  │   │                                              │ │               │    │
│  │   │  ┌───────┐    ┌───────┐    ┌───────┐        │ │               │    │
│  │   │  │ Judge │───▶│Extract│───▶│ Merge │────────┼─┘               │    │
│  │   │  │       │    │       │    │       │        │                 │    │
│  │   │  └───────┘    └───────┘    └───┬───┘        │                 │    │
│  │   │                               │            │                 │    │
│  │   │                               ▼            │                 │    │
│  │   │                        ┌───────────┐        │                 │    │
│  │   │                        │   Store   │        │                 │    │
│  │   │                        │ to Qdrant │        │                 │    │
│  │   │                        └───────────┘        │                 │    │
│  │   └──────────────────────────────────────────────┘                 │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ MILESTONES                                                           │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  Week 1:                                                             │    │
│  │  ├── Trajectory schema and storage                                   │    │
│  │  ├── FeedbackSignal types and aggregation                            │    │
│  │  ├── Feedback Binder (validation + execution sources)                │    │
│  │  └── RecordTrajectory + AddFeedback endpoints                        │    │
│  │                                                                       │    │
│  │  Week 2:                                                             │    │
│  │  ├── LLMProvider interface                                           │    │
│  │  ├── OpenAI + Anthropic + Ollama implementations                     │    │
│  │  ├── Provider Manager (failover, rate limiting)                      │    │
│  │  └── Judge implementation (rule-based + LLM hybrid)                  │    │
│  │                                                                       │    │
│  │  Week 3:                                                             │    │
│  │  ├── Extractor implementation                                        │    │
│  │  ├── Extraction prompts for each domain                              │    │
│  │  ├── Merger with Bayesian confidence update                          │    │
│  │  └── Pattern Links CRUD + retrieval expansion                        │    │
│  │                                                                       │    │
│  │  Week 4:                                                             │    │
│  │  ├── MCP Server implementation                                       │    │
│  │  ├── Background workers (extraction, decay)                          │    │
│  │  ├── UI integration (👍/👎 buttons)                                  │    │
│  │  ├── Monitoring setup (Prometheus + Grafana)                         │    │
│  │  └── Integration testing                                             │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ SUCCESS CRITERIA                                                     │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  ✓ New patterns extracted automatically from trajectories            │    │
│  │  ✓ Pattern confidence updates based on feedback                      │    │
│  │  ✓ Duplicate patterns merged correctly                               │    │
│  │  ✓ All 4 feedback sources integrated                                 │    │
│  │  ✓ MCP server works with Claude Desktop                              │    │
│  │  ✓ Learning pipeline processes trajectories < 30s                    │    │
│  │  ✓ Measurable improvement in accuracy over 1 week of usage           │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

### 9.4 PHASE 3: Advanced Scaling (4-5 недель)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                     PHASE 3: Advanced Scaling                                │
│                     Цель: Максимальное качество и надёжность                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ SCOPE                                                                │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  Core Layer — Scaling Engine:                                        │    │
│  │  ✓ MaTTS Parallel Scaling (Best-of-N)                                │    │
│  │  ✓ MaTTS Sequential Scaling (Self-Refinement)                        │    │
│  │  ✓ Self-Contrast (compare success/failure trajectories)              │    │
│  │  ✓ SCEC Container (Self-Contained Execution Context)                 │    │
│  │  ✓ SCEC Verifier (A/B testing before pattern admission)              │    │
│  │  ✓ Selection methods (LLM Judge, Majority Voting, Hybrid)            │    │
│  │                                                                       │    │
│  │  Core Layer — Advanced Features:                                     │    │
│  │  ✓ Cross-domain knowledge transfer                                   │    │
│  │  ✓ Pattern suggestion system                                         │    │
│  │  ✓ Automatic link inference                                          │    │
│  │  ✓ Pattern versioning and rollback                                   │    │
│  │                                                                       │    │
│  │  Provider Layer:                                                     │    │
│  │  ✓ vLLM provider (for self-hosted scaling)                           │    │
│  │  ✓ Vertex AI embedding provider                                      │    │
│  │  ✓ Cost optimization (route by cost/quality tradeoff)                │    │
│  │  ✓ Caching layer for repeated queries                                │    │
│  │                                                                       │    │
│  │  Transport Layer:                                                    │    │
│  │  ✓ Streaming APIs for scaling progress                               │    │
│  │  ✓ Batch operations                                                  │    │
│  │  ✓ Admin API (export, import, cleanup)                               │    │
│  │                                                                       │    │
│  │  Application Layer:                                                  │    │
│  │  ✓ Scaling integration with IntentParser                             │    │
│  │  ✓ Quality mode selector (fast/balanced/quality)                     │    │
│  │  ✓ Pattern health dashboard                                          │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ DELIVERABLES                                                         │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  1. Complete Go module (production-ready):                           │    │
│  │     ├── /pkg/scaling       # MaTTS, SCEC, Self-Contrast              │    │
│  │     ├── /pkg/transfer      # Cross-domain knowledge                  │    │
│  │     ├── /pkg/cache         # Caching layer                           │    │
│  │     └── /pkg/admin         # Admin operations                        │    │
│  │                                                                       │    │
│  │  2. CLI tool:                                                        │    │
│  │     • rb-cli patterns list/get/delete                                │    │
│  │     • rb-cli export/import                                           │    │
│  │     • rb-cli stats                                                   │    │
│  │     • rb-cli health                                                  │    │
│  │                                                                       │    │
│  │  3. Admin Dashboard:                                                 │    │
│  │     • Pattern browser                                                │    │
│  │     • Confidence heatmaps                                            │    │
│  │     • Learning metrics                                               │    │
│  │     • SCEC verification logs                                         │    │
│  │                                                                       │    │
│  │  4. Production infrastructure:                                       │    │
│  │     • Helm chart for Kubernetes                                      │    │
│  │     • Auto-scaling configuration                                     │    │
│  │     • Backup/restore procedures                                      │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ ARCHITECTURE (Phase 3 — Complete)                                    │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │                         User Request                                 │    │
│  │                              │                                       │    │
│  │                              ▼                                       │    │
│  │                    ┌─────────────────┐                               │    │
│  │                    │   Quality Mode  │                               │    │
│  │                    │    Selector     │                               │    │
│  │                    │ fast/balanced/  │                               │    │
│  │                    │    quality      │                               │    │
│  │                    └────────┬────────┘                               │    │
│  │                             │                                        │    │
│  │         ┌───────────────────┼───────────────────┐                    │    │
│  │         │                   │                   │                    │    │
│  │         ▼                   ▼                   ▼                    │    │
│  │  ┌────────────┐     ┌────────────┐      ┌────────────┐              │    │
│  │  │   FAST     │     │ BALANCED   │      │  QUALITY   │              │    │
│  │  │            │     │            │      │            │              │    │
│  │  │ Single     │     │ Parallel   │      │ Parallel   │              │    │
│  │  │ generation │     │ N=3        │      │ N=5 +      │              │    │
│  │  │            │     │            │      │ Sequential │              │    │
│  │  └─────┬──────┘     └─────┬──────┘      └─────┬──────┘              │    │
│  │        │                  │                   │                      │    │
│  │        └──────────────────┴───────────────────┘                      │    │
│  │                           │                                          │    │
│  │                           ▼                                          │    │
│  │  ┌────────────────────────────────────────────────────────────────┐ │    │
│  │  │                    SCALING ENGINE                               │ │    │
│  │  │                                                                 │ │    │
│  │  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │ │    │
│  │  │  │   Parallel   │  │  Sequential  │  │    Best      │          │ │    │
│  │  │  │   Scaler     │  │   Refiner    │  │   Selector   │          │ │    │
│  │  │  │              │  │              │  │ (Judge/Vote) │          │ │    │
│  │  │  │  Generate    │  │  Critique    │  │              │          │ │    │
│  │  │  │  N variants  │  │  & Refine    │  │  Pick best   │          │ │    │
│  │  │  └──────────────┘  └──────────────┘  └──────────────┘          │ │    │
│  │  └────────────────────────────────────────────────────────────────┘ │    │
│  │                           │                                          │    │
│  │                           ▼                                          │    │
│  │                   Best Response + All Trajectories                   │    │
│  │                           │                                          │    │
│  │         ┌─────────────────┴─────────────────┐                        │    │
│  │         │                                   │                        │    │
│  │         ▼                                   ▼                        │    │
│  │  ┌────────────┐                     ┌────────────────┐              │    │
│  │  │  Return    │                     │ Self-Contrast  │              │    │
│  │  │  to User   │                     │   Learning     │              │    │
│  │  └────────────┘                     │                │              │    │
│  │                                     │ Compare S/F    │              │    │
│  │                                     │ trajectories   │              │    │
│  │                                     └───────┬────────┘              │    │
│  │                                             │                        │    │
│  │                                             ▼                        │    │
│  │                                     ┌────────────────┐              │    │
│  │                                     │ SCEC Verifier  │              │    │
│  │                                     │                │              │    │
│  │                                     │ A/B test new   │              │    │
│  │                                     │ patterns       │              │    │
│  │                                     └───────┬────────┘              │    │
│  │                                             │                        │    │
│  │                           ┌─────────────────┴─────────────────┐      │    │
│  │                           │                                   │      │    │
│  │                           ▼                                   ▼      │    │
│  │                    ┌────────────┐                     ┌────────────┐ │    │
│  │                    │   ADMIT    │                     │   REJECT   │ │    │
│  │                    │   Store    │                     │   Discard  │ │    │
│  │                    │  pattern   │                     │   Log      │ │    │
│  │                    └────────────┘                     └────────────┘ │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ MILESTONES                                                           │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  Week 1:                                                             │    │
│  │  ├── Parallel Scaler implementation                                  │    │
│  │  ├── Best-of-N selection (LLM Judge)                                 │    │
│  │  ├── Majority Voting selection                                       │    │
│  │  └── Temperature variation strategies                                │    │
│  │                                                                       │    │
│  │  Week 2:                                                             │    │
│  │  ├── Sequential Refiner implementation                               │    │
│  │  ├── Critique prompts                                                │    │
│  │  ├── Stop condition detection                                        │    │
│  │  └── Hybrid scaling mode                                             │    │
│  │                                                                       │    │
│  │  Week 3:                                                             │    │
│  │  ├── SCEC Container implementation                                   │    │
│  │  ├── SCEC storage and caching                                        │    │
│  │  ├── A/B Verification pipeline                                       │    │
│  │  └── Admission criteria configuration                                │    │
│  │                                                                       │    │
│  │  Week 4:                                                             │    │
│  │  ├── Self-Contrast implementation                                    │    │
│  │  ├── Contrastive analysis prompts                                    │    │
│  │  ├── High-confidence pattern extraction                              │    │
│  │  └── Cross-domain transfer                                           │    │
│  │                                                                       │    │
│  │  Week 5:                                                             │    │
│  │  ├── CLI tool                                                        │    │
│  │  ├── Admin dashboard                                                 │    │
│  │  ├── Helm chart                                                      │    │
│  │  ├── Production hardening                                            │    │
│  │  └── Final documentation                                             │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │ SUCCESS CRITERIA                                                     │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                       │    │
│  │  ✓ Quality mode shows measurable improvement (fast < balanced < quality) │
│  │  ✓ SCEC verification prevents bad patterns (< 5% false positives)    │    │
│  │  ✓ Self-Contrast produces higher-confidence patterns                 │    │
│  │  ✓ System handles 100+ patterns without retrieval degradation        │    │
│  │  ✓ Production deployment successful                                  │    │
│  │  ✓ Target KPI: ≥ 95% accuracy on first attempt                       │    │
│  │  ✓ Full documentation and runbooks                                   │    │
│  │                                                                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

### 9.5 Сводная таблица этапов

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                          Summary: All Phases                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────┬─────────────────┬─────────────────┬─────────────────────┐  │
│  │             │    PHASE 1      │    PHASE 2      │      PHASE 3        │  │
│  │             │   Foundation    │  Learning Loop  │  Advanced Scaling   │  │
│  ├─────────────┼─────────────────┼─────────────────┼─────────────────────┤  │
│  │ Duration    │   3-4 weeks     │   3-4 weeks     │    4-5 weeks        │  │
│  ├─────────────┼─────────────────┼─────────────────┼─────────────────────┤  │
│  │ Focus       │ Storage +       │ Feedback +      │ MaTTS + SCEC +      │  │
│  │             │ Retrieval       │ Learning        │ Self-Contrast       │  │
│  ├─────────────┼─────────────────┼─────────────────┼─────────────────────┤  │
│  │ Memory      │ ✓ Full          │ ✓ Full          │ ✓ Full              │  │
│  │ Engine      │                 │ + Links         │ + Cross-domain      │  │
│  ├─────────────┼─────────────────┼─────────────────┼─────────────────────┤  │
│  │ Learning    │ ✗               │ ✓ Judge         │ ✓ Full              │  │
│  │ Engine      │                 │ ✓ Extractor     │ + Self-Contrast     │  │
│  │             │                 │ ✓ Merger        │                     │  │
│  ├─────────────┼─────────────────┼─────────────────┼─────────────────────┤  │
│  │ Scaling     │ ✗               │ ✗               │ ✓ MaTTS Parallel    │  │
│  │ Engine      │                 │                 │ ✓ MaTTS Sequential  │  │
│  │             │                 │                 │ ✓ SCEC Verifier     │  │
│  ├─────────────┼─────────────────┼─────────────────┼─────────────────────┤  │
│  │ Providers   │ Embedding only  │ + LLM           │ + vLLM, Vertex      │  │
│  │             │ (OpenAI,Ollama) │ + Failover      │ + Cost optimization │  │
│  ├─────────────┼─────────────────┼─────────────────┼─────────────────────┤  │
│  │ Transport   │ ✓ Go SDK        │ ✓ + MCP Server  │ ✓ + Streaming       │  │
│  │             │ ✓ gRPC/REST     │ ✓ + WebSocket   │ ✓ + Admin API       │  │
│  ├─────────────┼─────────────────┼─────────────────┼─────────────────────┤  │
│  │ Adapter     │ ✓ Retrieve      │ ✓ + Feedback    │ ✓ + Scaling         │  │
│  │             │ ✓ Format        │ ✓ + Trajectory  │ ✓ + Quality modes   │  │
│  │             │ ✓ Seeds         │                 │                     │  │
│  ├─────────────┼─────────────────┼─────────────────┼─────────────────────┤  │
│  │ Expected    │ Baseline +      │ Auto-improving  │ ≥ 95% accuracy      │  │
│  │ Outcome     │ seed patterns   │ with feedback   │ Production-ready    │  │
│  └─────────────┴─────────────────┴─────────────────┴─────────────────────┘  │
│                                                                              │
│  Total estimated time: 10-13 weeks                                          │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

