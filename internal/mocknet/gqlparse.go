package mocknet

import (
	"fmt"
	"strings"
	"unicode"
)

// A small GraphQL parser for the query shapes gh 2.103.0 sends:
// operations, variables, aliases, arguments, named fragments, and inline fragments.

type gqlDoc struct {
	opName string
	kind   string
	sels   []gqlSel
	frags  map[string]gqlFrag
}

type gqlFrag struct {
	on   string
	sels []gqlSel
}

type gqlSel struct {
	alias    string
	name     string
	args     map[string]any
	sels     []gqlSel
	onType   string
	fragName string
}

type varRef struct{ name string }

type parser struct {
	s string
	i int
}

func parseGQL(src string) (gqlDoc, error) {
	p := &parser{s: src}
	doc := gqlDoc{kind: "query", frags: map[string]gqlFrag{}}
	for {
		p.skip()
		if p.eof() {
			break
		}
		switch {
		case p.consume("fragment"):
			name := p.ident()
			if !p.consume("on") {
				return gqlDoc{}, fmt.Errorf("fragment %s: expected on", name)
			}
			on := p.ident()
			sels, err := p.selectionSet()
			if err != nil {
				return gqlDoc{}, err
			}
			doc.frags[name] = gqlFrag{on: on, sels: sels}
		case p.consume("query"):
			doc.kind = "query"
			if err := p.operation(&doc); err != nil {
				return gqlDoc{}, err
			}
		case p.consume("mutation"):
			doc.kind = "mutation"
			if err := p.operation(&doc); err != nil {
				return gqlDoc{}, err
			}
		case p.peek() == '{':
			sels, err := p.selectionSet()
			if err != nil {
				return gqlDoc{}, err
			}
			doc.sels = sels
		default:
			return gqlDoc{}, fmt.Errorf("unexpected token near %q", p.rest())
		}
	}
	if len(doc.sels) == 0 {
		return gqlDoc{}, fmt.Errorf("no operation")
	}
	return doc, nil
}

func (p *parser) operation(doc *gqlDoc) error {
	p.skip()
	if p.peek() != '(' && p.peek() != '{' && p.peek() != 0 {
		doc.opName = p.ident()
	}
	p.skip()
	if p.peek() == '(' {
		if err := p.skipBalanced('(', ')'); err != nil {
			return err
		}
	}
	sels, err := p.selectionSet()
	if err != nil {
		return err
	}
	doc.sels = sels
	return nil
}

func (p *parser) selectionSet() ([]gqlSel, error) {
	p.skip()
	if !p.consume("{") {
		return nil, fmt.Errorf("expected selection set near %q", p.rest())
	}
	var sels []gqlSel
	for {
		p.skip()
		if p.consume("}") {
			break
		}
		if p.eof() {
			return nil, fmt.Errorf("unterminated selection set")
		}
		sel, err := p.selection()
		if err != nil {
			return nil, err
		}
		sels = append(sels, sel)
	}
	return sels, nil
}

func (p *parser) selection() (gqlSel, error) {
	if p.consume("...") {
		p.skip()
		if p.consume("on") {
			on := p.ident()
			sels, err := p.selectionSet()
			if err != nil {
				return gqlSel{}, err
			}
			return gqlSel{onType: on, sels: sels}, nil
		}
		return gqlSel{fragName: p.ident()}, nil
	}
	name := p.ident()
	p.skip()
	alias := ""
	if p.consume(":") {
		alias = name
		name = p.ident()
		p.skip()
	}
	var args map[string]any
	if p.peek() == '(' {
		parsed, err := p.args()
		if err != nil {
			return gqlSel{}, err
		}
		args = parsed
		p.skip()
	}
	var sels []gqlSel
	if p.peek() == '{' {
		var err error
		sels, err = p.selectionSet()
		if err != nil {
			return gqlSel{}, err
		}
	}
	return gqlSel{alias: alias, name: name, args: args, sels: sels}, nil
}

func (p *parser) args() (map[string]any, error) {
	if err := p.expect("("); err != nil {
		return nil, err
	}
	out := map[string]any{}
	for {
		p.skip()
		if p.consume(")") {
			break
		}
		key := p.ident()
		if !p.consume(":") {
			return nil, fmt.Errorf("expected : after %s", key)
		}
		val, err := p.value()
		if err != nil {
			return nil, err
		}
		out[key] = val
	}
	return out, nil
}

