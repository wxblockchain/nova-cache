# nova-cache

In-memory and Redis caching and rate limiting for Go.

```sh
go get github.com/china-wanxiang-blockchain/nova-cache@v0.2.0
```

[使用说明](docs/readme.md)

Redis 集成测试使用独立测试实例。运行 `go test ./...` 前可设置 `NOVA_TEST_REDIS_ADDR`，如需认证可设置 `NOVA_TEST_REDIS_PASSWORD`。这些变量仅用于测试。

## License

Licensed under the [Apache License, Version 2.0](LICENSE). See [NOTICE](NOTICE) for attribution.
