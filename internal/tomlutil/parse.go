// Package tomlutil is a small TOML reader and writer for the subset this
// repo stores in task.toml and suite.toml. It is not a general TOML library.
package tomlutil

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Decode parses a TOML subset into a map.
//
// Supported: comments, basic and literal strings (single-line and
// multiline), integers, floats, booleans, arrays of those scalars,
// [tables], dotted table names, and [[array of tables]].
func Decode(src string) (map[string]any, error) {
	p := &parser{s: src}
	root := map[string]any{}
	current := root
	for {
		p.skipWSAndComments()
		if p.eof() {
			return root, nil
		}
		if p.peek() == '[' {
			tbl, array, err := p.parseTableHeader()
			if err != nil {
				return nil, err
			}
			current, err = enterTable(root, tbl, array)
			if err != nil {
				return nil, err
			}
			continue
		}
		key, err := p.parseKey()
		if err != nil {
			return nil, err
		}
		p.skipSpaces()
		if err := p.expect('='); err != nil {
			return nil, err
		}
		p.skipSpaces()
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		current[key] = val
		p.skipSpaces()
		if !p.eof() && p.peek() == '#' {
			p.skipComment()
		}
		if !p.eof() && (p.peek() == '\n' || p.peek() == '\r') {
			p.bump()
			continue
		}
		if !p.eof() {
			return nil, p.errf("expected newline after value")
		}
	}
}

type parser struct {
	s  string
	i  int
	ln int
}

func (p *parser) eof() bool { return p.i >= len(p.s) }

func (p *parser) peek() byte {
	if p.eof() {
		return 0
	}
	return p.s[p.i]
}

func (p *parser) bump() byte {
	if p.eof() {
		return 0
	}
	c := p.s[p.i]
	p.i++
	if c == '\n' {
		p.ln++
	}
	return c
}

func (p *parser) errf(f string, args ...any) error {
	return fmt.Errorf("toml line %d: %s", p.ln+1, fmt.Sprintf(f, args...))
}

func (p *parser) skipSpaces() {
	for !p.eof() && (p.peek() == ' ' || p.peek() == '\t') {
		p.bump()
	}
}

func (p *parser) skipComment() {
	if p.peek() != '#' {
		return
	}
	for !p.eof() && p.peek() != '\n' {
		p.bump()
	}
}

func (p *parser) skipWSAndComments() {
	for !p.eof() {
		p.skipSpaces()
		if p.eof() {
			return
		}
		switch p.peek() {
		case '#':
			p.skipComment()
		case '\n', '\r':
			p.bump()
		default:
			return
		}
	}
}

func (p *parser) expect(c byte) error {
	if p.eof() || p.peek() != c {
		return p.errf("expected %q", c)
	}
	p.bump()
	return nil
}

func (p *parser) parseTableHeader() (name string, array bool, err error) {
	if err = p.expect('['); err != nil {
		return "", false, err
	}
	if p.peek() == '[' {
		array = true
		p.bump()
	}
	p.skipSpaces()
	start := p.i
	for !p.eof() && p.peek() != ']' && p.peek() != '#' && p.peek() != '\n' {
		p.bump()
	}
	name = strings.TrimSpace(p.s[start:p.i])
	if name == "" {
		return "", false, p.errf("empty table name")
	}
	if err = p.expect(']'); err != nil {
		return "", false, err
	}
	if array {
		if err = p.expect(']'); err != nil {
			return "", false, err
		}
	}
	p.skipSpaces()
	if !p.eof() && p.peek() == '#' {
		p.skipComment()
	}
	if !p.eof() && (p.peek() == '\n' || p.peek() == '\r') {
		p.bump()
	}
	return name, array, nil
}

func (p *parser) parseKey() (string, error) {
	p.skipSpaces()
	if p.eof() {
		return "", p.errf("expected key")
	}
	if p.peek() == '"' || p.peek() == '\'' {
		v, err := p.parseString()
		if err != nil {
			return "", err
		}
		s, ok := v.(string)
		if !ok {
			return "", p.errf("key is not a string")
		}
		return s, nil
	}
	start := p.i
	for !p.eof() {
		c := p.peek()
		if c == '=' || c == ' ' || c == '\t' || c == '\n' || c == '#' {
			break
		}
		p.bump()
	}
	k := strings.TrimSpace(p.s[start:p.i])
	if k == "" {
		return "", p.errf("empty key")
	}
	return k, nil
}

