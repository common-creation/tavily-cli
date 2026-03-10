---
name: tavily
description: Search the web, extract content from URLs, crawl websites, map URL structures, and run research tasks using the Tavily CLI. Use when you need to search the internet, fetch web page content, crawl a site, or conduct in-depth research.
allowed-tools: Bash(tavily *)
---

# Tavily CLI

Use the `tavily` command to interact with the Tavily API. The API key must be set via the `TAVILY_API_KEY` environment variable.

## Commands

### search — Web search

```bash
tavily search --query "your query" [options]
```

| Flag | Type | Description |
|---|---|---|
| `--query` | string | **(required)** Search query |
| `--search_depth` | string | `basic`, `advanced`, `fast`, or `ultra-fast` |
| `--max_results` | int | Number of results (0-20) |
| `--topic` | string | `general` or `news` |
| `--time_range` | string | `day`, `week`, `month`, `year` (or `d`, `w`, `m`, `y`) |
| `--start_date` | string | Results after date (YYYY-MM-DD) |
| `--end_date` | string | Results before date (YYYY-MM-DD) |
| `--include_answer` | string | `true`, `false`, `basic`, or `advanced` |
| `--include_raw_content` | string | `true`, `false`, `markdown`, or `text` |
| `--include_images` | bool | Include image results |
| `--include_image_descriptions` | bool | Add image descriptions |
| `--include_favicon` | bool | Include favicon URLs |
| `--include_domains` | strings | Comma-separated whitelist |
| `--exclude_domains` | strings | Comma-separated blocklist |
| `--country` | string | Boost results from country |
| `--auto_parameters` | bool | Auto-configure based on query |
| `--exact_match` | bool | Exact phrase matching |
| `--include_usage` | bool | Show credit usage |

### extract — Content extraction

```bash
tavily extract --urls "https://example.com" [options]
```

| Flag | Type | Description |
|---|---|---|
| `--urls` | strings | **(required)** Comma-separated URLs |
| `--query` | string | Rerank chunks by relevance to query |
| `--chunks_per_source` | int | Max chunks per source (1-5) |
| `--extract_depth` | string | `basic` or `advanced` |
| `--include_images` | bool | Include image URLs |
| `--include_favicon` | bool | Include favicons |
| `--format` | string | `markdown` or `text` |
| `--timeout` | float | Timeout in seconds (1.0-60.0) |
| `--include_usage` | bool | Show credit usage |

### crawl — Website crawling

```bash
tavily crawl --url "https://example.com" [options]
```

| Flag | Type | Description |
|---|---|---|
| `--url` | string | **(required)** Root URL to crawl |
| `--instructions` | string | Natural language guidance |
| `--chunks_per_source` | int | Max snippets per source (1-5) |
| `--max_depth` | int | Crawl depth (1-5) |
| `--max_breadth` | int | Links per page (1-500) |
| `--limit` | int | Total links to process |
| `--select_paths` | strings | Regex to include paths |
| `--select_domains` | strings | Regex to include domains |
| `--exclude_paths` | strings | Regex to exclude paths |
| `--exclude_domains` | strings | Regex to exclude domains |
| `--allow_external` | bool | Allow external links (default: true) |
| `--include_images` | bool | Include images |
| `--extract_depth` | string | `basic` or `advanced` |
| `--format` | string | `markdown` or `text` |
| `--include_favicon` | bool | Include favicons |
| `--timeout` | float | Timeout in seconds (10-150) |
| `--include_usage` | bool | Show credit usage |

### map — URL structure mapping

```bash
tavily map --url "https://example.com" [options]
```

| Flag | Type | Description |
|---|---|---|
| `--url` | string | **(required)** Root URL to map |
| `--instructions` | string | Natural language guidance |
| `--max_depth` | int | Mapping depth (1-5) |
| `--max_breadth` | int | Links per level (1-500) |
| `--limit` | int | Total links to process |
| `--select_paths` | strings | Regex to include paths |
| `--select_domains` | strings | Regex to include domains |
| `--exclude_paths` | strings | Regex to exclude paths |
| `--exclude_domains` | strings | Regex to exclude domains |
| `--allow_external` | bool | Allow external links (default: true) |
| `--timeout` | float | Timeout in seconds (10-150) |
| `--include_usage` | bool | Show credit usage |

### research — In-depth research

```bash
tavily research --input "your research question" [options]
```

| Flag | Type | Description |
|---|---|---|
| `--input` | string | **(required)** Research task or question |
| `--model` | string | `mini`, `pro`, or `auto` |
| `--citation_format` | string | `numbered`, `mla`, `apa`, or `chicago` |
| `--output_schema` | string | JSON Schema for structured output |
| `--wait` | bool | Wait for completion and return results |
| `--poll_interval` | int | Polling interval in seconds (default: 5) |

### research-get — Retrieve research results

```bash
tavily research-get --request_id "uuid"
```

| Flag | Type | Description |
|---|---|---|
| `--request_id` | string | **(required)** Research task request ID |

## Output

All commands output raw JSON. Pipe through `jq` for formatting:

```bash
tavily search --query "example" | jq .
```
