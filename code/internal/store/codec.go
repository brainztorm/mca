package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"unicode/utf16"
)

type jsonKV struct {
	Key string
	Raw json.RawMessage
}

// parseJSONObject extrait les paires clé/valeur de premier niveau d'un objet JSON dans leur ordre d'apparition.
func parseJSONObject(raw []byte) ([]jsonKV, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return nil, false
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return nil, false
	}
	var out []jsonKV
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return nil, false
		}
		key, ok := kt.(string)
		if !ok {
			return nil, false
		}
		var val json.RawMessage
		if err := dec.Decode(&val); err != nil {
			return nil, false
		}
		out = append(out, jsonKV{Key: key, Raw: val})
	}
	if _, err := dec.Token(); err != nil {
		return nil, false
	}
	return out, true
}

// marshalWithExtra sérialise une struct typée en réinjectant les clés inconnues conservées à la frontière.
func marshalWithExtra(typed any, extra map[string]json.RawMessage) ([]byte, error) {
	base, err := json.Marshal(typed)
	if err != nil {
		return nil, err
	}
	if len(extra) == 0 {
		return base, nil
	}
	kvs, ok := parseJSONObject(base)
	if !ok {
		return base, nil
	}
	seen := make(map[string]bool, len(kvs))
	var buf bytes.Buffer
	buf.WriteByte('{')
	first := true
	writePair := func(k string, v json.RawMessage) {
		if !first {
			buf.WriteByte(',')
		}
		first = false
		writeJSONStr(&buf, k, false)
		buf.WriteByte(':')
		buf.Write(v)
	}
	for _, kv := range kvs {
		seen[kv.Key] = true
		writePair(kv.Key, kv.Raw)
	}
	extraKeys := make([]string, 0, len(extra))
	for k := range extra {
		if !seen[k] {
			extraKeys = append(extraKeys, k)
		}
	}
	sort.Strings(extraKeys)
	for _, k := range extraKeys {
		writePair(k, extra[k])
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

func writeJSONStr(buf *bytes.Buffer, s string, ascii bool) {
	buf.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		case '\b':
			buf.WriteString(`\b`)
		case '\f':
			buf.WriteString(`\f`)
		case '\n':
			buf.WriteString(`\n`)
		case '\r':
			buf.WriteString(`\r`)
		case '\t':
			buf.WriteString(`\t`)
		default:
			if r < 0x20 || (ascii && r >= 0x7f) {
				if r > 0xffff {
					r1, r2 := utf16.EncodeRune(r)
					fmt.Fprintf(buf, `\u%04x\u%04x`, r1, r2)
				} else {
					fmt.Fprintf(buf, `\u%04x`, r)
				}
			} else {
				buf.WriteRune(r)
			}
		}
	}
	buf.WriteByte('"')
}

func writeIndent(buf *bytes.Buffer, n int) {
	for i := 0; i < n; i++ {
		buf.WriteByte(' ')
	}
}

func formatJSONBytes(raw []byte, indent int, compact, sortKeys, ascii bool) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var buf bytes.Buffer
	if err := formatNextToken(dec, &buf, indent, 0, compact, sortKeys, ascii); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func formatNextToken(dec *json.Decoder, buf *bytes.Buffer, indent, depth int, compact, sortKeys, ascii bool) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	return formatToken(dec, tok, buf, indent, depth, compact, sortKeys, ascii)
}

