# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

货主端下单直接用不了了，一提交就断连，订舱列表也整个打不开。

```
$ curl -sS -X POST localhost:58594/api/v1/voyages -d @voyage.json
http_code=201
$ curl -sS -X POST localhost:58594/api/v1/storage-locations -d '{"zone":"DG-A","capacity":4}'
http_code=201

$ curl -sS -X POST localhost:58594/api/v1/bookings -d @booking.json
curl: (52) Empty reply from server
http_code=000

$ curl -sS localhost:58594/api/v1/bookings
curl: (52) Empty reply from server
http_code=000

$ curl -sS localhost:58594/api/v1/bookings/BK-3
curl: (52) Empty reply from server
http_code=000

$ curl -sS localhost:58594/api/v1/voyages/VY-1/capacity
{"voyage_id":"VY-1","available_dg":4,"available_gen":4,"holds_dg":0,"waitlist_length":0,...}
http_code=200

$ curl -sS localhost:58594/api/v1/health
{"status":"ok"}
http_code=200
```

服务端日志只有这么一行：

```
http: panic serving 192.168.215.1:36417: runtime error: invalid memory address or nil pointer dereference
```

航次、堆存位、健康检查都好好的，就是订舱相关的读写全断。而且看起来单子其实是建进去了，只是响应发不出来——之后连列表都打不开，我们没法确认到底建了几条，运营完全瞎了。

货代把危包证和装箱清单交上来之后的单子是能查的；卡住的是「刚下单、还没交单据」这一段，而这恰恰是每一票的第一步。

帮我修好，让还没提交装箱清单的订舱也能正常返回详情和列表（申报重量按 0 报），交过清单的按清单明细汇总重量。已有测试跑一遍不要有回归。

## 含 Bug 版本

- 仓库：11DingKing/go-a1047b-t013-03
- 仓库地址：https://github.com/11DingKing/go-a1047b-t013-03.git
- parent SHA：fa35916f2ec97af0583f94f6075c21003c4b3183

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-a1047b-t013-03.git bug-repro
cd bug-repro
git checkout --detach fa35916f2ec97af0583f94f6075c21003c4b3183
go test ./internal/httpapi/ -run "TestBookingDetailBeforeDocumentsSubmitted|TestBookingListBeforeDocumentsSubmitted|TestBookingWeightAfterDocumentsSubmitted|TestBookingListMixedDocumentStates|TestBookingWeightWithEmptyPackingList" -count=1 -timeout=120s
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/httpapi/ -run "TestBookingDetailBeforeDocumentsSubmitted|TestBookingListBeforeDocumentsSubmitted|TestBookingWeightAfterDocumentsSubmitted|TestBookingListMixedDocumentStates|TestBookingWeightWithEmptyPackingList" -count=1 -timeout=120s
2026/08/17 04:04:05 http: panic serving 127.0.0.1:55768: runtime error: invalid memory address or nil pointer dereference
goroutine 21 [running]:
net/http.(*conn).serve.func1()
	/usr/local/go/src/net/http/server.go:1897 +0xbd
panic({0x7afee0?, 0xb48020?})
	/usr/local/go/src/runtime/panic.go:860 +0x13a
arcticexpress/internal/domain.(*PackingList).TotalWeight(...)
	/app/internal/domain/cargo.go:50
arcticexpress/internal/httpapi.toBookingResp(_)
	/app/internal/httpapi/handler.go:125 +0x30
arcticexpress/internal/httpapi.(*Handler).createBooking(0x5f697674040, {0x84db20, 0x5f6976b1680}, 0x5f6976d88c0)
	/app/internal/httpapi/handler.go:201 +0x216
net/http.HandlerFunc.ServeHTTP(0x5f6976160c0?, {0x84db20?, 0x5f6976b1680?}, 0x5f69785db20?)
	/usr/local/go/src/net/http/server.go:2284 +0x29
net/http.(*ServeMux).ServeHTTP(0x423dc5?, {0x84db20, 0x5f6976b1680}, 0x5f6976d88c0)
	/usr/local/go/src/net/http/server.go:2826 +0x1c7
