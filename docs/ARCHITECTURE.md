# Architecture Document

## Concurrent Web Scraper

**Project:** Concurrent Web Scraper
**Repository:** `go-concurrent-web-scraper`
**Document:** Architecture
**Version:** 1.0
**Status:** Initial Baseline

---

## 1. Architectural Overview

### 1.1 Architecture Style

The application will follow a **Modular Layered Monolithic Architecture**.

The architecture separates application orchestration, business logic, infrastructure operations, and external interactions into well-defined packages.

The initial implementation will run as a single Go application process.

The design will prioritize:

- Simplicity and maintainability.
- Clear separation of responsibilities.
- Controlled concurrency.
- Testability.
- Dependency isolation.
- Efficient resource utilization.
- Future extensibility.

### 1.2 Architectural Principles

The following principles will guide implementation:

1. **Single Responsibility:** Each package and component shall have a clearly defined responsibility.
2. **Separation of Concerns:** Business logic shall remain independent of HTTP and file-system implementation details.
3. **Dependency Inversion:** Components shall depend on small interfaces where abstraction provides meaningful value.
4. **Concurrency Safety:** Shared mutable state shall be avoided or explicitly synchronized.
5. **Explicit Lifecycle Management:** Goroutine creation, channel ownership, cancellation, and shutdown shall be clearly defined.
6. **Standard Library First:** Go standard library capabilities shall be preferred.
7. **Testability:** Components shall support isolated unit testing and controlled integration testing.
8. **Resource Boundedness:** Workers, request frequency, response sizes, and memory consumption shall be controlled.

---

## 2. High-Level Logical Architecture

The application will consist of the following logical components:

1. Input Management
2. Configuration Management
3. Application Orchestration
4. Task Distribution
5. Concurrent Worker Pool
6. HTTP Fetching
7. Rate Limiting and Access Policy
8. HTML Extraction
9. Result Aggregation
10. Output Management
11. Logging and Observability

### 2.1 Logical Architecture Diagram

```
flowchart TD
    A["CLI / Application Entry Point"]
    B["Configuration Manager"]
    C["Input Manager"]
    D["Application Orchestrator"]
    E["Task Channel"]
    F["Worker Pool"]
    G["HTTP Fetcher"]
    H["Rate Limiter"]
    I["Access Policy / robots.txt"]
    J["HTML Extractor"]
    K["Result Channel"]
    L["Result Aggregator"]
    M["JSON Output"]
    N["Structured Logging"]

    A --> B
    A --> C
    B --> D
    C --> D
    D --> E
    E --> F
    F --> H
    H --> I
    I --> G
    G --> J
    J --> K
    K --> L
    L --> M

    D -.-> N
    F -.-> N
    G -.-> N
    L -.-> N
```

### 2.2 Architectural Flow

1. The application starts through the command-line entry point.
2. Configuration is loaded and validated.
3. Input URLs are accepted and validated.
4. The application orchestrator initializes the processing pipeline.
5. URL tasks are submitted to the task channel.
6. Workers consume tasks concurrently.
7. Each worker coordinates access-policy checks and request rate control.
8. The HTTP fetcher retrieves the website content.
9. The HTML extractor processes the response.
10. Workers publish individual results.
11. The result aggregator collects and normalizes results.
12. The output manager generates structured JSON.
13. The application completes its execution and shuts down cleanly.

---

## 3. Repository and Package Structure

The following structure represents the proposed application organization.

```
go-concurrent-web-scraper/
│
├── cmd/
│   └── scraper/
│       └── main.go
│
├── internal/
│   ├── app/
│   │   ├── application.go
│   │   └── pipeline.go
│   │
│   ├── config/
│   │   ├── config.go
│   │   └── validation.go
│   │
│   ├── input/
│   │   ├── urls.go
│   │   └── validation.go
│   │
│   ├── domain/
│   │   ├── url.go
│   │   ├── task.go
│   │   └── result.go
│   │
│   ├── worker/
│   │   ├── pool.go
│   │   └── worker.go
│   │
│   ├── fetcher/
│   │   ├── client.go
│   │   └── retry.go
│   │
│   ├── limiter/
│   │   ├── rate_limiter.go
│   │   └── host_limiter.go
│   │
│   ├── policy/
│   │   └── robots.go
│   │
│   ├── extractor/
│   │   ├── html.go
│   │   └── selectors.go
│   │
│   ├── aggregator/
│   │   └── aggregator.go
│   │
│   ├── output/
│   │   ├── json.go
│   │   └── writer.go
│   │
│   └── observability/
│       └── logger.go
│
├── configs/
│   └── config.example.json
│
├── docs/
│   ├── EXECUTIVE_OVERVIEW.md
│   ├── REQUIREMENTS.md
│   ├── ARCHITECTURE.md
│   ├── DEVELOPMENT_PLAN.md
│   └── TESTING_STRATEGY.md
│
├── README.md
├── go.mod
├── go.sum
└── .gitignore
```

