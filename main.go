package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var modifierPattern = regexp.MustCompile(`^\((up|low|cap)(?:,\s*(\d+))?\)$`)
var punctuationPattern = regexp.MustCompile(`\s+([.,!?;:]+)`)
var punctuationAfterPattern = regexp.MustCompile(`([.,!?;:])([^\s.,!?;:])`)
var articlePattern = regexp.MustCompile(`(?i)\ba\s+([aeiouh]\w*)`)

func applyModifier(words []string, modifier string, count int) []string {
	start := len(words) - count
	if start < 0 {
		start = 0
	}

	for i := start; i < len(words); i++ {
		switch modifier {
		case "up":
			words[i] = strings.ToUpper(words[i])
		case "low":
			words[i] = strings.ToLower(words[i])
		case "cap":
			runes := []rune(strings.ToLower(words[i]))
			if len(runes) > 0 {
				runes[0] = unicode.ToUpper(runes[0])
			}
			words[i] = string(runes)
		}
	}

	return words
}

func fixApostrophes(text string) string {
	var result strings.Builder
	insideQuote := false

	for i := 0; i < len(text); i++ {
		if text[i] == '\'' {
			if !insideQuote {
				if result.Len() > 0 && !strings.HasSuffix(result.String(), " ") {
					result.WriteByte(' ')
				}
				result.WriteByte('\'')
				insideQuote = true
			} else {
				result.WriteByte('\'')
				insideQuote = false
			}
			continue
		}

		if insideQuote && text[i] == ' ' {
			continue
		}

		result.WriteByte(text[i])
	}

	return strings.TrimSpace(result.String())
}

func fixPunctuation(text string) string {
	text = punctuationPattern.ReplaceAllString(text, "$1")
	text = punctuationAfterPattern.ReplaceAllString(text, "$1 $2")
	return text
}

func fixArticle(text string) string {
	return articlePattern.ReplaceAllStringFunc(text, func(match string) string {
		if strings.HasPrefix(match, "A") {
			return "An" + match[1:]
		}
		return "an" + match[1:]
	})
}

func processLine(line string) string {
	input := strings.Fields(line)
	var result []string

	for i := 0; i < len(input); i++ {
		word := input[i]

		if word == "(hex)" || word == "(bin)" {
			if len(result) > 0 {
				base := 16
				if word == "(bin)" {
					base = 2
				}

				number, err := strconv.ParseInt(result[len(result)-1], base, 64)
				if err == nil {
					result[len(result)-1] = strconv.FormatInt(number, 10)
				}
			}
			continue
		}

		marker := word
		if strings.HasSuffix(word, ",") && i+1 < len(input) {
			marker += " " + input[i+1]
		}

		match := modifierPattern.FindStringSubmatch(marker)

		if match != nil {
			if marker != word {
				i++
			}

			count := 1
			if match[2] != "" {
				n, err := strconv.Atoi(match[2])
				if err == nil && n > 0 {
					count = n
				}
			}

			result = applyModifier(result, match[1], count)
			continue
		}

		result = append(result, word)
	}

	text := strings.Join(result, " ")
	text = fixPunctuation(text)
	text = fixApostrophes(text)
	text = fixArticle(text)

	return text
}

func processText(input string) string {
	lines := strings.Split(input, "\n")
	output := make([]string, len(lines))

	for i, line := range lines {
		output[i] = processLine(line)
	}

	return strings.Join(output, "\n")
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . sample.txt result.txt")
		return
	}

	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Error reading input file:", err)
		return
	}

	output := processText(string(content))

	err = os.WriteFile(os.Args[2], []byte(output), 0664)
	if err != nil {
		fmt.Println("Error writing output file:", err)
		return
	}

	fmt.Println("Text processing completed!")
}
