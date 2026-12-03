// Package yamlcompat lit du YAML selon les règles de PyYAML 6.0.1 (`yaml.safe_load`, YAML 1.1)
// au-dessus de `go.yaml.in/yaml/v3`, en conservant l'ordre des clés et en exposant une conversion
// directe vers JSON/structs Go sans dépendance dynamique.
package yamlcompat

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// Entry représente une paire clé/valeur d'un mapping YAML 1.1 ordonné.
type Entry struct {
	Key   string
	Value any
}

// Map représente un objet YAML 1.1 en conservant l'ordre d'apparition des clés
// (une clé dupliquée met à jour sa valeur à la position initiale, comme dict en Python).
type Map struct {
	entries []Entry
	index   map[string]int
}

// NewMap crée un mapping ordonné vide.
func NewMap() *Map {
	return &Map{index: map[string]int{}}
}

// Set insère ou remplace la valeur associée à k en conservant l'ordre d'insertion initial.
func (m *Map) Set(k string, v any) *Map {
	if m.index == nil {
		m.index = map[string]int{}
	}
	if idx, ok := m.index[k]; ok {
		m.entries[idx].Value = v
		return m
	}
	m.index[k] = len(m.entries)
	m.entries = append(m.entries, Entry{Key: k, Value: v})
	return m
}

// Get retourne la valeur associée à k et un booléen de présence.
func (m *Map) Get(k string) (any, bool) {
	if m == nil || m.index == nil {
		return nil, false
	}
	idx, ok := m.index[k]
	if !ok {
		return nil, false
	}
	return m.entries[idx].Value, true
}

// Keys retourne les clés dans leur ordre d'insertion.
func (m *Map) Keys() []string {
	if m == nil {
		return nil
	}
	out := make([]string, len(m.entries))
	for i, e := range m.entries {
		out[i] = e.Key
	}
	return out
}

// Entries retourne les entrées dans leur ordre d'insertion.
func (m *Map) Entries() []Entry {
	if m == nil {
		return nil
	}
	out := make([]Entry, len(m.entries))
	copy(out, m.entries)
	return out
}

// Len retourne le nombre de clés du mapping.
func (m *Map) Len() int {
	if m == nil {
		return 0
	}
	return len(m.entries)
}

var (
	// Expressions régulières YAML 1.1 fidèles à `yaml/resolver.py` de PyYAML 6.0.1.
	reNull     = regexp.MustCompile(`^(?:~|null|Null|NULL|)$`)
	reBool     = regexp.MustCompile(`^(?:yes|Yes|YES|no|No|NO|true|True|TRUE|false|False|FALSE|on|On|ON|off|Off|OFF)$`)
	reIntBin   = regexp.MustCompile(`^([-+]?)0b([0-1_]+)$`)
	reIntOct   = regexp.MustCompile(`^([-+]?)0([0-7_]+)$`)
	reIntDec   = regexp.MustCompile(`^([-+]?)(0|[1-9][0-9_]*)$`)
	reIntHex   = regexp.MustCompile(`^([-+]?)0x([0-9a-fA-F_]+)$`)
	reIntSexa  = regexp.MustCompile(`^([-+]?)([1-9][0-9_]*(?::[0-5]?[0-9])+)$`)
	reFloatStd = regexp.MustCompile(`^(?:[-+]?(?:[0-9][0-9_]*)\.[0-9_]*(?:[eE][-+][0-9]+)?|[-+]?(?:[0-9][0-9_]*)(?:[eE][-+][0-9]+)|\.[0-9_]+(?:[eE][-+][0-9]+)?)$`)
	reFloatSex = regexp.MustCompile(`^([-+]?)([0-9][0-9_]*(?::[0-5]?[0-9])+\.[0-9_]*)$`)
	reFloatInf = regexp.MustCompile(`^([-+]?)\.(?:inf|Inf|INF)$`)
	reFloatNaN = regexp.MustCompile(`^\.(?:nan|NaN|NAN)$`)
	reDateOnly = regexp.MustCompile(`^([0-9]{4})-([0-9]{2})-([0-9]{2})$`)
	reDateTime = regexp.MustCompile(`^([0-9]{4})-([0-9]{1,2})-([0-9]{1,2})(?:[Tt]|[ \t]+)([0-9]{1,2}):([0-9]{2}):([0-9]{2})(?:\.([0-9]*))?(?:[ \t]*(Z|[-+][0-9]{1,2}(?::[0-9]{2})?))?$`)
)

