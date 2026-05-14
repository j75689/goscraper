# Backlog & Implementation Plan: GopherScraper

| Project | GopherScraper |
| :--- | :--- |
| **Document Version** | v1.0 |
| **Focus** | Phase 1 (CLI-First) |
| **Status** | Implementation Ready |

---

## 1. Roadmap Overview

The implementation is divided into five milestones to ensure incremental value and testability.

### 1.1 Milestone Timeline Summary

1.  **M1: Project Setup & CLI Shell** - Foundation & Configuration.
2.  **M2: Concurrency & Downloader Core** - Network & Scaling.
3.  **M3: Multi-Mode Resolver Engine** - Parsing Logic.
4.  **M4: Data Pipeline & Export** - Data Processing.
5.  **M5: Final Polish & QA** - Observability & User Experience.

---

## 2. Milestone Details

### Milestone 1: Foundation & CLI Shell
*Goal: Establish project structure and be able to parse flags and load config.*

| Task ID | Task Description | Priority |
| :--- | :--- | :--- |
| **T1.1** | Initialize Go module and directory structure (`cmd/`, `internal/`, `pkg/`). | High |
| **T1.2** | Implement CLI flag parsing using `flag` or `cobra` (`--config`, `--output`, etc.). | High |
| **T1.3** | Define `Config` and `Task` internal structs. | High |
| **T1.4** | Implement YAML Config Loader using `gopkg.in/yaml.v3`. | High |
| **T1.5** | Basic logging setup (Standard log or Zap). | Medium |

### Milestone 2: Downloader & Concurrency
*Goal: Robust network requests and worker pool management.*

| Task ID | Task Description | Priority |
| :--- | :--- | :--- |
| **T2.1** | Implement `Downloader` with `net/http` and custom timeouts. | High |
| **T2.2** | Implement Header merging logic (Global + Task level). | High |
| **T2.3** | Setup `Scheduler` with Worker Pool (Goroutines/Channels). | High |
| **T2.4** | Implement Rate Limiting/Delay logic between tasks. | Medium |
| **T2.5** | Add `context` support for graceful shutdown/cancellation. | Medium |

### Milestone 3: Multi-Mode Resolver Engine
*Goal: The "brain" of GopherScraper - parsing raw data into structured maps.*

| Task ID | Task Description | Priority |
| :--- | :--- | :--- |
| **T3.1** | Define the `Resolver` interface. | High |
| **T3.2** | Implement `HTMLResolver` using `goquery` (CSS Selectors). | High |
| **T3.3** | Implement `JSONResolver` using `gjson` (Path queries). | High |
| **T3.4** | Implement `XMLResolver` using `xmlquery` (XPath). | High |
| **T3.5** | Implement `YAMLResolver` for static config parsing. | Medium |
| **T3.6** | Implement `ResolverDispatcher` (Factory) to route tasks to correct resolver. | High |

### Milestone 4: Data Pipeline & Export
*Goal: Clean the data and output it to the user's desired format.*

| Task ID | Task Description | Priority |
| :--- | :--- | :--- |
| **T4.1** | Implement `Transformer` for string normalization (trimming, entity decoding). | Medium |
| **T4.2** | Integrate `bluemonday` for HTML/XML tag sanitization. | Medium |
| **T4.3** | Implement result mapping based on `fields[].name`. | High |
| **T4.4** | Implement `Exporter` for JSON and YAML serialization. | High |
| **T4.5** | Support output to File vs. Stdout. | Medium |

### Milestone 5: Polish & Observability
*Goal: High-quality metrics, error handling, and documentation.*

| Task ID | Task Description | Priority |
| :--- | :--- | :--- |
| **T5.1** | Implement `elapsed_ms` and `timestamp` tracking for all results. | High |
| **T5.2** | Comprehensive Error Handling (prevent Panics on bad selectors). | High |
| **T5.3** | Add `Content-Type` auto-detection for `parser_type` fallback. | Low |
| **T5.4** | Integration Testing with mock HTTP servers. | High |
| **T5.5** | Final README and Usage Documentation. | High |

---

## 3. Future Expansion (Phase 2 & Beyond)

- **LLM Integration**: Implement `LLMResolver` using external AI APIs.
- **Dynamic User-Agents**: Implement a UA rotating service.
- **Schema Validation**: Validate output against a predefined JSON Schema.
- **Distributed Workers**: Redis-backed task distribution.
