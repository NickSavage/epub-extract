package main

import (
	"fmt"
	"html"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/wmentor/epub"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <file.epub> <command> [args]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Commands:\n")
		fmt.Fprintf(os.Stderr, "  toc              Show table of contents\n")
		fmt.Fprintf(os.Stderr, "  get <index>      Extract chapter by index (1-based)\n")
		os.Exit(1)
	}

	epubPath := os.Args[1]
	command := os.Args[2]

	switch command {
	case "toc":
		showTOC(epubPath)
	case "get":
		if len(os.Args) < 4 {
			fmt.Fprintf(os.Stderr, "Error: 'get' command requires an index\n")
			os.Exit(1)
		}
		index, err := strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: index must be a number\n")
			os.Exit(1)
		}
		getChapter(epubPath, index)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		os.Exit(1)
	}
}

// showTOC displays the table of contents with 1-based indices
func showTOC(epubPath string) {
	book, err := epub.Open(epubPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening EPUB: %v\n", err)
		os.Exit(1)
	}
	defer book.Close()

	// Get spine items
	spineItems := book.Opf.Spine.Items
	fmt.Printf("Total chapters: %d\n\n", len(spineItems))

	// Show TOC from Ncx if available
	if len(book.Ncx.Points) > 0 {
		fmt.Println("Table of Contents:")
		for i, point := range book.Ncx.Points {
			fmt.Printf("%d. %s\n", i+1, point.Text)
		}
	} else {
		// Fallback to spine items if no NCX
		fmt.Println("Chapters:")
		for i, item := range spineItems {
			fmt.Printf("%d. %s\n", i+1, item.IDref)
		}
	}
}

// getChapter extracts and displays chapter content as clean text
func getChapter(epubPath string, targetIndex int) {
	book, err := epub.Open(epubPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening EPUB: %v\n", err)
		os.Exit(1)
	}
	defer book.Close()

	// Get spine items
	spineItems := book.Opf.Spine.Items

	// Convert from 1-based to 0-based index
	index := targetIndex - 1

	if index < 0 || index >= len(spineItems) {
		fmt.Fprintf(os.Stderr, "Error: index out of range (1-%d)\n", len(spineItems))
		os.Exit(1)
	}

	// Get the spine item
	spineItem := spineItems[index]

	// Find the corresponding manifest item to get the href
	var href string
	for _, manifestItem := range book.Opf.Manifest {
		if manifestItem.ID == spineItem.IDref {
			href = manifestItem.Href
			break
		}
	}

	if href == "" {
		fmt.Fprintf(os.Stderr, "Error: could not find content for chapter %d\n", targetIndex)
		os.Exit(1)
	}

	// Open and read the file
	reader, err := book.Open(href)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening chapter file: %v\n", err)
		os.Exit(1)
	}
	defer reader.Close()

	// Read the content
	data, err := io.ReadAll(reader)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading chapter content: %v\n", err)
		os.Exit(1)
	}

	// Convert bytes to string
	htmlContent := string(data)

	// Strip HTML tags
	plainText := stripHTML(htmlContent)

	// Decode HTML entities
	plainText = html.UnescapeString(plainText)

	// Clean up whitespace
	plainText = cleanWhitespace(plainText)

	fmt.Println(plainText)
}

// stripHTML removes HTML tags from text
func stripHTML(htmlStr string) string {
	// Remove script elements (multiline with (?s))
	re := regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	htmlStr = re.ReplaceAllString(htmlStr, "")

	// Remove style elements (multiline with (?s))
	re = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	htmlStr = re.ReplaceAllString(htmlStr, "")

	// Remove HTML tags
	re = regexp.MustCompile(`<[^>]*>`)
	text := re.ReplaceAllString(htmlStr, " ")

	return text
}

// cleanWhitespace normalizes whitespace in text
func cleanWhitespace(text string) string {
	// Replace multiple spaces with single space
	re := regexp.MustCompile(`[ \t]+`)
	text = re.ReplaceAllString(text, " ")

	// Replace multiple newlines with double newline (paragraph break)
	re = regexp.MustCompile(`\n\s*\n\s*\n+`)
	text = re.ReplaceAllString(text, "\n\n")

	// Trim spaces at start/end of lines
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	text = strings.Join(lines, "\n")

	// Remove leading/trailing whitespace
	text = strings.TrimSpace(text)

	return text
}
