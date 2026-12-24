package jsn

import (
	"bytes"
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"errors"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

type (
	namedString string
	namedBytes  []byte
)

func TestDecode(t *testing.T) {
	type document struct {
		Value int `json:"value"`
	}
	for _, tc := range []struct {
		name  string
		input string
		valid bool
	}{
		{"valid", `{"value":42}`, true},
		{"whitespace", " \n{\"value\":42}\t\r\n", true},
		{"extra_value", `{"value":42} {}`, false},
		{"extra_array_end", `{"value":42}]`, false},
		{"extra_object_end", `{"value":42}}`, false},
		{"trailing_garbage", `{"value":42} junk`, false},
		{"unknown_field", `{"value":42,"extra":1}`, false},
		{"case_mismatch", `{"Value":42}`, false},
		{"duplicate_name", `{"value":1,"value":42}`, false},
		{"invalid_utf8", "{\"\xff\":42}", false},
		{"empty", "", false},
		{"only_whitespace", " \n\t", false},
		{"incomplete", `{"value":`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, decode := range []struct {
				name string
				fn   func(string, *document) error
			}{
				{"bytes", func(s string, v *document) error { return Decode([]byte(s), v) }},
				{"string", func(s string, v *document) error { return Decode(s, v) }},
				{"named_string", func(s string, v *document) error { return Decode(namedString(s), v) }},
				{"named_bytes", func(s string, v *document) error { return Decode(namedBytes(s), v) }},
				{"reader", func(s string, v *document) error { return DecodeFrom(strings.NewReader(s), v) }},
				{"bytes_generic", func(s string, v *document) error {
					var err error
					*v, err = DecodeAs[document]([]byte(s))
					return err
				}},
				{"string_generic", func(s string, v *document) error {
					var err error
					*v, err = DecodeAs[document](s)
					return err
				}},
				{"named_string_generic", func(s string, v *document) error {
					var err error
					*v, err = DecodeAs[document](namedString(s))
					return err
				}},
				{"named_bytes_generic", func(s string, v *document) error {
					var err error
					*v, err = DecodeAs[document](namedBytes(s))
					return err
				}},
				{"reader_generic", func(s string, v *document) error {
					var err error
					*v, err = DecodeFromAs[document](strings.NewReader(s))
					return err
				}},
			} {
				var got document
				err := decode.fn(tc.input, &got)
				if (err == nil) != tc.valid {
					t.Fatalf("%s: error=%v, valid=%v", decode.name, err, tc.valid)
				}
				if tc.valid && got.Value != 42 {
					t.Fatalf("%s: got %+v", decode.name, got)
				}
			}
		})
	}
}

func TestDecodeFromReaderError(t *testing.T) {
	want := errors.New("reader failed")
	for _, suffix := range []string{"", " \n\t"} {
		r := io.MultiReader(strings.NewReader(`{"value":42}`+suffix), iotest.ErrReader(want))
		var got O
		if err := DecodeFrom(r, &got); !errors.Is(err, want) {
			t.Fatalf("got %v, want reader error", err)
		}
	}
}

func TestDecodeFromChunkedReader(t *testing.T) {
	var got O
	r := iotest.OneByteReader(strings.NewReader("{\"value\":42}\n"))
	if err := DecodeFrom(r, &got); err != nil {
		t.Fatal(err)
	}
	if got["value"] != float64(42) {
		t.Fatalf("got %v", got)
	}
}

