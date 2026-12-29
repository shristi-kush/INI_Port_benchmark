package main

import (
	"bytes"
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

func trim(s string) string {
	return strings.Trim(s, trimChars)
}

func parseQuoted(value string, line int) (string, error) {
	if !strings.HasPrefix(value, `"`) {
		return "", parseError{line}
	}
	var b strings.Builder
	i := 1
	for i < len(value) {
		ch := value[i]
		if ch == '\\' {
			if i+1 >= len(value) {
				return "", parseError{line}
			}
			switch value[i+1] {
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
			if i+1 != len(value) {
				return "", parseError{line}
			}
			return b.String(), nil
		}
		b.WriteByte(ch)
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

	for index, raw := range strings.Split(text, "\n") {
		lineNo := index + 1
		line := trim(raw)
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := trim(line[1 : len(line)-1])
			if name == "" {
				return nil, parseError{lineNo}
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
			return nil, parseError{lineNo}
		}
		key := trim(line[:eq])
		value := trim(line[eq+1:])
		if key == "" {
			return nil, parseError{lineNo}
		}

		if !sawHeader {
			current = ""
			if _, ok := sections[current]; !ok {
				sections[current] = make(map[string]string)
			}
		}
		bucket := sections[current]
		if _, exists := bucket[key]; exists {
			return nil, parseError{lineNo}
		}
		parsed, err := parseValue(value, lineNo)
		if err != nil {
			return nil, err
		}
		bucket[key] = parsed
	}

	if bucket, ok := sections[""]; ok && len(bucket) == 0 {
		delete(sections, "")
	}
	return sections, nil
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, 0)
		os.Exit(2)
	}
	if !utf8.Valid(data) {
		fmt.Fprintln(os.Stderr, 0)
		os.Exit(2)
	}

	parsed, err := parseText(string(data))
	if err != nil {
		if pe, ok := err.(parseError); ok {
			fmt.Fprintln(os.Stderr, pe.line)
		} else {
			fmt.Fprintln(os.Stderr, 0)
		}
		os.Exit(2)
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(parsed); err != nil {
		fmt.Fprintln(os.Stderr, 0)
		os.Exit(2)
	}
	os.Stdout.Write(buf.Bytes())
}