The structure is a logical starting point. We will introduce files and packages incrementally when their responsibilities are implemented, rather than creating unnecessary empty packages.

---

## 4. Component Responsibilities

### 4.1 Application Entry Point

**Location:** `cmd/scraper/main.go`

Responsibilities:

- Initialize the application.
- Load configuration.
- Initialize structured logging.
- Establish application context.
- Handle operating-system termination signals.
- Invoke application orchestration.
- Coordinate final shutdown.

The entry point shall contain minimal business logic.

### 4.2 Configuration Manager

**Location:** `internal/config/`

Responsibilities:

- Load configuration.
- Apply default values.
- Validate configuration parameters.
- Expose immutable configuration to application components.

Configuration includes:

- Worker count.
- Request timeout.
- Retry attempts.
- Retry backoff.
- Per-host request rate.
- Maximum URLs per batch.
- Maximum response size.
- User-Agent.
- Output location.

### 4.3 Input Manager

**Location:** `internal/input/`

Responsibilities:

- Accept URL collections.
- Validate URL syntax.
- Validate supported protocols.
- Reject unsafe destinations.
- Remove duplicates according to the agreed policy.
- Produce validated scraping tasks.

URL validation shall include protections against private-network access and unsafe redirect destinations.

### 4.4 Domain Package

**Location:** `internal/domain/`

Responsibilities:

Define the core application data structures.

Primary models:

- URL
- ScrapingTask
- ScrapingResult
- ExtractionData
- ExecutionSummary

The domain package shall not depend on HTTP clients, file-system operations, or concurrency infrastructure.

### 4.5 Application Orchestrator

**Location:** `internal/app/`

Responsibilities:

- Coordinate application components.
- Initialize processing resources.
- Submit validated tasks.
- Coordinate worker execution.
- Collect results.
- Handle application cancellation.
- Coordinate output generation.

The orchestrator owns the overall execution lifecycle.

### 4.6 Worker Pool

**Location:** `internal/worker/`

Responsibilities:

- Initialize a bounded number of workers.
- Distribute tasks using channels.
- Execute scraping tasks.
- Collect individual outcomes.
- Handle worker errors.
- Terminate workers gracefully.

Each worker processes one task at a time.

The worker pool controls global concurrency.

### 4.7 HTTP Fetcher

**Location:** `internal/fetcher/`

Responsibilities:

- Execute HTTP requests.
- Apply request timeouts.
- Set request headers.
- Validate HTTP response status.
- Enforce response size limits.
- Handle redirects safely.
- Apply retry policies.
- Return response data or structured errors.

HTTP client and transport resources should be reused instead of creating a new client for every request.

### 4.8 Rate Limiter

**Location:** `internal/limiter/`

Responsibilities:

- Control request frequency.
- Apply per-host rate limits.
- Coordinate concurrent workers targeting the same host.
- Prevent excessive request bursts.
- Support cancellation while waiting.

The rate limiter shall be concurrency-safe.

### 4.9 Access Policy Manager

**Location:** `internal/policy/`

Responsibilities:

- Retrieve and evaluate robots.txt policies.
- Cache policy information where appropriate.
- Determine whether a requested resource is permitted.
- Avoid unnecessary repeated policy requests.

Policy retrieval shall also follow appropriate request limits and timeout rules.

### 4.10 HTML Extractor

**Location:** `internal/extractor/`

Responsibilities:

- Parse HTML documents.
- Extract page title.
- Extract meta description.
- Extract headings.
- Support configurable CSS selectors.
- Normalize extracted content.
- Handle missing or malformed HTML elements.

The extractor shall operate independently of HTTP request execution.

### 4.11 Result Aggregator

**Location:** `internal/aggregator/`

Responsibilities:

- Collect scraping results.
- Track successful and failed tasks.
- Maintain execution statistics.
- Produce a consolidated execution summary.
- Ensure consistent result ordering where required.

### 4.12 Output Manager

**Location:** `internal/output/`

Responsibilities:

- Serialize results into JSON.
- Write output to the configured destination.
- Handle file-system errors.
- Ensure output generation happens after result collection.
- Avoid concurrent writes to the same output file.

