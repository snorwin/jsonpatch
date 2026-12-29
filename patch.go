package jsonpatch

import (
	"encoding/json"
	"reflect"
	"slices"
)

// JSONPatch format is specified in RFC 6902
type JSONPatch struct {
	Operation string      `json:"op"`
	Path      string      `json:"path"`
	Value     interface{} `json:"value,omitempty"`
}

// JSONPatchList is a list of JSONPatch
type JSONPatchList struct {
	list []JSONPatch
	raw  []byte
}

// Empty returns true if the JSONPatchList is empty
func (l JSONPatchList) Empty() bool {
	return l.Len() == 0
}

// Len returns the length of the JSONPatchList
func (l JSONPatchList) Len() int {
	return len(l.list)
}

// String returns the encoded JSON string of the JSONPatchList
func (l JSONPatchList) String() string {
	return string(l.raw)
}

// Raw returns the raw encoded JSON of the JSONPatchList
func (l JSONPatchList) Raw() []byte {
	return l.raw
}

// List returns a copy of the underlying JSONPatch slice
func (l JSONPatchList) List() []JSONPatch {
	return slices.Clone(l.list)
}

// CreateJSONPatch compares two JSON data structures and creates a JSONPatch according to RFC 6902
func CreateJSONPatch(modified, current interface{}, options ...Option) (JSONPatchList, error) {
	// create a new walker
	w := &walker{
		handler:   &DefaultHandler{},
		predicate: Funcs{},
		prefix:    []string{""},
	}

	// apply options to the walker
	for _, apply := range options {
		apply(w)
	}

	// the value of a partial patch might be omitted in the JSON, hence it is processed like an omitempty struct field
	partial := len(w.prefix) > 1

	if err := w.walk(reflect.ValueOf(modified), reflect.ValueOf(current), w.prefix, partial, false); err != nil {
		return JSONPatchList{}, err
	}

	list := w.patchList
	if len(list) == 0 {
		return JSONPatchList{}, nil
	}
	raw, err := json.Marshal(list)

	return JSONPatchList{list: list, raw: raw}, err
}

// CreateThreeWayJSONPatch compares three JSON data structures and creates a three-way JSONPatch according to RFC 6902
func CreateThreeWayJSONPatch(modified, current, original interface{}, options ...Option) (JSONPatchList, error) {
	var list []JSONPatch

	// create a new walker
	w := &walker{
		handler:   &DefaultHandler{},
		predicate: Funcs{},
		prefix:    []string{""},
	}

	// apply options to the walker
	for _, apply := range options {
		apply(w)
	}

	// the value of a partial patch might be omitted in the JSON, hence it is processed like an omitempty struct field
	partial := len(w.prefix) > 1

	// compare modified with original in order to identify the values which have been deleted
	if err := w.walk(reflect.ValueOf(modified), reflect.ValueOf(original), w.prefix, partial, false); err != nil {
		return JSONPatchList{}, err
	}
	deleted := map[string]struct{}{}
	for _, patch := range w.patchList {
		if patch.Operation == "remove" {
			deleted[patch.Path] = struct{}{}
		}
	}

	// reset walker
	w.patchList = []JSONPatch{}

	// compare modified with current and keep additions and changes, deletions are only kept if the value has been
	// deleted from the original as well.
	if err := w.walk(reflect.ValueOf(modified), reflect.ValueOf(current), w.prefix, partial, false); err != nil {
		return JSONPatchList{}, err
	}
	for _, patch := range w.patchList {
		if _, ok := deleted[patch.Path]; ok || patch.Operation != "remove" {
			list = append(list, patch)
		}
	}

	if len(list) == 0 {
		return JSONPatchList{}, nil
	}
	raw, err := json.Marshal(list)

	return JSONPatchList{list: list, raw: raw}, err
}
