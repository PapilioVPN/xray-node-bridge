<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Xray Node Bridge">
  </picture>
  <h1>Xray Node Bridge</h1>
  <p lang="ru">Библиотека Go для подключения к Xray Node.</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <strong lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</strong> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

## Установка

В вашем модуле Go с версией 1.26.11 или новее:

```sh
go get github.com/PapilioVPN/xray-node-bridge/bridge@v0.1.0-alpha.2
```

## Пример использования

Доступны отдельные Unix-сокеты для HTTP и gRPC. См. [подключение](docs/packages.md).

Запускайте пример на тестовой ноде. Он запускает Xray с пустой конфигурацией.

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

## Документация

[Пакеты](docs/packages.md)

См. [синхронизацию учётных записей](docs/accounts.md), [статистику](docs/statistics.md) и [маршрутизацию](docs/routing.md).

## Участие в проекте

Прочитайте [руководство для участников](CONTRIBUTING.md).

## Лицензия

[GNU General Public License version 3](LICENSE)
