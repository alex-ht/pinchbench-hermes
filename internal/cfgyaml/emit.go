package cfgyaml

import (
	"fmt"
	"strconv"
	"strings"
)

// Emit renders v as YAML. Maps and sequences use block style. Scalars that
// would be re-read as a different type are quoted.
func Emit(v Value) string {
	var b strings.Builder
	emitNode(&b, v, 0, true)
	return b.String()
}

func emitNode(b *strings.Builder, v Value, indent int, root bool) {
	switch v.Kind {
	case KindMap:
		if len(v.Keys) == 0 {
			b.WriteString("{}\n")
			return
		}
		for _, k := range v.Keys {
			child := v.Map[k]
			writeIndent(b, indent)
			b.WriteString(emitKey(k))
			b.WriteByte(':')
			if child.Kind == KindMap && len(child.Keys) == 0 {
				b.WriteString(" {}\n")
				continue
			}
			if child.Kind == KindSeq && len(child.Seq) == 0 {
				b.WriteString(" []\n")
				continue
			}
			if child.Kind == KindMap || child.Kind == KindSeq {
				b.WriteByte('\n')
				emitNode(b, child, indent+2, false)
				continue
			}
			b.WriteByte(' ')
			b.WriteString(emitScalar(child))
			b.WriteByte('\n')
		}
	case KindSeq:
		if len(v.Seq) == 0 {
			if root {
				b.WriteString("[]\n")
			}
			return
		}
		for _, item := range v.Seq {
			writeIndent(b, indent)
			b.WriteString("-")
			if item.Kind == KindMap && len(item.Keys) > 0 {
				b.WriteByte('\n')
				emitNode(b, item, indent+2, false)
				continue
			}
			if item.Kind == KindSeq {
				b.WriteByte('\n')
				emitNode(b, item, indent+2, false)
				continue
			}
			b.WriteByte(' ')
			b.WriteString(emitScalar(item))
			b.WriteByte('\n')
		}
	default:
		if root {
			b.WriteString(emitScalar(v))
			b.WriteByte('\n')
		}
	}
}

func writeIndent(b *strings.Builder, n int) {
	for i := 0; i < n; i++ {
		b.WriteByte(' ')
	}
}

func emitKey(k string) string {
	if k == "" || needsQuotes(k, true) {
		return quote(k)
	}
	return k
}

func emitScalar(v Value) string {
	switch v.Kind {
	case KindNull:
		return "null"
	case KindBool:
		if v.Bool {
			return "true"
		}
		return "false"
	case KindInt:
		return strconv.FormatInt(v.Int, 10)
	case KindFloat:
		return strconv.FormatFloat(v.Float, 'g', -1, 64)
	case KindString:
		if needsQuotes(v.Str, false) {
			return quote(v.Str)
		}
		return v.Str
	case KindMap:
		if len(v.Keys) == 0 {
			return "{}"
		}
		return quote(fmt.Sprintf("map(%d)", len(v.Keys)))
	case KindSeq:
		if len(v.Seq) == 0 {
			return "[]"
		}
		return quote(fmt.Sprintf("seq(%d)", len(v.Seq)))
	default:
		return "null"
	}
}

func needsQuotes(s string, key bool) bool {
	if s == "" {
		return true
	}
	if strings.TrimSpace(s) != s {
		return true
	}
	switch s {
	case "true", "True", "TRUE", "false", "False", "FALSE",
		"null", "Null", "NULL", "~", "yes", "no", "Yes", "No":
		return true
	}
	if isIntLiteral(s) || isFloatLiteral(s) {
		return true
	}
	if strings.ContainsAny(s, ":#{}[],&*!|>'\"%@`\n\r\t") {
		return true
	}
	if strings.HasPrefix(s, "- ") || s == "-" || strings.HasPrefix(s, "?") {
		return true
	}
	if key && strings.ContainsAny(s, " ") {
		return true
	}
	return false
}

func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
