# Bridge نوشته‌شده با Go برای Xray Node

[English](README.md)

کلاینت کوچک Go برای مدیریت یک نمونهٔ Xray Node از طریق Unix socket محلی.
کلاینت اتصال‌های HTTP خود را مدیریت می‌کند. برای هر نمونه یک کلاینت بسازید
و از همان دوباره استفاده کنید.

```go
import xraynode "github.com/PapilioVPN/xray-node-bridge"

client, err := xraynode.New("/path/to/private-runtime/api.sock", "example")
if err != nil {
    return err
}
defer client.CloseIdleConnections()

state, err := client.Start(ctx)
if err != nil {
    return err
}
// Read Status after an ambiguous result. Start does not attest traffic.
_, err = client.Stop(ctx, state.ExecutionID)
return err
```

کلاینت از قرارداد چرخهٔ اجرای v1 در `docs/lifecycle.md` مخزن سرویس
استفاده می‌کند. خطای ارتباط ممکن است پس از اعمال عملیات رخ دهد. کلاینت
درخواست تغییردهنده را خودکار تکرار نمی‌کند. پاسخ خطای سرور از نوع
`*xraynode.APIError` است. این ماژول در این برش منتشر نشده است.

در Xray Node 0.1.0-alpha.4 یا جدیدتر، اگر سوکت آمار بومی تنظیم شده باشد،
`client.BackendStats(ctx)` آمار اجرای فرایند مدیریت‌شده را از همان اتصال‌ها
می‌خواند.

از Xray Node 0.1.0-alpha.5 به بعد، `client.ReadTraffic(ctx, selection)` و
`client.ResetTraffic(ctx, selection)` شمارنده‌های گروهی یا نام‌دار را از
همان کلاینت می‌گیرند. reset تأییدنشده را خودکار تکرار نکنید.

با Go 1.26.11 یا جدیدتر، `GOWORK=off go test -race ./...` را اجرا کنید. برای
تست واقعی، مسیرهای مطلق سرویس ساخته‌شده و Xray رسمی v26.11.9 را به‌ترتیب در
`XRAY_NODE_TEST_BINARY` و `XRAY_TEST_BINARY` تنظیم کنید. تست‌ها از سوکت موقت
و ترافیک loopback استفاده می‌کنند.

[مجوز عمومی همگانی گنو نسخهٔ ۳](LICENSE)
