<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Xray Node Bridge">
  </picture>
  <h1>Xray Node Bridge</h1>
  <p lang="en">The Go client for the Xray Node management API.</p>
  <p><a href="#quickstart">Quickstart</a> · <a href="CONTRIBUTING.md">Contributing</a> · <strong lang="en">English</strong> · <a href="README.fa.md" lang="fa">فارسی</a></p>
</div>

<a name="quickstart"></a>

## Quickstart

With Go 1.26.11 or newer, add this checkout to your application's Go module.
The Bridge is not published yet.

```sh
go mod edit -replace github.com/PapilioVPN/xray-node-bridge=/absolute/path/to/xray-node-bridge
go get github.com/PapilioVPN/xray-node-bridge@v0.0.0
```

Save this as `main.go`. Run `XRAY_NODE_SOCKET=/absolute/path/to/node.sock go run .`
against a started Xray Node daemon. The example prints `false` until the
managed Xray process starts.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	xraynode "github.com/PapilioVPN/xray-node-bridge"
)

func main() {
	client, err := xraynode.New(os.Getenv("XRAY_NODE_SOCKET"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.CloseIdleConnections()

	info, err := client.BaseInfo(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(info.Started)
}
```

The client provides `Start`, `BaseInfo`, `Stop`, and `Logs` over the daemon's
private Unix socket. Close each log stream when done. After a lost Start reply,
check BaseInfo before making a new request.

See [statistics](docs/statistics.md) for traffic reads and resets, online addresses, latency, and host and engine samples.

See [account synchronization](docs/accounts.md) for live changes and full snapshots.

See [routing](docs/routing.md) for the typed rule, route-test, and balancer calls.

## License

[GNU General Public License version 3](LICENSE)
