<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Xray Node Bridge">
  </picture>
  <h1>Xray Node Bridge</h1>
  <p lang="fa" dir="rtl">کلاینت Go برای رابط مدیریتی Xray Node.</p>
  <p><a href="#quickstart">شروع سریع</a> · <a href="CONTRIBUTING.md">مشارکت</a> · <a href="README.md" lang="en">English</a> · <strong lang="fa">فارسی</strong></p>
</div>

<div dir="rtl" lang="fa">

<a name="quickstart"></a>

## شروع سریع

با Go 1.26.11 یا جدیدتر، این نسخهٔ محلی را به ماژول Go برنامه اضافه کنید.
Bridge هنوز منتشر نشده است.

```sh
go mod edit -replace github.com/PapilioVPN/xray-node-bridge=/absolute/path/to/xray-node-bridge
go get github.com/PapilioVPN/xray-node-bridge@v0.0.0
```

این نمونه را در `main.go` ذخیره کنید و در حالی که سرویس Xray Node در حال
اجراست، دستور `XRAY_NODE_SOCKET=/absolute/path/to/node.sock go run .` را بزنید.
پیش از شروع فرایند مدیریت‌شدهٔ Xray، نمونه `false` چاپ می‌کند.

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

کلاینت از طریق سوکت خصوصی یونیکس سرویس، `Start`، `BaseInfo`، `Stop` و
`Logs` را در دسترس می‌گذارد. جریان لاگ را پس از استفاده ببندید. اگر پاسخ
Start نرسید، قبل از درخواست جدید وضعیت را با BaseInfo بررسی کنید.

برای خواندن و بازنشانی ترافیک، آدرس‌های آنلاین، تأخیر و آمار میزبان و هسته، [مستند آمار](docs/statistics.md) را ببینید.

برای تغییر زنده و جایگزینی کامل حساب‌ها، [مستند همگام‌سازی کاربران](docs/accounts.md) را ببینید.

فراخوانی‌های تایپ‌شدهٔ قواعد، آزمون مسیر و متعادل‌کننده‌ها در [مستند مسیریابی](docs/routing.md) آمده‌اند.

## مجوز

[GNU General Public License version 3](LICENSE)

</div>