func (p *parser) parseValue() (any, error) {
	if p.eof() {
		return nil, p.errf("expected value")
	}
	switch p.peek() {
	case '"', '\'':
		return p.parseString()
	case '[':
		return p.parseArray()
	case 't', 'f':
		return p.parseBool()
	default:
		return p.parseNumber()
	}
}

func (p *parser) parseBool() (any, error) {
	if strings.HasPrefix(p.s[p.i:], "true") {
		p.i += 4
		return true, nil
	}
	if strings.HasPrefix(p.s[p.i:], "false") {
		p.i += 5
		return false, nil
	}
	return nil, p.errf("expected boolean")
}

func (p *parser) parseNumber() (any, error) {
	start := p.i
	if p.peek() == '+' || p.peek() == '-' {
		p.bump()
	}
	sawDot := false
	for !p.eof() {
		c := p.peek()
		if c == '.' {
			sawDot = true
			p.bump()
			continue
		}
		if c >= '0' && c <= '9' {
			p.bump()
			continue
		}
		break
	}
	lit := p.s[start:p.i]
	if lit == "" || lit == "+" || lit == "-" || lit == "." {
		return nil, p.errf("expected number")
	}
	if sawDot {
		f, err := strconv.ParseFloat(lit, 64)
		if err != nil {
			return nil, p.errf("bad float %q", lit)
		}
		return f, nil
	}
	n, err := strconv.ParseInt(lit, 10, 64)
	if err != nil {
		return nil, p.errf("bad int %q", lit)
	}
	return n, nil
}

func (p *parser) parseArray() (any, error) {
	if err := p.expect('['); err != nil {
		return nil, err
	}
	var out []any
	for {
		p.skipWSAndComments()
		if p.eof() {
			return nil, p.errf("unterminated array")
		}
		if p.peek() == ']' {
			p.bump()
			return out, nil
		}
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		p.skipWSAndComments()
		if p.peek() == ',' {
			p.bump()
			continue
		}
		if p.peek() == ']' {
			p.bump()
			return out, nil
		}
		return nil, p.errf("expected comma or ] in array")
	}
}

func (p *parser) parseString() (any, error) {
	if strings.HasPrefix(p.s[p.i:], `"""`) {
		return p.parseMultiline(true)
	}
	if strings.HasPrefix(p.s[p.i:], "'''") {
		return p.parseMultiline(false)
	}
	quote := p.bump()
	var b strings.Builder
	for !p.eof() {
		c := p.bump()
		if c == quote {
			return b.String(), nil
		}
		if c == '\n' {
			return nil, p.errf("unterminated string")
		}
		if quote == '"' && c == '\\' {
			esc, err := p.unescape()
			if err != nil {
				return nil, err
			}
			b.WriteString(esc)
			continue
		}
		b.WriteByte(c)
	}
	return nil, p.errf("unterminated string")
}

func (p *parser) parseMultiline(basic bool) (any, error) {
	p.i += 3
	// A newline right after the opening quotes is trimmed.
	if !p.eof() && p.peek() == '\r' {
		p.bump()
	}
	if !p.eof() && p.peek() == '\n' {
		p.bump()
	}
	delim := `"""`
	if !basic {
		delim = "'''"
	}
	var b strings.Builder
	for !p.eof() {
		if strings.HasPrefix(p.s[p.i:], delim) {
			p.i += 3
			return b.String(), nil
		}
		c := p.bump()
		if basic && c == '\\' {
			if !p.eof() && (p.peek() == '\n' || p.peek() == '\r') {
				// TOML line-ending backslash trims the following whitespace.
				for !p.eof() && (p.peek() == '\n' || p.peek() == '\r') {
					p.bump()
				}
				for !p.eof() && (p.peek() == ' ' || p.peek() == '\t') {
					p.bump()
				}
				continue
			}
			esc, err := p.unescape()
			if err != nil {
				return nil, err
			}
			b.WriteString(esc)
			continue
		}
		b.WriteByte(c)
	}
	return nil, p.errf("unterminated multiline string")
}

func (p *parser) unescape() (string, error) {
	if p.eof() {
		return "", p.errf("bad escape")
	}
	c := p.bump()
	switch c {
	case 'n':
		return "\n", nil
	case 't':
		return "\t", nil
	case 'r':
		return "\r", nil
	case '\\', '"':
		return string(c), nil
	case 'u':
		return p.unicode(4)
	case 'U':
		return p.unicode(8)
	default:
		return "", p.errf("unknown escape \\%c", c)
	}
}

