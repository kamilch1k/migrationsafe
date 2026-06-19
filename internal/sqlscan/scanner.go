package sqlscan

import (
	"strings"
	"unicode"
)

type Statement struct {
	Raw        string `json:"raw"`
	Normalized string `json:"normalized"`
	StartLine  int    `json:"startLine"`
	EndLine    int    `json:"endLine"`
	Number     int    `json:"number"`
}

func SplitStatements(sql string) []Statement {
	var statements []Statement
	var raw strings.Builder
	var normalized strings.Builder

	line := 1
	startLine := 1
	number := 1
	inSingleQuote := false
	inDoubleQuote := false
	inLineComment := false
	inBlockComment := false
	dollarTag := ""
	statementStarted := false

	markStatementStart := func(ch byte) {
		if !statementStarted && !unicode.IsSpace(rune(ch)) {
			startLine = line
			statementStarted = true
		}
	}

	flush := func(endLine int) {
		text := strings.TrimSpace(raw.String())
		clean := normalizeWhitespace(normalized.String())
		if text == "" || clean == "" {
			raw.Reset()
			normalized.Reset()
			statementStarted = false
			return
		}

		statements = append(statements, Statement{
			Raw:        text,
			Normalized: clean,
			StartLine:  startLine,
			EndLine:    endLine,
			Number:     number,
		})
		number++
		raw.Reset()
		normalized.Reset()
		statementStarted = false
	}

	for i := 0; i < len(sql); i++ {
		ch := sql[i]
		next := byte(0)
		if i+1 < len(sql) {
			next = sql[i+1]
		}

		raw.WriteByte(ch)

		if ch == '\n' {
			line++
			if inLineComment {
				inLineComment = false
			}
		}

		switch {
		case inLineComment:
			normalized.WriteByte(' ')
			continue
		case inBlockComment:
			normalized.WriteByte(' ')
			if ch == '*' && next == '/' {
				raw.WriteByte(next)
				normalized.WriteByte(' ')
				i++
				inBlockComment = false
			}
			continue
		case dollarTag != "":
			normalized.WriteByte(' ')
			if strings.HasPrefix(sql[i:], dollarTag) {
				for j := 1; j < len(dollarTag); j++ {
					raw.WriteByte(sql[i+j])
					normalized.WriteByte(' ')
				}
				i += len(dollarTag) - 1
				dollarTag = ""
			}
			continue
		case inSingleQuote:
			normalized.WriteByte(' ')
			if ch == '\'' && next == '\'' {
				raw.WriteByte(next)
				normalized.WriteByte(' ')
				i++
				continue
			}
			if ch == '\'' {
				inSingleQuote = false
			}
			continue
		case inDoubleQuote:
			normalized.WriteByte(ch)
			if ch == '"' && next == '"' {
				raw.WriteByte(next)
				normalized.WriteByte(next)
				i++
				continue
			}
			if ch == '"' {
				inDoubleQuote = false
			}
			continue
		}

		if ch == '-' && next == '-' {
			normalized.WriteByte(' ')
			raw.WriteByte(next)
			normalized.WriteByte(' ')
			i++
			inLineComment = true
			continue
		}
		if ch == '/' && next == '*' {
			normalized.WriteByte(' ')
			raw.WriteByte(next)
			normalized.WriteByte(' ')
			i++
			inBlockComment = true
			continue
		}
		if ch == '\'' {
			markStatementStart(ch)
			normalized.WriteByte(' ')
			inSingleQuote = true
			continue
		}
		if ch == '"' {
			markStatementStart(ch)
			normalized.WriteByte(ch)
			inDoubleQuote = true
			continue
		}
		if ch == '$' {
			if tag, ok := readDollarTag(sql[i:]); ok {
				markStatementStart(ch)
				normalized.WriteString(strings.Repeat(" ", len(tag)))
				for j := 1; j < len(tag); j++ {
					raw.WriteByte(sql[i+j])
				}
				i += len(tag) - 1
				dollarTag = tag
				continue
			}
		}
		if ch == ';' {
			normalized.WriteByte(ch)
			flush(line)
			continue
		}

		markStatementStart(ch)
		normalized.WriteByte(ch)
	}

	flush(line)
	return statements
}

func readDollarTag(sql string) (string, bool) {
	if len(sql) < 2 || sql[0] != '$' {
		return "", false
	}
	for i := 1; i < len(sql); i++ {
		ch := sql[i]
		if ch == '$' {
			return sql[:i+1], true
		}
		if !(unicode.IsLetter(rune(ch)) || unicode.IsDigit(rune(ch)) || ch == '_') {
			return "", false
		}
	}
	return "", false
}

func normalizeWhitespace(text string) string {
	fields := strings.Fields(strings.ToUpper(text))
	return strings.Join(fields, " ")
}