func formatToken(dec *json.Decoder, tok json.Token, buf *bytes.Buffer, indent, depth int, compact, sortKeys, ascii bool) error {
	switch v := tok.(type) {
	case nil:
		buf.WriteString("null")
	case bool:
		if v {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case json.Number:
		buf.WriteString(v.String())
	case float64:
		buf.WriteString(strconv.FormatFloat(v, 'f', -1, 64))
	case string:
		writeJSONStr(buf, v, ascii)
	case json.Delim:
		switch v {
		case '[':
			var elems []json.RawMessage
			for dec.More() {
				var el json.RawMessage
				if err := dec.Decode(&el); err != nil {
					return err
				}
				elems = append(elems, el)
			}
			if _, err := dec.Token(); err != nil {
				return err
			}
			if len(elems) == 0 {
				buf.WriteString("[]")
				return nil
			}
			buf.WriteByte('[')
			for i, el := range elems {
				if i > 0 {
					buf.WriteByte(',')
					if indent == 0 && !compact {
						buf.WriteByte(' ')
					}
				}
				if indent > 0 {
					buf.WriteByte('\n')
					writeIndent(buf, (depth+1)*indent)
				}
				subDec := json.NewDecoder(bytes.NewReader(el))
				subDec.UseNumber()
				if err := formatNextToken(subDec, buf, indent, depth+1, compact, sortKeys, ascii); err != nil {
					return err
				}
			}
			if indent > 0 {
				buf.WriteByte('\n')
				writeIndent(buf, depth*indent)
			}
			buf.WriteByte(']')
		case '{':
			var pairs []jsonKV
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return err
				}
				key, ok := kt.(string)
				if !ok {
					return io.ErrUnexpectedEOF
				}
				var val json.RawMessage
				if err := dec.Decode(&val); err != nil {
					return err
				}
				pairs = append(pairs, jsonKV{Key: key, Raw: val})
			}
			if _, err := dec.Token(); err != nil {
				return err
			}
			if len(pairs) == 0 {
				buf.WriteString("{}")
				return nil
			}
			if sortKeys {
				sort.Slice(pairs, func(i, j int) bool { return pairs[i].Key < pairs[j].Key })
			}
			buf.WriteByte('{')
			for i, p := range pairs {
				if i > 0 {
					buf.WriteByte(',')
					if indent == 0 && !compact {
						buf.WriteByte(' ')
					}
				}
				if indent > 0 {
					buf.WriteByte('\n')
					writeIndent(buf, (depth+1)*indent)
				}
				writeJSONStr(buf, p.Key, ascii)
				if compact {
					buf.WriteByte(':')
				} else {
					buf.WriteString(": ")
				}
				subDec := json.NewDecoder(bytes.NewReader(p.Raw))
				subDec.UseNumber()
				if err := formatNextToken(subDec, buf, indent, depth+1, compact, sortKeys, ascii); err != nil {
					return err
				}
			}
			if indent > 0 {
				buf.WriteByte('\n')
				writeIndent(buf, depth*indent)
			}
			buf.WriteByte('}')
		}
	}
	return nil
}

// MarshalStateJSON encode au format exact de `state.json` Python :
// indentation 1 espace, clés triées lexicographiquement, ASCII (\uXXXX), séparateurs `: ` et `,`, sans saut de ligne final.
func MarshalStateJSON(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return formatJSONBytes(raw, 1, false, true, true)
}

// MarshalCompactJSON encode au format exact de `JSONResponse` Starlette :
// compact (`,` et `:`), UTF-8 conservé (ensure_ascii=False), sans échappement HTML.
func MarshalCompactJSON(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return formatJSONBytes(raw, 0, true, false, false)
}

// MarshalPythonDefaultJSON encode au format exact de `json.dumps(v)` Python :
// séparateurs `, ` et `: `, ASCII (\uXXXX).
func MarshalPythonDefaultJSON(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return formatJSONBytes(raw, 0, false, false, true)
}

// FormatPythonIndent1JSON reformate un JSON brut au format exact de `json.dumps(body, indent=1)` Python :
// indentation 1 espace, ordre des clés préservé (`sort_keys=False`), ASCII (\uXXXX), séparateurs `: ` et `,`.
func FormatPythonIndent1JSON(raw []byte) ([]byte, error) {
	return formatJSONBytes(raw, 1, false, false, true)
}

func unmarshalExtra(raw []byte, known map[string]bool) (map[string]json.RawMessage, map[string]bool, bool) {
	kvs, ok := parseJSONObject(raw)
	if !ok {
		return nil, nil, false
	}
	present := make(map[string]bool, len(kvs))
	var extra map[string]json.RawMessage
	for _, kv := range kvs {
		present[kv.Key] = true
		if !known[kv.Key] {
			if extra == nil {
				extra = map[string]json.RawMessage{}
			}
			extra[kv.Key] = append(json.RawMessage(nil), kv.Raw...)
		}
	}
	return extra, present, true
}

// stripAbsentNulls retire d'un objet JSON les clés marquées absentes à la lecture lorsqu'elles valent encore `null`.
func stripAbsentNulls(raw []byte, absent map[string]bool) []byte {
	if len(absent) == 0 {
		return raw
	}
	kvs, ok := parseJSONObject(raw)
	if !ok {
		return raw
	}
	var buf bytes.Buffer
	buf.WriteByte('{')
	first := true
	for _, kv := range kvs {
		if absent[kv.Key] && bytes.Equal(bytes.TrimSpace(kv.Raw), []byte("null")) {
			continue
		}
		if !first {
			buf.WriteByte(',')
		}
		first = false
		writeJSONStr(&buf, kv.Key, false)
		buf.WriteByte(':')
		buf.Write(kv.Raw)
	}
	buf.WriteByte('}')
	return buf.Bytes()
}