net/http.serverHandler.ServeHTTP({0x84c788?}, {0x84db20?, 0x5f6976b1680?}, 0x1?)
	/usr/local/go/src/net/http/server.go:3309 +0x8e
net/http.(*conn).serve(0x5f697762240, {0x84e110, 0x5f697725230})
	/usr/local/go/src/net/http/server.go:2067 +0x690
created by net/http.(*Server).Serve in goroutine 6
	/usr/local/go/src/net/http/server.go:3462 +0x485
--- FAIL: TestBookingDetailBeforeDocumentsSubmitted (0.04s)
    packing_weight_test.go:76: do: Post "http://127.0.0.1:36343/api/v1/bookings": EOF
2026/08/17 04:04:05 http: panic serving 127.0.0.1:42888: runtime error: invalid memory address or nil pointer dereference
goroutine 38 [running]:
net/http.(*conn).serve.func1()
	/usr/local/go/src/net/http/server.go:1897 +0xbd
panic({0x7afee0?, 0xb48020?})
	/usr/local/go/src/runtime/panic.go:860 +0x13a
arcticexpress/internal/domain.(*PackingList).TotalWeight(...)
	/app/internal/domain/cargo.go:50
arcticexpress/internal/httpapi.toBookingResp(_)
	/app/internal/httpapi/handler.go:125 +0x30
arcticexpress/internal/httpapi.(*Handler).createBooking(0x5f6978141a0, {0x84db20, 0x5f697831c20}, 0x5f69783da40)
	/app/internal/httpapi/handler.go:201 +0x216
net/http.HandlerFunc.ServeHTTP(0x5f697908000?, {0x84db20?, 0x5f697831c20?}, 0x5f69780fb20?)
	/usr/local/go/src/net/http/server.go:2284 +0x29
net/http.(*ServeMux).ServeHTTP(0x423dc5?, {0x84db20, 0x5f697831c20}, 0x5f69783da40)
	/usr/local/go/src/net/http/server.go:2826 +0x1c7
net/http.serverHandler.ServeHTTP({0x84c788?}, {0x84db20?, 0x5f697831c20?}, 0x1?)
	/usr/local/go/src/net/http/server.go:3309 +0x8e
net/http.(*conn).serve(0x5f697804480, {0x84e110, 0x5f697867320})
	/usr/local/go/src/net/http/server.go:2067 +0x690
created by net/http.(*Server).Serve in goroutine 36
	/usr/local/go/src/net/http/server.go:3462 +0x485
--- FAIL: TestBookingListBeforeDocumentsSubmitted (0.00s)
    packing_weight_test.go:98: do: Post "http://127.0.0.1:43411/api/v1/bookings": EOF
2026/08/17 04:04:05 http: panic serving 127.0.0.1:55652: runtime error: invalid memory address or nil pointer dereference
goroutine 53 [running]:
net/http.(*conn).serve.func1()
	/usr/local/go/src/net/http/server.go:1897 +0xbd
panic({0x7afee0?, 0xb48020?})
	/usr/local/go/src/runtime/panic.go:860 +0x13a
arcticexpress/internal/domain.(*PackingList).TotalWeight(...)
	/app/internal/domain/cargo.go:50
arcticexpress/internal/httpapi.toBookingResp(_)
	/app/internal/httpapi/handler.go:125 +0x30
arcticexpress/internal/httpapi.(*Handler).createBooking(0x5f697892040, {0x84db20, 0x5f697831e00}, 0x5f6979423c0)
	/app/internal/httpapi/handler.go:201 +0x216
net/http.HandlerFunc.ServeHTTP(0x5f6978d4000?, {0x84db20?, 0x5f697831e00?}, 0x5f69780bb20?)
	/usr/local/go/src/net/http/server.go:2284 +0x29
net/http.(*ServeMux).ServeHTTP(0x423dc5?, {0x84db20, 0x5f697831e00}, 0x5f6979423c0)
	/usr/local/go/src/net/http/server.go:2826 +0x1c7