func TestDecodeRelaxed(t *testing.T) {
	type nested struct {
		Flag bool `json:"flag"`
	}
	type document struct {
		Value  int     `json:"value"`
		Nested *nested `json:"nested"`
	}
	for _, tc := range []struct {
		name  string
		input string
		want  document
		valid bool
	}{
		{"known_fields", `{"value":42}`, document{Value: 42}, true},
		{"unknown_field", `{"value":42,"extra":{"items":[true,1]}}`, document{Value: 42}, true},
		{"nested_unknown", `{"value":42,"nested":{"flag":true,"extra":1}}`, document{42, &nested{true}}, true},
		{"case_mismatch", `{"Value":42}`, document{}, true},
		{"null", `null`, document{}, true},
		{"duplicate_known", `{"value":1,"value":42}`, document{}, false},
		{"duplicate_unknown", `{"extra":1,"extra":2}`, document{}, false},
		{"duplicate_inside_unknown", `{"extra":{"x":1,"x":2}}`, document{}, false},
		{"invalid_utf8_inside_unknown", "{\"extra\":\"\xff\"}", document{}, false},
		{"extra_value", `{"value":42} {}`, document{}, false},
		{"extra_array_end", `{"value":42}]`, document{}, false},
		{"extra_object_end", `{"value":42}}`, document{}, false},
		{"trailing_garbage", `{"value":42} junk`, document{}, false},
		{"malformed_unknown", `{"value":42,"extra":[}`, document{}, false},
		{"invalid_known_type", `{"value":"hello"}`, document{}, false},
		{"empty", "", document{}, false},
		{"only_whitespace", " \n\t", document{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, decode := range []struct {
				name string
				fn   func(string, *document) error
			}{
				{"bytes", func(s string, v *document) error { return DecodeRelaxed([]byte(s), v) }},
				{"string", func(s string, v *document) error { return DecodeRelaxed(s, v) }},
				{"named_string", func(s string, v *document) error { return DecodeRelaxed(namedString(s), v) }},
				{"named_bytes", func(s string, v *document) error { return DecodeRelaxed(namedBytes(s), v) }},
			} {
				var got document
				err := decode.fn(tc.input, &got)
				if (err == nil) != tc.valid {
					t.Fatalf("%s: error=%v, valid=%v", decode.name, err, tc.valid)
				}
				if tc.valid && !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("%s: got %+v, want %+v", decode.name, got, tc.want)
				}
			}
		})
	}
	for _, input := range []string{
		`{"value":42,"extra":1}`,
		`{"nested":{"flag":true,"extra":1}}`,
	} {
		var got document
		if err := Decode(input, &got); err == nil {
			t.Errorf("strict Decode accepted unknown members: %s", input)
		}
	}
}

func TestDecodeInvalidDestination(t *testing.T) {
	for _, dst := range []any{nil, (*O)(nil), O{}, 42} {
		if err := Decode(`{}`, dst); err == nil {
			t.Errorf("Decode accepted destination %T", dst)
		}
		if err := DecodeRelaxed(`{}`, dst); err == nil {
			t.Errorf("DecodeRelaxed accepted destination %T", dst)
		}
	}
}

func TestDecodeNilBytes(t *testing.T) {
	var got any
	if err := Decode([]byte(nil), &got); err == nil {
		t.Error("Decode accepted nil input")
	}
	if err := DecodeRelaxed(namedBytes(nil), &got); err == nil {
		t.Error("DecodeRelaxed accepted nil input")
	}
}

func TestF(t *testing.T) {
	for _, tc := range []struct {
		value float64
		want  string
	}{
		{0, "0.0"},
		{math.Copysign(0, -1), "-0.0"},
		{1, "1.0"},
		{-1, "-1.0"},
		{1.25, "1.25"},
		{1e20, "100000000000000000000.0"},
		{-1e20, "-100000000000000000000.0"},
		{1e-8, "0.00000001"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			b, err := F(tc.value).MarshalJSON()
			if err != nil || string(b) != tc.want {
				t.Fatalf("got %s, %v; want %s", b, err, tc.want)
			}
			if got := string(mustEncode(t, F(tc.value))); got != tc.want {
				t.Fatalf("v2 got %s, want %s", got, tc.want)
			}
			var got F
			if err := Decode(b, &got); err != nil {
				t.Fatal(err)
			}
			if math.Float64bits(float64(got)) != math.Float64bits(tc.value) {
				t.Fatalf("round trip got %v, want %v", got, tc.value)
			}
		})
	}
	for _, x := range []float64{math.SmallestNonzeroFloat64, math.MaxFloat64} {
		b := mustEncode(t, F(x))
		if !strings.Contains(string(b), ".") || strings.ContainsAny(string(b), "eE") {
			t.Fatalf("expected fixed-point decimal: %s", b)
		}
		var got F
		if err := Decode(b, &got); err != nil || float64(got) != x {
			t.Fatalf("round trip got %v, %v; want %v", got, err, x)
		}
	}
}

