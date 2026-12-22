module github.com/go-openapi/swag/jsonutils/fixtures_test

require (
	github.com/go-openapi/go-yaml v0.0.7
	github.com/go-openapi/testify/v2 v2.9.0
)

require (
	github.com/go-openapi/core/json v0.0.5 // indirect
	github.com/go-openapi/swag/conv v0.31.0 // indirect
	github.com/go-openapi/swag/pools v0.31.0 // indirect
)

replace (
	github.com/go-openapi/swag/conv => ../../conv
	github.com/go-openapi/swag/pools => ../../pools
)

go 1.26.0
