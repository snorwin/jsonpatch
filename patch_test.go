package jsonpatch_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gmeasure"

	jsonpatch2 "github.com/evanphx/json-patch/v5"
	"github.com/go-faker/faker/v4"

	"github.com/snorwin/jsonpatch/v2"
)

type A struct {
	B *B `json:"ptr,omitempty"`
	C C  `json:"struct"`
}

type B struct {
	Str     string    `json:"str,omitempty"`
	Bool    bool      `json:"bool"`
	Int     int       `json:"int"`
	Int8    int8      `json:"int8"`
	Int16   int16     `json:"int16"`
	Int32   int32     `json:"int32"`
	Int64   int64     `json:"int64"`
	Uint    uint      `json:"uint"`
	Uint8   uint8     `json:"uint8"`
	Uint16  uint16    `json:"uint16"`
	Uint32  uint32    `json:"uint32"`
	Uint64  uint64    `json:"uint64"`
	UintPtr uintptr   `json:"ptr" faker:"-"`
	Float32 float32   `json:"float32"`
	Float64 float64   `json:"float64"`
	Time    time.Time `json:"time"`
}

type C struct {
	Str       string            `json:"str,omitempty"`
	StrMap    map[string]string `json:"strmap"`
	IntMap    map[string]int    `json:"intmap"`
	BoolMap   map[string]bool   `json:"boolmap"`
	StructMap map[string]B      `json:"structmap"`
	PtrMap    map[string]*B     `json:"ptrmap"`
}

type D struct {
	PtrSlice           []*B      `json:"ptr"`
	StructSlice        []C       `json:"structs"`
	StringSlice        []string  `json:"strs"`
	IntSlice           []int     `json:"ints"`
	FloatSlice         []float64 `json:"floats"`
	StructSliceWithKey []C       `json:"structsWithKey"`
	PtrSliceWithKey    []*B      `json:"ptrWithKey"`
}

type E struct {
	unexported int
	Exported   int `json:"exported"`
}

type F struct {
	Str  string `json:"a~bc//2a"`
	Int  int    `json:"a/b"`
	Bool bool   `json:"x~~e"`
}

type G struct {
	A *A `json:"a"`
	B *B `json:"b,omitempty"`
	C C  `json:"c"`
	D D  `json:"d"`
	E E  `json:"e"`
	F F  `json:"f"`
}

type H struct {
	Ignored    string `json:"_"`
	NotIgnored string `json:"notIgnored"`
}

type I struct {
	I interface{} `json:"i"`
}

type K struct {
	Ignored    string `json:"-"`
	Dash       string `json:"-,"` //nolint:staticcheck // the tag "-," is used on purpose for a field with the name "-"
	NotIgnored string `json:"notIgnored"`
}

type J struct {
	Str       string            `json:"str,omitempty"`
	Bool      bool              `json:"bool,omitempty"`
	Int       int               `json:"int,omitempty"`
	Uint      uint              `json:"uint,omitempty"`
	Float     float64           `json:"float,omitempty"`
	Ptr       *string           `json:"ptr,omitempty"`
	Slice     []string          `json:"slice,omitempty"`
	Map       map[string]string `json:"map,omitempty"`
	Interface interface{}       `json:"interface,omitempty"`
	Time      time.Time         `json:"time,omitzero"`
	ZeroSlice []string          `json:"zeroSlice,omitzero"`
}

