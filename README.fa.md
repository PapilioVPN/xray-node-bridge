<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Xray Node Bridge">
  </picture>
  <h1>Xray Node Bridge</h1>
  <p lang="fa" dir="rtl">کتابخانهٔ Go برای اتصال به Xray Node.</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <strong lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</strong> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

<div dir="rtl" lang="fa">

## نصب

در ماژول Go خود، با Go 1.26.11 یا جدیدتر اجرا کنید.

```sh
go get github.com/PapilioVPN/xray-node-bridge/bridge@v0.1.0-alpha.1
```

## نمونهٔ استفاده

می‌توانید از سوکت مدیریتی HTTP یا سوکت جداگانهٔ gRPC استفاده کنید. [راهنمای اتصال](docs/packages.md) را ببینید.

نمونه را روی یک Node آزمایشی اجرا کنید. Xray را با کانفیگ خالی راه می‌اندازد.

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

## مستندات

[پکیج‌ها](docs/packages.md)

مستندات [همگام‌سازی حساب‌ها](docs/accounts.md)، [آمار](docs/statistics.md) و [مسیریابی](docs/routing.md) را ببینید.

## مشارکت

[راهنمای مشارکت](CONTRIBUTING.md) را بخوانید.

## مجوز

[GNU General Public License version 3](LICENSE)

</div>
