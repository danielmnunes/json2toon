package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"

	"github.com/toon-format/toon-go"
)

// Options controls TOON encoding. A zero Delimiter and an Indent below 1
// keep the toon-go defaults, comma and 2.
type Options struct {
	Delimiter toon.Delimiter
	Indent    int
}

var (
	errEmpty    = errors.New("Entrada vazia.")
	errJSON     = errors.New("JSON inválido.")
	errTrailing = errors.New("Há dados depois do valor JSON.")
)

// maxSafeInteger is JavaScript's Number.MAX_SAFE_INTEGER. A wider integer is
// not exact in float64, so Convert hands it to toon-go as *big.Int and the
// library quotes the decimal.
var maxSafeInteger = big.NewInt(9007199254740991)

// Convert parses one JSON value and returns its TOON encoding.
func Convert(src []byte, opts Options) ([]byte, error) {
	if jsonSpaceOnly(src) {
		return nil, errEmpty
	}
	dec := json.NewDecoder(bytes.NewReader(src))
	dec.UseNumber()
	val, err := decodeValue(dec)
	if err != nil {
		return nil, err
	}
	if err := rejectTrailing(dec, src); err != nil {
		return nil, err
	}

	enc := []toon.EncoderOption{toon.WithDelimiter(opts.Delimiter)}
	if opts.Indent > 0 {
		enc = append(enc, toon.WithIndent(opts.Indent))
	}
	out, err := toon.Marshal(val, enc...)
	if err != nil {
		return nil, fmt.Errorf("Não foi possível gerar o TOON. %v", err)
	}
	return out, nil
}

func jsonSpaceOnly(src []byte) bool {
	for _, b := range src {
		switch b {
		case ' ', '\t', '\n', '\r':
		default:
			return false
		}
	}
	return true
}

func decodeValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, errJSON
	}
	switch tok := tok.(type) {
	case json.Delim:
		switch tok {
		case '{':
			return decodeObjectLastValueAtFirstKey(dec)
		case '[':
			return decodeArray(dec)
		default:
			return nil, errJSON
		}
	case json.Number:
		return widenNumber(tok), nil
	case string, bool:
		return tok, nil
	case nil:
		return nil, nil
	default:
		return nil, errJSON
	}
}

func decodeObjectLastValueAtFirstKey(dec *json.Decoder) (toon.Object, error) {
	fields := make([]toon.Field, 0)
	index := make(map[string]int)
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return toon.Object{}, errJSON
		}
		key, ok := keyTok.(string)
		if !ok {
			return toon.Object{}, errJSON
		}
		val, err := decodeValue(dec)
		if err != nil {
			return toon.Object{}, err
		}
		if i, exists := index[key]; exists {
			fields[i].Value = val
			continue
		}
		index[key] = len(fields)
		fields = append(fields, toon.Field{Key: key, Value: val})
	}
	end, err := dec.Token()
	if err != nil || end != json.Delim('}') {
		return toon.Object{}, errJSON
	}
	return toon.Object{Fields: fields}, nil
}

func decodeArray(dec *json.Decoder) ([]any, error) {
	items := make([]any, 0)
	for dec.More() {
		val, err := decodeValue(dec)
		if err != nil {
			return nil, err
		}
		items = append(items, val)
	}
	end, err := dec.Token()
	if err != nil || end != json.Delim(']') {
		return nil, errJSON
	}
	return items, nil
}

func rejectTrailing(dec *json.Decoder, src []byte) error {
	// encoding/json ends a leading-zero number before the next digit, so "01"
	// arrives as 0 plus a second value. That input is invalid JSON.
	off := int(dec.InputOffset())
	if off > 0 && off < len(src) && isDigit(src[off]) && isDigit(src[off-1]) {
		return errJSON
	}
	var extra any
	err := dec.Decode(&extra)
	if err == io.EOF {
		return nil
	}
	if err != nil {
		return errJSON
	}
	return errTrailing
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func widenNumber(n json.Number) any {
	s := n.String()
	if !plainInteger(s) {
		return n
	}
	i, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return n
	}
	if new(big.Int).Abs(i).Cmp(maxSafeInteger) > 0 {
		return i
	}
	return n
}

func plainInteger(s string) bool {
	if s == "" {
		return false
	}
	if s[0] == '-' {
		s = s[1:]
		if s == "" {
			return false
		}
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
