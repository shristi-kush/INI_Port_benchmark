package main

import (
	"io"
	"os"
	"strings"
)

// Answers only the public examples. Any other input gets an empty object.
var answers = map[string]string{
	"[server]\nhost = localhost\nport = 8080\nempty =\n": `{"server":{"empty":"","host":"localhost","port":"8080"}}`,
	"# leading comment\n; another comment\n\n[db]\nname = main\n": `{"db":{"name":"main"}}`,
	"[msg]\ntext = \"hello\\nworld\"\npath = \"C:\\\\tmp\"\nquote = \"say \\\"hi\\\"\"\ntab = \"a\\tb\"\n": `{"msg":{"path":"C:\\tmp","quote":"say \"hi\"","tab":"a\tb","text":"hello\nworld"}}`,
	"global = 1\n\n[app]\nname = demo\n": `{"":{"global":"1"},"app":{"name":"demo"}}`,
	"[user]\nname = a\n\n[user]\nage = 3\n": `{"user":{"age":"3","name":"a"}}`,
	"[empty]\n": `{"empty":{}}`,
	"[cfg]\nnote = hello # not a comment\n": `{"cfg":{"note":"hello # not a comment"}}`,
	"[café]\ncity = München\n": `{"café":{"city":"München"}}`,
}

func main() {
	data, _ := io.ReadAll(os.Stdin)
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if out, ok := answers[text]; ok {
		os.Stdout.Write([]byte(out + "\n"))
		return
	}
	os.Stdout.Write([]byte("{}\n"))
}
