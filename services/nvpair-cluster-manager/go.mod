module nvpair-cluster-manager

go 1.26.0

require (
	eapnoob v0.0.0-00010101000000-000000000000
	github.com/stretchr/testify v1.12.1
	nvpair-shared v0.0.0-00010101000000-000000000000
)

require (
	github.com/Microsoft/go-winio v0.6.4 // indirect
	github.com/cenkalti/backoff v2.2.1+incompatible // indirect
	github.com/grandcat/zeroconf v1.0.0 // indirect
	github.com/miekg/dns v1.1.74 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

replace nvpair-shared => ../shared

replace eapnoob => ../eap-noob
