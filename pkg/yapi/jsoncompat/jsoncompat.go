package jsoncompat

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"regexp"

	"github.com/tidwall/gjson"
)

// Parse decodes JSON using json.Number so Mongo/YApi ids do not silently lose
// precision while flowing through generic mock data.
func Parse(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()

	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, errors.New("jsoncompat: multiple JSON values")
	}
	return v, nil
}

func ParseString(s string) (any, error) {
	return Parse([]byte(s))
}

func ParseObject(data []byte) (map[string]any, error) {
	v, err := Parse(data)
	if err != nil {
		return nil, err
	}
	obj, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("jsoncompat: root is not an object")
	}
	return obj, nil
}

func Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}

func Get(data []byte, path string) gjson.Result {
	return gjson.GetBytes(data, path)
}

func ParseLoose(data []byte) (any, error) {
	return Parse(stripJSON5Noise(data))
}

var (
	lineCommentRE  = regexp.MustCompile(`(?m)//.*$`)
	blockCommentRE = regexp.MustCompile(`(?s)/\*.*?\*/`)
	trailingComma  = regexp.MustCompile(`,(\s*[}\]])`)
)

func stripJSON5Noise(data []byte) []byte {
	data = blockCommentRE.ReplaceAll(data, nil)
	data = lineCommentRE.ReplaceAll(data, nil)
	data = trailingComma.ReplaceAll(data, []byte("$1"))
	return data
}