// ParseError décrit une erreur de syntaxe YAML avec son nom d'exception PyYAML (`ParserError`...).
type ParseError struct {
	PyType  string
	Message string
	Err     error
}

func (e *ParseError) Error() string { return e.Message }
func (e *ParseError) Unwrap() error { return e.Err }

var reYAMLLineErr = regexp.MustCompile(`^yaml: line ([0-9]+): (.+)$`)

func wrapYAMLParseError(raw []byte, err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if m := reYAMLLineErr.FindStringSubmatch(msg); m != nil {
		lineNo, _ := strconv.Atoi(m[1])
		detail := m[2]
		if strings.Contains(detail, "did not find expected ',' or ']'") {
			lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
			lineText := ""
			if lineNo >= 1 && lineNo <= len(lines) {
				lineText = lines[lineNo-1]
			}
			col := strings.IndexByte(lineText, '[') + 1
			if col <= 0 {
				col = 1
			}
			pyMsg := fmt.Sprintf("while parsing a flow sequence\n  in \"<unicode string>\", line %d, column %d:\n    %s\n    %s^\nexpected ',' or ']', but got '<stream end>'",
				lineNo, col, lineText, strings.Repeat(" ", col-1))
			return &ParseError{PyType: "ParserError", Message: pyMsg, Err: err}
		}
	}
	return &ParseError{PyType: "ParserError", Message: msg, Err: err}
}

// Load lit un document YAML unique comme `yaml.safe_load` de PyYAML 6.0.1.
// Une entrée vide ou composée uniquement de commentaires rend (nil, nil).
// Un flux contenant plusieurs documents retourne une erreur.
func Load(raw []byte) (any, error) {
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, nil
		}
		return nil, wrapYAMLParseError(raw, err)
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); err == nil {
		return nil, errors.New("yamlcompat: expected a single document in the stream")
	} else if !errors.Is(err, io.EOF) {
		return nil, err
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return nil, nil
	}
	return convertNode(&doc, map[*yaml.Node]bool{})
}

