package precontract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The wire structs are the schema. Validate exact property names and reject
// aliases, duplicates and null before decoding with encoding/json.
func decode(data []byte, target any) error {
	if len(data) > MaxInputBytes {
		return fmt.Errorf("JSON input exceeds %d bytes", MaxInputBytes)
	}
	if !utf8.Valid(data) {
		return fmt.Errorf("JSON input must be UTF-8")
	}
	if err := checkUnicodeEscapes(data); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := checkJSON(dec, reflect.TypeOf(target).Elem(), 0); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("unexpected trailing JSON data")
	}
	return json.Unmarshal(data, target)
}

func checkJSON(dec *json.Decoder, typ reflect.Type, depth int) error {
	if depth > 16 {
		return fmt.Errorf("JSON nesting exceeds 16 levels")
	}
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	token, err := dec.Token()
	if err != nil {
		return err
	}
	switch typ.Kind() {
	case reflect.Struct:
		if token != json.Delim('{') {
			return fmt.Errorf("expected a JSON object")
		}
		if err := checkObject(dec, typ, depth); err != nil {
			return err
		}
	case reflect.Slice:
		if token != json.Delim('[') {
			return fmt.Errorf("expected a JSON array")
		}
		for dec.More() {
			if err := checkJSON(dec, typ.Elem(), depth+1); err != nil {
				return err
			}
		}
	case reflect.String, reflect.Bool, reflect.Int:
		if token == nil {
			return fmt.Errorf("JSON null is not supported")
		}
		if _, compound := token.(json.Delim); compound {
			return fmt.Errorf("expected a JSON scalar")
		}
		return nil // json.Unmarshal enforces the scalar's concrete type.
	default:
		return fmt.Errorf("unsupported specification wire type %s", typ)
	}
	_, err = dec.Token()
	return err
}

func checkObject(dec *json.Decoder, typ reflect.Type, depth int) error {
	fields := make(map[string]reflect.Type, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		key, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		fields[key] = f.Type
	}
	seen := make(map[string]bool)
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok {
			return fmt.Errorf("expected a JSON property name")
		}
		if seen[key] {
			return fmt.Errorf("duplicate JSON property %q", key)
		}
		seen[key] = true
		typ, ok := fields[key]
		if !ok {
			return fmt.Errorf("unknown JSON property %q", key)
		}
		if err := checkJSON(dec, typ, depth+1); err != nil {
			return fmt.Errorf("property %q: %w", key, err)
		}
	}
	return nil
}

// encoding/json normalizes lone UTF-16 surrogates to U+FFFD. Inspect raw
// string escapes before decoding so a malformed string cannot acquire the
// same canonical identity as a legitimate replacement character.
func checkUnicodeEscapes(data []byte) error {
	inString := false
	for i := 0; i < len(data); i++ {
		switch data[i] {
		case '"':
			inString = !inString
		case '\\':
			if !inString || i+1 >= len(data) {
				continue
			}
			if data[i+1] != 'u' {
				i++ // Ignore escaped quotes and literal backslashes.
				continue
			}
			code, ok := readUnicodeEscape(data[i:])
			if !ok {
				return fmt.Errorf("invalid Unicode escape at byte %d", i+1)
			}
			switch {
			case code >= 0xdc00 && code <= 0xdfff:
				return fmt.Errorf("unpaired low surrogate at byte %d", i+1)
			case code >= 0xd800 && code <= 0xdbff:
				low, ok := readUnicodeEscape(data[i+6:])
				if !ok || low < 0xdc00 || low > 0xdfff {
					return fmt.Errorf("unpaired high surrogate at byte %d", i+1)
				}
				i += 6
			}
			i += 5 // Advance past the last consumed hex digit.
		}
	}
	return nil
}

func readUnicodeEscape(data []byte) (uint64, bool) {
	if len(data) < 6 || data[0] != '\\' || data[1] != 'u' {
		return 0, false
	}
	code, err := strconv.ParseUint(string(data[2:6]), 16, 16)
	return code, err == nil
}