var _ = Describe("JSONPatch", func() {
	Context("CreateJsonPatch_pointer_values", func() {
		It("pointer", func() {
			// add
			testPatch(A{B: &B{Str: "test"}}, A{})
			// remove
			testPatch(A{}, A{B: &B{Str: "test"}})
			// replace
			testPatch(A{B: &B{Str: "test1"}}, A{B: &B{Str: "test2"}})
			testPatch(&B{Str: "test1"}, &B{Str: "test2"})
			// no change
			testPatch(A{B: &B{Str: "test2"}}, A{B: &B{Str: "test2"}})
			testPatch(A{}, A{})
		})
	})
	Context("CreateJsonPatch_struct", func() {
		It("pointer", func() {
			// add
			testPatch(A{C: C{}}, A{})
			// remove
			testPatch(A{}, A{C: C{}})
			// replace
			testPatch(A{C: C{Str: "test1"}}, A{C: C{Str: "test2"}})
			// no change
			testPatch(A{C: C{Str: "test2"}}, A{C: C{Str: "test2"}})
		})
	})
	Context("CreateJsonPatch_data_type_values", func() {
		It("string", func() {
			// add
			testPatch(B{Str: "test"}, B{})
			// remove
			testPatch(B{}, B{Str: "test"})
			// replace
			testPatch(B{Str: "test1"}, B{Str: "test2"})
			// no change
			testPatch(B{Str: "test1"}, B{Str: "test1"})
		})
		It("bool", func() {
			// add
			testPatch(B{Bool: true}, B{})
			// remove
			testPatch(B{}, B{Bool: false})
			// replace
			testPatch(B{Bool: false}, B{Bool: true})
			// no change
			testPatch(B{Bool: false}, B{Bool: false})
		})
		It("int", func() {
			// add
			testPatch(B{Int: -1, Int8: 2, Int16: 5, Int32: -1, Int64: 12}, B{})
			// remove
			testPatch(B{}, B{Int: 1, Int8: 2, Int16: 5, Int32: 1, Int64: 12})
			// replace
			testPatch(B{Int: -1, Int8: 2, Int16: 5, Int32: 1, Int64: 12}, B{Int: 1, Int8: 1, Int16: 1, Int32: 1, Int64: 1})
			// mixed
			testPatch(B{Int: -1, Int16: 5, Int32: 1, Int64: 3}, B{Int: -1, Int8: 1, Int32: 1, Int64: 1})
			testPatch(B{Int32: 22, Int64: 22}, B{Int: 1, Int8: 1, Int32: 1, Int64: 1})
			// no change
			testPatch(B{Int: -1, Int8: 1, Int16: 1, Int32: 1, Int64: 1}, B{Int: -1, Int8: 1, Int16: 1, Int32: 1, Int64: 1})
		})
		It("uint", func() {
			// add
			testPatch(B{Uint: 1, Uint8: 2, Uint16: 5, Uint32: 1, Uint64: 12, UintPtr: 3}, B{})
			// remove
			testPatch(B{}, B{Uint: 1, Uint8: 2, Uint16: 5, Uint32: 1, Uint64: 12, UintPtr: 3})
			// replace
			testPatch(B{Uint: 1, Uint8: 2, Uint16: 5, Uint32: 1, Uint64: 12}, B{Uint: 1, Uint8: 1, Uint16: 1, Uint32: 1, Uint64: 1})
			// mixed
			testPatch(B{Uint: 1, Uint16: 5, Uint32: 1, Uint64: 3}, B{Uint: 1, Uint8: 1, Uint32: 1, Uint64: 1})
			testPatch(B{Uint32: 22, Uint64: 22}, B{Uint: 1, Uint8: 1, Uint32: 1, Uint64: 1})
			// no change
			testPatch(B{Uint: 1, Uint8: 1, Uint16: 1, Uint32: 1, Uint64: 1}, B{Uint: 1, Uint8: 1, Uint16: 1, Uint32: 1, Uint64: 1})
		})
		It("float", func() {
			// add
			testPatch(B{Float32: 1.1, Float64: 2.2}, B{})
			// remove
			testPatch(B{}, B{Float32: 1.1, Float64: 2.2})
			// replace
			testPatch(B{Float32: 1.1, Float64: 2.2}, B{Float32: 1.12, Float64: 2.22})
			// mixed
			testPatch(B{Float32: 1.1}, B{Float64: 2.2})
			testPatch(B{Float32: 1.0, Float64: 2.0}, B{Float64: 2.2})
			// no change
			testPatch(B{Float32: 1.1, Float64: 2.2}, B{Float32: 1.1, Float64: 2.2})
		})
		It("time", func() {
			now := time.Now()
			// add
			testPatch(B{Time: now}, B{})
			// remove
			testPatch(B{}, B{Time: now})
			// replace
			testPatch(B{Time: now}, B{Time: now.Add(1 * time.Hour)})
			// no change
			testPatch(B{Time: now}, B{Time: now})
		})
	})
	Context("CreateJsonPatch_map", func() {
		It("string map", func() {
			// add
			testPatch(C{StrMap: map[string]string{"key1": "value1"}}, C{})
			// remove
			testPatch(C{StrMap: map[string]string{}}, C{StrMap: map[string]string{"key1": "value1"}})
			// replace
			testPatch(C{StrMap: map[string]string{"key1": "value1", "key2": "value2", "key3": "value3"}}, C{StrMap: map[string]string{}})
			testPatch(C{StrMap: map[string]string{"key1": "value1", "key2": "value2", "key3": "value3"}}, C{StrMap: map[string]string{"key1": "value1"}})
			testPatch(C{StrMap: map[string]string{"key1": "value1"}}, C{StrMap: map[string]string{"key1": "value2"}})
			// no change
			testPatch(C{StrMap: map[string]string{"key1": "value1", "key2": "value2"}}, C{StrMap: map[string]string{"key1": "value1", "key2": "value2"}})
		})
		It("struct map", func() {
			// add
			testPatch(C{StructMap: map[string]B{"key1": {Str: "value1"}}}, C{})
			testPatch(C{StructMap: map[string]B{"key1": {Str: "value1"}, "key2": {Str: "value2"}}}, C{StructMap: map[string]B{"key1": {Str: "value1"}}})
			// remove
			testPatch(C{StructMap: map[string]B{"key1": {Str: "value1"}}}, C{StructMap: map[string]B{"key1": {Str: "value1"}, "key2": {Str: "value2"}}})
			// replace
			testPatch(C{StructMap: map[string]B{"key1": {Str: "value1", Bool: true}}}, C{StructMap: map[string]B{"key1": {Str: "old"}}})
			// no change
			testPatch(C{StructMap: map[string]B{"key1": {Str: "value1", Bool: true}, "key2": {Str: "value2"}}}, C{StructMap: map[string]B{"key1": {Str: "value1", Bool: true}, "key2": {Str: "value2"}}})
		})
		It("empty and nil values", func() {
			// empty string
			testPatch(C{StrMap: map[string]string{"key1": ""}}, C{StrMap: map[string]string{"key1": "value1"}})
			testPatch(C{StrMap: map[string]string{"key1": "value1"}}, C{StrMap: map[string]string{"key1": ""}})
			testPatch(map[string]*string{"key1": new("")}, map[string]*string{"key1": new("value1")})
			// nil pointer
			testPatch(C{PtrMap: map[string]*B{"key1": nil}}, C{PtrMap: map[string]*B{"key1": {Str: "value1"}}})
			testPatch(C{PtrMap: map[string]*B{"key1": {Str: "value1"}}}, C{PtrMap: map[string]*B{"key1": nil}})
			// empty slice and map
			testPatch(map[string][]int{"key1": {1, 2}}, map[string][]int{"key1": {}})
			testPatch(map[string]map[string]int{"key1": {"key2": 1}}, map[string]map[string]int{"key1": {}})
			// no change
			testPatch(C{StrMap: map[string]string{"key1": ""}}, C{StrMap: map[string]string{"key1": ""}})
			testPatch(C{PtrMap: map[string]*B{"key1": nil}}, C{PtrMap: map[string]*B{"key1": nil}})
		})
	})
	Context("CreateJsonPatch_slice", func() {
		It("empty and nil elements", func() {
			// empty string
			testPatch(D{StringSlice: []string{"str1", ""}}, D{StringSlice: []string{"str1", "str2"}})
			testPatch(D{StringSlice: []string{"str1", "str2"}}, D{StringSlice: []string{"str1", ""}})
			testPatch(D{StringSlice: []string{"str1", "str2"}}, D{StringSlice: []string{"", "str2"}})
			testPatch([]string{"", "str2", "str3"}, []string{"str1", "str2", "str3"})
			testPatch([]*string{new("str1"), new("")}, []*string{new("str1"), new("str2")})
			testPatch([]interface{}{"", "str2"}, []interface{}{"str1", ""})
			// nil pointer
			testPatch(D{PtrSlice: []*B{{Str: "str1"}, nil}}, D{PtrSlice: []*B{{Str: "str1"}, {Str: "str2"}}})
			testPatch(D{PtrSlice: []*B{{Str: "str1"}, {Str: "str2"}}}, D{PtrSlice: []*B{nil, {Str: "str2"}}})
			// empty slice and map
			testPatch([][]int{{1}, {2}, {3}}, [][]int{{1}, {}, {3}})
			testPatch([]map[string]int{{"key1": 1}, {"key2": 2}}, []map[string]int{{}, {"key2": 2}})
			testPatch([]map[string]int{{"key1": 1}, {"key2": 2}}, []map[string]int{nil, {"key2": 2}})
			// struct fields of elements are still added and removed
			testPatch(D{PtrSlice: []*B{{Str: "str1"}, {}}}, D{PtrSlice: []*B{{}, {Str: "str2"}}})
			// ignore order
			testPatchWithExpected([]*string{new("str2"), new("")}, []*string{new("str1"), new("str2")}, []*string{new("str2"), new("")}, jsonpatch.IgnoreSliceOrder())
			// no change
			testPatch(D{StringSlice: []string{"", "str2"}}, D{StringSlice: []string{"", "str2"}})
			testPatch(D{PtrSlice: []*B{nil, {Str: "str2"}}}, D{PtrSlice: []*B{nil, {Str: "str2"}}})
		})
		It("empty and nil elements are replaced", func() {
			list, err := jsonpatch.CreateJSONPatch([]string{"str1", ""}, []string{"", "str2"})
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.String()).Should(Equal(`[{"op":"replace","path":"/0","value":"str1"},{"op":"replace","path":"/1","value":""}]`))

			list, err = jsonpatch.CreateJSONPatch([]*B{nil}, []*B{{Str: "str1"}})
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.String()).Should(Equal(`[{"op":"replace","path":"/0","value":null}]`))

			list, err = jsonpatch.CreateJSONPatch([][]int{{1}}, [][]int{{}})
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.String()).Should(Equal(`[{"op":"replace","path":"/0","value":[1]}]`))
		})
		It("int slice", func() {
			// add
			testPatch(D{IntSlice: []int{1, 2, 3}}, D{})
			testPatch(D{IntSlice: []int{1, 2, 3}}, D{IntSlice: []int{}})
			testPatch(D{IntSlice: []int{1, 2, 3}}, D{IntSlice: []int{1, 2}})
			testPatch(D{IntSlice: []int{1, 2, 3}}, D{IntSlice: []int{1, 3}})
			testPatch(D{IntSlice: []int{1, 2, 3}}, D{IntSlice: []int{2, 3}})
			// remove
			testPatch(D{IntSlice: []int{1, 2, 3}}, D{IntSlice: []int{1, 2, 3, 4}})
			testPatch(D{IntSlice: []int{1, 2}}, D{IntSlice: []int{1, 2, 3, 4}})
			testPatch(D{IntSlice: []int{1}}, D{IntSlice: []int{1, 2, 3, 4}})
			testPatch(D{IntSlice: []int{}}, D{IntSlice: []int{1, 2, 3, 4}})
			// replace
			testPatch(D{IntSlice: []int{3, 2, 1}}, D{IntSlice: []int{1, 2, 3}})
			// mixed
			testPatch(D{IntSlice: []int{2}}, D{IntSlice: []int{1, 2, 3, 4}})
			testPatch(D{IntSlice: []int{4, 3, 2}}, D{IntSlice: []int{1, 2, 3, 4}})
			// no change
			testPatch(D{IntSlice: []int{1, 2, 3}}, D{IntSlice: []int{1, 2, 3}})
		})
		It("int slice ignore order", func() {
			// add
			testPatchWithExpected([]int{1, 2, 3}, []int{1, 3}, []int{1, 3, 2}, jsonpatch.IgnoreSliceOrder())
			testPatchWithExpected([]int{1, 2, 3}, []int{1, 2}, []int{1, 2, 3}, jsonpatch.IgnoreSliceOrder())
			// no change
			testPatchWithExpected([]int{3, 2, 1}, []int{1, 2, 3}, []int{1, 2, 3}, jsonpatch.IgnoreSliceOrder())
			testPatchWithExpected([]int{1, 2, 3}, []int{3, 2, 1}, []int{3, 2, 1}, jsonpatch.IgnoreSliceOrder())
			// remove
			testPatchWithExpected([]int{3, 1}, []int{1, 2, 3}, []int{1, 3}, jsonpatch.IgnoreSliceOrder())
			testPatchWithExpected([]int{3, 2}, []int{1, 2, 3}, []int{2, 3}, jsonpatch.IgnoreSliceOrder())
		})
		It("float slice ignore order", func() {
			// add
			testPatchWithExpected([]float32{1.1, 2.1, 3.1}, []float32{1.1, 3.1}, []float32{1.1, 3.1, 2.1}, jsonpatch.IgnoreSliceOrder())
			testPatchWithExpected([]float64{1.1, 2.1, 3.1}, []float64{1.1, 2.1}, []float64{1.1, 2.1, 3.1}, jsonpatch.IgnoreSliceOrder())
			// no change
			testPatchWithExpected([]float32{3.1, 2.1, 1.1}, []float32{1.1, 2.1, 3.1}, []float32{1.1, 2.1, 3.1}, jsonpatch.IgnoreSliceOrder())
			testPatchWithExpected([]float64{1.1, 2.1, 3.1}, []float64{3.1, 2.1, 1.1}, []float64{3.1, 2.1, 1.1}, jsonpatch.IgnoreSliceOrder())
			// remove
			testPatchWithExpected([]float32{3.1, 1.1}, []float32{1.1, 2.1, 3.1}, []float32{1.1, 3.1}, jsonpatch.IgnoreSliceOrder())
			testPatchWithExpected([]float64{3.1, 2.1}, []float64{1.1, 2.1, 3.1}, []float64{2.1, 3.1}, jsonpatch.IgnoreSliceOrder())
		})
		It("uint slice ignore order", func() {
			// add
			testPatchWithExpected([]uint{1, 2, 3}, []uint{1, 3}, []uint{1, 3, 2}, jsonpatch.IgnoreSliceOrder())
			testPatchWithExpected([]uint16{1, 2, 3}, []uint16{1, 2}, []uint16{1, 2, 3}, jsonpatch.IgnoreSliceOrder())
			// remove
			testPatchWithExpected([]uint32{3, 1}, []uint32{1, 2, 3}, []uint32{1, 3}, jsonpatch.IgnoreSliceOrder())
			testPatchWithExpected([]uint64{3, 2}, []uint64{1, 2, 3}, []uint64{2, 3}, jsonpatch.IgnoreSliceOrder())
		})
		It("bool slice ignore order", func() {
			// add
			testPatchWithExpected([]bool{true, false}, []bool{false}, []bool{false, true}, jsonpatch.IgnoreSliceOrder())
			testPatchWithExpected([]bool{true, false}, []bool{true}, []bool{true, false}, jsonpatch.IgnoreSliceOrder())
			// remove
			testPatchWithExpected([]bool{true}, []bool{false, true}, []bool{true}, jsonpatch.IgnoreSliceOrder())
			testPatchWithExpected([]bool{true}, []bool{true, false}, []bool{true}, jsonpatch.IgnoreSliceOrder())
		})
		It("ptr slice ignore order", func() {
			// add
			testPatchWithExpected(D{PtrSliceWithKey: []*B{{Str: "key1"}}}, D{}, D{PtrSliceWithKey: []*B{{Str: "key1"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/ptrWithKey", "str"}}))
			testPatchWithExpected(D{PtrSliceWithKey: []*B{{Str: "key1"}}}, D{PtrSliceWithKey: []*B{}}, D{PtrSliceWithKey: []*B{{Str: "key1"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/ptrWithKey", "str"}}))
			testPatchWithExpected(D{PtrSliceWithKey: []*B{{Str: "key1"}, {Str: "new"}, {Str: "key3"}}}, D{PtrSliceWithKey: []*B{{Str: "key1"}, {Str: "key3"}}}, D{PtrSliceWithKey: []*B{{Str: "key1"}, {Str: "key3"}, {Str: "new"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/ptrWithKey", "str"}}))
		})
		It("struct slice ignore order", func() {
			// add
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key1"}}}, D{}, D{StructSliceWithKey: []C{{Str: "key1"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key1"}}}, D{StructSliceWithKey: []C{}}, D{StructSliceWithKey: []C{{Str: "key1"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "new"}, {Str: "key3"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key3"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key3"}, {Str: "new"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			// remove
			testPatchWithExpected(D{StructSliceWithKey: []C{}}, D{StructSliceWithKey: []C{{Str: "key1"}}}, D{StructSliceWithKey: []C{}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key3"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key2"}, {Str: "key3"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key3"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key2"}, {Str: "key3"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key2"}, {Str: "key3"}}}, D{StructSliceWithKey: []C{{Str: "key2"}, {Str: "key3"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key2"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key2"}, {Str: "key3"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key2"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key3"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key2"}, {Str: "key3"}, {Str: "key4"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key3"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key3"}, {Str: "key2"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key2"}, {Str: "key3"}, {Str: "key4"}}}, D{StructSliceWithKey: []C{{Str: "key2"}, {Str: "key3"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			// replace
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key", StrMap: map[string]string{"key": "value1"}}}}, D{StructSliceWithKey: []C{{Str: "key", StrMap: map[string]string{"key": "value2"}}}}, D{StructSliceWithKey: []C{{Str: "key", StrMap: map[string]string{"key": "value1"}}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key", StrMap: map[string]string{"key1": "value"}}}}, D{StructSliceWithKey: []C{{Str: "key", StrMap: map[string]string{"key1": "value"}}}}, D{StructSliceWithKey: []C{{Str: "key", StrMap: map[string]string{"key1": "value"}}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			// mixed
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "new"}, {Str: "key3"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key2"}, {Str: "key3"}, {Str: "key4"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key3"}, {Str: "new"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key3"}, {Str: "key2"}, {Str: "new"}}}, D{StructSliceWithKey: []C{{Str: "key1"}, {Str: "key2"}, {Str: "key3"}, {Str: "key4"}}}, D{StructSliceWithKey: []C{{Str: "key2"}, {Str: "key3"}, {Str: "new"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			// no change
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key3"}, {Str: "key2", StrMap: map[string]string{"key": "value"}}}}, D{StructSliceWithKey: []C{{Str: "key2", StrMap: map[string]string{"key": "value"}}, {Str: "key3"}}}, D{StructSliceWithKey: []C{{Str: "key2", StrMap: map[string]string{"key": "value"}}, {Str: "key3"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
			testPatchWithExpected(D{StructSliceWithKey: []C{{Str: "key2", StrMap: map[string]string{"key": "value"}}, {Str: "key3"}}}, D{StructSliceWithKey: []C{{Str: "key2", StrMap: map[string]string{"key": "value"}}, {Str: "key3"}}}, D{StructSliceWithKey: []C{{Str: "key2", StrMap: map[string]string{"key": "value"}}, {Str: "key3"}}}, jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{"/structsWithKey", "str"}}))
		})
	})
	Context("CreateJsonPatch_escape_pointer", func() {
		It("separator", func() {
			// add
			testPatch(F{"value2", 2, false}, F{})
			// replace
			testPatch(F{"value1", 1, true}, F{"value2", 2, false})
			// no change
			testPatch(F{"value1", 1, true}, F{"value1", 1, true})
		})
	})
	Context("CreateJsonPatch_interface", func() {
		It("int", func() {
			// replace
			testPatch(I{2}, I{3})
			// no change
			testPatch(I{2}, I{2})
		})
		It("string", func() {
			// replace
			testPatch(I{"value1"}, I{"value2"})
			// no change
			testPatch(I{"value1"}, I{"value1"})
		})
		It("nil", func() {
			// add
			testPatch(map[string]interface{}{"key1": nil, "key2": 1}, map[string]interface{}{"key2": 1})
			testPatch([]interface{}{1, nil}, []interface{}{1})
			testPatch(I{[]interface{}{1, nil}}, I{[]interface{}{1}})
			// remove
			testPatch(map[string]interface{}{"key2": 1}, map[string]interface{}{"key1": nil, "key2": 1})
			testPatch([]interface{}{1}, []interface{}{1, nil})
			// no change
			testPatch(map[string]interface{}{"key1": nil}, map[string]interface{}{"key1": nil})

			list, err := jsonpatch.CreateJSONPatch(map[string]interface{}{"key1": nil, "key2": 1}, map[string]interface{}{"key2": 1})
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.String()).Should(Equal(`[{"op":"add","path":"/key1","value":null}]`))
		})
	})
	Context("ReplaceOnKindMismatch", func() {
		current := map[string]interface{}{"property": "value"}
		modified := map[string]interface{}{"property": map[string]interface{}{"nested": "value"}}

		It("keeps the default error and opts into a single replacement", func() {
			_, err := jsonpatch.CreateJSONPatch(modified, current)
			Ω(err).Should(MatchError("kind does not match at: /property modified: map current: string"))

			list, err := jsonpatch.CreateJSONPatch(modified, current, jsonpatch.ReplaceOnKindMismatch())
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.Raw()).Should(MatchJSON(`[{"op":"replace","path":"/property","value":{"nested":"value"}}]`))
			testPatchWithExpected(current, modified, current, jsonpatch.ReplaceOnKindMismatch())
		})

		It("supports changes to and from null", func() {
			withNull := map[string]interface{}{"property": nil}
			list, err := jsonpatch.CreateJSONPatch(withNull, current, jsonpatch.ReplaceOnKindMismatch())
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.Raw()).Should(MatchJSON(`[{"op":"replace","path":"/property","value":null}]`))
			testPatchWithExpected(modified, withNull, modified, jsonpatch.ReplaceOnKindMismatch())
		})

		It("honors the replace predicate", func() {
			filter := jsonpatch.Funcs{
				ReplaceFunc: func(pointer jsonpatch.JSONPointer, _, _ interface{}) bool {
					return pointer.String() != "/property"
				},
			}
			testPatchWithExpected(modified, current, current, jsonpatch.ReplaceOnKindMismatch(), jsonpatch.WithPredicate(filter))
		})

		It("emits the replacement once in a three-way patch", func() {
			list, err := jsonpatch.CreateThreeWayJSONPatch(modified, current, current, jsonpatch.ReplaceOnKindMismatch())
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.Raw()).Should(MatchJSON(`[{"op":"replace","path":"/property","value":{"nested":"value"}}]`))
		})

		It("does not remove children of a replaced value but still removes other keys", func() {
			original := map[string]interface{}{"property": map[string]interface{}{"old": true}, "property2": true}
			live := map[string]interface{}{"property": "value", "property2": true}
			testThreeWayPatchWithExpected(modified, live, original, modified, jsonpatch.ReplaceOnKindMismatch())
		})

		It("does not remove an empty string after replacing an object", func() {
			empty := map[string]interface{}{"property": ""}
			testThreeWayPatchWithExpected(empty, modified, current, empty, jsonpatch.ReplaceOnKindMismatch())
		})

		It("leaves the entire current value alone when a predicate rejects the replacement", func() {
			original := map[string]interface{}{"property": map[string]interface{}{"old": true}}
			filter := jsonpatch.Funcs{
				ReplaceFunc: func(_ jsonpatch.JSONPointer, _, _ interface{}) bool { return false },
			}
			testThreeWayPatchWithExpected(modified, current, original, current, jsonpatch.ReplaceOnKindMismatch(), jsonpatch.WithPredicate(filter))
		})
	})
	Context("CreateJsonPatch_ignore", func() {
		It("unexported", func() {
			// add
			testPatch(E{unexported: 1, Exported: 2}, E{unexported: 2})
			// replace
			testPatch(E{unexported: 2, Exported: 2}, E{unexported: 1, Exported: 1})
			// remove
			testPatch(E{unexported: 1}, E{unexported: 1, Exported: 2})
			testPatch(E{unexported: 1}, E{Exported: 2})
			// no change
			testPatch(E{unexported: 2}, E{})
			testPatch(E{unexported: 1, Exported: 2}, E{unexported: 2, Exported: 2})
		})
		It("ignored", func() {
			// no change
			testPatchWithExpected(H{Ignored: "new", NotIgnored: "new"}, H{Ignored: "old", NotIgnored: "old"}, H{Ignored: "old", NotIgnored: "new"})
		})
		It("ignored with dash", func() {
			// no change
			testPatch(K{Ignored: "new"}, K{Ignored: "old"})
			// replace
			testPatch(K{Ignored: "new", Dash: "new", NotIgnored: "new"}, K{Ignored: "old", Dash: "old", NotIgnored: "old"})
		})
		It("ignore slice order pattern is not modified", func() {
			patterns := make([]jsonpatch.IgnorePattern, 1, 2)
			patterns[0] = jsonpatch.IgnorePattern{Pattern: "/ints"}
			_, err := jsonpatch.CreateJSONPatch(D{}, D{}, jsonpatch.IgnoreSliceOrder(), jsonpatch.IgnoreSliceOrderWithPattern(patterns))
			Ω(err).ShouldNot(HaveOccurred())
			Ω(patterns[:2]).Should(Equal([]jsonpatch.IgnorePattern{{Pattern: "/ints"}, {}}))
		})
	})
	Context("CreateJsonPatch_omitempty", func() {
		It("zero values", func() {
			// add
			testPatch(J{Str: "value1"}, J{})
			testPatch(J{Bool: true}, J{})
			testPatch(J{Int: 1}, J{})
			testPatch(J{Uint: 1}, J{})
			testPatch(J{Float: 1.1}, J{})
			testPatch(J{Interface: 1}, J{})
			// remove
			testPatch(J{}, J{Str: "value1"})
			testPatch(J{}, J{Bool: true})
			testPatch(J{}, J{Int: 1})
			testPatch(J{}, J{Uint: 1})
			testPatch(J{}, J{Float: 1.1})
			testPatch(J{}, J{Interface: 1})
			// replace
			testPatch(J{Str: "value1", Bool: true, Int: 1, Uint: 1, Float: 1.1, Interface: 1}, J{Str: "value2", Bool: true, Int: 2, Uint: 2, Float: 2.1, Interface: 2})
			// no change
			testPatch(J{}, J{})
			testPatch(J{Str: "value1", Bool: true, Int: 1, Uint: 1, Float: 1.1, Interface: 1}, J{Str: "value1", Bool: true, Int: 1, Uint: 1, Float: 1.1, Interface: 1})
		})
		It("pointer", func() {
			// add
			testPatch(J{Ptr: new("value1")}, J{})
			testPatch(J{Ptr: new("")}, J{})
			// remove
			testPatch(J{}, J{Ptr: new("value1")})
			testPatch(J{}, J{Ptr: new("")})
			// replace
			testPatch(J{Ptr: new("")}, J{Ptr: new("value1")})
			testPatch(J{Ptr: new("value1")}, J{Ptr: new("")})
		})
		It("slice and map", func() {
			// add
			testPatch(J{Slice: []string{"value1"}}, J{})
			testPatch(J{Slice: []string{"value1"}}, J{Slice: []string{}})
			testPatch(J{Map: map[string]string{"key1": "value1"}}, J{})
			testPatch(J{Map: map[string]string{"key1": "value1"}}, J{Map: map[string]string{}})
			// remove
			testPatch(J{}, J{Slice: []string{"value1", "value2"}})
			testPatch(J{Slice: []string{}}, J{Slice: []string{"value1", "value2"}})
			testPatch(J{}, J{Map: map[string]string{"key1": "value1", "key2": "value2"}})
			testPatch(J{Map: map[string]string{}}, J{Map: map[string]string{"key1": "value1", "key2": "value2"}})
			// replace
			testPatch(J{Slice: []string{"value1"}}, J{Slice: []string{"value1", "value2"}})
			testPatch(J{Map: map[string]string{"key1": "value1"}}, J{Map: map[string]string{"key1": "value1", "key2": "value2"}})
			// no change
			testPatch(J{}, J{Slice: []string{}, Map: map[string]string{}})
			testPatch(J{Slice: []string{}, Map: map[string]string{}}, J{})
		})
		It("omitzero", func() {
			now := time.Now()
			// add
			testPatch(J{Time: now}, J{})
			testPatch(J{ZeroSlice: []string{"value1"}}, J{})
			testPatch(J{ZeroSlice: []string{}}, J{})
			// remove
			testPatch(J{}, J{Time: now})
			testPatch(J{}, J{ZeroSlice: []string{"value1"}})
			testPatch(J{}, J{ZeroSlice: []string{}})
			// replace
			testPatch(J{Time: now}, J{Time: now.Add(time.Hour)})
			testPatch(J{ZeroSlice: []string{"value1"}}, J{ZeroSlice: []string{}})
			testPatch(J{ZeroSlice: []string{}}, J{ZeroSlice: []string{"value1"}})
		})
		It("nil pointer, slice and map without omitempty are replaced", func() {
			// pointer
			testPatch(G{}, G{A: &A{}})
			testPatch(G{A: &A{}}, G{})
			// slice
			testPatch(D{}, D{StringSlice: []string{"value1"}})
			testPatch(D{StringSlice: []string{"value1"}}, D{})
			testPatch(D{}, D{StringSlice: []string{}})
			testPatch(D{StringSlice: []string{}}, D{})
			// map
			testPatch(C{}, C{StrMap: map[string]string{"key1": "value1"}})
			testPatch(C{StrMap: map[string]string{"key1": "value1"}}, C{})
			testPatch(C{}, C{StrMap: map[string]string{}})
			testPatch(C{StrMap: map[string]string{}}, C{})
			// elements
			testPatch([][]int{{1}, nil}, [][]int{{1}, {2}})
			testPatch([]map[string]int{nil}, []map[string]int{{"key1": 1}})

			list, err := jsonpatch.CreateJSONPatch(D{}, D{StringSlice: []string{"value1"}})
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.String()).Should(Equal(`[{"op":"replace","path":"/strs","value":null}]`))
		})
		It("empty string without omitempty is replaced", func() {
			testPatch(H{NotIgnored: ""}, H{NotIgnored: "value1"})
			testPatch(H{NotIgnored: "value1"}, H{NotIgnored: ""})
			testPatch(I{new("")}, I{new("value1")})

			list, err := jsonpatch.CreateJSONPatch(H{NotIgnored: ""}, H{NotIgnored: "value1"})
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.String()).Should(Equal(`[{"op":"replace","path":"/notIgnored","value":""}]`))
		})
		It("omitted fields are added and removed", func() {
			list, err := jsonpatch.CreateJSONPatch(J{}, J{Int: 42})
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.String()).Should(Equal(`[{"op":"remove","path":"/int"}]`))

			list, err = jsonpatch.CreateJSONPatch(J{Int: 42}, J{})
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.String()).Should(Equal(`[{"op":"add","path":"/int","value":42}]`))

			list, err = jsonpatch.CreateJSONPatch(J{}, J{Slice: []string{"value1", "value2"}})
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.String()).Should(Equal(`[{"op":"remove","path":"/slice"}]`))
		})
	})
	Context("CreateJsonPatch_with_predicates", func() {
		It("predicate_nil", func() {
			testPatchWithExpected(B{Str: "new"}, B{Str: "old"}, B{Str: "new"}, jsonpatch.WithPredicate(nil))
			testPatchWithExpected([]int{1, 2}, []int{1}, []int{1, 2}, jsonpatch.WithPredicate(nil))
		})
		It("predicate_replace_map", func() {
			predicate := jsonpatch.Funcs{
				ReplaceFunc: func(_ jsonpatch.JSONPointer, modified, _ interface{}) bool {
					// do not update maps
					_, ok := modified.(map[string]string)
					return !ok
				},
			}
			testPatchWithExpected(C{Str: "new", StrMap: map[string]string{"key1": "new"}}, C{Str: "old", StrMap: map[string]string{"key1": "old"}}, C{Str: "new", StrMap: map[string]string{"key1": "old"}}, jsonpatch.WithPredicate(predicate))
		})
		var predicate jsonpatch.Predicate
		BeforeEach(func() {
			predicate = jsonpatch.Funcs{
				AddFunc: func(_ jsonpatch.JSONPointer, modified interface{}) bool {
					if b, ok := modified.(B); ok {
						return b.Bool || b.Int > 2
					}

					return true
				},
				ReplaceFunc: func(_ jsonpatch.JSONPointer, modified, current interface{}) bool {
					if modifiedC, ok := modified.(C); ok {
						if currentC, ok := current.(C); ok {
							return len(modifiedC.StrMap) > len(currentC.StrMap)
						}
					}

					return true
				},
				RemoveFunc: func(_ jsonpatch.JSONPointer, current interface{}) bool {
					if b, ok := current.(B); ok {
						return b.Str != "don't remove me"
					}

					return true
				},
			}
		})
		It("predicate_add", func() {
			// add
			testPatchWithExpected(G{B: &B{Bool: true, Str: "str"}}, G{}, G{B: &B{Bool: true, Str: "str"}}, jsonpatch.WithPredicate(predicate))
			testPatchWithExpected(G{B: &B{Int: 7, Str: "str"}}, G{}, G{B: &B{Int: 7, Str: "str"}}, jsonpatch.WithPredicate(predicate))
			// don't add
			testPatchWithExpected(G{B: &B{Bool: false, Str: "str"}, C: C{StrMap: map[string]string{"key": "value"}}}, G{}, G{C: C{StrMap: map[string]string{"key": "value"}}}, jsonpatch.WithPredicate(predicate))
			testPatchWithExpected(G{B: &B{Int: 0, Str: "str"}, C: C{StrMap: map[string]string{"key": "value"}}}, G{}, G{C: C{StrMap: map[string]string{"key": "value"}}}, jsonpatch.WithPredicate(predicate))
		})
		It("predicate_replace", func() {
			// replace
			testPatchWithExpected(G{C: C{Str: "new", StrMap: map[string]string{"key": "value"}}}, G{C: C{Str: "old"}}, G{C: C{Str: "new", StrMap: map[string]string{"key": "value"}}}, jsonpatch.WithPredicate(predicate))
			// don't replace
			testPatchWithExpected(G{C: C{Str: "new"}}, G{C: C{Str: "old", StrMap: map[string]string{"key": "value"}}}, G{C: C{Str: "old", StrMap: map[string]string{"key": "value"}}}, jsonpatch.WithPredicate(predicate))
		})
		It("predicate_remove", func() {
			// remove
			testPatchWithExpected(G{}, G{B: &B{Str: "remove me"}}, G{B: nil}, jsonpatch.WithPredicate(predicate))
			// don't remove
			testPatchWithExpected(G{}, G{B: &B{Str: "don't remove me"}}, G{B: &B{Str: "don't remove me"}}, jsonpatch.WithPredicate(predicate))
		})
	})
	Context("CreateJsonPatch_with_prefix", func() {
		It("empty prefix", func() {
			testPatchWithExpected(G{B: &B{Bool: true, Str: "str"}}, G{}, G{B: &B{Bool: true, Str: "str"}}, jsonpatch.WithPrefix([]string{""}))
		})
		It("pointer prefix", func() {
			prefix := "/a/ptr"
			modified := G{A: &A{B: &B{Bool: true, Str: "str"}}}
			current := G{A: &A{}}
			expected := G{A: &A{B: &B{Bool: true, Str: "str"}}}

			currentJSON, err := json.Marshal(current)
			Ω(err).ShouldNot(HaveOccurred())
			_, err = json.Marshal(modified)
			Ω(err).ShouldNot(HaveOccurred())
			expectedJSON, err := json.Marshal(expected)
			Ω(err).ShouldNot(HaveOccurred())

			list, err := jsonpatch.CreateJSONPatch(modified.A.B, current.A.B, jsonpatch.WithPrefix(jsonpatch.ParseJSONPointer(prefix)))
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.String()).ShouldNot(Equal(""))
			Ω(list.List()).Should(ContainElement(WithTransform(func(p jsonpatch.JSONPatch) string { return p.Path }, HavePrefix(prefix))))
			jsonPatch, err := jsonpatch2.DecodePatch(list.Raw())
			Ω(err).ShouldNot(HaveOccurred())
			patchedJSON, err := jsonPatch.Apply(currentJSON)
			Ω(err).ShouldNot(HaveOccurred())
			Ω(patchedJSON).Should(MatchJSON(expectedJSON))
		})
		It("string prefix", func() {
			prefix := []string{"b"}
			modified := G{B: &B{Bool: true, Str: "str"}}
			current := G{}
			expected := G{B: &B{Bool: true, Str: "str"}}

			currentJSON, err := json.Marshal(current)
			Ω(err).ShouldNot(HaveOccurred())
			_, err = json.Marshal(modified)
			Ω(err).ShouldNot(HaveOccurred())
			expectedJSON, err := json.Marshal(expected)
			Ω(err).ShouldNot(HaveOccurred())

			list, err := jsonpatch.CreateJSONPatch(modified.B, current.B, jsonpatch.WithPrefix(prefix))
			Ω(err).ShouldNot(HaveOccurred())
			Ω(list.String()).ShouldNot(Equal(""))
			Ω(list.List()).Should(ContainElement(WithTransform(func(p jsonpatch.JSONPatch) string { return p.Path }, HavePrefix("/"+strings.Join(prefix, "/")))))
			jsonPatch, err := jsonpatch2.DecodePatch(list.Raw())
			Ω(err).ShouldNot(HaveOccurred())
			patchedJSON, err := jsonPatch.Apply(currentJSON)
			Ω(err).ShouldNot(HaveOccurred())
			Ω(patchedJSON).Should(MatchJSON(expectedJSON))
		})
	})
	Context("CreateJsonPatch_errors", func() {
		It("not matching types", func() {
			_, err := jsonpatch.CreateJSONPatch(A{}, B{})
			Ω(err).Should(HaveOccurred())
		})
		It("not matching interface types", func() {
			_, err := jsonpatch.CreateJSONPatch(I{1}, I{"str"})
			Ω(err).Should(HaveOccurred())
		})
		It("invalid map (map[int]string)", func() {
			_, err := jsonpatch.CreateJSONPatch(I{map[int]string{1: "value"}}, I{map[int]string{2: "value"}})
			Ω(err).Should(HaveOccurred())
		})
		It("ignore slice order failed (duplicated key)", func() {
			_, err := jsonpatch.CreateJSONPatch([]int{1, 1, 1, 1}, []int{1, 2, 3}, jsonpatch.IgnoreSliceOrder())
			Ω(err).Should(HaveOccurred())
			_, err = jsonpatch.CreateJSONPatch([]string{"1", "2", "3"}, []string{"1", "1"}, jsonpatch.IgnoreSliceOrder())
			Ω(err).Should(HaveOccurred())
		})
	})
	Context("CreateJsonPatch_fuzzy", func() {
		var (
			current  G
			modified G
		)
		BeforeEach(func() {
			current = G{}
			err := faker.FakeData(&current)
			Ω(err).ShouldNot(HaveOccurred())

			modified = G{}
			err = faker.FakeData(&modified)
			Ω(err).ShouldNot(HaveOccurred())
		})

		for i := 0; i < 100; i++ {
			It("fuzzy "+strconv.Itoa(i), func() {
				testPatch(modified, current)
			})
		}

		It("fuzzy benchmark", func() {
			currentJSON, err := json.Marshal(current)
			Ω(err).ShouldNot(HaveOccurred())
			modifiedJSON, err := json.Marshal(modified)
			Ω(err).ShouldNot(HaveOccurred())

			// Measure the same inputs on each run, outside setup and validation.
			experiment := gmeasure.NewExperiment("CreateJSONPatch")
			var list jsonpatch.JSONPatchList
			for range 100 {
				experiment.MeasureDuration("runtime", func() {
					list, err = jsonpatch.CreateJSONPatch(modified, current)
				})
				Ω(err).ShouldNot(HaveOccurred())
			}
			AddReportEntry(experiment.Name, experiment)

			if list.Empty() {
				Ω(currentJSON).Should(MatchJSON(modifiedJSON))
				Ω(list.Len()).Should(Equal(0))

				return
			}

			jsonPatch, err := jsonpatch2.DecodePatch(list.Raw())
			Ω(err).ShouldNot(HaveOccurred())
			patchedJSON, err := jsonPatch.Apply(currentJSON)
			Ω(err).ShouldNot(HaveOccurred())
			Ω(patchedJSON).Should(MatchJSON(modifiedJSON))
		})
	})
	Context("CreateThreeWayJSONPatch_simple", func() {
		It("should replace and add", func() {
			// add
			testThreeWayPatchWithExpected(D{IntSlice: []int{1, 2, 3, 4}}, D{IntSlice: []int{1, 2, 3}}, D{IntSlice: []int{1, 2, 3}}, D{IntSlice: []int{1, 2, 3, 4}})
			// replace
			testThreeWayPatchWithExpected(B{Str: "new"}, B{Str: "old"}, B{Str: "old"}, B{Str: "new"})
		})
		It("should remove omitted field only if exists in original", func() {
			// not remove
			testThreeWayPatchWithExpected(J{}, J{Int: 42}, J{}, J{Int: 42})
			// remove
			testThreeWayPatchWithExpected(J{}, J{Int: 42}, J{Int: 42}, J{})
		})
		It("should replace nil values without omitempty", func() {
			testThreeWayPatchWithExpected(D{IntSlice: []int{1, 2, 3}}, D{IntSlice: []int{1, 2, 3}, StringSlice: []string{"str1"}}, D{IntSlice: []int{1, 2, 3}}, D{IntSlice: []int{1, 2, 3}})
		})
		It("should not remove if not exists in current", func() {
			// omitted struct field
			testThreeWayPatchWithExpected(J{Int: 1}, J{Int: 1}, J{Int: 1, Str: "str1"}, J{Int: 1})
			testThreeWayPatchWithExpected(J{Int: 1}, J{Int: 1}, J{Int: 1, Ptr: new("str1")}, J{Int: 1})
			testThreeWayPatchWithExpected(J{Int: 1}, J{Int: 1}, J{Int: 1, Slice: []string{"str1", "str2"}}, J{Int: 1})
			// map key
			testThreeWayPatchWithExpected(C{StrMap: map[string]string{"key1": "value1"}}, C{StrMap: map[string]string{"key1": "value1"}}, C{StrMap: map[string]string{"key1": "value1", "key2": "value2"}}, C{StrMap: map[string]string{"key1": "value1"}})
			// slice element
			testThreeWayPatchWithExpected(D{StringSlice: []string{"str1", "str2"}}, D{StringSlice: []string{"str1"}}, D{StringSlice: []string{"str1", "str2", "str3"}}, D{StringSlice: []string{"str1", "str2"}})
			testThreeWayPatchWithExpected(D{StringSlice: []string{"str1"}}, D{StringSlice: []string{"str1"}}, D{StringSlice: []string{"str1", "str2", "str3"}}, D{StringSlice: []string{"str1"}})
		})
		It("should remove based on current", func() {
			// only the element which exists in original is removed
			testThreeWayPatchWithExpected(D{StringSlice: []string{"str1"}}, D{StringSlice: []string{"str1", "str2", "str3"}}, D{StringSlice: []string{"str1", "str2"}}, D{StringSlice: []string{"str1", "str3"}})
			testThreeWayPatchWithExpected(C{StrMap: map[string]string{"key1": "value1"}}, C{StrMap: map[string]string{"key1": "value1", "key2": "value2", "key3": "value3"}}, C{StrMap: map[string]string{"key1": "value1", "key2": "value2"}}, C{StrMap: map[string]string{"key1": "value1", "key3": "value3"}})
		})
		It("should remove only if exists in original", func() {
			// not remove
			testThreeWayPatchWithExpected(J{Int: 1}, J{Int: 1, Slice: []string{"str1"}}, J{Int: 1}, J{Int: 1, Slice: []string{"str1"}})
			testThreeWayPatchWithExpected(J{Int: 1}, J{Int: 1, Ptr: new("str1")}, J{Int: 1}, J{Int: 1, Ptr: new("str1")})
			// remove
			testThreeWayPatchWithExpected(J{Int: 1}, J{Int: 1, Slice: []string{"str1"}}, J{Int: 1, Slice: []string{"str1"}}, J{Int: 1})
			testThreeWayPatchWithExpected(J{Int: 1}, J{Int: 1, Ptr: new("str1")}, J{Int: 1, Ptr: new("str1")}, J{Int: 1})
			testThreeWayPatchWithExpected(D{IntSlice: []int{1, 2, 3}, StringSlice: []string{}}, D{IntSlice: []int{1, 2, 3}, StringSlice: []string{"str1"}}, D{IntSlice: []int{1, 2, 3}, StringSlice: []string{"str1"}}, D{IntSlice: []int{1, 2, 3}, StringSlice: []string{}})
		})
	})
	Context("CreateThreeWayJSONPatch_fuzzy", func() {
		var (
			current  G
			modified G
		)
		BeforeEach(func() {
			current = G{}
			err := faker.FakeData(&current)
			Ω(err).ShouldNot(HaveOccurred())

			modified = G{}
			err = faker.FakeData(&modified)
			Ω(err).ShouldNot(HaveOccurred())
		})

		for i := 0; i < 100; i++ {
			It("fuzzy "+strconv.Itoa(i), func() {
				testThreeWayPatch(modified, current)
			})
		}
	})
})