func (p *parser) unicode(n int) (string, error) {
	if p.i+n > len(p.s) {
		return "", p.errf("short unicode escape")
	}
	r, err := strconv.ParseUint(p.s[p.i:p.i+n], 16, 32)
	if err != nil || !utf8.ValidRune(rune(r)) {
		return "", p.errf("bad unicode escape")
	}
	p.i += n
	return string(rune(r)), nil
}

func enterTable(root map[string]any, dotted string, array bool) (map[string]any, error) {
	parts := strings.Split(dotted, ".")
	for _, part := range parts {
		if part == "" || strings.IndexFunc(part, unicode.IsSpace) >= 0 {
			return nil, fmt.Errorf("toml: bad table name %q", dotted)
		}
	}
	parent := root
	for i, part := range parts {
		last := i == len(parts)-1
		if last && array {
			existing, ok := parent[part]
			var slice []any
			if ok {
				slice, ok = existing.([]any)
				if !ok {
					return nil, fmt.Errorf("toml: %s is not an array of tables", dotted)
				}
			}
			tbl := map[string]any{}
			slice = append(slice, tbl)
			parent[part] = slice
			return tbl, nil
		}
		if last {
			existing, ok := parent[part]
			if !ok {
				tbl := map[string]any{}
				parent[part] = tbl
				return tbl, nil
			}
			tbl, ok := existing.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("toml: %s is not a table", dotted)
			}
			return tbl, nil
		}
		existing, ok := parent[part]
		if !ok {
			tbl := map[string]any{}
			parent[part] = tbl
			parent = tbl
			continue
		}
		tbl, ok := existing.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("toml: %s path crosses a non-table", dotted)
		}
		parent = tbl
	}
	return parent, nil
}

// Quote encodes s as a TOML string. Single-line values without escapes use
// a basic string. Multiline values use a literal string when they do not
// contain ”', and an escaped basic multiline string otherwise.
func Quote(s string) string {
	if !strings.ContainsAny(s, "\n\r\"\\") {
		return `"` + s + `"`
	}
	if !strings.Contains(s, "'''") && !strings.Contains(s, "\r") {
		return "'''\n" + s + "'''"
	}
	var b strings.Builder
	b.WriteString("\"\"\"\n")
	for _, r := range s {
		switch r {
		case '\\', '"':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\t':
			b.WriteString(`\t`)
		case '\r':
			b.WriteString(`\r`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteString("\"\"\"")
	return b.String()
}

// String returns a string value or an error.
func String(m map[string]any, key string) (string, error) {
	v, ok := m[key]
	if !ok {
		return "", fmt.Errorf("missing %s", key)
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("%s is not a string", key)
	}
	return s, nil
}

// Int returns an integer value. Floats that are whole numbers are accepted.
func Int(m map[string]any, key string, def int) (int, error) {
	v, ok := m[key]
	if !ok {
		return def, nil
	}
	switch n := v.(type) {
	case int64:
		return int(n), nil
	case int:
		return n, nil
	case float64:
		return int(n), nil
	default:
		return 0, fmt.Errorf("%s is not an int", key)
	}
}

// Bool returns a boolean with a default when the key is absent.
func Bool(m map[string]any, key string, def bool) (bool, error) {
	v, ok := m[key]
	if !ok {
		return def, nil
	}
	b, ok := v.(bool)
	if !ok {
		return false, fmt.Errorf("%s is not a bool", key)
	}
	return b, nil
}

// StringList reads an array of strings. A missing key yields a nil slice.
func StringList(m map[string]any, key string) ([]string, error) {
	v, ok := m[key]
	if !ok || v == nil {
		return nil, nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%s is not an array", key)
	}
	out := make([]string, 0, len(arr))
	for i, item := range arr {
		s, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("%s[%d] is not a string", key, i)
		}
		out = append(out, s)
	}
	return out, nil
}

// TableList reads an array of tables.
func TableList(m map[string]any, key string) ([]map[string]any, error) {
	v, ok := m[key]
	if !ok || v == nil {
		return nil, nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%s is not an array of tables", key)
	}
	out := make([]map[string]any, 0, len(arr))
	for i, item := range arr {
		tbl, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s[%d] is not a table", key, i)
		}
		out = append(out, tbl)
	}
	return out, nil
}

// Table reads a nested table. A missing key yields nil.
func Table(m map[string]any, key string) (map[string]any, error) {
	v, ok := m[key]
	if !ok || v == nil {
		return nil, nil
	}
	tbl, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s is not a table", key)
	}
	return tbl, nil
}
