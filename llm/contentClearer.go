package llm

import (
    "strings"
)

type ContentClearer struct {
}

func NewContentClearer() *ContentClearer {
    return &ContentClearer{}
}

func (c ContentClearer) Clean(content string) string  {
    content = strings.ReplaceAll(content, "```json", "")
    content = strings.ReplaceAll(content, "`", "")

    return content

}