func testPatch(modified, current interface{}) {
	currentJSON, err := json.Marshal(current)
	Ω(err).ShouldNot(HaveOccurred())
	modifiedJSON, err := json.Marshal(modified)
	Ω(err).ShouldNot(HaveOccurred())

	list, err := jsonpatch.CreateJSONPatch(modified, current)
	Ω(err).ShouldNot(HaveOccurred())
	if list.Empty() {
		Ω(currentJSON).Should(MatchJSON(modifiedJSON))
		Ω(list.Len()).Should(Equal(0))
		Ω(list.String()).Should(Equal(""))

		return
	}

	Ω(list.String()).ShouldNot(Equal(""))
	jsonPatch, err := jsonpatch2.DecodePatch(list.Raw())
	Ω(err).ShouldNot(HaveOccurred())
	patchedJSON, err := jsonPatch.Apply(currentJSON)
	Ω(err).ShouldNot(HaveOccurred())
	Ω(patchedJSON).Should(MatchJSON(modifiedJSON))
}

func testThreeWayPatch(modified, current interface{}) {
	currentJSON, err := json.Marshal(current)
	Ω(err).ShouldNot(HaveOccurred())
	modifiedJSON, err := json.Marshal(modified)
	Ω(err).ShouldNot(HaveOccurred())

	list, err := jsonpatch.CreateThreeWayJSONPatch(modified, current, current)
	Ω(err).ShouldNot(HaveOccurred())
	if list.Empty() {
		Ω(currentJSON).Should(MatchJSON(modifiedJSON))
		Ω(list.Len()).Should(Equal(0))
		Ω(list.String()).Should(Equal(""))

		return
	}

	Ω(list.String()).ShouldNot(Equal(""))
	jsonPatch, err := jsonpatch2.DecodePatch(list.Raw())
	Ω(err).ShouldNot(HaveOccurred())
	patchedJSON, err := jsonPatch.Apply(currentJSON)
	Ω(err).ShouldNot(HaveOccurred())
	Ω(patchedJSON).Should(MatchJSON(modifiedJSON))
}

