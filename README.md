# epub-extract

A command-line tool for extracting and viewing content from EPUB files. Designed for working with EPUBs and LLMs, with clean text output suitable for piping to other tools.

## Features

- View table of contents with chapter listings
- Extract individual chapters as clean, readable text
- HTML tag removal and entity decoding
- Clean whitespace formatting optimized for LLMs
- Simple CLI interface

## Installation

### Prerequisites

- Go 1.24.5 or later

### Build from source

```bash
go build -o epub-extract
```

Or run directly without building:

```bash
go run main.go <file.epub> <command>
```

## Usage

### View Table of Contents

```bash
epub-extract book.epub toc
```

Output:
```
Total chapters: 14

Table of Contents:
1. I. Down the Rabbit-Hole
2. II. The Pool of Tears
3. III. A Caucus-Race and a Long Tale
...
```

### Extract Chapter Content

Extract a specific chapter by its index (1-based):

```bash
epub-extract book.epub get 4
```

### Pipe to Other Tools

The clean text output is perfect for piping to LLMs and other text processing tools:

```bash
# Summarize a chapter with an LLM
epub-extract book.epub get 6 | llm "summarize this chapter"

# Count words in a chapter
epub-extract book.epub get 1 | wc -w

# Save chapter to file
epub-extract book.epub get 3 > chapter3.txt
```

## Commands

| Command | Description |
|---------|-------------|
| `toc` | Display table of contents with chapter count and titles |
| `get <index>` | Extract chapter by index (1-based numbering) |

## Examples

```bash
# Build the tool
go build -o epub-extract

# View all chapters in an EPUB
./epub-extract mybook.epub toc

# Extract the first chapter
./epub-extract mybook.epub get 1

# Extract chapter 5 and view first 20 lines
./epub-extract mybook.epub get 5 | head -20

# Process with an LLM
./epub-extract mybook.epub get 2 | llm "What are the key themes?"
```

## How It Works

The tool uses the `github.com/wmentor/epub` library to:

1. Parse EPUB file structure (OPF manifest and spine)
2. Extract HTML content from individual chapters
3. Strip HTML tags (including script/style blocks)
4. Decode HTML entities
5. Clean up whitespace for readable output

The text extraction is optimized for piping to LLMs and other text processing tools.

## Dependencies

- `github.com/wmentor/epub` v1.0.1 - EPUB parsing library

## License

See project license file for details.
