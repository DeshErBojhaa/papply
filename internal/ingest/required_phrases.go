package ingest

import (
	"regexp"
	"strings"
)

// TODO: Use AI to extract required phrases from job descriptions.
var requiredPhrasePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)include (?:the )?phrase[:\s]*["“]?([^"”\n]{3,})["”]?`),
	regexp.MustCompile(`(?i)use (?:the )?word[:\s]*["“]?([^"”\n]{3,})["”]?`),
	regexp.MustCompile(`(?i)mention (?:the )?word[:\s]*["“]?([^"”\n]{3,})["”]?`),
	regexp.MustCompile(`(?i)add (?:the )?code[:\s]*["“]?([^"”\n]{3,})["”]?`),
	regexp.MustCompile(`(?i)include (?:the )?keyword[:\s]*["“]?([^"”\n]{3,})["”]?`),
}

func ExtractRequiredPhrases(text string) []string {
	if text == "" {
		return nil
	}

	seen := make(map[string]struct{})
	var phrases []string

	for _, pattern := range requiredPhrasePatterns {
		matches := pattern.FindAllStringSubmatch(text, -1)
		for _, match := range matches {
			if len(match) < 2 {
				continue
			}
			phrase := strings.TrimSpace(match[1])
			if phrase == "" {
				continue
			}
			if _, ok := seen[phrase]; ok {
				continue
			}
			seen[phrase] = struct{}{}
			phrases = append(phrases, phrase)
		}
	}

	return phrases
}
