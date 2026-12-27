module yumebox/override-wasi

go 1.27.5

require (
	github.com/tetratelabs/wazero v1.12.0
	yumebox/profileyaml v0.0.0
)

require (
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/sys v0.44.0 // indirect
)

replace yumebox/profileyaml => ../yaml
