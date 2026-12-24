// Package jsn provides small JSON helpers using encoding/json/v2.
package jsn

import (
	"bytes"
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"math"
	"strconv"
)

// A represents a JSON array.
type A = []any

// O represents a JSON object.
type O = map[string]any

// AO represents a JSON array of objects.
type AO = []O

// Raw represents a raw JSON value.
type Raw = jsontext.Value

// N represents a JSON number without conversion to floating point.
// Its zero value marshals as 0. Both JSON v1 and v2 support this type.
type N = jsonv1.Number

// F represents a JSON number that always includes a decimal point.
// It uses fixed-point notation and rejects NaN and infinities.
type F float64

// MarshalJSON encodes f as a JSON number with a decimal point.
func (f F) MarshalJSON() ([]byte, error) {
	x := float64(f)
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return json.Marshal(x)
	}

	b := strconv.AppendFloat(nil, x, 'f', -1, 64)
	if bytes.IndexByte(b, '.') < 0 {
		b = append(b, '.', '0')
	}
	return b, nil
}

// MarshalJSONTo encodes f and respects the JSON v2 StringifyNumbers option.
func (f F) MarshalJSONTo(enc *jsontext.Encoder) error {
	b, err := f.MarshalJSON()
	if err != nil {
		return err
	}
	if stringify, _ := json.GetOption(enc.Options(), json.StringifyNumbers); stringify {
		return enc.WriteToken(jsontext.String(string(b)))
	}
	return enc.WriteValue(b)
}

// Encode encodes v as JSON with deterministic map ordering.
func Encode(v any) ([]byte, error) {
	return json.Marshal(v, json.Deterministic(true))
}

// EncodeString is like [Encode] but returns a string.
func EncodeString(v any) (string, error) {
	b, err := Encode(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// EncodeTo encodes v as JSON to w with deterministic map ordering.
// On error, w may contain partial output.
func EncodeTo(w io.Writer, v any) error {
	return json.MarshalWrite(w, v, json.Deterministic(true))
}

// Must encodes v as JSON and panics on encoding errors.
func Must(v any) string {
	b, err := Encode(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// DecodeAs is like [Decode] but returns a value of type T.
func DecodeAs[T any, B ~string | ~[]byte](b B) (T, error) {
	var v T
	err := Decode(b, &v)
	return v, err
}

// DecodeFromAs is like [DecodeFrom] but returns a value of type T.
func DecodeFromAs[T any](r io.Reader) (T, error) {
	var v T
	err := DecodeFrom(r, &v)
	return v, err
}

// Decode decodes exactly one JSON value from a string or byte slice into v.
// The destination must be a non-nil pointer.
// It rejects unknown struct fields, duplicate object names, and invalid UTF-8.
func Decode[B ~string | ~[]byte](b B, v any) error {
	return json.Unmarshal([]byte(b), v, json.RejectUnknownMembers(true))
}

// DecodeRelaxed is like [Decode] but ignores unknown struct fields.
// It still rejects duplicate object names, invalid UTF-8, and trailing data.
func DecodeRelaxed[B ~string | ~[]byte](b B, v any) error {
	return json.Unmarshal([]byte(b), v)
}

// DecodeFrom decodes exactly one JSON value from r into v.
// It applies the same checks as Decode and reads through trailing whitespace
// until EOF. The reader must contain a complete, bounded JSON document.
func DecodeFrom(r io.Reader, v any) error {
	return json.UnmarshalRead(r, v, json.RejectUnknownMembers(true))
}

// Indent encodes v with two-space indentation.
// It returns an empty string on encoding errors.
func Indent(v any) string {
	b, _ := json.Marshal(v, json.Deterministic(true), jsontext.WithIndent("  "))
	return string(b)
}
