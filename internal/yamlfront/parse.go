// Package yamlfront parses the small YAML subset used by PinchBench task
// frontmatter: nested maps, lists of maps, block scalars, quoted scalars,
// and the empty flow list [].
package yamlfront

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Node is one YAML value.
type Node struct {
	Kind  string // map, list, scalar, null
	Value string
	Keys  []string
	Map   map[string]Node
	List  []Node
	Line  int
}

// Parse parses a YAML document.
func Parse(src string) (Node, error) {
	lines := splitLines(src)
	p := &parser{lines: lines}
	n, err := p.parseMap(0)
	if err != nil {
		return Node{}, err
	}
	return n, nil
}

type line struct {
	num    int
	indent int
	text   string // trimmed structural text
	raw    string // original line without newline
	blank  bool
}

type parser struct {
	lines []line
	i     int
}

func splitLines(src string) []line {
	rawLines := strings.Split(src, "\n")
	out := make([]line, 0, len(rawLines))
	for i, raw := range rawLines {
		if strings.HasSuffix(raw, "\r") {
			raw = strings.TrimSuffix(raw, "\r")
		}
		// Drop a trailing empty split from a final newline.
		if i == len(rawLines)-1 && raw == "" {
			continue
		}
		out = append(out, classify(i+1, raw))
	}
	return out
}

func classify(num int, raw string) line {
	if strings.TrimSpace(raw) == "" {
		return line{num: num, raw: raw, blank: true}
	}
	indent := 0
	for indent < len(raw) && raw[indent] == ' ' {
		indent++
	}
	if indent < len(raw) && raw[indent] == '\t' {
		// Tabs are illegal as indentation. Keep the line and let the parser fail.
		indent = -1
	}
	return line{num: num, indent: indent, text: strings.TrimSpace(raw), raw: raw}
}

func (p *parser) parseMap(indent int) (Node, error) {
	n := Node{Kind: "map", Map: map[string]Node{}}
	for p.i < len(p.lines) {
		ln := p.lines[p.i]
		if ln.blank {
			p.i++
			continue
		}
		if ln.indent < 0 {
			return Node{}, fmt.Errorf("yaml line %d: tabs are not allowed", ln.num)
		}
		if ln.indent < indent {
			break
		}
		if ln.indent > indent {
			return Node{}, fmt.Errorf("yaml line %d: unexpected indent", ln.num)
		}
		if strings.HasPrefix(ln.text, "- ") || ln.text == "-" {
			break
		}
		key, rest, ok := splitKey(stripComment(ln.text))
		if !ok {
			return Node{}, fmt.Errorf("yaml line %d: expected key", ln.num)
		}
		keyIndent := ln.indent
		p.i++
		val, err := p.parseValue(rest, keyIndent)
		if err != nil {
			return Node{}, err
		}
		if _, exists := n.Map[key]; exists {
			return Node{}, fmt.Errorf("yaml line %d: duplicate key %s", ln.num, key)
		}
		n.Keys = append(n.Keys, key)
		n.Map[key] = val
	}
	return n, nil
}

func (p *parser) parseValue(rest string, keyIndent int) (Node, error) {
	rest = strings.TrimSpace(stripComment(rest))
	if isBlock(rest) {
		return p.parseBlock(keyIndent, rest)
	}
	if rest == "[]" {
		return Node{Kind: "list"}, nil
	}
	if rest != "" {
		return Node{Kind: "scalar", Value: unquote(rest)}, nil
	}
	for p.i < len(p.lines) && p.lines[p.i].blank {
		p.i++
	}
	if p.i >= len(p.lines) || p.lines[p.i].indent <= keyIndent {
		return Node{Kind: "null"}, nil
	}
	ln := p.lines[p.i]
	if strings.HasPrefix(ln.text, "- ") || ln.text == "-" {
		return p.parseList(ln.indent)
	}
	return p.parseMap(ln.indent)
}

func (p *parser) parseList(indent int) (Node, error) {
	n := Node{Kind: "list"}
	for p.i < len(p.lines) {
		ln := p.lines[p.i]
		if ln.blank {
			p.i++
			continue
		}
		if ln.indent < 0 {
			return Node{}, fmt.Errorf("yaml line %d: tabs are not allowed", ln.num)
		}
		if ln.indent < indent {
			break
		}
		if ln.indent > indent {
			return Node{}, fmt.Errorf("yaml line %d: unexpected indent in list", ln.num)
		}
		itemText := ""
		switch {
		case ln.text == "-":
			itemText = ""
		case strings.HasPrefix(ln.text, "- "):
			itemText = strings.TrimSpace(ln.text[2:])
		default:
			return Node{}, fmt.Errorf("yaml line %d: expected list item", ln.num)
		}
		p.i++
		item, err := p.parseListItem(itemText, indent)
		if err != nil {
			return Node{}, err
		}
		n.List = append(n.List, item)
	}
	return n, nil
}

