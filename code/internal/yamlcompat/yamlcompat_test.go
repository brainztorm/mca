package yamlcompat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestLoadEmptyAndComments(t *testing.T) {
	for _, in := range []string{"", "   \n  \n", "# only comment\n"} {
		v, err := Load([]byte(in))
		if err != nil {
			t.Fatalf("Load(%q) error: %v", in, err)
		}
		if v != nil {
			t.Fatalf("Load(%q) = %#v, want nil", in, v)
		}
	}
	if _, err := Load([]byte("   \n\t\n")); err == nil {
		t.Fatalf("tab indentation should return YAML scanner error")
	}
}

func TestLoadYAML11BooleansAndNulls(t *testing.T) {
	src := `
b_true: true
b_True: True
b_TRUE: TRUE
b_yes: yes
b_Yes: Yes
b_YES: YES
b_on: on
b_On: On
b_ON: ON
b_false: false
b_False: False
b_FALSE: FALSE
b_no: no
b_No: No
b_NO: NO
b_off: off
b_Off: Off
b_OFF: OFF
s_mixed: YeS
s_y: y
s_n: n
s_quoted_yes: "yes"
s_quoted_true: 'true'
n_null: null
n_Null: Null
n_NULL: NULL
n_tilde: ~
n_empty:
s_quoted_null: "null"
s_quoted_tilde: "~"
`
	v, err := Load([]byte(src))
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	d := v.(*Map)
	for _, k := range []string{"b_true", "b_True", "b_TRUE", "b_yes", "b_Yes", "b_YES", "b_on", "b_On", "b_ON"} {
		got, _ := d.Get(k)
		if got != true {
			t.Errorf("%s = %#v, want true", k, got)
		}
	}
	for _, k := range []string{"b_false", "b_False", "b_FALSE", "b_no", "b_No", "b_NO", "b_off", "b_Off", "b_OFF"} {
		got, _ := d.Get(k)
		if got != false {
			t.Errorf("%s = %#v, want false", k, got)
		}
	}
	wantStrs := map[string]string{
		"s_mixed": "YeS", "s_y": "y", "s_n": "n",
		"s_quoted_yes": "yes", "s_quoted_true": "true",
		"s_quoted_null": "null", "s_quoted_tilde": "~",
	}
	for k, want := range wantStrs {
		got, _ := d.Get(k)
		if got != want {
			t.Errorf("%s = %#v, want %q", k, got, want)
		}
	}
	for _, k := range []string{"n_null", "n_Null", "n_NULL", "n_tilde", "n_empty"} {
		got, ok := d.Get(k)
		if !ok || got != nil {
			t.Errorf("%s = (%#v, %v), want (nil, true)", k, got, ok)
		}
	}
}

func TestLoadYAML11IntsAndFloats(t *testing.T) {
	src := `
dec: 42
dec_u: 1_000_000
neg: -7
pos: +12
zero: 0
neg_zero: -0
oct: 017
oct_neg: -017
oct12_str: 0o17
bad_oct: 08
hex: 0x1_a
bin: 0b1010_0101
sexa: 1:30
sexa3: 1:02:03
sexa_neg: -1:30
big: 123456789012345678901234567890
f_std: 3.14
f_u: 1_000.5
f_dot: 1.
f_lead: .5
f_neg_zero: -0.0
f_exp_sign: 1e+3
f_exp_neg: 1.5e-2
s_exp_nosign: 1e3
s_fexp_nosign: 1.0e3
f_inf: .inf
f_pinf: +.Inf
f_ninf: -.INF
f_nan: .nan
f_sexa: 1:30.5
`
	v, err := Load([]byte(src))
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	d := v.(*Map)
	wantNums := map[string]json.Number{
		"dec": "42", "dec_u": "1000000", "neg": "-7", "pos": "12", "zero": "0", "neg_zero": "0",
		"oct": "15", "oct_neg": "-15", "hex": "26", "bin": "165",
		"sexa": "90", "sexa3": "3723", "sexa_neg": "-90",
		"big": "123456789012345678901234567890",
		"f_std": "3.14", "f_u": "1000.5", "f_dot": "1.0", "f_lead": "0.5", "f_neg_zero": "-0.0",
		"f_exp_sign": "1000.0", "f_exp_neg": "0.015",
		"f_inf": "Infinity", "f_pinf": "Infinity", "f_ninf": "-Infinity", "f_nan": "NaN",
		"f_sexa": "90.5",
	}
	for k, want := range wantNums {
		got, _ := d.Get(k)
		if got != want {
			t.Errorf("%s = %#v, want %#v", k, got, want)
		}
	}
	for _, k := range []string{"dec", "oct", "sexa", "big"} {
		got, _ := d.Get(k)
		if !IsIntNumber(got) {
			t.Errorf("IsIntNumber(%s=%#v) = false, want true", k, got)
		}
	}
	for _, k := range []string{"f_std", "f_dot", "f_exp_sign", "f_inf", "f_nan", "f_sexa"} {
		got, _ := d.Get(k)
		if IsIntNumber(got) {
			t.Errorf("IsIntNumber(%s=%#v) = true, want false", k, got)
		}
	}
	for k, want := range map[string]string{
		"oct12_str": "0o17", "bad_oct": "08", "s_exp_nosign": "1e3", "s_fexp_nosign": "1.0e3",
	} {
		got, _ := d.Get(k)
		if got != want {
			t.Errorf("%s = %#v, want string %q", k, got, want)
		}
	}
}

