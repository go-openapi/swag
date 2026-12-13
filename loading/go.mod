module github.com/go-openapi/swag/loading

require (
	github.com/go-openapi/swag/yamlutils v0.29.3
	github.com/go-openapi/testify/enable/yaml/v2 v2.8.2
	github.com/go-openapi/testify/v2 v2.8.2
)

require (
	github.com/go-openapi/core/json v0.0.3 // indirect
	github.com/go-openapi/go-yaml v0.0.5 // indirect
	github.com/go-openapi/swag/conv v0.29.3 // indirect
	github.com/go-openapi/swag/jsonutils v0.29.3 // indirect
	github.com/go-openapi/swag/pools v0.29.3 // indirect
	github.com/go-openapi/swag/typeutils v0.29.3 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
)

replace (
	github.com/go-openapi/swag/conv => ../conv
	github.com/go-openapi/swag/jsonutils => ../jsonutils
	github.com/go-openapi/swag/jsonutils/fixtures_test => ../jsonutils/fixtures_test
	github.com/go-openapi/swag/pools => ../pools
	github.com/go-openapi/swag/typeutils => ../typeutils
	github.com/go-openapi/swag/yamlutils => ../yamlutils
)

go 1.26.0
