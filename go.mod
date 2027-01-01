module github.com/mackee/cfhat-go

go 1.26.0

tool (
	github.com/mackee/go-genddl/cmd/genddl
	github.com/mackee/go-sqlla/v3/cmd/sqlla
	github.com/syumai/workers-go/cmd/workers-assets-gen
)

require (
	github.com/mackee/go-genddl v1.0.0
	github.com/mackee/go-sqlla/v3 v3.0.2
	github.com/syumai/workers-go v0.36.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/Masterminds/goutils v1.1.1 // indirect
	github.com/alecthomas/kong v1.17.0 // indirect
	github.com/gertd/go-pluralize v0.2.1 // indirect
	github.com/go-sql-driver/mysql v1.11.0 // indirect
	github.com/go-task/slim-sprig v0.0.0-20210107165309-348f09dbbbc0 // indirect
	github.com/nxadm/tail v1.4.11 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/serenize/snaker v0.0.0-20201027110005-a7ad2135616e // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)
