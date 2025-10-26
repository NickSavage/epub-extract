# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a CLI tool for extracting and viewing content from EPUB files using the `github.com/timsims/pamphlet` library. It's designed for working with EPUBs and LLMs, with clean text output suitable for piping to other tools.

## Development Commands

Build and run:
```bash
go run main.go book.epub toc
go run main.go book.epub get 6
```

Build executable:
```bash
go build -o epub-extract
```

Install dependencies:
```bash
go mod download
```

Update dependencies:
```bash
go mod tidy
```

## Usage

View table of contents:
```bash
epub-extract <file.epub> toc
```

Extract chapter text (1-based index):
```bash
epub-extract <file.epub> get <index>
```

Pipe to other tools:
```bash
epub-extract book.epub get 6 | llm "summarize this chapter"
```

## Architecture

Single-file CLI tool (main.go) with two main functions:

1. **showTOC()**: Lists all chapters with their indices
2. **getChapter()**: Extracts chapter content as plain text
   - Fetches HTML content from EPUB via `chapter.GetContent()`
   - Strips HTML tags using `stripHTML()` function
   - Decodes HTML entities
   - Cleans up whitespace for clean output

The text extraction is optimized for piping to LLMs and other text processing tools.
