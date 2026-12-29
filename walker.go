package jsonpatch

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	jsonTag = "json"
)

type walker struct {
	predicate             Predicate
	handler               Handler
	prefix                []string
	patchList             []JSONPatch
	ignoredSlices         []IgnorePattern
	replaceOnKindMismatch bool
}

// walk recursively processes the modified and current JSON data structures simultaneously and in every step it compares
// the value of them with each other. omitempty and omitzero specify whether the value is a struct field with the
// corresponding JSON tag option.
func (w *walker) walk(modified, current reflect.Value, pointer JSONPointer, omitempty, omitzero bool) error {
	if modified.Kind() != current.Kind() {
		if w.replaceOnKindMismatch {
			w.replace(pointer, valueOrNil(modified), valueOrNil(current))
			return nil
		}
		return fmt.Errorf("kind does not match at: %s modified: %s current: %s", pointer, modified.Kind(), current.Kind())
	}
	switch modified.Kind() {
	case reflect.Struct:
		return w.processStruct(modified, current, pointer, omitzero)
	case reflect.Pointer:
		return w.processPtr(modified, current, pointer, omitempty || omitzero)
	case reflect.Slice:
		return w.processSlice(modified, current, pointer, omitempty, omitzero)
	case reflect.Map:
		return w.processMap(modified, current, pointer, omitempty, omitzero)
	case reflect.Interface:
		return w.processInterface(modified, current, pointer, omitempty || omitzero)
	case reflect.String:
		processValue(w, modified.String(), current.String(), pointer, omitempty || omitzero)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		processValue(w, modified.Int(), current.Int(), pointer, omitempty || omitzero)
	case reflect.Uint, reflect.Uintptr, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		processValue(w, modified.Uint(), current.Uint(), pointer, omitempty || omitzero)
	case reflect.Float32:
		processValue(w, float32(modified.Float()), float32(current.Float()), pointer, omitempty || omitzero)
	case reflect.Float64:
		processValue(w, modified.Float(), current.Float(), pointer, omitempty || omitzero)
	case reflect.Bool:
		processValue(w, modified.Bool(), current.Bool(), pointer, omitempty || omitzero)
	case reflect.Invalid:
		// undefined interfaces are ignored for now
		return nil
	default:
		return fmt.Errorf("unsupported kind: %s at: %s", modified.Kind(), pointer)
	}

	return nil
}

// A JSON null unwrapped from an interface has no valid reflect.Value.
func valueOrNil(v reflect.Value) interface{} {
	if !v.IsValid() {
		return nil
	}
	return v.Interface()
}

// processInterface processes reflect.Interface values
func (w *walker) processInterface(modified reflect.Value, current reflect.Value, pointer JSONPointer, omit bool) error {
	if modified.IsNil() && current.IsNil() {
		return nil
	}

	if omit {
		if current.IsNil() {
			w.add(pointer, modified.Interface())
			return nil
		}
		if modified.IsNil() {
			w.remove(pointer, current.Interface())
			return nil
		}
	}

	// extract the value form the interface and try to process it further
	return w.walk(reflect.ValueOf(modified.Interface()), reflect.ValueOf(current.Interface()), pointer, false, false)
}

// processValue processes values of built-in types
func processValue[T comparable](w *walker, modified, current T, pointer JSONPointer, omit bool) {
	if modified == current {
		return
	}

	if omit {
		var zero T
		if current == zero {
			w.add(pointer, modified)
			return
		}
		if modified == zero {
			w.remove(pointer, current)
			return
		}
	}

	w.replace(pointer, modified, current)
}

