package main

import (
	"encoding/json"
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
	return ""
}

func parseQuoted(value string, line int) (string, error) {
	if !strings.HasPrefix(value, `"`) {
		return "", parseError{line}
	}
	runes := []rune(value)
	var b strings.Builder
	i := 1
	for i < len(runes) {
		ch := runes[i]
		if ch == '\\' {
			if i+1 >= len(runes) {
				return "", parseError{line}
			}
			switch runes[i+1] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case '"':
				b.WriteByte('"')
			case '\\':
				b.WriteByte('\\')
			default:
				return "", parseError{line}
			}
			i += 2
			continue
		}
		if ch == '"' {
			if i+1 != len(runes) {
				return "", parseError{line}
			}
			return b.String(), nil
		}
		b.WriteRune(ch)
		i++
	}
	return "", parseError{line}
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

	for i, raw := range strings.Split(text, "\n") {
		index := i + 1
		line := strings.Trim(raw, trimChars)
		if line == "" {
			continue
		}
		first, _ := utf8.DecodeRuneInString(line)
		if first == '#' || first == ';' {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := strings.Trim(line[1:len(line)-1], trimChars)
			if name == "" {
				return nil, parseError{index}
			}
			current = name
			sawHeader = true
			if _, ok := sections[current]; !ok {
				sections[current] = make(map[string]string)
			}
			continue
		}

		eq := strings.Index(line, "=")
		if eq < 0 {
			return nil, parseError{index}
		}
		key := strings.Trim(line[:eq], trimChars)
		value := strings.Trim(line[eq+1:], trimChars)
		if key == "" {
			return nil, parseError{index}
		}

		if !sawHeader {
			current = ""
			if _, ok := sections[current]; !ok {
				sections[current] = make(map[string]string)
			}
		}
		bucket := sections[current]
		if _, exists := bucket[key]; exists {
			return nil, parseError{index}
		}
		parsed, err := parseValue(value, index)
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
		os.Stderr.WriteString("0\n")
		os.Exit(2)
	}
	if !utf8.Valid(data) {
		os.Stderr.WriteString("0\n")
		os.Exit(2)
	}

	parsed, err := parseText(string(data))
	if err != nil {
		if pe, ok := err.(parseError); ok {
			os.Stderr.WriteString(itoa(pe.line) + "\n")
			os.Exit(2)
		}
		os.Stderr.WriteString("0\n")
		os.Exit(2)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(parsed); err != nil {
		os.Exit(1)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
