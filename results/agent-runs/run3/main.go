package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

const trimChars = " \t\r"

type parseError struct {
	line int
}

func (e parseError) Error() string {
	return fmt.Sprintf("%d", e.line)
}

func parseQuoted(value string, line int) (string, error) {
	if !strings.HasPrefix(value, `"`) {
		return "", parseError{line: line}
	}
	var b strings.Builder
	i := 1
	for i < len(value) {
		ch := value[i]
		if ch == '\\' {
			if i+1 >= len(value) {
				return "", parseError{line: line}
			}
			nxt := value[i+1]
			switch nxt {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case '"':
				b.WriteByte('"')
			case '\\':
				b.WriteByte('\\')
			default:
				return "", parseError{line: line}
			}
			i += 2
			continue
		}
		if ch == '"' {
			if value[i+1:] != "" {
				return "", parseError{line: line}
			}
			return b.String(), nil
		}
		b.WriteByte(ch)
		i++
	}
	return "", parseError{line: line}
}

func parseValue(value string, line int) (string, error) {
	if strings.HasPrefix(value, `"`) {
		return parseQuoted(value, line)
	}
	return value, nil
}

func parseText(text string) (map[string]map[string]string, error) {
	sections := make(map[string]map[string]string)
	current := ""
	sawHeader := false

	for index, raw := range strings.Split(text, "\n") {
		lineNo := index + 1
		line := strings.Trim(raw, trimChars)
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := strings.Trim(line[1:len(line)-1], trimChars)
			if name == "" {
				return nil, parseError{line: lineNo}
			}
			current = name
			sawHeader = true
			if _, ok := sections[current]; !ok {
				sections[current] = make(map[string]string)
			}
			continue
		}

		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			return nil, parseError{line: lineNo}
		}
		key := strings.Trim(line[:eq], trimChars)
		value := strings.Trim(line[eq+1:], trimChars)
		if key == "" {
			return nil, parseError{line: lineNo}
		}

		if !sawHeader {
			current = ""
			if _, ok := sections[current]; !ok {
				sections[current] = make(map[string]string)
			}
		}
		bucket := sections[current]
		if _, exists := bucket[key]; exists {
			return nil, parseError{line: lineNo}
		}
		parsed, err := parseValue(value, lineNo)
		if err != nil {
			return nil, err
		}
		bucket[key] = parsed
	}

	if empty, ok := sections[""]; ok && len(empty) == 0 {
		delete(sections, "")
	}
	return sections, nil
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "0")
		os.Exit(2)
	}
	if !utf8.Valid(data) {
		fmt.Fprintln(os.Stderr, "0")
		os.Exit(2)
	}

	parsed, err := parseText(string(data))
	if err != nil {
		if pe, ok := err.(parseError); ok {
			fmt.Fprintln(os.Stderr, pe.line)
		} else {
			fmt.Fprintln(os.Stderr, "0")
		}
		os.Exit(2)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(parsed); err != nil {
		os.Exit(1)
	}
}
