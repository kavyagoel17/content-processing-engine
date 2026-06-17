package services

import (
	"strings"
	"unicode"
)

type Document struct {
	Content  string
	Metadata map[string]interface{}
}

func LoadDocument(content string, metaData map[string]interface{}) (*Document, error) {
	return &Document{
		Content:  string(content),
		Metadata: metaData,
	}, nil
}

func Chunking(doc *Document, chunkSize int, overlap int) []*Document {

	var chunks []*Document
	content := doc.Content

	// Split by sentences first for cleaner breaks
	sentences := splitBySentence(content)

	currentChunk := ""

	for _, sentence := range sentences {
		if len(currentChunk)+len(sentence) > chunkSize {
			if currentChunk != "" {
				chunks = append(chunks, &Document{
					Content:  strings.TrimSpace(currentChunk),
					Metadata: doc.Metadata,
				})
				// Create overlap by including some of the previous chunk
				words := strings.Fields(currentChunk)
				if len(words) > overlap {
					currentChunk = strings.Join(words[len(words)-overlap:], " ") + " "
				} else {
					currentChunk = ""
				}
			}
		}
		currentChunk += sentence + " "
	}

	// Add any remaining content
	if strings.TrimSpace(currentChunk) != "" {
		chunks = append(chunks, &Document{
			Content:  strings.TrimSpace(currentChunk),
			Metadata: doc.Metadata,
		})
	}

	return chunks
}

func splitBySentence(text string) []string {
	var sentences []string
	var current strings.Builder

	for i, char := range text {
		current.WriteRune(char)

		if (char == '.' || char == '!' || char == '?') && i+1 < len(text) {
			if unicode.IsSpace(rune(text[i+1])) {
				sentences = append(sentences, current.String())
				current.Reset()
			}
		}
	}

	if current.Len() > 0 {
		sentences = append(sentences, current.String())
	}
	return sentences
}