// LoadAll lit tous les documents d'un flux YAML (`---`), comme `list(yaml.safe_load_all(raw))`.
func LoadAll(raw []byte) ([]any, error) {
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	out := []any{}
	for {
		var doc yaml.Node
		err := dec.Decode(&doc)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if doc.Kind == 0 || len(doc.Content) == 0 {
			out = append(out, nil)
			continue
		}
		v, err := convertNode(&doc, map[*yaml.Node]bool{})
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

type jsonDateMode int

const (
	jsonDatesReject jsonDateMode = iota
	jsonDatesTagged
)

func formatYAMLTime(t time.Time) string {
	if t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 && t.Nanosecond() == 0 && t.Location() == time.UTC {
		return t.Format("2006-01-02")
	}
	return t.Format(time.RFC3339)
}

// ToJSONBytes analyse un document YAML 1.1 unique et le sérialise en JSON compact
// en conservant l'ordre des clés et en convertissant les dates YAML 1.1 nues (`time.Time`) en chaînes ISO-8601.
func ToJSONBytes(raw []byte) ([]byte, error) {
	v, err := Load(raw)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := writeJSONValue(&buf, v, 0, 0, jsonDatesReject); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ToJSONBytesTaggedDates analyse un document YAML 1.1 en balisant les dates YAML nues (`{"__yaml_date__":"..."}`)
// afin que les contrats (`projects.yaml`) distinguent une date YAML nue d'une chaîne citée (C-011).
func ToJSONBytesTaggedDates(raw []byte) ([]byte, error) {
	v, err := Load(raw)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := writeJSONValue(&buf, v, 0, 0, jsonDatesTagged); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// LoadAllJSON convertit tous les documents d'un flux YAML 1.1 en octets JSON compacts.
func LoadAllJSON(raw []byte) ([][]byte, error) {
	docs, err := LoadAll(raw)
	if err != nil {
		return nil, err
	}
	out := make([][]byte, 0, len(docs))
	for _, doc := range docs {
		var buf bytes.Buffer
		if err := writeJSONValue(&buf, doc, 0, 0, jsonDatesReject); err != nil {
			return nil, err
		}
		out = append(out, buf.Bytes())
	}
	return out, nil
}

// LoadInto analyse un document YAML 1.1 unique et le décode dans une struct Go typée.
func LoadInto(raw []byte, dst any) error {
	b, err := ToJSONBytes(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst)
}

// ToJSONYAML sérialise v (issu de Load ou une valeur Go) en JSON indenté de 2 espaces
// sans échappement ASCII ni HTML (= `json.dumps(v, indent=2, ensure_ascii=False)`).
// Retourne une erreur sur les types non sérialisables en JSON (ex. date YAML nue time.Time).
func ToJSONYAML(v any) (string, error) {
	var buf bytes.Buffer
	if err := writeJSONValue(&buf, v, 2, 0, jsonDatesReject); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func writeJSONValue(buf *bytes.Buffer, v any, indent, depth int, dateMode jsonDateMode) error {
	switch x := v.(type) {
	case nil:
		buf.WriteString("null")
		return nil
	case bool:
		if x {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
		return nil
	case string:
		writeJSONString(buf, x)
		return nil
	case json.Number:
		buf.WriteString(string(x))
		return nil
	case int:
		buf.WriteString(strconv.Itoa(x))
		return nil
	case int64:
		buf.WriteString(strconv.FormatInt(x, 10))
		return nil
	case float64:
		buf.WriteString(FormatFloat(x))
		return nil
	case time.Time:
		switch dateMode {
		case jsonDatesTagged:
			buf.WriteString(`{"__yaml_date__":`)
			writeJSONString(buf, formatYAMLTime(x))
			buf.WriteByte('}')
			return nil
		case jsonDatesReject:
			return fmt.Errorf("yamlcompat: type %T is not JSON serializable", v)
		}
		return fmt.Errorf("yamlcompat: type %T is not JSON serializable", v)
	case []byte:
		return fmt.Errorf("yamlcompat: type %T is not JSON serializable", v)
	case *Map:
		if x == nil {
			buf.WriteString("null")
			return nil
		}
		if len(x.entries) == 0 {
			buf.WriteString("{}")
			return nil
		}
		buf.WriteByte('{')
		for i, e := range x.entries {
			if i > 0 {
				buf.WriteByte(',')
			}
			if indent > 0 {
				buf.WriteByte('\n')
				writeSpaces(buf, indent*(depth+1))
			}
			writeJSONString(buf, e.Key)
			if indent > 0 {
				buf.WriteString(": ")
			} else {
				buf.WriteByte(':')
			}
			if err := writeJSONValue(buf, e.Value, indent, depth+1, dateMode); err != nil {
				return err
			}
		}
		if indent > 0 {
			buf.WriteByte('\n')
			writeSpaces(buf, indent*depth)
		}
		buf.WriteByte('}')
		return nil
	case []any:
		if x == nil {
			buf.WriteString("null")
			return nil
		}
		if len(x) == 0 {
			buf.WriteString("[]")
			return nil
		}
		buf.WriteByte('[')
		for i, item := range x {
			if i > 0 {
				buf.WriteByte(',')
			}
			if indent > 0 {
				buf.WriteByte('\n')
				writeSpaces(buf, indent*(depth+1))
			}
			if err := writeJSONValue(buf, item, indent, depth+1, dateMode); err != nil {
				return err
			}
		}
		if indent > 0 {
			buf.WriteByte('\n')
			writeSpaces(buf, indent*depth)
		}
		buf.WriteByte(']')
		return nil
	default:
		var tmp bytes.Buffer
		enc := json.NewEncoder(&tmp)
		enc.SetEscapeHTML(false)
		if indent > 0 {
			enc.SetIndent(strings.Repeat(" ", indent*depth), strings.Repeat(" ", indent))
		}
		if err := enc.Encode(v); err != nil {
			return err
		}
		s := strings.TrimSuffix(tmp.String(), "\n")
		buf.WriteString(s)
		return nil
	}
}

func writeSpaces(buf *bytes.Buffer, n int) {
	for range n {
		buf.WriteByte(' ')
	}
}

func writeJSONString(buf *bytes.Buffer, s string) {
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
			if r < 0x20 {
				fmt.Fprintf(buf, `\u%04x`, r)
			} else {
				buf.WriteRune(r)
			}
		}
	}
	buf.WriteByte('"')
}

// FormatFloat formate un flottant comme `json.dumps` / `repr(float)` en Python.
func FormatFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	}
	if f == 0 {
		if math.Signbit(f) {
			return "-0.0"
		}
		return "0.0"
	}
	s := strconv.FormatFloat(f, 'e', -1, 64)
	mant, e, _ := strings.Cut(s, "e")
	ex, _ := strconv.Atoi(e)
	if ex >= -4 && ex < 16 {
		out := strconv.FormatFloat(f, 'f', -1, 64)
		if !strings.Contains(out, ".") {
			out += ".0"
		}
		return out
	}
	sign := "+"
	if ex < 0 {
		sign, ex = "-", -ex
	}
	return fmt.Sprintf("%se%s%02d", mant, sign, ex)
}

func keyString(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case string:
		return x
	case json.Number:
		return string(x)
	case time.Time:
		return x.Format(time.RFC3339)
	default:
		return fmt.Sprint(x)
	}
}

// IsIntNumber indique si une valeur numérique issue de Load représente un entier YAML 1.1.
func IsIntNumber(v any) bool {
	n, ok := v.(json.Number)
	if !ok {
		return false
	}
	s := string(n)
	if s == "" || strings.ContainsAny(s, ".eE") || s == "NaN" || s == "Infinity" || s == "-Infinity" {
		return false
	}
	_, ok = new(big.Int).SetString(s, 10)
	return ok
}

type kvPair struct {
	k *yaml.Node
	v *yaml.Node
}

func isQuotedOrBlock(style yaml.Style) bool {
	return style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle|yaml.LiteralStyle|yaml.FoldedStyle) != 0
}

