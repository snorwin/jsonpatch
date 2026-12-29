package jsonpatch_test

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/snorwin/jsonpatch"
)

// A port is encoded as a number or a name, never as a JSON object.
type port struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
}

func (p port) MarshalJSON() ([]byte, error) {
	if p.Name != "" {
		return json.Marshal(p.Name)
	}
	return json.Marshal(p.Number)
}

type portHandler struct {
	jsonpatch.DefaultHandler
}

func (h *portHandler) HandleStruct(pointer jsonpatch.JSONPointer, modified, current interface{}) ([]jsonpatch.JSONPatch, bool) {
	m, ok := modified.(port)
	if !ok {
		return nil, false
	}
	c, ok := current.(port)
	if ok && m.Name == c.Name && (m.Name != "" || m.Number == c.Number) {
		return nil, true
	}
	return h.Replace(pointer, m, current), true
}

var _ = Describe("Custom struct handler", func() {
	type service struct {
		Port port   `json:"port"`
		Host string `json:"host"`
	}

	It("replaces a custom JSON value without walking its fields and falls back for ordinary structs", func() {
		modified := service{Port: port{Name: "http"}, Host: "new"}
		current := service{Port: port{Number: 80}, Host: "old"}
		patch, err := jsonpatch.CreateJSONPatch(modified, current, jsonpatch.WithHandler(&portHandler{}))
		Expect(err).NotTo(HaveOccurred())
		Expect(patch.String()).To(MatchJSON(`[
			{"op":"replace","path":"/port","value":"http"},
			{"op":"replace","path":"/host","value":"new"}
		]`))
	})

	It("allows a handler to suppress changes that do not affect the JSON value", func() {
		modified := service{Port: port{Name: "http", Number: 80}}
		current := service{Port: port{Name: "http"}}
		patch, err := jsonpatch.CreateJSONPatch(modified, current, jsonpatch.WithHandler(&portHandler{}))
		Expect(err).NotTo(HaveOccurred())
		Expect(patch.Empty()).To(BeTrue())
	})

	It("respects the replace predicate before dispatching to a struct handler", func() {
		filter := jsonpatch.Funcs{ReplaceFunc: func(pointer jsonpatch.JSONPointer, _, _ interface{}) bool {
			return pointer.String() != "/port"
		}}
		patch, err := jsonpatch.CreateJSONPatch(service{Port: port{Number: 80}}, service{},
			jsonpatch.WithHandler(&portHandler{}), jsonpatch.WithPredicate(filter))
		Expect(err).NotTo(HaveOccurred())
		Expect(patch.Empty()).To(BeTrue())
	})
})
