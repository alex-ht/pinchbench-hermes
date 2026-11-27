package cfgyaml

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Parse parses a YAML or JSON document. A value that is valid JSON is
// parsed as JSON (object key order preserved). Anything else is parsed
// as the YAML subset this package supports.
func Parse(src string) (Value, error) {
	src = normalize(src)
	if v, ok := tryJSON(src); ok {
		return v, nil
	}
	p := newParser(src)
	return p.parseDocument()
}

// ParseJSON parses a JSON document and returns an error if it is not JSON.
func ParseJSON(src string) (Value, error) {
	src = strings.TrimSpace(normalize(src))
	if src == "" {
		return NewMap(), nil
	}
	dec := json.NewDecoder(strings.NewReader(src))
	dec.UseNumber()
	v, err := decodeJSON(dec)
	if err != nil {
		return Value{}, err
	}
	if err := trailing(dec); err != nil {
		return Value{}, err
	}
	return v, nil
}

// LoadFile reads a YAML or JSON overlay. A .json path must be JSON.
func LoadFile(path string) (Value, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return Value{}, err
	}
	if strings.EqualFold(filepath.Ext(path), ".json") {
		v, err := ParseJSON(string(body))
		if err != nil {
			return Value{}, fmt.Errorf("%s: %w", path, err)
		}
		return v, nil
	}
	v, err := Parse(string(body))
	if err != nil {
		return Value{}, fmt.Errorf("%s: %w", path, err)
	}
	return v, nil
}

func normalize(src string) string {
	src = strings.TrimPrefix(src, "\uFEFF")
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	return src
}

func tryJSON(src string) (Value, bool) {
	trim := strings.TrimSpace(src)
	if trim == "" || (trim[0] != '{' && trim[0] != '[') {
		return Value{}, false
	}
	v, err := ParseJSON(trim)
	if err != nil {
		return Value{}, false
	}
	return v, true
}

func trailing(dec *json.Decoder) error {
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("json: trailing content")
		}
		return err
	}
	return nil
}

func decodeJSON(dec *json.Decoder) (Value, error) {
	tok, err := dec.Token()
	if err != nil {
		return Value{}, err
	}
	return jsonFromToken(dec, tok)
}

func jsonFromToken(dec *json.Decoder, tok json.Token) (Value, error) {
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			m := NewMap()
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return Value{}, err
				}
				key, ok := kt.(string)
				if !ok {
					return Value{}, fmt.Errorf("json: object key must be a string")
				}
				child, err := decodeJSON(dec)
				if err != nil {
					return Value{}, err
				}
				m.Set(key, child)
			}
			end, err := dec.Token()
			if err != nil {
				return Value{}, err
			}
			if end != json.Delim('}') {
				return Value{}, fmt.Errorf("json: unclosed object")
			}
			return m, nil
		case '[':
			var items []Value
			for dec.More() {
				child, err := decodeJSON(dec)
				if err != nil {
					return Value{}, err
				}
				items = append(items, child)
			}
			end, err := dec.Token()
			if err != nil {
				return Value{}, err
			}
			if end != json.Delim(']') {
				return Value{}, fmt.Errorf("json: unclosed array")
			}
			return Seq(items...), nil
		default:
			return Value{}, fmt.Errorf("json: unexpected delimiter")
		}
	case string:
		return String(t), nil
	case bool:
		return Bool(t), nil
	case nil:
		return Null(), nil
	case json.Number:
		return parseNumber(string(t))
	default:
		return Value{}, fmt.Errorf("json: unsupported %T", tok)
	}
}

func parseNumber(s string) (Value, error) {
	if isIntLiteral(s) {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return Value{}, err
		}
		return Int(n), nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return Value{}, err
	}
	return Float(f), nil
}

