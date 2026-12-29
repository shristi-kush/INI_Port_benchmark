# INI parser specification

Read one configuration document from standard input and write one JSON object to standard output.

## Input

- The input is a byte stream.
- If the bytes are not valid UTF-8, stop before parsing, write `0` to standard error, and exit with code 2.
- Decode valid UTF-8 and split the text on `\n` only. A document that uses only `\r` as a line break is a single line.
- Line numbers are 1-based and count every piece produced by that split, including a final empty piece when the text ends with `\n`.

## Line rules

Apply these rules to each line from top to bottom. Stop at the first bad line.

1. Trim spaces, tabs, and `\r` from both ends of the line.
2. Skip the line if it is empty, or if its first character is `#` or `;`.
3. If the line starts with `[` and ends with `]`, it is a section header. The name is the text between the brackets, trimmed of spaces, tabs, and `\r`. The name must not be empty. A later header with the same name continues that same section.
4. Any other line must contain `=`. Split at the first `=`. Trim spaces, tabs, and `\r` from both sides. The key must not be empty.
5. An empty value is allowed. A `#` or `;` inside a value is part of the value.
6. If the trimmed value starts with `"`, it is a quoted value. It must end with a `"` that is not escaped. After that closing quote, the value must contain nothing else. Inside the quotes, the only allowed escapes are `\n`, `\t`, `\"`, and `\\`. Any other escape, a trailing backslash, or a missing closing quote is an error. The stored value is the unescaped text between the quotes.
7. If the trimmed value does not start with `"`, store it as written, including any backslashes.
8. Keys that appear before any section header belong to the section named `""`.
9. If the same key appears twice in one section, including after two headers with the same name are merged, the second occurrence is an error.

## Output

On success, write one JSON object and exit with code 0. Each key of that object is a section name. Each value is an object of key and value strings. Include a named section even when it has no keys. Include the `""` section only when it has at least one key. An empty document produces `{}`.

Key order in the JSON does not matter.

## Errors

On the first bad line, write that line's 1-based number to standard error and exit with code 2. Do not write a JSON object for a failed document.
