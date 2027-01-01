// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlutils_test

import (
	"fmt"
	"os"
	"strings"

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

func ExampleWriteToJSON() {
	err := yamlutils.WriteToJSON(os.Stdout, strings.NewReader("name: petstore\ntags: [pets, store]\n"))
	if err != nil {
		panic(err)
	}

	// Output: {"name":"petstore","tags":["pets","store"]}
}