func TestLoadDatesAndJSONUnserializable(t *testing.T) {
	raw := []byte("d: 2026-01-01\ndt: 2026-01-01T12:30:00Z\ntz: 2026-01-01 12:30:00+02:00\nquoted: '2026-01-01'\n")
	v, err := Load(raw)
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	d := v.(*Map)
	dv, _ := d.Get("d")
	dt, ok := dv.(time.Time)
	if !ok || dt.Year() != 2026 || dt.Month() != 1 || dt.Day() != 1 {
		t.Fatalf("d = %#v, want 2026-01-01", dv)
	}
	qv, _ := d.Get("quoted")
	if qv != "2026-01-01" {
		t.Fatalf("quoted = %#v, want string", qv)
	}
	// Comme PyYAML + json.dumps : une date nue ne se sérialise pas en JSON (C-011).
	if _, err := ToJSONYAML(v); err == nil {
		t.Fatalf("expected ToJSONYAML to return error on bare YAML date")
	}
	if _, err := ToJSONBytes(raw); err == nil {
		t.Fatalf("expected ToJSONBytes to return error on bare YAML date")
	}
}

func TestAnchorsAliasesAndMergeKeys(t *testing.T) {
	src := `
base1: &b1
  a: 1
  b: 2
  shared: from_b1
base2: &b2
  b: 20
  c: 30
  shared: from_b2
single:
  <<: *b1
  b: 99
multi:
  <<: [*b1, *b2]
  c: 300
literal_merge:
  "<<": not_a_merge
`
	v, err := Load([]byte(src))
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	d := v.(*Map)
	single := func() *Map { x, _ := d.Get("single"); return x.(*Map) }()
	if got, _ := single.Get("a"); got != json.Number("1") {
		t.Errorf("single.a = %#v, want 1", got)
	}
	if got, _ := single.Get("b"); got != json.Number("99") {
		t.Errorf("single.b = %#v, want 99 (own overrides merge)", got)
	}

	multi := func() *Map { x, _ := d.Get("multi"); return x.(*Map) }()
	if got, _ := multi.Get("a"); got != json.Number("1") {
		t.Errorf("multi.a = %#v, want 1", got)
	}
	if got, _ := multi.Get("b"); got != json.Number("2") {
		t.Errorf("multi.b = %#v, want 2 (first alias in list wins)", got)
	}
	if got, _ := multi.Get("shared"); got != "from_b1" {
		t.Errorf("multi.shared = %#v, want from_b1", got)
	}
	if got, _ := multi.Get("c"); got != json.Number("300") {
		t.Errorf("multi.c = %#v, want 300 (own overrides merge)", got)
	}

	lit := func() *Map { x, _ := d.Get("literal_merge"); return x.(*Map) }()
	if got, _ := lit.Get("<<"); got != "not_a_merge" {
		t.Errorf("literal_merge['<<'] = %#v, want not_a_merge", got)
	}
}

func TestKeyOrderAndDuplicateKeys(t *testing.T) {
	src := "z: 1\na: 2\nm: 3\na: 20\n"
	v, err := Load([]byte(src))
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	d := v.(*Map)
	wantKeys := []string{"z", "a", "m"}
	if !reflect.DeepEqual(d.Keys(), wantKeys) {
		t.Fatalf("Keys() = %v, want %v", d.Keys(), wantKeys)
	}
	if got, _ := d.Get("a"); got != json.Number("20") {
		t.Fatalf("a = %#v, want 20", got)
	}
	raw, err := ToJSONBytes([]byte(src))
	if err != nil {
		t.Fatalf("ToJSONBytes: %v", err)
	}
	if string(raw) != `{"z":1,"a":20,"m":3}` {
		t.Fatalf("ToJSONBytes = %s", raw)
	}
}

