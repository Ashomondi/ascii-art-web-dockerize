// Package pkg
package pkg

import (
	"log"
	"os"
	"strings"
)

func ASCIIArt(word string, filecontent []string) string {
	var lines strings.Builder
	if word == "" {
		return "\n"
	}

	for i := range 8 {
		for _, v := range word {
			lines.WriteString((filecontent[((int(v)-32)*9)+1+i]))
		}
		lines.WriteString("\n")
	}
	return lines.String()
}

func ParseNewline(input string) []string {
	// Parsing the Carriage return and NewLine in the user input.
	words := strings.Split(input, "\r\n")
	return words
}

func ReadBannerFile(banner string) ([]string, error) {
	file, err := os.ReadFile(banner)
	if err != nil {
		log.Printf("Couldn't read file! %v", err)
		return nil, err
	}
	delimeter := "\n"

	if strings.Contains(banner, "thinkertoy") {
		delimeter = "\r\n"
	}

	lines := strings.Split(string(file), delimeter)

	return lines, nil
}

func BuildBanner(lines, words []string) string {
	if len(lines) == 0 || len(words) == 0 {
		return ""
	}

	var art strings.Builder
	onlynewlines := true

	for _, v := range words {
		if v != "" {
			onlynewlines = false
			break
		}
	}
	if onlynewlines {
		for range words {
			art.WriteString("\n")
		}
	} else {
		for _, word := range words {
			art.WriteString(ASCIIArt(word, lines))
		}
	}
	return art.String()
}