net/http.serverHandler.ServeHTTP({0x84c788?}, {0x84db20?, 0x5f697831e00?}, 0x1?)
	/usr/local/go/src/net/http/server.go:3309 +0x8e
net/http.(*conn).serve(0x5f697880360, {0x84e110, 0x5f697884de0})
	/usr/local/go/src/net/http/server.go:2067 +0x690
created by net/http.(*Server).Serve in goroutine 51
	/usr/local/go/src/net/http/server.go:3462 +0x485
--- FAIL: TestBookingWeightAfterDocumentsSubmitted (0.00s)
    packing_weight_test.go:117: do: Post "http://127.0.0.1:38633/api/v1/bookings": EOF
2026/08/17 04:04:05 http: panic serving 127.0.0.1:52456: runtime error: invalid memory address or nil pointer dereference
goroutine 66 [running]:
net/http.(*conn).serve.func1()
	/usr/local/go/src/net/http/server.go:1897 +0xbd
panic({0x7afee0?, 0xb48020?})
	/usr/local/go/src/runtime/panic.go:860 +0x13a
arcticexpress/internal/domain.(*PackingList).TotalWeight(...)
	/app/internal/domain/cargo.go:50
arcticexpress/internal/httpapi.toBookingResp(_)
	/app/internal/httpapi/handler.go:125 +0x30
arcticexpress/internal/httpapi.(*Handler).createBooking(0x5f697814660, {0x84db20, 0x5f69795fb30}, 0x5f697943540)
	/app/internal/httpapi/handler.go:201 +0x216
net/http.HandlerFunc.ServeHTTP(0x5f697908c00?, {0x84db20?, 0x5f69795fb30?}, 0x5f69780bb20?)
	/usr/local/go/src/net/http/server.go:2284 +0x29
net/http.(*ServeMux).ServeHTTP(0x423dc5?, {0x84db20, 0x5f69795fb30}, 0x5f697943540)
	/usr/local/go/src/net/http/server.go:2826 +0x1c7
net/http.serverHandler.ServeHTTP({0x84c788?}, {0x84db20?, 0x5f69795fb30?}, 0x1?)
	/usr/local/go/src/net/http/server.go:3309 +0x8e
net/http.(*conn).serve(0x5f6978050e0, {0x84e110, 0x5f6979411a0})
	/usr/local/go/src/net/http/server.go:2067 +0x690
created by net/http.(*Server).Serve in goroutine 48
	/usr/local/go/src/net/http/server.go:3462 +0x485
--- FAIL: TestBookingListMixedDocumentStates (0.00s)
    packing_weight_test.go:158: do: Post "http://127.0.0.1:39475/api/v1/bookings": EOF
2026/08/17 04:04:05 http: panic serving 127.0.0.1:45924: runtime error: invalid memory address or nil pointer dereference
goroutine 74 [running]:
net/http.(*conn).serve.func1()
	/usr/local/go/src/net/http/server.go:1897 +0xbd
panic({0x7afee0?, 0xb48020?})
	/usr/local/go/src/runtime/panic.go:860 +0x13a
arcticexpress/internal/domain.(*PackingList).TotalWeight(...)
	/app/internal/domain/cargo.go:50
arcticexpress/internal/httpapi.toBookingResp(_)
	/app/internal/httpapi/handler.go:125 +0x30
arcticexpress/internal/httpapi.(*Handler).createBooking(0x5f6978149c0, {0x84db20, 0x5f697981860}, 0x5f697992a00)
	/app/internal/httpapi/handler.go:201 +0x216
net/http.HandlerFunc.ServeHTTP(0x5f697909800?, {0x84db20?, 0x5f697981860?}, 0x5f69780bb20?)
	/usr/local/go/src/net/http/server.go:2284 +0x29
net/http.(*ServeMux).ServeHTTP(0x423dc5?, {0x84db20, 0x5f697981860}, 0x5f697992a00)
	/usr/local/go/src/net/http/server.go:2826 +0x1c7