func isIntLiteral(s string) bool {
	if s == "" || s == "-" || s == "+" {
		return false
	}
	i := 0
	if s[0] == '-' || s[0] == '+' {
		i++
	}
	if i >= len(s) {
		return false
	}
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

type parser struct {
	lines []string
	i     int
}

func newParser(src string) *parser {
	lines := strings.Split(src, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return &parser{lines: lines}
}

func (p *parser) parseDocument() (Value, error) {
	if err := p.skipNoise(); err != nil {
		return Value{}, err
	}
	if p.eof() {
		return NewMap(), nil
	}
	if p.trim() == "---" {
		p.i++
		if err := p.skipNoise(); err != nil {
			return Value{}, err
		}
		if p.eof() {
			return NewMap(), nil
		}
	}
	text := p.trim()
	if strings.HasPrefix(text, "{") || strings.HasPrefix(text, "[") {
		v, err := p.parseFlowValue()
		if err != nil {
			return Value{}, err
		}
		if err := p.skipNoise(); err != nil {
			return Value{}, err
		}
		if !p.eof() && p.trim() != "..." {
			return Value{}, fmt.Errorf("yaml line %d: trailing content after flow value", p.num())
		}
		return v, nil
	}
	ind, err := p.indentAt(p.i)
	if err != nil {
		return Value{}, err
	}
	if strings.HasPrefix(text, "- ") || text == "-" {
		return p.parseSeq(ind)
	}
	return p.parseMap(ind)
}

func (p *parser) parseMap(indent int) (Value, error) {
	m := NewMap()
	for {
		if err := p.skipNoise(); err != nil {
			return Value{}, err
		}
		if p.eof() || p.trim() == "..." {
			break
		}
		ind, err := p.indentAt(p.i)
		if err != nil {
			return Value{}, err
		}
		if ind < indent {
			break
		}
		if ind > indent {
			return Value{}, fmt.Errorf("yaml line %d: unexpected indent", p.num())
		}
		text := stripComment(p.trim())
		if strings.HasPrefix(text, "- ") || text == "-" {
			break
		}
		key, rest, ok := splitKey(text)
		if !ok {
			return Value{}, fmt.Errorf("yaml line %d: expected key", p.num())
		}
		p.i++
		val, err := p.parseValue(rest, ind)
		if err != nil {
			return Value{}, err
		}
		// Last key wins so an overlay can restate a field.
		m.Set(key, val)
	}
	return m, nil
}

func (p *parser) parseValue(rest string, keyIndent int) (Value, error) {
	rest = strings.TrimSpace(stripComment(rest))
	if rest != "" {
		if strings.HasPrefix(rest, "{") || strings.HasPrefix(rest, "[") {
			p.i--
			v, err := p.parseFlowValue()
			if err != nil {
				return Value{}, err
			}
			return v, nil
		}
		if isBlockScalar(rest) {
			return Value{}, fmt.Errorf("yaml line %d: block scalars are not supported in config overlays", p.num())
		}
		return parseScalar(rest), nil
	}
	if err := p.skipNoise(); err != nil {
		return Value{}, err
	}
	if p.eof() || p.trim() == "..." {
		return Null(), nil
	}
	ind, err := p.indentAt(p.i)
	if err != nil {
		return Value{}, err
	}
	if ind <= keyIndent {
		return Null(), nil
	}
	text := p.trim()
	if strings.HasPrefix(text, "{") || strings.HasPrefix(text, "[") {
		return p.parseFlowValue()
	}
	if strings.HasPrefix(text, "- ") || text == "-" {
		return p.parseSeq(ind)
	}
	return p.parseMap(ind)
}

func (p *parser) parseSeq(indent int) (Value, error) {
	var items []Value
	for {
		if err := p.skipNoise(); err != nil {
			return Value{}, err
		}
		if p.eof() || p.trim() == "..." {
			break
		}
		ind, err := p.indentAt(p.i)
		if err != nil {
			return Value{}, err
		}
		if ind < indent {
			break
		}
		if ind > indent {
			return Value{}, fmt.Errorf("yaml line %d: unexpected indent in list", p.num())
		}
		text := p.trim()
		var itemText string
		switch {
		case text == "-":
			itemText = ""
		case strings.HasPrefix(text, "- "):
			itemText = strings.TrimSpace(text[2:])
		default:
			return Value{}, fmt.Errorf("yaml line %d: expected list item", p.num())
		}
		p.i++
		item, err := p.parseListItem(itemText, indent)
		if err != nil {
			return Value{}, err
		}
		items = append(items, item)
	}
	return Seq(items...), nil
}

func (p *parser) parseListItem(itemText string, dashIndent int) (Value, error) {
	itemText = strings.TrimSpace(stripComment(itemText))
	if itemText == "" {
		if err := p.skipNoise(); err != nil {
			return Value{}, err
		}
		if p.eof() {
			return Null(), nil
		}
		ind, err := p.indentAt(p.i)
		if err != nil {
			return Value{}, err
		}
		if ind <= dashIndent {
			return Null(), nil
		}
		text := p.trim()
		if strings.HasPrefix(text, "- ") || text == "-" {
			return p.parseSeq(ind)
		}
		return p.parseMap(ind)
	}
	if strings.HasPrefix(itemText, "{") || strings.HasPrefix(itemText, "[") {
		// The flow started on the dash line. Step back so parseFlowValue
		// sees that line, but only the flow portion.
		p.i--
		idx := p.i
		raw := p.lines[idx]
		col := strings.Index(raw, itemText)
		if col < 0 {
			return Value{}, fmt.Errorf("yaml line %d: flow list item", idx+1)
		}
		p.lines[idx] = strings.Repeat(" ", col) + itemText
		v, err := p.parseFlowValue()
		p.lines[idx] = raw
		return v, err
	}
	if key, rest, ok := splitKey(itemText); ok {
		val, err := p.parseValue(rest, dashIndent+2)
		if err != nil {
			return Value{}, err
		}
		item := NewMap()
		item.Set(key, val)
		for {
			if err := p.skipNoise(); err != nil {
				return Value{}, err
			}
			if p.eof() {
				break
			}
			ind, err := p.indentAt(p.i)
			if err != nil {
				return Value{}, err
			}
			if ind <= dashIndent {
				break
			}
			text := stripComment(p.trim())
			if strings.HasPrefix(text, "- ") || text == "-" {
				break
			}
			k, r, ok := splitKey(text)
			if !ok {
				return Value{}, fmt.Errorf("yaml line %d: expected key in list item", p.num())
			}
			keyIndent := ind
			p.i++
			child, err := p.parseValue(r, keyIndent)
			if err != nil {
				return Value{}, err
			}
			item.Set(k, child)
		}
		return item, nil
	}
	return parseScalar(itemText), nil
}

func (p *parser) parseFlowValue() (Value, error) {
	startLine := p.i
	chunk, next, err := p.collectFlow(p.i)
	if err != nil {
		return Value{}, err
	}
	v, err := parseFlow(chunk, startLine+1)
	if err != nil {
		return Value{}, err
	}
	p.i = next
	return v, nil
}

// collectFlow returns the flow text starting at the first [ or { on line
// i, consuming following lines until brackets balance, and the index of
// the line after the flow.
func (p *parser) collectFlow(i int) (string, int, error) {
	if i >= len(p.lines) {
		return "", i, fmt.Errorf("yaml: unexpected end of flow value")
	}
	raw := p.lines[i]
	col := indexFlowStart(raw)
	if col < 0 {
		return "", i, fmt.Errorf("yaml line %d: expected inline list or map", i+1)
	}
	var b strings.Builder
	depth := 0
	inSingle, inDouble := false, false
	line := i
	pos := col
	for line < len(p.lines) {
		s := p.lines[line]
		if line != i {
			pos = 0
			b.WriteByte('\n')
		} else {
			// Keep only the flow, not the "key:" prefix.
		}
		for pos < len(s) {
			c := s[pos]
			b.WriteByte(c)
			if inSingle {
				if c == '\'' {
					if pos+1 < len(s) && s[pos+1] == '\'' {
						b.WriteByte('\'')
						pos += 2
						continue
					}
					inSingle = false
				}
				pos++
				continue
			}
			if inDouble {
				if c == '\\' && pos+1 < len(s) {
					b.WriteByte(s[pos+1])
					pos += 2
					continue
				}
				if c == '"' {
					inDouble = false
				}
				pos++
				continue
			}
			switch c {
			case '\'':
				inSingle = true
			case '"':
				inDouble = true
			case '#':
				// A comment runs to end of line. Brackets inside it must not
				// change depth. The '#' byte is already in the chunk.
				prev := byte(' ')
				if pos > 0 {
					prev = s[pos-1]
				}
				if prev == ' ' || prev == '\t' || pos == 0 {
					for pos+1 < len(s) {
						pos++
						b.WriteByte(s[pos])
					}
				}
			case '{', '[':
				depth++
			case '}', ']':
				depth--
				if depth == 0 {
					return b.String(), line + 1, nil
				}
				if depth < 0 {
					return "", line, fmt.Errorf("yaml line %d: unmatched bracket", line+1)
				}
			}
			pos++
		}
		line++
		pos = 0
	}
	return "", line, fmt.Errorf("yaml line %d: unclosed inline list or map", startLineNo(i))
}

func startLineNo(i int) int { return i + 1 }

func indexFlowStart(raw string) int {
	trim := strings.TrimLeft(raw, " ")
	if strings.HasPrefix(trim, "- ") {
		trim = strings.TrimSpace(trim[2:])
		idx := strings.Index(raw, trim)
		if idx >= 0 && (strings.HasPrefix(trim, "{") || strings.HasPrefix(trim, "[")) {
			return idx
		}
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] == '{' || raw[i] == '[' {
			return i
		}
	}
	return -1
}

func (p *parser) skipNoise() error {
	for p.i < len(p.lines) {
		if _, err := p.indentAt(p.i); err != nil {
			return err
		}
		t := p.trim()
		if t == "" || strings.HasPrefix(t, "#") {
			p.i++
			continue
		}
		return nil
	}
	return nil
}

func (p *parser) eof() bool { return p.i >= len(p.lines) }

func (p *parser) trim() string {
	if p.eof() {
		return ""
	}
	return strings.TrimSpace(p.lines[p.i])
}

func (p *parser) num() int {
	if p.eof() {
		return len(p.lines)
	}
	return p.i + 1
}

func (p *parser) indentAt(i int) (int, error) {
	if i >= len(p.lines) {
		return 0, nil
	}
	raw := p.lines[i]
	n := 0
	for n < len(raw) && raw[n] == ' ' {
		n++
	}
	if n < len(raw) && raw[n] == '\t' {
		return 0, fmt.Errorf("yaml line %d: tabs are not allowed", i+1)
	}
	return n, nil
}

func parseFlow(src string, line int) (Value, error) {
	s := &flow{s: src, line: line}
	s.skip()
	v, err := s.parseValue()
	if err != nil {
		return Value{}, err
	}
	s.skip()
	if s.i < len(s.s) {
		return Value{}, fmt.Errorf("yaml line %d: trailing %q in inline value", line, s.s[s.i:])
	}
	return v, nil
}

type flow struct {
	s    string
	i    int
	line int
}

func (s *flow) skip() {
	for s.i < len(s.s) {
		c := s.s[s.i]
		switch c {
		case ' ', '\t', '\n', '\r':
			if c == '\n' {
				s.line++
			}
			s.i++
		case '#':
			for s.i < len(s.s) && s.s[s.i] != '\n' {
				s.i++
			}
		default:
			return
		}
	}
}

func (s *flow) parseValue() (Value, error) {
	s.skip()
	if s.i >= len(s.s) {
		return Value{}, fmt.Errorf("yaml line %d: unexpected end of inline value", s.line)
	}
	switch s.s[s.i] {
	case '{':
		return s.parseMap()
	case '[':
		return s.parseSeq()
	case '"', '\'':
		str, err := s.quoted()
		if err != nil {
			return Value{}, err
		}
		return String(str), nil
	default:
		return parseScalar(s.plain()), nil
	}
}

func (s *flow) parseMap() (Value, error) {
	s.i++ // {
	m := NewMap()
	for {
		s.skip()
		if s.i < len(s.s) && s.s[s.i] == '}' {
			s.i++
			return m, nil
		}
		key, err := s.key()
		if err != nil {
			return Value{}, err
		}
		s.skip()
		if s.i >= len(s.s) || s.s[s.i] != ':' {
			return Value{}, fmt.Errorf("yaml line %d: expected ':' after %q", s.line, key)
		}
		s.i++
		val, err := s.parseValue()
		if err != nil {
			return Value{}, err
		}
		m.Set(key, val)
		s.skip()
		if s.i >= len(s.s) {
			return Value{}, fmt.Errorf("yaml line %d: unclosed inline map", s.line)
		}
		switch s.s[s.i] {
		case ',':
			s.i++
		case '}':
			s.i++
			return m, nil
		default:
			return Value{}, fmt.Errorf("yaml line %d: expected ',' or '}' in inline map", s.line)
		}
	}
}

func (s *flow) parseSeq() (Value, error) {
	s.i++ // [
	var items []Value
	for {
		s.skip()
		if s.i < len(s.s) && s.s[s.i] == ']' {
			s.i++
			return Seq(items...), nil
		}
		val, err := s.parseValue()
		if err != nil {
			return Value{}, err
		}
		items = append(items, val)
		s.skip()
		if s.i >= len(s.s) {
			return Value{}, fmt.Errorf("yaml line %d: unclosed inline list", s.line)
		}
		switch s.s[s.i] {
		case ',':
			s.i++
		case ']':
			s.i++
			return Seq(items...), nil
		default:
			return Value{}, fmt.Errorf("yaml line %d: expected ',' or ']' in inline list", s.line)
		}
	}
}

func (s *flow) key() (string, error) {
	s.skip()
	if s.i >= len(s.s) {
		return "", fmt.Errorf("yaml line %d: expected key", s.line)
	}
	if s.s[s.i] == '"' || s.s[s.i] == '\'' {
		return s.quoted()
	}
	start := s.i
	for s.i < len(s.s) {
		c := s.s[s.i]
		if c == ':' || c == '\n' || c == '}' || c == ',' {
			break
		}
		s.i++
	}
	key := strings.TrimSpace(s.s[start:s.i])
	if key == "" {
		return "", fmt.Errorf("yaml line %d: empty key", s.line)
	}
	return key, nil
}

func (s *flow) plain() string {
	start := s.i
	for s.i < len(s.s) {
		c := s.s[s.i]
		if c == ',' || c == '}' || c == ']' || c == '\n' {
			break
		}
		if c == '#' && (s.i == start || s.s[s.i-1] == ' ' || s.s[s.i-1] == '\t') {
			break
		}
		s.i++
	}
	return strings.TrimSpace(s.s[start:s.i])
}

func (s *flow) quoted() (string, error) {
	if s.i >= len(s.s) {
		return "", fmt.Errorf("yaml line %d: unclosed string", s.line)
	}
	q := s.s[s.i]
	s.i++
	var b strings.Builder
	for s.i < len(s.s) {
		c := s.s[s.i]
		if c == '\n' {
			s.line++
		}
		if q == '\'' {
			if c == '\'' {
				if s.i+1 < len(s.s) && s.s[s.i+1] == '\'' {
					b.WriteByte('\'')
					s.i += 2
					continue
				}
				s.i++
				return b.String(), nil
			}
			b.WriteByte(c)
			s.i++
			continue
		}
		if c == '\\' && s.i+1 < len(s.s) {
			esc, n, err := decodeEscape(s.s[s.i:])
			if err != nil {
				return "", fmt.Errorf("yaml line %d: %w", s.line, err)
			}
			b.WriteString(esc)
			s.i += n
			continue
		}
		if c == '"' {
			s.i++
			return b.String(), nil
		}
		b.WriteByte(c)
		s.i++
	}
	return "", fmt.Errorf("yaml line %d: unclosed string", s.line)
}

func parseScalar(s string) Value {
	s = strings.TrimSpace(s)
	switch s {
	case "":
		return Null()
	case "~", "null", "Null", "NULL":
		return Null()
	case "true", "True", "TRUE":
		return Bool(true)
	case "false", "False", "FALSE":
		return Bool(false)
	}
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') {
		out, err := unquoteAll(s)
		if err == nil {
			return String(out)
		}
	}
	if isIntLiteral(s) {
		n, err := strconv.ParseInt(s, 10, 64)
		if err == nil {
			return Int(n)
		}
	}
	if isFloatLiteral(s) {
		f, err := strconv.ParseFloat(s, 64)
		if err == nil {
			return Float(f)
		}
	}
	return String(s)
}

