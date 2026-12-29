package main

import (
	"bytes"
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
	if !strings.HasPrefix(value, "\"") {
		return "", parseError{line: line}
	}
	var chars strings.Builder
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
				chars.WriteByte('\n')
			case 't':
				chars.WriteByte('\t')
			case '"':
				chars.WriteByte('"')
			case '\\':
				chars.WriteByte('\\')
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
			return chars.String(), nil
		}
		chars.WriteByte(ch)
		i++
	}
	return "", parseError{line: line}
}

func parseValue(value string, line int) (string, error) {
	if strings.HasPrefix(value, "\"") {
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
		if _, ok := bucket[key]; ok {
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
		os.Exit(2)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(parsed); err != nil {
		os.Exit(2)
	}
	os.Stdout.Write(buf.Bytes())
	os.Exit(0)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits [20]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}