func TestLoadAllAndMultiDocRejection(t *testing.T) {
	stream := "---\na: 1\n---\nb: yes\n---\n- x\n- y\n"
	if _, err := Load([]byte(stream)); err == nil {
		t.Fatalf("Load should reject multi-document stream")
	}
	docs, err := LoadAll([]byte(stream))
	if err != nil {
		t.Fatalf("LoadAll error: %v", err)
	}
	if len(docs) != 3 {
		t.Fatalf("len(docs) = %d, want 3", len(docs))
	}
	if got, _ := docs[1].(*Map).Get("b"); got != true {
		t.Fatalf("doc[1].b = %#v, want true", got)
	}
	jsonDocs, err := LoadAllJSON([]byte(stream))
	if err != nil {
		t.Fatalf("LoadAllJSON error: %v", err)
	}
	if len(jsonDocs) != 3 || string(jsonDocs[1]) != `{"b":true}` {
		t.Fatalf("LoadAllJSON = %q", jsonDocs)
	}
}

func TestRejectInvalidYAMLAndUnsafeTags(t *testing.T) {
	badInputs := []string{
		"images: [unterminated\n",
		"x: !custom foo\n",
		"x: !!python/object/apply:os.system ['echo hi']\n",
		"a: &self\n  loop: *self\n",
		"m:\n  <<: 42\n",
		"? [a, b]\n: val\n",
	}
	for _, in := range badInputs {
		if v, err := Load([]byte(in)); err == nil {
			t.Errorf("Load(%q) succeeded with %#v, expected error", in, v)
		}
	}
}

func TestExplicitTags(t *testing.T) {
	src := "s: !!str 123\ni: !!int '017'\nf: !!float '1.5'\nb: !!bool 'yes'\nn: !!null 'anything'\n"
	v, err := Load([]byte(src))
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	d := v.(*Map)
	if got, _ := d.Get("s"); got != "123" {
		t.Errorf("s = %#v", got)
	}
	if got, _ := d.Get("i"); got != json.Number("15") {
		t.Errorf("i = %#v", got)
	}
	if got, _ := d.Get("f"); got != json.Number("1.5") {
		t.Errorf("f = %#v", got)
	}
	if got, _ := d.Get("b"); got != true {
		t.Errorf("b = %#v", got)
	}
	if got, _ := d.Get("n"); got != nil {
		t.Errorf("n = %#v", got)
	}
}

func TestLoadIntoTypedStruct(t *testing.T) {
	type cfg struct {
		Enabled bool   `json:"enabled"`
		Port    int    `json:"port"`
		Name    string `json:"name"`
	}
	var got cfg
	if err := LoadInto([]byte("enabled: yes\nport: 017\nname: demo\n"), &got); err != nil {
		t.Fatalf("LoadInto: %v", err)
	}
	if !got.Enabled || got.Port != 15 || got.Name != "demo" {
		t.Fatalf("got = %+v", got)
	}
}

func TestToJSONYAMLAndRealFiles(t *testing.T) {
	for _, rel := range []string{
		filepath.Join("..", "..", "gitops", "apps-gitops", "production", "demo-app", "kustomization.yaml"),
		filepath.Join("..", "..", "..", "config", "projects.yaml"),
	} {
		raw, err := os.ReadFile(rel)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		v, err := Load(raw)
		if err != nil {
			t.Fatalf("Load(%s): %v", rel, err)
		}
		out, err := ToJSONYAML(v)
		if err != nil {
			t.Fatalf("ToJSONYAML(%s): %v", rel, err)
		}
		if !json.Valid([]byte(out)) {
			t.Fatalf("ToJSONYAML(%s) produced invalid JSON", rel)
		}
	}

	d2 := NewMap().Set("titre", "préserver: oui").Set("ordre", []any{"b", "a"})
	want := "{\n  \"titre\": \"préserver: oui\",\n  \"ordre\": [\n    \"b\",\n    \"a\"\n  ]\n}"
	got, err := ToJSONYAML(d2)
	if err != nil {
		t.Fatalf("ToJSONYAML: %v", err)
	}
	if got != want {
		t.Fatalf("ToJSONYAML:\ngot:\n%s\nwant:\n%s", got, want)
	}
}
