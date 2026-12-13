// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlutils_test

import (
	"encoding/json"
	"fmt"

	"github.com/go-openapi/go-yaml/codec"
	"github.com/go-openapi/swag/yamlutils"
)

func ExampleBytesToJSON() {
	const doc = `
defaults: &defaults
  type: object
  required: [id]
pet:
  <<: *defaults
  maximum: 18446744073709551615
`

	jazon, err := yamlutils.BytesToJSON([]byte(doc))
	if err != nil {
		panic(err)
	}
	fmt.Println(string(jazon))

	// a repeated key is an error, unless WithAllowDuplicateKeys is set
	_, err = yamlutils.BytesToJSON([]byte("a: 1\na: 2\n"))
	fmt.Println(err)

	// Output:
	// {"defaults":{"type":"object","required":["id"]},"pet":{"maximum":18446744073709551615,"type":"object","required":["id"]}}
	// [2:1] mapping key "a" already defined at [1:1]: yaml error
}

func ExampleYAMLToJSON() {
	const doc = `
---
object:
  key: x
  b: true
  n: 1
`

	yml, err := yamlutils.BytesToYAMLDoc([]byte(doc))
	if err != nil {
		panic(err)
	}

	d, err := yamlutils.YAMLToJSON(yml)
	if err != nil {
		panic(err)
	}

	jazon, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		panic(err)
	}

	fmt.Println(string(jazon))
	// Output:
	// {
	//   "object": {
	//     "key": "x",
	//     "b": true,
	//     "n": 1
	//   }
	// }
}

func ExampleYAMLMapSlice() {
	const doc = `
---
object:
  key: x
  b: true
  n: 1
`

	ydoc, err := yamlutils.BytesToYAMLDoc([]byte(doc))
	if err != nil {
		panic(err)
	}

	jazon, err := yamlutils.YAMLToJSON(ydoc)
	if err != nil {
		panic(err)
	}

	var data yamlutils.YAMLMapSlice
	err = json.Unmarshal(jazon, &data)
	if err != nil {
		panic(err)
	}

	// reconstruct the initial YAML document, preserving the order of keys
	// (but not YAML specifics such as anchors, comments, ...).
	reconstructed, err := data.MarshalYAML()
	if err != nil {
		panic(err)
	}

	fmt.Println(string(reconstructed.([]byte)))
	// Output:
	// object:
	//     key: x
	//     b: true
	//     n: 1
}

// The codec package of go-yaml replaces YAMLMapSlice.
func ExampleYAMLMapSlice_replacement() {
	const doc = `
zone: eu
app:
  name: x
  debug: true
200: ok
`

	// UseOrderedMap keeps the order of nested objects, and UseStringKeys reads the key 200 as "200"
	var data codec.MapSlice
	if err := codec.Unmarshal([]byte(doc), &data, codec.UseOrderedMap(), codec.UseStringKeys()); err != nil {
		panic(err)
	}

	jazon, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(jazon))

	// a MapSlice also reads JSON, at every level
	var fromJSON codec.MapSlice
	if err = json.Unmarshal(jazon, &fromJSON); err != nil {
		panic(err)
	}

	text, err := codec.Marshal(fromJSON)
	if err != nil {
		panic(err)
	}
	fmt.Print(string(text))

	// Output:
	// {"zone":"eu","app":{"name":"x","debug":true},"200":"ok"}
	// zone: eu
	// app:
	//   name: x
	//   debug: true
	// "200": ok
}