net/http.serverHandler.ServeHTTP({0x84c788?}, {0x84db20?, 0x5f697981860?}, 0x1?)
	/usr/local/go/src/net/http/server.go:3309 +0x8e
net/http.(*conn).serve(0x5f6978058c0, {0x84e110, 0x5f69798e8a0})
	/usr/local/go/src/net/http/server.go:2067 +0x690
created by net/http.(*Server).Serve in goroutine 72
	/usr/local/go/src/net/http/server.go:3462 +0x485
--- FAIL: TestBookingWeightWithEmptyPackingList (0.00s)
    packing_weight_test.go:198: do: Post "http://127.0.0.1:46791/api/v1/bookings": EOF
FAIL
FAIL	arcticexpress/internal/httpapi	0.100s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/httpapi/ -run "TestBookingDetailBeforeDocumentsSubmitted|TestBookingListBeforeDocumentsSubmitted|TestBookingWeightAfterDocumentsSubmitted|TestBookingListMixedDocumentStates|TestBookingWeightWithEmptyPackingList" -count=1 -timeout=120s
2026/08/17 04:04:45 http: panic serving 127.0.0.1:50734: runtime error: invalid memory address or nil pointer dereference
goroutine 34 [running]:
net/http.(*conn).serve.func1()
	/usr/local/go/src/net/http/server.go:1897 +0xac
panic({0x347ba0?, 0x6cb080?})
	/usr/local/go/src/runtime/panic.go:860 +0x12c
arcticexpress/internal/domain.(*PackingList).TotalWeight(...)
	/app/internal/domain/cargo.go:50
arcticexpress/internal/httpapi.toBookingResp(_)
	/app/internal/httpapi/handler.go:125 +0x28
arcticexpress/internal/httpapi.(*Handler).createBooking(0x17c55cb34400, {0x3e53c8, 0x17c55cbb00f0}, 0x17c55cbbd2c0)
	/app/internal/httpapi/handler.go:201 +0x12c
net/http.HandlerFunc.ServeHTTP(0x17c55cb28180?, {0x3e53c8?, 0x17c55cbb00f0?}, 0x17c55cbddad0?)
	/usr/local/go/src/net/http/server.go:2284 +0x38
net/http.(*ServeMux).ServeHTTP(0x10?, {0x3e53c8, 0x17c55cbb00f0}, 0x17c55cbbd2c0)
	/usr/local/go/src/net/http/server.go:2826 +0x190
net/http.serverHandler.ServeHTTP({0x3e4088?}, {0x3e53c8?, 0x17c55cbb00f0?}, 0x1?)
	/usr/local/go/src/net/http/server.go:3309 +0xb0
net/http.(*conn).serve(0x17c55cc98090, {0x3e5a08, 0x17c55cc82120})
	/usr/local/go/src/net/http/server.go:2067 +0x55c
created by net/http.(*Server).Serve in goroutine 22
	/usr/local/go/src/net/http/server.go:3462 +0x37c
--- FAIL: TestBookingDetailBeforeDocumentsSubmitted (0.00s)
    packing_weight_test.go:76: do: Post "http://127.0.0.1:39935/api/v1/bookings": EOF
2026/08/17 04:04:45 http: panic serving 127.0.0.1:35916: runtime error: invalid memory address or nil pointer dereference
goroutine 55 [running]:
net/http.(*conn).serve.func1()
	/usr/local/go/src/net/http/server.go:1897 +0xac
panic({0x347ba0?, 0x6cb080?})
	/usr/local/go/src/runtime/panic.go:860 +0x12c
arcticexpress/internal/domain.(*PackingList).TotalWeight(...)
	/app/internal/domain/cargo.go:50
arcticexpress/internal/httpapi.toBookingResp(_)
	/app/internal/httpapi/handler.go:125 +0x28
arcticexpress/internal/httpapi.(*Handler).createBooking(0x17c55cb94320, {0x3e53c8, 0x17c55cbb1d10}, 0x17c55cd343c0)
	/app/internal/httpapi/handler.go:201 +0x12c