func isMergeKey(n *yaml.Node) bool {
	if n == nil || n.Kind != yaml.ScalarNode {
		return false
	}
	if n.Style&yaml.TaggedStyle != 0 {
		return n.Tag == "!!merge"
	}
	return !isQuotedOrBlock(n.Style) && n.Value == "<<"
}

func derefAlias(n *yaml.Node, visiting map[*yaml.Node]bool) (*yaml.Node, error) {
	seen := map[*yaml.Node]bool{}
	for n != nil && n.Kind == yaml.AliasNode {
		if n.Alias == nil {
			return nil, errors.New("yamlcompat: unresolved alias")
		}
		if seen[n] || visiting[n.Alias] {
			return nil, errors.New("yamlcompat: recursive alias cycle detected")
		}
		seen[n] = true
		n = n.Alias
	}
	return n, nil
}

// flattenMapping applique la fusion `<<` selon `BaseConstructor.flatten_mapping` de PyYAML :
// les clés propres de l'objet l'emportent sur les clés fusionnées, et dans une liste `<<: [*a, *b]`
// les premiers éléments l'emportent sur les suivants.
func flattenMapping(n *yaml.Node, visiting map[*yaml.Node]bool) ([]kvPair, error) {
	if visiting[n] {
		return nil, errors.New("yamlcompat: recursive alias cycle detected")
	}
	visiting[n] = true
	defer delete(visiting, n)

	var merged []kvPair
	var own []kvPair
	for i := 0; i+1 < len(n.Content); i += 2 {
		kNode, vNode := n.Content[i], n.Content[i+1]
		if isMergeKey(kNode) {
			target, err := derefAlias(vNode, visiting)
			if err != nil {
				return nil, err
			}
			switch target.Kind {
			case yaml.MappingNode:
				sub, err := flattenMapping(target, visiting)
				if err != nil {
					return nil, err
				}
				merged = append(merged, sub...)
			case yaml.SequenceNode:
				submerge := make([][]kvPair, 0, len(target.Content))
				for _, elem := range target.Content {
					et, err := derefAlias(elem, visiting)
					if err != nil {
						return nil, err
					}
					if et == nil || et.Kind != yaml.MappingNode {
						return nil, errors.New("yamlcompat: expected a mapping for merge key")
					}
					sub, err := flattenMapping(et, visiting)
					if err != nil {
						return nil, err
					}
					submerge = append(submerge, sub)
				}
				for j := len(submerge) - 1; j >= 0; j-- {
					merged = append(merged, submerge[j]...)
				}
			case yaml.DocumentNode, yaml.ScalarNode, yaml.AliasNode:
				return nil, errors.New("yamlcompat: expected a mapping or list of mappings for merge key")
			default:
				return nil, errors.New("yamlcompat: expected a mapping or list of mappings for merge key")
			}
			continue
		}
		own = append(own, kvPair{k: kNode, v: vNode})
	}
	return append(merged, own...), nil
}