### 4.13 Observability

**Location:** `internal/observability/`

Responsibilities:

- Configure structured logging.
- Record execution events.
- Record errors and retry attempts.
- Record worker lifecycle events.
- Provide useful execution summaries.

The implementation shall use Go's `log/slog` package.

---

## 5. Concurrent Worker Pool Architecture

The worker pool is the central engineering component of this project.

### 5.1 Design

The application will use a bounded worker-pool model.

The orchestrator submits tasks to a task channel.

A fixed number of workers consume tasks concurrently and publish results through a result channel.

The number of workers shall be determined by configuration.

### 5.2 Worker Pool Diagram

```
flowchart TD
    A["Validated URL Collection"]
    B["Task Channel"]
    C["Worker Pool"]
    D["Worker 1"]
    E["Worker 2"]
    F["Worker N"]
    G["Result Channel"]
    H["Result Aggregator"]

    A --> B
    B --> D
    B --> E
    B --> F
    D --> G
    E --> G
    F --> G
    G --> H
```

### 5.3 Concurrency Model

The implementation shall use:

| Go Feature      | Responsibility                                  |
| --------------- | ----------------------------------------------- |
| Goroutines      | Execute independent scraping tasks concurrently |
| Channels        | Distribute tasks and collect results            |
| sync.WaitGroup  | Track worker completion                         |
| context.Context | Propagate cancellation                          |
| sync.Mutex      | Protect shared mutable state where necessary    |
| sync.Once       | Protect one-time initialization where necessary |

These primitives shall be used only where their responsibilities justify them.

### 5.4 Channel Ownership

Channel lifecycle management is important for preventing deadlocks and goroutine leaks.

The following ownership rules shall apply:

- The orchestrator owns task submission and closes the task channel.
- Workers consume tasks but do not close the task channel.
- The orchestrator coordinates worker completion.
- The result channel shall be closed only after all workers have completed.
- The aggregator consumes results until the result channel is closed.

There shall be one clearly defined owner for each channel's closure.

### 5.5 Worker Lifecycle

Each worker shall follow this general lifecycle:

1. Wait for a task.
2. Receive a task from the task channel.
3. Check whether the context has been cancelled.
4. Execute the scraping operation.
5. Produce a success or failure result.
6. Publish the result.
7. Wait for another task.
8. Exit when the task channel is closed or cancellation is complete.

### 5.6 Concurrency Boundaries

The application shall maintain two separate limits:

**Global concurrency limit**

Controls the maximum number of active workers.

**Per-host request limit**

Controls request frequency and, where configured, simultaneous requests to an individual website.

These limits solve different problems and shall not be treated as interchangeable.

---

## 6. Data Flow and Execution Lifecycle

### 6.1 Normal Execution

```
sequenceDiagram
    participant CLI
    participant App
    participant Input
    participant Pool
    participant Worker
    participant Fetcher
    participant Extractor
    participant Aggregator
    participant Output

    CLI->>App: Start application
    App->>Input: Validate URLs
    Input-->>App: Validated tasks
    App->>Pool: Initialize workers
    App->>Pool: Submit tasks
    Pool->>Worker: Distribute tasks
    Worker->>Fetcher: Fetch webpage
    Fetcher-->>Worker: HTTP response
    Worker->>Extractor: Extract HTML data
    Extractor-->>Worker: Extraction result
    Worker->>Aggregator: Publish result
    Aggregator-->>Output: Consolidated results
    Output-->>CLI: JSON output
```

### 6.2 Execution States

An individual scraping task may have the following states:

- Pending
- Processing
- Retrying
- Completed
- Failed
- Cancelled

State transitions shall be controlled by the task-processing workflow.

A failed task shall retain meaningful information about its final failure.

---

## 7. Error Handling Architecture

Errors shall be handled at the component responsible for the corresponding operation.

### 7.1 Error Categories

| Category      | Examples                         | Handling                                 |
| ------------- | -------------------------------- | ---------------------------------------- |
| Input         | Invalid URL                      | Reject before processing                 |
| Configuration | Invalid worker count             | Fail application initialization          |
| Network       | DNS or connection error          | Retry if eligible                        |
| HTTP          | Server error                     | Apply retry policy                       |
| Access Policy | Disallowed URL                   | Reject task                              |
| Timeout       | Request timeout                  | Record failure or retry                  |
| Extraction    | Malformed or missing HTML fields | Return partial extraction where possible |
| Output        | File-write failure               | Report application-level failure         |
| Cancellation  | Context cancellation             | Stop work and clean up                   |