func isFloatLiteral(s string) bool {
	if s == "" {
		return false
	}
	seenDot, seenExp, digit := false, false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '+' || c == '-':
			if i != 0 && s[i-1] != 'e' && s[i-1] != 'E' {
				return false
			}
		case c >= '0' && c <= '9':
			digit = true
		case c == '.':
			if seenDot || seenExp {
				return false
			}
			seenDot = true
		case c == 'e' || c == 'E':
			if seenExp || !digit {
				return false
			}
			seenExp = true
			digit = false
		default:
			return false
		}
	}
	return digit && (seenDot || seenExp)
}

func unquoteAll(s string) (string, error) {
	f := &flow{s: s}
	return f.quoted()
}

func decodeEscape(s string) (string, int, error) {
	if len(s) < 2 || s[0] != '\\' {
		return "", 0, fmt.Errorf("bad escape")
	}
	switch s[1] {
	case 'n':
		return "\n", 2, nil
	case 't':
		return "\t", 2, nil
	case 'r':
		return "\r", 2, nil
	case '\\', '"', '/', '\'':
		return string(s[1]), 2, nil
	case 'u':
		if len(s) < 6 {
			return "", 0, fmt.Errorf("short \\u escape")
		}
		r, ok := decodeHexRune(s[2:6])
		if !ok {
			return "", 0, fmt.Errorf("bad \\u escape")
		}
		return string(r), 6, nil
	default:
		return string(s[1]), 2, nil
	}
}

