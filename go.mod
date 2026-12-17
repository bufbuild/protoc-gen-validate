module github.com/envoyproxy/protoc-gen-validate

go 1.26.0

require (
	github.com/iancoleman/strcase v0.3.0
	github.com/lyft/protoc-gen-star/v2 v2.3.0
	golang.org/x/net v0.65.0
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/spf13/afero v1.15.0 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
)

retract [v0.6.9, v0.6.12] // Published accidentally