func (p *parser) parseListItem(itemText string, dashIndent int) (Node, error) {
	itemText = strings.TrimSpace(stripComment(itemText))
	if itemText == "" {
		for p.i < len(p.lines) && p.lines[p.i].blank {
			p.i++
		}
		if p.i >= len(p.lines) || p.lines[p.i].indent <= dashIndent {
			return Node{Kind: "null"}, nil
		}
		ln := p.lines[p.i]
		if strings.HasPrefix(ln.text, "- ") || ln.text == "-" {
			return p.parseList(ln.indent)
		}
		return p.parseMap(ln.indent)
	}
	if isBlock(itemText) {
		return Node{}, fmt.Errorf("yaml: block scalar on a bare list item is not supported")
	}
	key, rest, ok := splitKey(itemText)
	if !ok {
		return Node{Kind: "scalar", Value: unquote(itemText)}, nil
	}
	// Map item. The first key sits on the dash line, so its column is two
	// spaces past the dash. Later keys align with that column, and a block
	// scalar on this key must stop there rather than swallowing them.
	val, err := p.parseValue(rest, dashIndent+2)
	if err != nil {
		return Node{}, err
	}
	item := Node{Kind: "map", Map: map[string]Node{}, Keys: []string{key}}
	item.Map[key] = val
	for p.i < len(p.lines) {
		ln := p.lines[p.i]
		if ln.blank {
			next := p.i + 1
			for next < len(p.lines) && p.lines[next].blank {
				next++
			}
			if next >= len(p.lines) || p.lines[next].indent <= dashIndent {
				break
			}
			// A blank line between keys of this same item.
			p.i = next
			continue
		}
		if ln.indent <= dashIndent {
			break
		}
		if strings.HasPrefix(ln.text, "- ") && ln.indent == dashIndent {
			break
		}
		k, r, ok := splitKey(stripComment(ln.text))
		if !ok {
			return Node{}, fmt.Errorf("yaml line %d: expected key in list item", ln.num)
		}
		keyIndent := ln.indent
		p.i++
		child, err := p.parseValue(r, keyIndent)
		if err != nil {
			return Node{}, err
		}
		if _, exists := item.Map[k]; exists {
			return Node{}, fmt.Errorf("yaml line %d: duplicate key %s", ln.num, k)
		}
		item.Keys = append(item.Keys, k)
		item.Map[k] = child
	}
	return item, nil
}

func (p *parser) parseBlock(keyIndent int, marker string) (Node, error) {
	fold := strings.HasPrefix(marker, ">")
	chomp := ""
	if strings.Contains(marker, "-") {
		chomp = "-"
	} else if strings.Contains(marker, "+") {
		chomp = "+"
	}
	var raws []string
	for p.i < len(p.lines) {
		ln := p.lines[p.i]
		if !ln.blank && ln.indent <= keyIndent {
			break
		}
		raws = append(raws, ln.raw)
		p.i++
	}
	min := -1
	for _, r := range raws {
		if strings.TrimSpace(r) == "" {
			continue
		}
		ind := 0
		for ind < len(r) && r[ind] == ' ' {
			ind++
		}
		if min < 0 || ind < min {
			min = ind
		}
	}
	if min < 0 {
		min = 0
	}
	var b strings.Builder
	for _, r := range raws {
		if strings.TrimSpace(r) == "" {
			b.WriteByte('\n')
			continue
		}
		if len(r) < min {
			return Node{}, fmt.Errorf("yaml: block scalar under-indented")
		}
		b.WriteString(r[min:])
		b.WriteByte('\n')
	}
	s := b.String()
	// A block that runs to the end of the document matches PyYAML when the
	// document itself does not end in a newline: the final break is not kept.
	// A block followed by another key keeps one trailing newline (`|` clip).
	endedAtEOF := p.i >= len(p.lines)
	switch chomp {
	case "-":
		s = strings.TrimRight(s, "\n")
	case "+":
		// keep
	default:
		s = strings.TrimRight(s, "\n")
		if !endedAtEOF && (s != "" || len(raws) > 0) {
			s += "\n"
		}
	}
	if fold {
		s = foldScalar(s)
	}
	return Node{Kind: "scalar", Value: s}, nil
}

func foldScalar(s string) string {
	// Fold single newlines to spaces. A blank line stays a paragraph break.
	lines := strings.Split(s, "\n")
	var paras []string
	var cur []string
	flush := func() {
		if len(cur) == 0 {
			return
		}
		paras = append(paras, strings.Join(cur, " "))
		cur = nil
	}
	for _, ln := range lines {
		if strings.TrimSpace(ln) == "" {
			flush()
			continue
		}
		cur = append(cur, strings.TrimSpace(ln))
	}
	flush()
	return strings.Join(paras, "\n") + "\n"
}

func isBlock(rest string) bool {
	rest = strings.TrimSpace(rest)
	switch rest {
	case "|", "|-", "|+", ">", ">-", ">+":
		return true
	default:
		return false
	}
}

func splitKey(text string) (string, string, bool) {
	if text == "" || strings.HasPrefix(text, "- ") {
		return "", "", false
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

func unquote(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		body := s[1 : len(s)-1]
		var b strings.Builder
		for i := 0; i < len(body); i++ {
			if body[i] == '\\' && i+1 < len(body) {
				switch body[i+1] {
				case 'n':
					b.WriteByte('\n')
				case 't':
					b.WriteByte('\t')
				case '"', '\\':
					b.WriteByte(body[i+1])
				case 'u':
					if i+5 < len(body) {
						r, ok := decodeHexRune(body[i+2 : i+6])
						if ok {
							b.WriteRune(r)
							i += 5
							continue
						}
					}
					b.WriteByte(body[i+1])
				default:
					b.WriteByte(body[i+1])
				}
				i++
				continue
			}
			b.WriteByte(body[i])
		}
		return b.String()
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	return s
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

// Scalar returns the string value of a scalar child.
func (n Node) Scalar(key string) (string, bool) {
	c, ok := n.Map[key]
	if !ok || c.Kind != "scalar" {
		return "", false
	}
	return c.Value, true
}

// Child returns a child node.
func (n Node) Child(key string) (Node, bool) {
	c, ok := n.Map[key]
	return c, ok
}
