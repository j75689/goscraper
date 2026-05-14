# Product Requirement Document (PRD): GopherScraper v1.0

| Project Name | GopherScraper |
| :--- | :--- |
| **Version** | v1.0 (Multi-Mode Cross-Format Crawler) |
| **Status** | Design Phase |
| **Owner** | Development Team |
| **Last Updated** | 2026-05-15 |

---

## 1. Executive Summary

GopherScraper is an industrial-grade, high-performance data extraction framework built in Go. Version 1.0 introduces a unified multi-mode architecture that allows developers to scrape and parse web pages (HTML), APIs (JSON/XML), and configuration files (YAML) through a single, declarative configuration.

## 2. Product Positioning & Vision

### 2.1 Problem Statement
Traditional crawlers are often coupled with specific data formats or require extensive coding for each new source. Maintaining multiple scrapers for different data types (HTML for blogs, JSON for APIs) leads to code duplication and high maintenance costs.

### 2.2 Our Solution
A "Configuration-as-Code" crawler that abstracts the underlying parsing logic, identity management, and concurrency control into a robust framework. **Phase 1 prioritizes a CLI-first approach** for maximum developer productivity and easy integration into CI/CD pipelines or scripts.

### 2.3 Target Audience
- Data Scientists needing structured data from varied sources.
- Backend Developers building data aggregation services.
- DevOps Engineers monitoring web-based services.

## 3. Functional Requirements

### 3.1 Multi-Mode Parser Engine (The Core)
The engine must handle raw data bytes and transform them into structured objects based on the `parser_type`.

*   **HTML Parser (CSS Selector):** Leveraging `goquery` for DOM traversal.
*   **JSON Resolver (GJSON):** Fast path-based queries without predefined structs.
*   **XML/XPath Resolver:** Standard DOM tree parsing for RSS and complex XML.
*   **YAML Resolver:** Path-based extraction from configuration data.
*   **LLM Resolver (Planned):** Semantic extraction using Large Language Models (e.g., OpenAI, Anthropic) to handle unstructured or highly variable layouts.

### 3.2 Request & Identity Management
*   **Arbitrary Custom Headers:** Support for any HTTP headers at both the `global` and `task` levels. Task-specific headers will override or supplement global ones.
*   **Identity Masking:** Dynamic User-Agent switching and randomized header ordering to mitigate anti-scraping measures.

### 3.3 Concurrency & Traffic Control
*   **Worker Pool:** Managed Goroutines with `max_concurrency` limits.
*   **Rate Limiting:** Task-level `delay` settings to prevent IP bans.
*   **Robust Timeouts:** Context-aware timeouts for every request.

### 3.4 Data Transformation Pipeline
*   **Sanitization:** Automatic HTML/XML tag removal (via `bluemonday`).
*   **Normalization:** Trimming whitespace, unescaping HTML entities, and newline compression.
*   **Flexible Mapping:** Output keys are fully customizable via config.

## 4. Technical Architecture

### 4.1 System Components
1.  **Config Loader:** Parses YAML configurations into an internal task queue.
2.  **Scheduler:** Distributes tasks to the Worker Pool.
3.  **Downloader:** HTTP client wrapper with automated header injection.
4.  **Resolver Dispatcher:** Routes data to the appropriate parser module (GJSON, goquery, xmlquery).
5.  **Transformer:** Applies cleaning and normalization rules.
6.  **Exporter:** Serializes results to JSON or writes to standard output.

### 4.2 Tech Stack & Dependencies
- **Language:** Go 1.20+
- **HTML:** [goquery](https://github.com/PuerkitoBio/goquery)
- **JSON:** [gjson](https://github.com/tidwall/gjson)
- **XML:** [xmlquery](https://github.com/antchfx/xmlquery)
- **Sanitization:** [bluemonday](https://github.com/microcosm-cc/bluemonday)
- **Config:** `gopkg.in/yaml.v3`

## 5. Configuration Specification (Schema)

The system is driven by a YAML configuration file:

```yaml
global:
  max_concurrency: 20
  headers:
    "User-Agent": "Mozilla/5.0 GopherScraper/1.0"
    "Accept-Language": "en-US,en;q=0.9"
    "Cache-Control": "no-cache"

tasks:
  - task_id: "news_api_example"
    url: "https://api.example.com/v1/news"
    parser_type: "json"
    concurrency: 5
    headers:
      "Authorization": "Bearer token123"
      "X-Custom-Source": "GopherScraper-Task"
    fields:
      - name: "article_title"
        selector: "data.items.#.title"
      - name: "publish_time"
        selector: "data.items.#.timestamp"

  - task_id: "ai_summary_example"
    url: "https://news.example.com/article/101"
    parser_type: "llm"
    model: "gpt-4o"
    prompt: "Extract the main key points and sentiment of this article."
    fields:
      - name: "summary"
        selector: "$.summary"
      - name: "sentiment"
        selector: "$.sentiment"

  - task_id: "blog_web_example"
    url: "https://blog.example.com/post/1"
    parser_type: "html"
    fields:
      - name: "title"
        selector: "h1.entry-title"
      - name: "body"
        selector: "div.content"
        clean_html: true
      - name: "image_url"
        selector: "img.cover"
        attr: "src"
```

## 6. CLI Usage (Phase 1 Priority)

The primary interface for Phase 1 is a command-line tool.

```bash
# Basic usage
goscraper --config ./config.yaml

# Specify output format (json, yaml)
goscraper --config ./config.yaml -o json

# Run a specific task ID
goscraper --config ./config.yaml --task news_api_example
```

### 6.1 Supported Flags
- `--config`, `-c`: Path to the YAML configuration file (Required).
- `--output`, `-o`: Output format. Supported: `json` (default), `yaml`.
- `--task`, `-t`: Run only a specific task ID from the config.
- `--verbose`, `-v`: Enable debug logging.

## 7. Non-Functional Requirements

*   **Robustness:** No panics on invalid selectors; return `null` or empty values gracefully.
*   **Observability:** Every output must include `timestamp` and `elapsed_ms`.
*   **Flexibility:** Implement `Content-Type` auto-detection when `parser_type` is omitted.
*   **Performance:** Low memory footprint even under high concurrency.

## 7. Expected Output Sample

```json
{
  "task_id": "blog_web_example",
  "status": "success",
  "data": {
    "title": "OpenAI 推出 Daybreak 計畫",
    "body": "這是一篇關於 AI 安全的報導...",
    "image_url": "https://img.example.com/01.jpg"
  },
  "meta": {
    "elapsed_ms": 120,
    "user_agent": "Mozilla/5.0 GopherScraper/5.0"
  }
}
```

## 8. Future Roadmap

*   **V1.1: LLM Integration:** Official support for `parser_type: "llm"` with multi-provider support (OpenAI, Gemini, Local LLMs).
*   **V1.2: Structured Output Generation:** Automated JSON Schema generation based on natural language descriptions.
*   **V1.3: Distributed Crawling:** Support for Redis-backed task queues and distributed workers.