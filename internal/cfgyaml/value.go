// Package cfgyaml parses and emits the YAML/JSON subset used for trial
// config overlays. It is standard library only: nested maps, lists of
// scalars, booleans, ints, floats, strings, inline lists, inline maps,
// and comments.
package cfgyaml

import "strings"

// Kind is the type of a Value.
type Kind uint8

const (
	KindInvalid Kind = iota
	KindNull
	KindBool
	KindInt
	KindFloat
	KindString
	KindMap
	KindSeq
)

// Value is one YAML or JSON node. Map key order is preserved.
type Value struct {
	Kind  Kind
	Bool  bool
	Int   int64
	Float float64
	Str   string
	Keys  []string
	Map   map[string]Value
	Seq   []Value
}

// NewMap returns an empty map.
func NewMap() Value { return Value{Kind: KindMap, Map: map[string]Value{}} }

// Null returns a null value.
func Null() Value { return Value{Kind: KindNull} }

// Bool returns a boolean.
func Bool(b bool) Value { return Value{Kind: KindBool, Bool: b} }

// Int returns an integer.
func Int(n int64) Value { return Value{Kind: KindInt, Int: n} }

// Float returns a floating-point number.
func Float(f float64) Value { return Value{Kind: KindFloat, Float: f} }

// String returns a string.
func String(s string) Value { return Value{Kind: KindString, Str: s} }

// Seq returns a sequence.
func Seq(items ...Value) Value { return Value{Kind: KindSeq, Seq: items} }

// Set inserts or replaces a map entry, preserving first-seen key order.
func (v *Value) Set(key string, child Value) {
	if v.Kind != KindMap || v.Map == nil {
		*v = NewMap()
	}
	if _, ok := v.Map[key]; !ok {
		v.Keys = append(v.Keys, key)
	}
	v.Map[key] = child
}

// Get returns a map child.
func (v Value) Get(key string) (Value, bool) {
	if v.Kind != KindMap {
		return Value{}, false
	}
	c, ok := v.Map[key]
	return c, ok
}

// Lookup walks a path of map keys.
func Lookup(v Value, path ...string) (Value, bool) {
	cur := v
	for _, p := range path {
		n, ok := cur.Get(p)
		if !ok {
			return Value{}, false
		}
		cur = n
	}
	return cur, true
}

// Merge deep-merges overlay onto base. Map keys recurse. Overlay scalars
// and sequences replace the base value. Key order is base first, then
// overlay keys that were not already present.
func Merge(base, overlay Value) Value {
	if base.Kind == KindMap && overlay.Kind == KindMap {
		out := cloneMap(base)
		for _, k := range overlay.Keys {
			ov := overlay.Map[k]
			if bv, ok := out.Map[k]; ok && bv.Kind == KindMap && ov.Kind == KindMap {
				out.Set(k, Merge(bv, ov))
				continue
			}
			out.Set(k, ov)
		}
		return out
	}
	return overlay
}

func cloneMap(v Value) Value {
	out := NewMap()
	for _, k := range v.Keys {
		out.Set(k, v.Map[k])
	}
	return out
}

// StripAPIKeys removes api_key fields so a raw credential cannot be written
// into config.yaml. api_key_env is kept: it names an environment variable.
func StripAPIKeys(v Value) Value {
	switch v.Kind {
	case KindMap:
		out := NewMap()
		for _, k := range v.Keys {
			if isAPIKeyField(k) {
				continue
			}
			out.Set(k, StripAPIKeys(v.Map[k]))
		}
		return out
	case KindSeq:
		items := make([]Value, len(v.Seq))
		for i, it := range v.Seq {
			items[i] = StripAPIKeys(it)
		}
		return Seq(items...)
	default:
		return v
	}
}

func isAPIKeyField(key string) bool {
	switch strings.ToLower(strings.ReplaceAll(key, "-", "_")) {
	case "api_key", "apikey":
		return true
	default:
		return false
	}
}

// ContainsSecret reports whether secret appears in any string or map key.
func ContainsSecret(v Value, secret string) bool {
	if secret == "" {
		return false
	}
	switch v.Kind {
	case KindString:
		return strings.Contains(v.Str, secret)
	case KindMap:
		for _, k := range v.Keys {
			if strings.Contains(k, secret) || ContainsSecret(v.Map[k], secret) {
				return true
			}
		}
	case KindSeq:
		for _, it := range v.Seq {
			if ContainsSecret(it, secret) {
				return true
			}
		}
	}
	return false
}