func testPatchWithExpected(modified, current, expected interface{}, options ...jsonpatch.Option) {
	currentJSON, err := json.Marshal(current)
	Ω(err).ShouldNot(HaveOccurred())
	_, err = json.Marshal(modified)
	Ω(err).ShouldNot(HaveOccurred())
	expectedJSON, err := json.Marshal(expected)
	Ω(err).ShouldNot(HaveOccurred())

	list, err := jsonpatch.CreateJSONPatch(modified, current, options...)
	Ω(err).ShouldNot(HaveOccurred())
	if list.Empty() {
		Ω(currentJSON).Should(MatchJSON(expectedJSON))
		Ω(list.Len()).Should(Equal(0))
		Ω(list.String()).Should(Equal(""))

		return
	}

	Ω(list.String()).ShouldNot(Equal(""))
	jsonPatch, err := jsonpatch2.DecodePatch(list.Raw())
	Ω(err).ShouldNot(HaveOccurred())
	patchedJSON, err := jsonPatch.Apply(currentJSON)
	Ω(err).ShouldNot(HaveOccurred())
	Ω(patchedJSON).Should(MatchJSON(expectedJSON))
}

func testThreeWayPatchWithExpected(modified, current, original, expected interface{}, options ...jsonpatch.Option) {
	currentJSON, err := json.Marshal(current)
	Ω(err).ShouldNot(HaveOccurred())
	_, err = json.Marshal(modified)
	Ω(err).ShouldNot(HaveOccurred())
	expectedJSON, err := json.Marshal(expected)
	Ω(err).ShouldNot(HaveOccurred())

	list, err := jsonpatch.CreateThreeWayJSONPatch(modified, current, original, options...)
	Ω(err).ShouldNot(HaveOccurred())
	if list.Empty() {
		Ω(currentJSON).Should(MatchJSON(expectedJSON))
		Ω(list.Len()).Should(Equal(0))
		Ω(list.String()).Should(Equal(""))

		return
	}

	Ω(list.String()).ShouldNot(Equal(""))
	jsonPatch, err := jsonpatch2.DecodePatch(list.Raw())
	Ω(err).ShouldNot(HaveOccurred())
	patchedJSON, err := jsonPatch.Apply(currentJSON)
	Ω(err).ShouldNot(HaveOccurred())
	Ω(patchedJSON).Should(MatchJSON(expectedJSON))
}