net/http.HandlerFunc.ServeHTTP(0x17c55cd28000?, {0x3e53c8?, 0x17c55cbb1d10?}, 0x17c55cb8fad0?)
	/usr/local/go/src/net/http/server.go:2284 +0x38
net/http.(*ServeMux).ServeHTTP(0x10?, {0x3e53c8, 0x17c55cbb1d10}, 0x17c55cd343c0)
	/usr/local/go/src/net/http/server.go:2826 +0x190
net/http.serverHandler.ServeHTTP({0x3e4088?}, {0x3e53c8?, 0x17c55cbb1d10?}, 0x1?)
	/usr/local/go/src/net/http/server.go:3309 +0xb0
net/http.(*conn).serve(0x17c55cb84870, {0x3e5a08, 0x17c55cbe7950})
	/usr/local/go/src/net/http/server.go:2067 +0x55c
created by net/http.(*Server).Serve in goroutine 53
	/usr/local/go/src/net/http/server.go:3462 +0x37c
--- FAIL: TestBookingListBeforeDocumentsSubmitted (0.00s)
    packing_weight_test.go:98: do: Post "http://127.0.0.1:36569/api/v1/bookings": EOF
2026/08/17 04:04:45 http: panic serving 127.0.0.1:35252: runtime error: invalid memory address or nil pointer dereference
goroutine 26 [running]:
net/http.(*conn).serve.func1()
	/usr/local/go/src/net/http/server.go:1897 +0xac
panic({0x347ba0?, 0x6cb080?})
	/usr/local/go/src/runtime/panic.go:860 +0x12c
arcticexpress/internal/domain.(*PackingList).TotalWeight(...)
	/app/internal/domain/cargo.go:50
arcticexpress/internal/httpapi.toBookingResp(_)
	/app/internal/httpapi/handler.go:125 +0x28
arcticexpress/internal/httpapi.(*Handler).createBooking(0x17c55cb946a0, {0x3e53c8, 0x17c55cc0d680}, 0x17c55cc34780)
	/app/internal/httpapi/handler.go:201 +0x12c
net/http.HandlerFunc.ServeHTTP(0x17c55cd28c00?, {0x3e53c8?, 0x17c55cc0d680?}, 0x17c55cb8fad0?)
	/usr/local/go/src/net/http/server.go:2284 +0x38
net/http.(*ServeMux).ServeHTTP(0x10?, {0x3e53c8, 0x17c55cc0d680}, 0x17c55cc34780)
	/usr/local/go/src/net/http/server.go:2826 +0x190
net/http.serverHandler.ServeHTTP({0x3e4088?}, {0x3e53c8?, 0x17c55cc0d680?}, 0x1?)
	/usr/local/go/src/net/http/server.go:3309 +0xb0
net/http.(*conn).serve(0x17c55cb62480, {0x3e5a08, 0x17c55cc3ecc0})
	/usr/local/go/src/net/http/server.go:2067 +0x55c
created by net/http.(*Server).Serve in goroutine 61
	/usr/local/go/src/net/http/server.go:3462 +0x37c
--- FAIL: TestBookingWeightAfterDocumentsSubmitted (0.00s)
    packing_weight_test.go:117: do: Post "http://127.0.0.1:35951/api/v1/bookings": EOF
2026/08/17 04:04:45 http: panic serving 127.0.0.1:41580: runtime error: invalid memory address or nil pointer dereference
goroutine 5 [running]:
net/http.(*conn).serve.func1()
	/usr/local/go/src/net/http/server.go:1897 +0xac
panic({0x347ba0?, 0x6cb080?})
	/usr/local/go/src/runtime/panic.go:860 +0x12c
arcticexpress/internal/domain.(*PackingList).TotalWeight(...)
	/app/internal/domain/cargo.go:50
arcticexpress/internal/httpapi.toBookingResp(_)
	/app/internal/httpapi/handler.go:125 +0x28
arcticexpress/internal/httpapi.(*Handler).createBooking(0x17c55cb94980, {0x3e53c8, 0x17c55cd5f680}, 0x17c55cd35cc0)
	/app/internal/httpapi/handler.go:201 +0x12c
