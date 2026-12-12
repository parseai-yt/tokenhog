package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// SetKey sets one top-level key of a JSON object document to value and keeps
// every other byte as it was, so a hand-edited settings.json keeps its order,
// spacing and other settings. previous is the old value, nil if there was none.
func SetKey(doc []byte, key string, value []byte) (out []byte, previous json.RawMessage, err error) {
	if len(bytes.TrimSpace(doc)) == 0 {
		doc = []byte("{}")
	}
	if !json.Valid(value) {
		return nil, nil, errors.New("new value is not valid JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(doc))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, nil, errors.New("settings file is not a JSON object")
	}
	lastEnd := int64(-1)
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, nil, fmt.Errorf("settings file is not valid JSON: %w", err)
		}
		afterKey := dec.InputOffset()
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, nil, fmt.Errorf("settings file is not valid JSON: %w", err)
		}
		end := dec.InputOffset()
		if t == key {
			start := afterKey + int64(bytes.IndexFunc(doc[afterKey:end], func(r rune) bool {
				return r != ':' && r != ' ' && r != '\t' && r != '\n' && r != '\r'
			}))
			out = append(append(append([]byte(nil), doc[:start]...), value...), doc[end:]...)
			if !json.Valid(out) {
				return nil, nil, errors.New("could not edit the settings file safely")
			}
			return out, v, nil
		}
		lastEnd = end
	}
	if _, err := dec.Token(); err != nil {
		return nil, nil, fmt.Errorf("settings file is not valid JSON: %w", err)
	}
	k, _ := json.Marshal(key)
	if lastEnd < 0 {
		close := bytes.LastIndexByte(doc, '}')
		out = append(append([]byte(nil), doc[:bytes.IndexByte(doc, '{')+1]...), []byte("\n  "+string(k)+": "+string(value)+"\n")...)
		out = append(out, doc[close:]...)
	} else {
		out = append(append([]byte(nil), doc[:lastEnd]...), []byte(",\n  "+string(k)+": "+string(value))...)
		out = append(out, doc[lastEnd:]...)
	}
	if !json.Valid(out) {
		return nil, nil, errors.New("could not edit the settings file safely")
	}
	return out, nil, nil
}

// DeleteKey removes one top-level key, keeping every other byte as it was.
func DeleteKey(doc []byte, key string) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(doc))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, errors.New("settings file is not a JSON object")
	}
	first := true
	for dec.More() {
		memberStart := dec.InputOffset()
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		end := dec.InputOffset()
		if t == key {
			var out []byte
			if first {
				rest := doc[end:]
				trimmed := bytes.TrimLeft(rest, " \t\r\n")
				if len(trimmed) > 0 && trimmed[0] == ',' {
					rest = trimmed[1:]
				}
				out = append(append([]byte(nil), doc[:memberStart]...), rest...)
			} else {
				out = append(append([]byte(nil), doc[:memberStart]...), doc[end:]...)
			}
			if !json.Valid(out) {
				return nil, errors.New("could not edit the settings file safely")
			}
			return out, nil
		}
		first = false
	}
	return doc, nil
}
