# jsonpatch
[![GitHub Action](https://img.shields.io/badge/GitHub-Action-blue)](https://github.com/features/actions)
[![Documentation](https://img.shields.io/badge/godoc-reference-5272B4.svg)](https://pkg.go.dev/github.com/snorwin/jsonpatch/v2)
[![Test](https://img.shields.io/github/actions/workflow/status/snorwin/jsonpatch/test.yaml?label=tests&logo=github)](https://github.com/snorwin/sonpatch/actions)
[![Coverage Status](https://coveralls.io/repos/github/snorwin/jsonpatch/badge.svg?branch=main)](https://coveralls.io/github/snorwin/jsonpatch?branch=main)
[![Releases](https://img.shields.io/github/v/release/snorwin/jsonpatch)](https://github.com/snorwin/jsonpatch/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

`jsonpatch` is a Go library to create JSON patches ([RFC6902](http://tools.ietf.org/html/rfc6902)) directly from arbitrary Go objects and facilitates the implementation of sophisticated custom (e.g. filtered, validated) patch creation.
Since the Go objects do not have to be encoded to JSON first, creating a patch is about 3 to 6 times faster and needs less memory than with comparable libraries (see [Performance](#performance)).

## Basic Example

```go
package main

import (
	"fmt"

	"github.com/snorwin/jsonpatch/v2"
)

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	original := &Person{
		Name: "John Doe",
		Age:  42,
	}
	updated := &Person{
		Name: "Jane Doe",
		Age:  21,
	}

	patch, _ := jsonpatch.CreateJSONPatch(updated, original)
	fmt.Println(patch.String())
}
```
```json
[{"op":"replace","path":"/name","value":"Jane Doe"},{"op":"replace","path":"/age","value":21}]
```

## Options
### Filter patches using Predicates
The option `WithPredicate` sets a patch `Predicate` which can be used to filter or validate the patch creation.
For each kind of patch (`add`, `remove` and `replace`) a dedicated filter function can be configured. The 
predicate will be checked before a patch is created, or the JSON object is processed further.

#### Example
```go
package main

import (
	"fmt"

	"github.com/snorwin/jsonpatch/v2"
)

type Job struct {
	Position  string `json:"position"`
	Company   string `json:"company"`
	Volunteer bool   `json:"volunteer"`
}

func main() {
	original := []Job{
		{Position: "IT Trainer", Company: "Powercoders", Volunteer: true},
		{Position: "Software Engineer", Company: "Github"},
	}
	updated := []Job{
		{Position: "Senior IT Trainer", Company: "Powercoders", Volunteer: true},
		{Position: "Senior Software Engineer", Company: "Github"},
	}

	patch, _ := jsonpatch.CreateJSONPatch(updated, original, jsonpatch.WithPredicate(jsonpatch.Funcs{
		ReplaceFunc: func(pointer jsonpatch.JSONPointer, value, _ interface{}) bool {
			// only update volunteering jobs
			if job, ok := value.(Job); ok {
				return job.Volunteer
			}
			return true
		},
	}))
	fmt.Println(patch.String())
}
```

```json
[{"op":"replace","path":"/0/position","value":"Senior IT Trainer"}]
```


### Create partial patches
The option `WithPrefix` is used to specify a JSON pointer prefix if only a sub part of JSON structure needs to be patched,
but the patch still need to be applied on the entire JSON object.

#### Example
```go
package main

import (
	"fmt"

	"github.com/snorwin/jsonpatch/v2"
)

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	Jobs []Job  `json:"jobs"`
}

type Job struct {
	Position  string `json:"position"`
	Company   string `json:"company"`
	Volunteer bool   `json:"volunteer"`
}

func main() {
	original := &Person{
		Name: "John Doe",
		Age:  42,
		Jobs: []Job{{Position: "IT Trainer", Company: "Powercoders"}},
	}
	updated := []Job{
		{Position: "Senior IT Trainer", Company: "Powercoders", Volunteer: true},
		{Position: "Software Engineer", Company: "Github"},
	}
	
	patch, _ := jsonpatch.CreateJSONPatch(updated, original.Jobs, jsonpatch.WithPrefix(jsonpatch.ParseJSONPointer("/jobs")))
	fmt.Println(patch.String())
}
```
```json
[{"op":"replace","path":"/jobs/0/position","value":"Senior IT Trainer"},{"op":"replace","path":"/jobs/0/volunteer","value":true},{"op":"add","path":"/jobs/1","value":{"position":"Software Engineer","company":"Github","volunteer":false}}]
```

### Ignore slice order
There are two options to ignore the slice order:
- `IgnoreSliceOrder` will ignore the order of all slices of built-in types (e.g. `int`, `string`) during the patch creation
  and will instead use the value itself in order to match and compare the current and modified JSON.
- `IgnoreSliceOrderWithPattern` allows to specify for which slices the order should be ignored using JSONPointer patterns (e.g. `/jobs`, `/jobs/*`).
  Furthermore, the slice order of structs (and pointer of structs) slices can be ignored by specifying a JSON field which should be used 
  to match the struct values. 

> NOTE: Ignoring the slice order only works if the elements (or the values used to match structs) are unique

#### Example
```go
package main

import (
	"fmt"

	"github.com/snorwin/jsonpatch/v2"
)

type Person struct {
	Name       string   `json:"name"`
	Pseudonyms []string `json:"pseudonyms"`
	Jobs       []Job    `json:"jobs"`
}

type Job struct {
	Position  string `json:"position"`
	Company   string `json:"company"`
	Volunteer bool   `json:"volunteer"`
}

func main() {
	original := Person{
		Name:       "John Doe",
		Pseudonyms: []string{"Jo", "JayD"},
		Jobs: []Job{
			{Position: "Software Engineer", Company: "Github"},
			{Position: "IT Trainer", Company: "Powercoders"},
		},
	}
	updated := Person{
		Name:       "John Doe",
		Pseudonyms: []string{"Jonny", "Jo"},
		Jobs: []Job{
			{Position: "IT Trainer", Company: "Powercoders", Volunteer: true},
			{Position: "Senior Software Engineer", Company: "Github"},
		},
	}

	patch, _ := jsonpatch.CreateJSONPatch(updated, original,
		jsonpatch.IgnoreSliceOrderWithPattern([]jsonpatch.IgnorePattern{{Pattern: "/*", JSONField: "company"}}),
		jsonpatch.IgnoreSliceOrder(),
	)
	fmt.Println(patch.String())
}
```
```json
[{"op":"add","path":"/pseudonyms/2","value":"Jonny"},{"op":"remove","path":"/pseudonyms/1"},{"op":"replace","path":"/jobs/1/volunteer","value":true},{"op":"replace","path":"/jobs/0/position","value":"Senior Software Engineer"}]
```

### Replace values of different kinds
By default, comparing values of different Go kinds returns an error. The option `ReplaceOnKindMismatch` replaces
the value at the affected path in one operation instead.

#### Example
```go
package main

import (
	"fmt"

	"github.com/snorwin/jsonpatch/v2"
)

type Person struct {
	Name    string      `json:"name"`
	Contact interface{} `json:"contact"`
}

type Contact struct {
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func main() {
	original := &Person{
		Name:    "John Doe",
		Contact: "john.doe@example.com",
	}
	updated := &Person{
		Name:    "John Doe",
		Contact: Contact{Email: "john.doe@example.com", Phone: "+41 00 000 00 00"},
	}

	patch, _ := jsonpatch.CreateJSONPatch(updated, original, jsonpatch.ReplaceOnKindMismatch())
	fmt.Println(patch.String())
}
```
```json
[{"op":"replace","path":"/contact","value":{"email":"john.doe@example.com","phone":"+41 00 000 00 00"}}]
```

## Performance
`jsonpatch` compares the Go objects directly. Other libraries compare JSON documents, hence the Go objects have to be
encoded to JSON before a patch can be created. The following benchmark measures the time, the memory and the number
of allocations which are needed to create the encoded JSON patch from two Go objects (time / memory / allocations):

| Scenario                                   | snorwin/jsonpatch            | wI2L/jsondiff            | mattbaird/jsonpatch         | gomodules.xyz/jsonpatch  |
|--------------------------------------------|------------------------------|--------------------------|-----------------------------|--------------------------|
| Struct with 2 fields, 2 operations         | **1.0 µs** / 0.7 kB / 18     | 3.5 µs / 2.3 kB / 41     | 3.0 µs / 1.6 kB / 49        | 3.7 µs / 2.9 kB / 58     |
| Nested struct (1.9 kB JSON), 2 operations  | **14 µs** / 12 kB / 260      | 69 µs / 37 kB / 917      | 78 µs / 42 kB / 1,250       | 81 µs / 52 kB / 1,306    |
| Nested struct (1.9 kB JSON), 25 operations | **20 µs** / 20 kB / 371      | 87 µs / 53 kB / 1,054    | 86 µs / 53 kB / 1,423       | 91 µs / 61 kB / 1,408    |
| 1,000 structs (83 kB JSON), 210 operations | **0.54 ms** / 0.6 MB / 9,985 | 3.4 ms / 2.2 MB / 53,404 | 51.9 ms / 14.1 MB / 705,242 | 4.1 ms / 3.0 MB / 75,060 |

All libraries created a patch with the same number of operations in each scenario. The benchmark was run against the following versions:
- `github.com/wI2L/jsondiff` v0.7.2
- `github.com/mattbaird/jsonpatch` v0.0.0-20240118010651-0ba75a80ca38
- `gomodules.xyz/jsonpatch/v2` v2.5.0
