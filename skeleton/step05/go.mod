module example.com/secureapp

go 1.27.4

require example.com/securestring v1.0.1

require (
	example.com/securemem v1.0.1 // indirect
	example.com/securestring-gen v1.0.0 // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/google/capslock v0.3.4 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	golang.org/x/mod v0.41.0 // indirect
	golang.org/x/sync v0.23.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/tools v0.51.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

tool (
	example.com/securestring-gen
	github.com/google/capslock/cmd/capslock
)
