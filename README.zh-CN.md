<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Xray Node Bridge">
  </picture>
  <h1>Xray Node Bridge</h1>
  <p lang="zh-CN">用于连接 Xray Node 的 Go 库。</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <strong lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</strong>
  </p>
</div>

## 安装

在使用 Go 1.26.11 或更高版本的模块中运行：

```sh
go get github.com/PapilioVPN/xray-node-bridge/bridge@v0.1.0-alpha.1
```

## 使用示例

HTTP 与 gRPC 使用各自的私有 Unix 套接字。请参阅[连接指南](docs/packages.md)。

请在测试节点上运行此示例。示例使用空配置启动 Xray。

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

## 文档

[软件包](docs/packages.md)

参阅[账户同步](docs/accounts.md)、[统计](docs/statistics.md)和[路由](docs/routing.md)。

## 参与贡献

请阅读[贡献指南](CONTRIBUTING.md)。

## 许可证

[GNU General Public License version 3](LICENSE)
