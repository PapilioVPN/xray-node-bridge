# Contributing to Xray Node Bridge

Own the independently importable Go client for Xray Node. The daemon owns the operation and wire contract. The client owns typed requests and results and the lifetime of resources it creates. It does not import server implementation or connect directly to Xray Core.

Before proposing an operation, show the caller, one owner, the inputs and
observable result, and the native operation it uses. Keep Go code in small
ordinary packages and keep tests beside the code they verify. A completed
change should explain how to reproduce its behavior.

Run `go test -race ./...` and `go vet ./...`. Set `XRAY_NODE_TEST_BINARY` and
`XRAY_TEST_BINARY` to absolute paths to verify the real daemon and native core.