net/http.HandlerFunc.ServeHTTP(0x17c55cd29800?, {0x3e53c8?, 0x17c55cd5f680?}, 0x17c55cb91ad0?)
	/usr/local/go/src/net/http/server.go:2284 +0x38
net/http.(*ServeMux).ServeHTTP(0x10?, {0x3e53c8, 0x17c55cd5f680}, 0x17c55cd35cc0)
	/usr/local/go/src/net/http/server.go:2826 +0x190
net/http.serverHandler.ServeHTTP({0x3e4088?}, {0x3e53c8?, 0x17c55cd5f680?}, 0x1?)
	/usr/local/go/src/net/http/server.go:3309 +0xb0
net/http.(*conn).serve(0x17c55cae4090, {0x3e5a08, 0x17c55cade0c0})
	/usr/local/go/src/net/http/server.go:2067 +0x55c
created by net/http.(*Server).Serve in goroutine 67
	/usr/local/go/src/net/http/server.go:3462 +0x37c
--- FAIL: TestBookingListMixedDocumentStates (0.00s)
    packing_weight_test.go:158: do: Post "http://127.0.0.1:40417/api/v1/bookings": EOF
2026/08/17 04:04:45 http: panic serving 127.0.0.1:43902: runtime error: invalid memory address or nil pointer dereference
goroutine 31 [running]:
net/http.(*conn).serve.func1()
	/usr/local/go/src/net/http/server.go:1897 +0xac
panic({0x347ba0?, 0x6cb080?})
	/usr/local/go/src/runtime/panic.go:860 +0x12c
arcticexpress/internal/domain.(*PackingList).TotalWeight(...)
	/app/internal/domain/cargo.go:50
arcticexpress/internal/httpapi.toBookingResp(_)
	/app/internal/httpapi/handler.go:125 +0x28
arcticexpress/internal/httpapi.(*Handler).createBooking(0x17c55cb347e0, {0x3e53c8, 0x17c55cd8b3b0}, 0x17c55cda2000)
	/app/internal/httpapi/handler.go:201 +0x12c
net/http.HandlerFunc.ServeHTTP(0x17c55cb28d80?, {0x3e53c8?, 0x17c55cd8b3b0?}, 0x17c55cb8fad0?)
	/usr/local/go/src/net/http/server.go:2284 +0x38
net/http.(*ServeMux).ServeHTTP(0x10?, {0x3e53c8, 0x17c55cd8b3b0}, 0x17c55cda2000)
	/usr/local/go/src/net/http/server.go:2826 +0x190
net/http.serverHandler.ServeHTTP({0x3e4088?}, {0x3e53c8?, 0x17c55cd8b3b0?}, 0x1?)
	/usr/local/go/src/net/http/server.go:3309 +0xb0
net/http.(*conn).serve(0x17c55cb62b40, {0x3e5a08, 0x17c55cd900f0})
	/usr/local/go/src/net/http/server.go:2067 +0x55c
created by net/http.(*Server).Serve in goroutine 29
	/usr/local/go/src/net/http/server.go:3462 +0x37c
--- FAIL: TestBookingWeightWithEmptyPackingList (0.00s)
    packing_weight_test.go:198: do: Post "http://127.0.0.1:45623/api/v1/bookings": EOF
FAIL
FAIL	arcticexpress/internal/httpapi	0.009s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试与全量回归在 linux/amd64、linux/arm64 双架构下均通过。
刚创建、尚未提交装箱清单的订舱：创建接口返回 201，详情与列表接口正常返回，has_packing_list=false 且 packing_weight_kg=0。
提交装箱清单后 packing_weight_kg 等于各明细「数量 × 单件重量」之和（例如 3×250 + 2×125.5 = 1001）。
列表中同时存在已交单据与未交单据的订舱时都能正确返回各自的申报重量。
装箱清单为空明细时申报重量为 0。
不得放宽或删除既有断言，不得改测试来迁就实现。