// processMap processes reflect.Map values
func (w *walker) processMap(modified reflect.Value, current reflect.Value, pointer JSONPointer, omitempty, omitzero bool) error {
	if w.skip(modified, current, pointer) {
		return nil
	}

	if modified.IsNil() && current.IsNil() {
		return nil
	}

	if omitempty {
		if modified.Len() == 0 && current.Len() == 0 {
			return nil
		}
		if current.Len() == 0 {
			w.add(pointer, modified.Interface())
			return nil
		}
		if modified.Len() == 0 {
			w.remove(pointer, current.Interface())
			return nil
		}
	}

	if omitzero {
		if current.IsNil() {
			w.add(pointer, modified.Interface())
			return nil
		}
		if modified.IsNil() {
			w.remove(pointer, current.Interface())
			return nil
		}
	}

	if modified.IsNil() != current.IsNil() || (modified.Len() > 0 && current.Len() == 0) {
		// a nil map is encoded as null, hence the map is replaced as a whole
		w.replace(pointer, modified.Interface(), current.Interface())
		return nil
	}

	// NOTE: currently only map[string]interface{} are supported
	it := modified.MapRange()
	for it.Next() {
		key := it.Key()
		if key.Kind() != reflect.String {
			return fmt.Errorf("only strings are supported as map keys but was: %s at: %s", key.Kind(), pointer)
		}

		val1 := it.Value()
		val2 := current.MapIndex(key)
		if val2.Kind() == reflect.Invalid {
			w.add(pointer.Add(key.String()), val1.Interface())
		} else {
			if err := w.walk(val1, val2, pointer.Add(key.String()), false, false); err != nil {
				return err
			}
		}
	}
	it = current.MapRange()
	for it.Next() {
		key := it.Key()
		if key.Kind() != reflect.String {
			return fmt.Errorf("only strings are supported as map keys but was: %s at: %s", key.Kind(), pointer)
		}

		if !modified.MapIndex(key).IsValid() {
			w.remove(pointer.Add(key.String()), it.Value().Interface())
		}
	}

	return nil
}

// processSlice processes reflect.Slice values
func (w *walker) processSlice(modified reflect.Value, current reflect.Value, pointer JSONPointer, omitempty, omitzero bool) error {
	if w.skip(modified, current, pointer) {
		return nil
	}

	if modified.IsNil() && current.IsNil() {
		return nil
	}

	if omitempty {
		if modified.Len() == 0 && current.Len() == 0 {
			return nil
		}
		if current.Len() == 0 {
			w.add(pointer, modified.Interface())
			return nil
		}
		if modified.Len() == 0 {
			w.remove(pointer, current.Interface())
			return nil
		}
	}

	if omitzero {
		if current.IsNil() {
			w.add(pointer, modified.Interface())
			return nil
		}
		if modified.IsNil() {
			w.remove(pointer, current.Interface())
			return nil
		}
	}

	if modified.IsNil() != current.IsNil() || (modified.Len() > 0 && current.Len() == 0) {
		// a nil slice is encoded as null, hence the slice is replaced as a whole
		w.replace(pointer, modified.Interface(), current.Interface())
		return nil
	}

	var ignoreSliceOrder bool
	var patchSliceJSONField string

	// look for a slice tag which pattern matches the pointer
	for _, ignore := range w.ignoredSlices {
		if pointer.Match(ignore.Pattern) {
			ignoreSliceOrder = true
			patchSliceJSONField = ignore.JSONField
			break
		}
	}

	if ignoreSliceOrder {
		fieldName := jsonFieldNameToFieldName(modified.Type().Elem(), patchSliceJSONField)

		// maps the modified slice elements with the patchSliceKey to their index
		idxMap1 := map[string]int{}
		for j := 0; j < modified.Len(); j++ {
			fieldValue := extractIgnoreSliceOrderMatchValue(modified.Index(j), fieldName)
			if _, ok := idxMap1[fieldValue]; ok {
				return fmt.Errorf("ignore slice order failed at %s due to unique match field constraint, duplicated value: %s", pointer, fieldValue)
			}
			idxMap1[fieldValue] = j
		}

		// maps the current slice elements with the patchSliceKey to their index
		idxMap2 := map[string]int{}
		for j := 0; j < current.Len(); j++ {
			fieldValue := extractIgnoreSliceOrderMatchValue(current.Index(j), fieldName)
			if _, ok := idxMap2[fieldValue]; ok {
				return fmt.Errorf("ignore slice order failed at %s due to unique match field constraint, duplicated value: %s", pointer, fieldValue)
			}
			idxMap2[fieldValue] = j
		}

		// IMPORTANT: the order of the patches matters, because and add or delete will change the index of your
		// elements. Therefore, elements are only added at the end of the slice and all elements are updated
		// before any element is deleted.

		// iterate through the list of modified slice elements in order to identify updated or added elements
		idxMax := current.Len()
		for k, idx1 := range idxMap1 {
			idx2, ok := idxMap2[k]
			if ok {
				if err := w.walk(modified.Index(idx1), current.Index(idx2), pointer.Add(strconv.Itoa(idx2)), false, false); err != nil {
					return err
				}
			} else {
				if ok := w.add(pointer.Add(strconv.Itoa(idxMax)), modified.Index(idx1).Interface()); ok {
					idxMax++
				}
			}
		}

		// IMPORTANT: deleting must be done in reverse order

		// iterate through the list of current slice elements in order to identify deleted elements
		var deleted []int
		for k, idx2 := range idxMap2 {
			if _, ok := idxMap1[k]; !ok {
				deleted = append(deleted, idx2)
			}
		}
		sort.Ints(deleted)
		for j := len(deleted) - 1; j >= 0; j-- {
			idx2 := deleted[j]
			w.remove(pointer.Add(strconv.Itoa(idx2)), current.Index(idx2).Interface())
		}
	} else {
		// iterate through both slices and update their elements until on of them is completely processed
		for j := 0; j < modified.Len() && j < current.Len(); j++ {
			if err := w.walk(modified.Index(j), current.Index(j), pointer.Add(strconv.Itoa(j)), false, false); err != nil {
				return err
			}
		}
		if modified.Len() > current.Len() {
			// add the remaining elements of the modified slice
			idx := current.Len()
			for j := current.Len(); j < modified.Len(); j++ {
				if ok := w.add(pointer.Add(strconv.Itoa(idx)), modified.Index(j).Interface()); ok {
					idx++
				}
			}
		} else if modified.Len() < current.Len() {
			// delete the remaining elements of the current slice
			// IMPORTANT: deleting must be done in reverse order
			for j := current.Len() - 1; j >= modified.Len(); j-- {
				w.remove(pointer.Add(strconv.Itoa(j)), current.Index(j).Interface())
			}
		}
	}

	return nil
}