func decodeHexRune(s string) (rune, bool) {
	var n rune
	for _, c := range s {
		n <<= 4
		switch {
		case c >= '0' && c <= '9':
			n += c - '0'
		case c >= 'a' && c <= 'f':
			n += c - 'a' + 10
		case c >= 'A' && c <= 'F':
			n += c - 'A' + 10
		default:
			return 0, false
		}
	}
	if !utf8.ValidRune(n) {
		return 0, false
	}
	return n, true
}

func splitKey(text string) (string, string, bool) {
	text = strings.TrimSpace(text)
	if text == "" || strings.HasPrefix(text, "- ") || text == "-" {
		return "", "", false
	}
	if text[0] == '"' || text[0] == '\'' {
		f := &flow{s: text}
		key, err := f.quoted()
		if err != nil {
			return "", "", false
		}
		rest := strings.TrimSpace(text[f.i:])
		if !strings.HasPrefix(rest, ":") {
			return "", "", false
		}
		return key, strings.TrimSpace(rest[1:]), true
	}
	inSingle, inDouble := false, false
	for i := 0; i < len(text); i++ {
		c := text[i]
		if inSingle {
			if c == '\'' {
				inSingle = false
			}
			continue
		}
		if inDouble {
			if c == '\\' && i+1 < len(text) {
				i++
				continue
			}
			if c == '"' {
				inDouble = false
			}
			continue
		}
		switch c {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case ':':
			key := strings.TrimSpace(text[:i])
			if key == "" || strings.ContainsAny(key, " \t") {
				return "", "", false
			}
			return key, strings.TrimSpace(text[i+1:]), true
		}
	}
	return "", "", false
}

func stripComment(text string) string {
	inSingle, inDouble := false, false
	for i := 0; i < len(text); i++ {
		c := text[i]
		if inSingle {
			if c == '\'' {
				inSingle = false
			}
			continue
		}
		if inDouble {
			if c == '\\' && i+1 < len(text) {
				i++
				continue
			}
			if c == '"' {
				inDouble = false
			}
			continue
		}
		if c == '#' && (i == 0 || text[i-1] == ' ' || text[i-1] == '\t') {
			return strings.TrimSpace(text[:i])
		}
		if c == '\'' {
			inSingle = true
		} else if c == '"' {
			inDouble = true
		}
	}
	return text
}

func isBlockScalar(rest string) bool {
	switch strings.TrimSpace(rest) {
	case "|", "|-", "|+", ">", ">-", ">+":
		return true
	default:
		return false
	}
}