func convertNode(n *yaml.Node, visiting map[*yaml.Node]bool) (any, error) {
	if n == nil {
		return nil, nil
	}
	if n.Kind == yaml.AliasNode {
		target, err := derefAlias(n, visiting)
		if err != nil {
			return nil, err
		}
		return convertNode(target, visiting)
	}
	if n.Kind == yaml.DocumentNode {
		if len(n.Content) == 0 {
			return nil, nil
		}
		return convertNode(n.Content[0], visiting)
	}

	if n.Style&yaml.TaggedStyle != 0 {
		switch n.Tag {
		case "!!null", "!!bool", "!!int", "!!float", "!!str", "!!seq", "!!map", "!!timestamp", "!!binary", "!!merge", "!!set", "!!omap", "!!pairs":
		default:
			return nil, fmt.Errorf("yamlcompat: could not determine a constructor for the tag %q", n.Tag)
		}
	}

	switch n.Kind {
	case yaml.MappingNode:
		if n.Style&yaml.TaggedStyle != 0 && n.Tag != "!!map" && n.Tag != "!!set" {
			return nil, fmt.Errorf("yamlcompat: tag %q incompatible with mapping", n.Tag)
		}
		pairs, err := flattenMapping(n, visiting)
		if err != nil {
			return nil, err
		}
		visiting[n] = true
		defer delete(visiting, n)

		d := NewMap()
		for _, p := range pairs {
			kv, err := convertNode(p.k, visiting)
			if err != nil {
				return nil, err
			}
			switch kv.(type) {
			case *Map, []any:
				return nil, errors.New("yamlcompat: found unhashable key in mapping")
			}
			vv, err := convertNode(p.v, visiting)
			if err != nil {
				return nil, err
			}
			ks, ok := kv.(string)
			if !ok {
				ks = keyString(kv)
			}
			d.Set(ks, vv)
		}
		return d, nil

	case yaml.SequenceNode:
		if n.Style&yaml.TaggedStyle != 0 && n.Tag != "!!seq" && n.Tag != "!!omap" && n.Tag != "!!pairs" {
			return nil, fmt.Errorf("yamlcompat: tag %q incompatible with sequence", n.Tag)
		}
		if visiting[n] {
			return nil, errors.New("yamlcompat: recursive alias cycle detected")
		}
		visiting[n] = true
		defer delete(visiting, n)

		out := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			v, err := convertNode(c, visiting)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil

	case yaml.ScalarNode:
		return convertScalar(n)
	case yaml.DocumentNode, yaml.AliasNode:
		return nil, nil
	}
	return nil, nil
}

