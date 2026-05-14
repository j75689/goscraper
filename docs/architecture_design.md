# Architecture Design: GopherScraper

| Project | GopherScraper |
| :--- | :--- |
| **Document Version** | v1.0 |
| **Status** | Approved |
| **Date** | 2026-05-14 |

---

## 1. System Overview

GopherScraper is designed as a decoupled, pipeline-based scraping framework. The architecture prioritizes extensibility (for new data formats/LLMs) and performance (via Go's concurrency model).

### 1.1 High-Level Architecture Block Diagram

```mermaid
graph TD
    CLI[CLI Flags/Args] --> Loader[Config Loader]
    Config[YAML Config] --> Loader
    Loader --> Queue[Task Queue]
    Queue --> Scheduler[Scheduler/Worker Pool]
    
    subgraph Worker [Worker Logic]
        Downloader[HTTP Downloader] --> Resolver[Resolver Dispatcher]
        Resolver --> HTML[HTML Resolver]
        Resolver --> JSON[JSON Resolver]
        Resolver --> XML[XML/XPath Resolver]
        Resolver --> YAML[YAML Resolver]
        Resolver --> LLM[LLM Resolver - Future]
    end
    
    Worker --> Pipeline[Data Pipeline]
    Pipeline --> Cleaner[Sanitizer/Normalizer]
    Cleaner --> Exporter[Exporter - JSON/Stdout]
```

## 2. Component Descriptions

### 2.0 CLI Interface (Entry Point)
- **Responsibility**: Parses command-line flags and orchestrates the application startup.
- **Implementation**: Uses standard `flag` package or a library like `spf13/cobra`.
- **Mapping**: Flags like `--config` are passed to the `Config Loader`, while `--output` is passed to the `Exporter`.

### 2.1 Config Loader & Task Queue
- **Responsibility**: Reads and validates the YAML configuration.
- **Implementation**: Uses `gopkg.in/yaml.v3` to map YAML to internal `Config` and `Task` structs. Validates required fields (URL, TaskID).
- **Output**: A thread-safe queue (buffered channel) of `Task` objects.

### 2.2 Scheduler & Worker Pool
- **Responsibility**: Manages concurrency and task distribution.
- **Implementation**: Uses a fixed-size worker pool (Goroutines). The pool size is controlled by `global.max_concurrency`.
- **Traffic Control**: Implements `time.Sleep` based on task-level `delay` settings to avoid rate-limiting.

### 2.3 Downloader
- **Responsibility**: Executes HTTP requests.
- **Headers Management**: Merges `global.headers` with `task.headers`. Automatically injects `User-Agent` if missing.
- **Safety**: Uses `net/http` with custom `Transport` and `Timeout` settings derived from task context.

### 2.4 Multi-Mode Resolver (The Interface)
To support extensibility, all resolvers must implement the `Resolver` interface:

```go
type Resolver interface {
    Resolve(data []byte, fields []FieldConfig) (map[string]interface{}, error)
}
```

- **Dispatcher**: Inspects `parser_type` or `Content-Type` to instantiate the correct resolver.
- **Resolvers**:
    - `HTMLResolver`: Uses `goquery`.
    - `JSONResolver`: Uses `gjson`.
    - `XMLResolver`: Uses `xmlquery`.
    - `LLMResolver`: (Stub) Will interact with AI APIs.

### 2.5 Data Pipeline & Transformation
- **Sanitizer**: Uses `bluemonday` for HTML/XML tag stripping.
- **Normalizer**: String manipulation for whitespace and entity decoding.
- **Mapping**: Transforms raw extracted data into the final schema defined by `fields[].name`.

## 3. Data Flow

### 3.1 Task Lifecycle Sequence

```mermaid
sequenceDiagram
    participant App as Main Application
    participant Sched as Scheduler
    participant Down as Downloader
    participant Res as Resolver
    participant Pipe as Pipeline
    
    App->>Sched: Initialize with Config
    Sched->>Sched: Spin up Goroutines
    loop For each Task
        Sched->>Down: Execute Request (URL, Headers)
        Down-->>Sched: Raw Bytes ([]byte)
        Sched->>Res: Dispatch to Parser (Type)
        Res-->>Sched: Structured Data (Map)
        Sched->>Pipe: Clean & Normalize
        Pipe-->>Sched: Final Object
        Sched->>App: Export Result
    end
```

## 4. Concurrency Model

GopherScraper utilizes Go's primitive concurrency patterns:
- **Channels**: Used for task distribution (`chan Task`) and result collection (`chan Result`).
- **WaitGroups**: Ensures the main process waits for all workers to finish before exiting.
- **Context**: Propagates cancellation and timeouts across the downloader and parsers.

## 5. Extensibility Pattern: Adding LLM Support

The `Resolver` interface is the key to adding LLM support.
1.  **New Struct**: Create `LLMResolver`.
2.  **Implementation**: In `Resolve()`, send the `data` and `prompt` to an LLM provider.
3.  **Registration**: Add `llm` to the Dispatcher's factory method.

## 6. Observability

- **Metrics**: Each `Result` struct contains a `meta` field tracking:
    - `start_time`: Time request started.
    - `elapsed_ms`: Total time from request to final export.
- **Logging**: Level-based logging (Info, Error, Debug) to track worker status and parsing failures.
