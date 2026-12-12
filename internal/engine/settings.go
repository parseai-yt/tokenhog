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
	matchStart, matchEnd := int64(-1), int64(-1)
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
			// the last copy of a repeated key is the one Claude Code uses
			matchStart = afterKey + int64(bytes.IndexFunc(doc[afterKey:end], func(r rune) bool {
				return r != ':' && r != ' ' && r != '\t' && r != '\n' && r != '\r'
			}))
			matchEnd, previous = end, v
		}
		lastEnd = end
	}
	if _, err := dec.Token(); err != nil {
		return nil, nil, fmt.Errorf("settings file is not valid JSON: %w", err)
	}
	if matchStart >= 0 {
		out = append(append(append([]byte(nil), doc[:matchStart]...), value...), doc[matchEnd:]...)
		if !json.Valid(out) {
			return nil, nil, errors.New("could not edit the settings file safely")
		}
		return out, previous, nil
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

// GetKey returns the value of one top-level key, nil if it is not set. If a
// key appears twice, the last one wins, as in Claude Code's own parser.
func GetKey(doc []byte, key string) (json.RawMessage, error) {
	if len(bytes.TrimSpace(doc)) == 0 {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(doc))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, errors.New("settings file is not a JSON object")
	}
	var found json.RawMessage
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("settings file is not valid JSON: %w", err)
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, fmt.Errorf("settings file is not valid JSON: %w", err)
		}
		if t == key {
			found = v
		}
	}
	return found, nil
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