### 7.2 Error Propagation

- Errors shall be returned explicitly.
- Error context shall be preserved using Go error wrapping where appropriate.
- Errors shall not be silently discarded.
- Individual task failures shall be represented in scraping results.
- Critical initialization and output failures may terminate the complete execution.

---

## 8. Security Architecture

Security controls shall be incorporated into the application pipeline.

### 8.1 URL Safety

- Accept only HTTP and HTTPS.
- Reject loopback and private-network destinations.
- Validate DNS resolution and destination addresses.
- Validate redirect destinations.
- Protect against DNS rebinding and unsafe network transitions.
- Avoid forwarding sensitive headers across redirect boundaries.

### 8.2 HTTP Safety

- Enforce request timeouts.
- Limit response body size.
- Validate response content types.
- Retain TLS certificate verification.
- Use a clear User-Agent.
- Avoid logging sensitive response information unnecessarily.

### 8.3 Resource Protection

- Bound worker concurrency.
- Bound input batch size.
- Bound response body size.
- Avoid unbounded channel buffering.
- Ensure goroutines terminate on cancellation.

---

## 9. Dependency Strategy

The application shall prioritize the Go standard library.

### Standard Library

- `net/http`
- `context`
- `sync`
- `sync/atomic`
- `time`
- `net/url`
- `encoding/json`
- `os`
- `os/signal`
- `log/slog`
- `testing`

### External Dependencies

An HTML parsing library will be introduced because the Go standard library does not provide a complete HTML DOM parser or CSS selector engine.

The dependency will be selected during implementation based on:

- HTML standards compatibility.
- CSS selector support.
- Maintenance and community adoption.
- Testability.
- Minimal dependency overhead.

Other dependencies shall be introduced only when a clear technical requirement justifies them.

---

## 10. Architecture Decision Records

### ADR-001: Modular Layered Monolith

**Decision:** Use a modular layered monolithic architecture.

**Reason:** The initial project does not require distributed deployment. A modular monolith provides clear boundaries without unnecessary operational complexity.

### ADR-002: Standard Library First

**Decision:** Prefer Go's standard library.

**Reason:** The project aims to develop practical Go engineering capabilities and understand its native concurrency and networking features.

### ADR-003: Bounded Worker Pool

**Decision:** Use a fixed, configurable worker pool.

**Reason:** Bounded concurrency provides predictable resource utilization and prevents uncontrolled goroutine creation.

### ADR-004: Channel-Based Communication

**Decision:** Use channels for task distribution and result collection.

**Reason:** Channels provide clear communication boundaries between concurrent workers.

### ADR-005: Context-Based Cancellation

**Decision:** Use context.Context throughout the application execution pipeline.

**Reason:** Context propagation supports request cancellation, timeout management, and graceful shutdown.

### ADR-006: Independent HTML Extraction

**Decision:** Keep HTML parsing and extraction separate from HTTP fetching.

**Reason:** This enables independent testing, future extractor improvements, and potential reuse with other data sources.

### ADR-007: Per-Host Rate Limiting

**Decision:** Implement rate control per target host.

**Reason:** A global request limit alone cannot prevent excessive traffic to a single website.

### ADR-008: No Database in Initial Version

**Decision:** Use structured JSON output without persistent database storage.

**Reason:** Database integration is not necessary for demonstrating the primary concurrency and scraping capabilities.

### ADR-009: Single-Process Deployment

**Decision:** Keep the initial application as a locally executable Go application.

**Reason:** Docker, cloud deployment, and distributed processing are deferred to later portfolio stages.

---

## 11. Future Architectural Extensions

The architecture should permit future extensions without requiring a complete redesign.

Potential capabilities include:

- Persistent storage.
- Scheduled scraping.
- Historical price tracking.
- Change detection.
- REST API access.
- Distributed worker execution.
- Message queue integration.
- Business intelligence integration.

These extensions shall not complicate the initial implementation.

---

## 12. Architecture Success Criteria

The architecture shall be considered successfully implemented when:

1. Package responsibilities are clearly separated.
2. Components can be unit tested independently.
3. Worker concurrency is bounded and configurable.
4. Channel ownership and lifecycle are explicit.
5. Context cancellation propagates correctly.
6. HTTP requests and response bodies are managed safely.
7. Per-host rate limiting is enforced.
8. Individual task failures do not unnecessarily terminate the batch.
9. Graceful shutdown completes without goroutine leaks.
10. The implementation passes relevant race-detector tests.

---

**End of Document**