func TestFNonFinite(t *testing.T) {
	for _, x := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := F(x).MarshalJSON(); err == nil {
			t.Fatalf("direct marshal accepted %v", x)
		}
		if _, err := json.Marshal(F(x)); err == nil {
			t.Fatalf("v2 marshal accepted %v", x)
		}
		if _, err := jsonv1.Marshal(F(x)); err == nil {
			t.Fatalf("v1 marshal accepted %v", x)
		}
	}
}

func TestStringifyNumbers(t *testing.T) {
	for _, value := range []any{F(42), N("9007199254740993")} {
		b, err := json.Marshal(value, json.StringifyNumbers(true))
		if err != nil {
			t.Fatal(err)
		}
		want := `"42.0"`
		if _, ok := value.(N); ok {
			want = `"9007199254740993"`
		}
		if string(b) != want {
			t.Fatalf("%T: got %s, want %s", value, b, want)
		}
	}

	type document struct {
		Value F `json:"value,string"`
	}
	want := document{Value: 42}
	b := mustEncode(t, want)
	if string(b) != `{"value":"42.0"}` {
		t.Fatalf("got %s", b)
	}
	var got document
	if err := Decode(b, &got); err != nil || got != want {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestN(t *testing.T) {
	for _, s := range []string{"0", "-0", "1.25", "9007199254740993", "1e1000", "-1e-1000"} {
		n := N(s)
		if got := string(mustEncode(t, n)); got != s {
			t.Fatalf("got %s, want %s", got, s)
		}
		var got N
		if err := Decode([]byte(s), &got); err != nil || got != n {
			t.Fatalf("got %q, %v; want %q", got, err, n)
		}
	}
	if got := string(mustEncode(t, N(""))); got != "0" {
		t.Fatalf("zero value: got %s", got)
	}
	for _, s := range []string{`true`, `null`, `"hello"`, `{}`, `[]`, `01`, `+1`, `NaN`, `1 2`} {
		if _, err := json.Marshal(N(s)); err == nil {
			t.Errorf("marshal accepted %q", s)
		}
	}
	for _, s := range []string{`true`, `"hello"`, `{}`, `[]`} {
		var got N
		if err := Decode([]byte(s), &got); err == nil {
			t.Errorf("unmarshal accepted %q", s)
		}
	}
}

func TestEncodeHelpers(t *testing.T) {
	value := O{"z": F(1), "a": A{N("2"), true}}
	if got := string(mustEncode(t, value)); got != `{"a":[2,true],"z":1.0}` {
		t.Fatalf("got %s", got)
	}
	if got, err := EncodeString(value); err != nil || got != `{"a":[2,true],"z":1.0}` {
		t.Fatalf("got %q, %v", got, err)
	}
	var buf bytes.Buffer
	if err := EncodeTo(&buf, value); err != nil {
		t.Fatal(err)
	}
	if got := buf.String(); got != `{"a":[2,true],"z":1.0}` {
		t.Fatalf("writer got %q", got)
	}
}

func TestIndent(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
		want  string
	}{
		{"nil", nil, "null"},
		{"string", "hello", `"hello"`},
		{"number", F(42), "42.0"},
		{"empty_object", O{}, "{}"},
		{"empty_array", A{}, "[]"},
		{
			"nested_sorted",
			O{"z": F(1), "a": A{N("2"), true}},
			"{\n  \"a\": [\n    2,\n    true\n  ],\n  \"z\": 1.0\n}",
		},
		{
			"raw",
			O{"payload": Raw(`{"id":42}`)},
			"{\n  \"payload\": {\n    \"id\": 42\n  }\n}",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Indent(tc.value)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestIndentMarshalerError(t *testing.T) {
	want := errors.New("marshaler failed")
	got := Indent(indentErrorMarshaler{want})
	if got != "" {
		t.Fatalf("got partial output %q on error", got)
	}
}

type indentErrorMarshaler struct{ err error }

func (v indentErrorMarshaler) MarshalJSON() ([]byte, error) { return nil, v.err }

func TestV2Defaults(t *testing.T) {
	if got := string(mustEncode(t, O{"a": A(nil), "o": O(nil)})); got != `{"a":[],"o":{}}` {
		t.Fatalf("got %s", got)
	}
	var got O
	if err := Decode([]byte(`{"n":42}`), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, O{"n": float64(42)}) {
		t.Fatalf("got %#v", got)
	}
}

func TestEncodeErrors(t *testing.T) {
	value := O{"a": 1, "z": make(chan int)}
	if _, err := Encode(value); err == nil {
		t.Error("Encode accepted a channel")
	}
	if s, err := EncodeString(value); err == nil || s != "" {
		t.Errorf("EncodeString got %q, %v", s, err)
	}
	var buf bytes.Buffer
	if err := EncodeTo(&buf, value); err == nil {
		t.Error("EncodeTo accepted a channel")
	}
	want := errors.New("writer failed")
	if err := EncodeTo(errorWriter{want}, O{"a": 1}); !errors.Is(err, want) {
		t.Fatalf("got %v, want writer error", err)
	}
}

type errorWriter struct{ err error }

func (w errorWriter) Write([]byte) (int, error) { return 0, w.err }

func TestMust(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
		want  string
	}{
		{"nil", nil, "null"},
		{"string", "hello", `"hello"`},
		{"array", []int{1, 2, 3}, `[1,2,3]`},
		{"object", struct {
			ID int `json:"id"`
		}{ID: 42}, `{"id":42}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Must(tc.value); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMustPanics(t *testing.T) {
	want := errors.New("marshal failed")

	for _, tc := range []struct {
		name  string
		value any
		cause error
	}{
		{"unsupported_type", make(chan int), nil},
		{"marshaler_error", mustFailMarshaler{want}, want},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				p := recover()
				err, ok := p.(error)
				if !ok || err == nil {
					t.Fatalf("expected an error panic, got %#v", p)
				}
				if tc.cause != nil && !errors.Is(err, tc.cause) {
					t.Fatalf("panic %v does not wrap %v", err, tc.cause)
				}
			}()

			Must(tc.value)
		})
	}
}

type mustFailMarshaler struct{ err error }

func (v mustFailMarshaler) MarshalJSON() ([]byte, error) {
	return nil, v.err
}

func TestGenericTypes(t *testing.T) {
	type document struct {
		ID N `json:"id"`
	}
	const input = `[{"id":9007199254740993}]`
	got, err := DecodeAs[[]document](input)
	want := []document{{ID: N("9007199254740993")}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v", got, err)
	}
	m, err := DecodeAs[map[string]int]([]byte(`{"a":42}`))
	if err != nil || !reflect.DeepEqual(m, map[string]int{"a": 42}) {
		t.Fatalf("got %v, %v", m, err)
	}
	p, err := DecodeFromAs[*document](strings.NewReader(`{"id":42}`))
	if err != nil || p == nil || p.ID != "42" {
		t.Fatalf("got %+v, %v", p, err)
	}
	p, err = DecodeAs[*document](`null`)
	if err != nil || p != nil {
		t.Fatalf("null got %+v, %v", p, err)
	}
}

func TestRaw(t *testing.T) {
	type document struct {
		Payload Raw `json:"payload"`
	}
	input := []byte(`{"payload":{"id":42}}`)
	var got document
	if err := Decode(input, &got); err != nil {
		t.Fatal(err)
	}
	clear(input)
	if string(got.Payload) != `{"id":42}` {
		t.Fatalf("got %s", got.Payload)
	}
	if b := mustEncode(t, got); string(b) != `{"payload":{"id":42}}` {
		t.Fatalf("got %s", b)
	}
	if b := mustEncode(t, Raw(nil)); string(b) != "null" {
		t.Fatalf("nil raw got %s", b)
	}
	if _, err := Encode(Raw(`{"invalid":`)); err == nil {
		t.Error("accepted malformed raw JSON")
	}
}

func mustEncode(t *testing.T, v any) []byte {
	t.Helper()
	b, err := Encode(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