// processPtr processes reflect.Ptr values
func (w *walker) processPtr(modified reflect.Value, current reflect.Value, pointer JSONPointer, omit bool) error {
	if modified.IsNil() && current.IsNil() {
		return nil
	}

	if omit {
		if current.IsNil() {
			w.add(pointer, modified.Elem().Interface())
			return nil
		}
		if modified.IsNil() {
			w.remove(pointer, current.Elem().Interface())
			return nil
		}
	} else {
		if current.IsNil() {
			w.replace(pointer, modified.Elem().Interface(), current.Interface())
			return nil
		}
		if modified.IsNil() {
			w.replace(pointer, modified.Interface(), current.Elem().Interface())
			return nil
		}
	}

	// the values of the pointers will be processed in a next step
	return w.walk(modified.Elem(), current.Elem(), pointer, false, false)
}

// processStruct processes reflect.Struct values
func (w *walker) processStruct(modified, current reflect.Value, pointer JSONPointer, omitzero bool) error {
	if w.skip(modified, current, pointer) {
		return nil
	}

	if omitzero {
		modifiedZero, currentZero := modified.IsZero(), current.IsZero()
		if zero, ok := modified.Interface().(interface{ IsZero() bool }); ok {
			modifiedZero = zero.IsZero()
		}
		if zero, ok := current.Interface().(interface{ IsZero() bool }); ok {
			currentZero = zero.IsZero()
		}

		if modifiedZero && currentZero {
			return nil
		}
		if currentZero {
			w.add(pointer, modified.Interface())
			return nil
		}
		if modifiedZero {
			w.remove(pointer, current.Interface())
			return nil
		}
	}

	if modified.Type().PkgPath() == "time" && modified.Type().Name() == "Time" {
		m, err := toTimeStrValue(modified)
		if err != nil {
			return err
		}

		c, err := toTimeStrValue(current)
		if err != nil {
			return err
		}
		processValue(w, m.String(), c.String(), pointer, false)

		return nil
	}

	// process all struct fields, the order of the fields of the  modified and current JSON object is identical because their types match
	for j := 0; j < modified.NumField(); j++ {
		tag, options, hasOptions := strings.Cut(modified.Type().Field(j).Tag.Get(jsonTag), ",")
		if tag == "" || tag == "_" || !modified.Field(j).CanInterface() {
			// struct fields without a JSON tag set or unexported fields are ignored
			continue
		}
		if tag == "-" && !hasOptions {
			// struct fields with the JSON tag "-" are ignored
			continue
		}
		// process the child's value of the modified and current JSON in a next step
		omitempty := hasOption(options, "omitempty")
		omitzero := hasOption(options, "omitzero")
		if err := w.walk(modified.Field(j), current.Field(j), pointer.Add(tag), omitempty, omitzero); err != nil {
			return err
		}
	}

	return nil
}

