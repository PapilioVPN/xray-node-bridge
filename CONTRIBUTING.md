# Contributing to Xray Node Bridge

Own the independently importable Go client for Xray Node. The daemon owns the operation and wire contract. The client owns typed requests and results and the lifetime of resources it creates. It does not import server implementation or connect directly to Xray Core.

Before proposing an operation, show the caller, one owner, the inputs and
observable result, and the native operation it uses. Keep Go code in small
ordinary packages and keep unit tests beside their owners. Tests that consume the public
module and start real processes live in `integration/`. A completed
change should explain how to reproduce its behavior.

Run `go test -race ./...` and `go vet ./...`. Set `XRAY_NODE_TEST_BINARY` and
`XRAY_TEST_BINARY` to absolute paths to verify the real daemon and native core.
Set `HOST_NODE_TEST_BINARY` to include the Main Node integration.