func (p *parser) value() (any, error) {
	p.skip()
	switch c := p.peek(); c {
	case '$':
		p.i++
		return varRef{name: p.ident()}, nil
	case '"':
		return p.str()
	case '[':
		return p.list()
	case '{':
		return p.object()
	default:
		if c == '-' || (c >= '0' && c <= '9') {
			return p.number(), nil
		}
		word := p.ident()
		switch word {
		case "true":
			return true, nil
		case "false":
			return false, nil
		case "null":
			return nil, nil
		default:
			return word, nil // enum
		}
	}
}

func (p *parser) list() ([]any, error) {
	if err := p.expect("["); err != nil {
		return nil, err
	}
	var out []any
	for {
		p.skip()
		if p.consume("]") {
			break
		}
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func (p *parser) object() (map[string]any, error) {
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	out := map[string]any{}
	for {
		p.skip()
		if p.consume("}") {
			break
		}
		key := p.ident()
		if !p.consume(":") {
			return nil, fmt.Errorf("expected : in object")
		}
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		out[key] = v
	}
	return out, nil
}

func (p *parser) str() (string, error) {
	if p.peek() != '"' {
		return "", fmt.Errorf("expected string")
	}
	p.i++
	var b strings.Builder
	for p.i < len(p.s) {
		c := p.s[p.i]
		p.i++
		if c == '"' {
			return b.String(), nil
		}
		if c == '\\' && p.i < len(p.s) {
			b.WriteByte(p.s[p.i])
			p.i++
			continue
		}
		b.WriteByte(c)
	}
	return "", fmt.Errorf("unterminated string")
}

func (p *parser) number() any {
	start := p.i
	if p.peek() == '-' {
		p.i++
	}
	for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
		p.i++
	}
	frac := false
	if p.peek() == '.' {
		frac = true
		p.i++
		for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
			p.i++
		}
	}
	raw := p.s[start:p.i]
	if frac {
		var f float64
		fmt.Sscan(raw, &f)
		return f
	}
	return atoi(raw)
}

func (p *parser) skipBalanced(open, close byte) error {
	p.skip()
	if p.peek() != open {
		return fmt.Errorf("expected %c", open)
	}
	depth := 0
	inStr := false
	for p.i < len(p.s) {
		c := p.s[p.i]
		p.i++
		if c == '"' && (p.i < 2 || p.s[p.i-2] != '\\') {
			inStr = !inStr
			continue
		}
		if inStr {
			continue
		}
		if c == open {
			depth++
		} else if c == close {
			depth--
			if depth == 0 {
				return nil
			}
		}
	}
	return fmt.Errorf("unbalanced %c", open)
}

func (p *parser) expect(tok string) error {
	if !p.consume(tok) {
		return fmt.Errorf("expected %s near %q", tok, p.rest())
	}
	return nil
}

func (p *parser) consume(tok string) bool {
	p.skip()
	if p.i >= len(p.s) || !strings.HasPrefix(p.s[p.i:], tok) {
		return false
	}
	end := p.i + len(tok)
	if len(tok) > 1 && isIdent(rune(tok[len(tok)-1])) && end < len(p.s) && isIdent(rune(p.s[end])) {
		return false
	}
	p.i = end
	return true
}

func (p *parser) ident() string {
	p.skip()
	start := p.i
	for p.i < len(p.s) && isIdent(rune(p.s[p.i])) {
		p.i++
	}
	return p.s[start:p.i]
}

func (p *parser) skip() {
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == '#' {
			for p.i < len(p.s) && p.s[p.i] != '\n' {
				p.i++
			}
			continue
		}
		if c == ' ' || c == '\n' || c == '\t' || c == '\r' || c == ',' {
			p.i++
			continue
		}
		return
	}
}

func (p *parser) peek() byte {
	p.skip()
	if p.i >= len(p.s) {
		return 0
	}
	return p.s[p.i]
}

func (p *parser) eof() bool { return p.i >= len(p.s) }

func (p *parser) rest() string {
	if p.i >= len(p.s) {
		return ""
	}
	r := p.s[p.i:]
	if len(r) > 40 {
		r = r[:40]
	}
	return r
}

func isIdent(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