func hasOption(options, option string) bool {
	for options != "" {
		var name string
		name, options, _ = strings.Cut(options, ",")
		if name == option {
			return true
		}
	}
	return false
}

func toTimeStrValue(v reflect.Value) (reflect.Value, error) {
	t, err := v.Interface().(time.Time).MarshalText()
	if err != nil {
		return reflect.Value{}, err
	}
	return reflect.ValueOf(string(t)), nil
}

// extractIgnoreSliceOrderMatchValue extracts the value which is used to match the modified and current values to ignore the slice order
func extractIgnoreSliceOrderMatchValue(value reflect.Value, fieldName string) string {
	switch value.Kind() {
	case reflect.Struct:
		return extractIgnoreSliceOrderMatchValue(value.FieldByName(fieldName), "")
	case reflect.Pointer:
		if !value.IsNil() {
			return extractIgnoreSliceOrderMatchValue(value.Elem(), fieldName)
		}
		return ""
	case reflect.String:
		return value.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(value.Int(), 10)
	case reflect.Uint, reflect.Uintptr, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(value.Uint(), 10)
	case reflect.Float32:
		return strconv.FormatFloat(value.Float(), 'f', -1, 32)
	case reflect.Float64:
		return strconv.FormatFloat(value.Float(), 'f', -1, 64)
	case reflect.Bool:
		return strconv.FormatBool(value.Bool())
	}
	return ""
}

// jsonFieldNameToFieldName retrieves the actual Go field name for the JSON field name
func jsonFieldNameToFieldName(t reflect.Type, jsonFieldName string) string {
	switch t.Kind() {
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			if strings.Split(t.Field(i).Tag.Get(jsonTag), ",")[0] == jsonFieldName {
				return t.Field(i).Name
			}
		}
	case reflect.Pointer:
		return jsonFieldNameToFieldName(t.Elem(), jsonFieldName)
	}

	return ""
}

// skip returns true if the Replace Predicate does not allow to update the value, which stops the recursive processing
func (w *walker) skip(modified, current reflect.Value, pointer JSONPointer) bool {
	if funcs, ok := w.predicate.(Funcs); ok && funcs.ReplaceFunc == nil {
		return false
	}

	return !w.predicate.Replace(pointer, modified.Interface(), current.Interface())
}

// add adds an add JSON patch by checking the Predicate first and using the Handler to generate it
func (w *walker) add(pointer JSONPointer, modified interface{}) bool {
	if w.predicate != nil && !w.predicate.Add(pointer, modified) {
		return false
	}
	w.patchList = append(w.patchList, w.handler.Add(pointer, modified)...)

	return true
}

// replace adds a replace JSON patch by checking the Predicate first and using the Handler to generate it
func (w *walker) replace(pointer JSONPointer, modified, current interface{}) bool {
	if w.predicate != nil && !w.predicate.Replace(pointer, modified, current) {
		return false
	}
	w.patchList = append(w.patchList, w.handler.Replace(pointer, modified, current)...)

	return true
}

// remove adds a remove JSON patch by checking the Predicate first and using the Handler to generate it
func (w *walker) remove(pointer JSONPointer, current interface{}) bool {
	if w.predicate != nil && !w.predicate.Remove(pointer, current) {
		return false
	}
	w.patchList = append(w.patchList, w.handler.Remove(pointer, current)...)

	return true
}
