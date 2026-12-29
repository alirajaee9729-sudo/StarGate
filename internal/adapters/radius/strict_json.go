package radius

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"unicode/utf8"
)

var errInvalidSourceObject = errors.New("invalid or ambiguous RADIUS JSON object")

// DecodeStrictSourceObject accepts flat objects with exact JSON field names.
// Reject duplicate keys, nulls and case aliases before typed decoding.
func DecodeStrictSourceObject(data []byte, dst interface{}) error {
	if !utf8.Valid(data) {
		return errInvalidSourceObject
	}
	t := reflect.TypeOf(dst)
	if t == nil || t.Kind() != reflect.Ptr || t.Elem().Kind() != reflect.Struct {
		return errInvalidSourceObject
	}
	allowed := make(map[string]bool)
	for i := 0; i < t.Elem().NumField(); i++ {
		name := strings.Split(t.Elem().Field(i).Tag.Get("json"), ",")[0]
		if name != "" && name != "-" {
			allowed[name] = true
		}
	}
	d := json.NewDecoder(bytes.NewReader(data))
	tok, err := d.Token()
	if err != nil || tok != json.Delim('{') {
		return errInvalidSourceObject
	}
	seen := make(map[string]bool)
	for d.More() {
		tok, err = d.Token()
		key, ok := tok.(string)
		if err != nil || !ok || !allowed[key] || seen[key] {
			return errInvalidSourceObject
		}
		seen[key] = true
		var raw json.RawMessage
		if d.Decode(&raw) != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return errInvalidSourceObject
		}
	}
	tok, err = d.Token()
	if err != nil || tok != json.Delim('}') || d.Decode(new(interface{})) != io.EOF {
		return errInvalidSourceObject
	}
	if json.Unmarshal(data, dst) != nil {
		return errInvalidSourceObject
	}
	return nil
}