func convertScalar(n *yaml.Node) (any, error) {
	if n.Style&yaml.TaggedStyle != 0 {
		switch n.Tag {
		case "!!null":
			return nil, nil
		case "!!str", "!!merge":
			return n.Value, nil
		case "!!bool":
			return parseBoolExplicit(n.Value)
		case "!!int":
			return parseIntExplicit(n.Value)
		case "!!float":
			return parseFloatExplicit(n.Value)
		case "!!timestamp":
			return parseTimestamp(n.Value)
		case "!!binary":
			cleaned := strings.Map(func(r rune) rune {
				if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
					return -1
				}
				return r
			}, n.Value)
			return base64.StdEncoding.DecodeString(cleaned)
		default:
			return nil, fmt.Errorf("yamlcompat: tag %q incompatible with scalar", n.Tag)
		}
	}

	if isQuotedOrBlock(n.Style) {
		return n.Value, nil
	}

	return resolvePlainScalar(n.Value)
}

func resolvePlainScalar(s string) (any, error) {
	if reNull.MatchString(s) {
		return nil, nil
	}
	if reBool.MatchString(s) {
		switch strings.ToLower(s) {
		case "true", "yes", "on":
			return true, nil
		default:
			return false, nil
		}
	}
	if n, ok := tryParseInt(s); ok {
		return n, nil
	}
	if n, ok := tryParseFloat(s); ok {
		return n, nil
	}
	if reDateOnly.MatchString(s) || reDateTime.MatchString(s) {
		return parseTimestamp(s)
	}
	return s, nil
}

func parseBoolExplicit(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "yes", "on":
		return true, nil
	case "false", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("yamlcompat: invalid !!bool value %q", s)
	}
}

func tryParseInt(s string) (json.Number, bool) {
	if m := reIntBin.FindStringSubmatch(s); m != nil {
		return parseBigBase(m[1], m[2], 2)
	}
	if m := reIntHex.FindStringSubmatch(s); m != nil {
		return parseBigBase(m[1], m[2], 16)
	}
	if m := reIntOct.FindStringSubmatch(s); m != nil {
		return parseBigBase(m[1], m[2], 8)
	}
	if m := reIntDec.FindStringSubmatch(s); m != nil {
		return parseBigBase(m[1], m[2], 10)
	}
	if m := reIntSexa.FindStringSubmatch(s); m != nil {
		return parseSexagesimalInt(m[1], m[2])
	}
	return "", false
}

func parseIntExplicit(s string) (json.Number, error) {
	if n, ok := tryParseInt(strings.TrimSpace(s)); ok {
		return n, nil
	}
	return "", fmt.Errorf("yamlcompat: invalid !!int value %q", s)
}

func parseBigBase(sign, digits string, base int) (json.Number, bool) {
	clean := strings.ReplaceAll(digits, "_", "")
	if clean == "" {
		return "", false
	}
	v, ok := new(big.Int).SetString(clean, base)
	if !ok {
		return "", false
	}
	if sign == "-" && v.Sign() != 0 {
		v.Neg(v)
	}
	return json.Number(v.String()), true
}

func parseSexagesimalInt(sign, body string) (json.Number, bool) {
	parts := strings.Split(strings.ReplaceAll(body, "_", ""), ":")
	total := new(big.Int)
	sixty := big.NewInt(60)
	for _, p := range parts {
		if p == "" {
			return "", false
		}
		v, ok := new(big.Int).SetString(p, 10)
		if !ok {
			return "", false
		}
		total.Mul(total, sixty)
		total.Add(total, v)
	}
	if sign == "-" && total.Sign() != 0 {
		total.Neg(total)
	}
	return json.Number(total.String()), true
}

func tryParseFloat(s string) (json.Number, bool) {
	if m := reFloatInf.FindStringSubmatch(s); m != nil {
		if m[1] == "-" {
			return json.Number("-Infinity"), true
		}
		return json.Number("Infinity"), true
	}
	if reFloatNaN.MatchString(s) {
		return json.Number("NaN"), true
	}
	if reFloatStd.MatchString(s) {
		clean := strings.ReplaceAll(s, "_", "")
		clean = strings.TrimPrefix(clean, "+")
		f, err := strconv.ParseFloat(clean, 64)
		if err != nil {
			if errors.Is(err, strconv.ErrRange) {
				if strings.HasPrefix(clean, "-") {
					return json.Number("-Infinity"), true
				}
				return json.Number("Infinity"), true
			}
			return "", false
		}
		return json.Number(FormatFloat(f)), true
	}
	if m := reFloatSex.FindStringSubmatch(s); m != nil {
		return parseSexagesimalFloat(m[1], m[2])
	}
	return "", false
}

