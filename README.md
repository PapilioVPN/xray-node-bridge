<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Xray Node Bridge">
  </picture>
  <h1>Xray Node Bridge</h1>
  <p lang="en">A Go library for connecting to Xray Node.</p>
  <p align="center">
    <strong lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</strong> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

## Installation

In your Go module, with Go 1.26.11 or newer:

```sh
go get github.com/PapilioVPN/xray-node-bridge/bridge@v0.1.0-alpha.1
```

## Usage Example

Use the private management socket with HTTP, or use Go gRPC with the separate management gRPC socket. See the [connection guide](docs/packages.md).

Run this example against a disposable Node. It starts Xray with an empty config.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/PapilioVPN/xray-node-bridge/bridge"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := bridge.New(os.Getenv("XRAY_NODE_SOCKET"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.CloseIdleConnections()

	if _, err := client.Start(ctx, bridge.StartRequest{Config: `{}`}); err != nil {
		log.Fatal(err)
	}
	info, err := client.Info(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Node version: %s\nCore version: %s\n", info.NodeVersion, info.CoreVersion)
}
```

```sh
XRAY_NODE_SOCKET=/absolute/path/to/node.sock go run .
```

## Documentation

[Packages](docs/packages.md)

See [account synchronization](docs/accounts.md), [statistics](docs/statistics.md), and [routing](docs/routing.md).

## Contributors

Read the [contributing guide](CONTRIBUTING.md).

## License

[GNU General Public License version 3](LICENSE)