func parseFloatExplicit(s string) (json.Number, error) {
	trimmed := strings.TrimSpace(s)
	if n, ok := tryParseFloat(trimmed); ok {
		return n, nil
	}
	clean := strings.ReplaceAll(trimmed, "_", "")
	if f, err := strconv.ParseFloat(clean, 64); err == nil {
		return json.Number(FormatFloat(f)), nil
	} else if errors.Is(err, strconv.ErrRange) {
		if math.IsInf(f, -1) {
			return json.Number("-Infinity"), nil
		}
		return json.Number("Infinity"), nil
	}
	return "", fmt.Errorf("yamlcompat: invalid !!float value %q", s)
}

func parseSexagesimalFloat(sign, body string) (json.Number, bool) {
	parts := strings.Split(strings.ReplaceAll(body, "_", ""), ":")
	total := 0.0
	for i, p := range parts {
		var val float64
		var err error
		if i == len(parts)-1 {
			val, err = strconv.ParseFloat(p, 64)
		} else {
			var n int64
			n, err = strconv.ParseInt(p, 10, 64)
			val = float64(n)
		}
		if err != nil {
			return "", false
		}
		total = total*60 + val
	}
	if sign == "-" {
		total = -total
	}
	return json.Number(FormatFloat(total)), true
}

func parseTimestamp(s string) (time.Time, error) {
	if m := reDateOnly.FindStringSubmatch(s); m != nil {
		return buildDate(m[1], m[2], m[3], 0, 0, 0, 0, time.UTC)
	}
	if m := reDateTime.FindStringSubmatch(s); m != nil {
		hr, _ := strconv.Atoi(m[4])
		mn, _ := strconv.Atoi(m[5])
		sc, _ := strconv.Atoi(m[6])
		if hr > 23 || mn > 59 || sc > 59 {
			return time.Time{}, fmt.Errorf("yamlcompat: invalid time in timestamp %q", s)
		}
		nsec := 0
		if frac := m[7]; frac != "" {
			if len(frac) > 9 {
				frac = frac[:9]
			}
			for len(frac) < 9 {
				frac += "0"
			}
			nsec, _ = strconv.Atoi(frac)
		}
		loc := time.UTC
		if tz := m[8]; tz != "" && tz != "Z" {
			sign := 1
			if tz[0] == '-' {
				sign = -1
			}
			rest := tz[1:]
			tzH, tzM := 0, 0
			if hStr, mStr, ok := strings.Cut(rest, ":"); ok {
				tzH, _ = strconv.Atoi(hStr)
				tzM, _ = strconv.Atoi(mStr)
			} else {
				tzH, _ = strconv.Atoi(rest)
			}
			loc = time.FixedZone("", sign*(tzH*3600+tzM*60))
		}
		return buildDate(m[1], m[2], m[3], hr, mn, sc, nsec, loc)
	}
	return time.Time{}, fmt.Errorf("yamlcompat: invalid timestamp %q", s)
}

func buildDate(yStr, mStr, dStr string, hr, mn, sc, nsec int, loc *time.Location) (time.Time, error) {
	y, _ := strconv.Atoi(yStr)
	mo, _ := strconv.Atoi(mStr)
	d, _ := strconv.Atoi(dStr)
	if mo < 1 || mo > 12 || d < 1 || d > 31 {
		return time.Time{}, fmt.Errorf("yamlcompat: invalid date %s-%s-%s", yStr, mStr, dStr)
	}
	t := time.Date(y, time.Month(mo), d, hr, mn, sc, nsec, loc)
	if t.Year() != y || int(t.Month()) != mo || t.Day() != d {
		return time.Time{}, fmt.Errorf("yamlcompat: invalid calendar date %s-%s-%s", yStr, mStr, dStr)
	}
	return t, nil
}
