# Load Balancer - Interview Q&A / 面接 Q&A

---

## 1. Project Overview / プロジェクト概要

**Q: Can you explain what this project does?**
**Q: このプロジェクトは何をするものですか？**

A: This is an HTTP load balancer written in Go that distributes incoming client requests across multiple backend servers using a round-robin algorithm. It includes automatic health checking and failover — if a backend goes down, it is skipped and traffic is routed to healthy servers. The only external dependency is `gopkg.in/yaml.v3` for configuration parsing; everything else uses Go's standard library.

A: これはGoで書かれたHTTPロードバランサーです。ラウンドロビンアルゴリズムを使って、クライアントからのリクエストを複数のバックエンドサーバーに分散します。自動ヘルスチェックとフェイルオーバー機能を備えており、バックエンドがダウンした場合はスキップされ、正常なサーバーにトラフィックが転送されます。外部依存は設定解析用の `gopkg.in/yaml.v3` のみで、他は全てGoの標準ライブラリを使用しています。

---

## 2. Architecture / アーキテクチャ

**Q: Walk me through the architecture of this project.**
**Q: このプロジェクトのアーキテクチャを説明してください。**

```
Client Request
      |
      v
LoadBalancer (implements http.Handler)
      |
      v
ServerPool (round-robin selection via atomic counter)
      |
      v
Backend 1 / Backend 2 / Backend 3  (each with ReverseProxy + alive status)
      |
      v
HealthChecker (background goroutine, periodic TCP checks)
```

A: The project is split into 6 packages under `internal/`:

| Package | Responsibility |
|---------|---------------|
| `config` | Loads YAML configuration |
| `server` | `Backend` struct — holds URL, alive status (with RWMutex), and a ReverseProxy |
| `pool` | `ServerPool` — manages backends, round-robin selection, health check execution |
| `proxy` | Creates `httputil.ReverseProxy` with correct Host header |
| `balancer` | `LoadBalancer` — implements `http.Handler`, delegates to ServerPool |
| `health` | `Checker` — background goroutine with `time.Ticker` for periodic health checks |

A: プロジェクトは `internal/` 配下の6つのパッケージに分割されています：

| パッケージ | 責務 |
|---------|------|
| `config` | YAML設定の読み込み |
| `server` | `Backend`構造体 — URL、alive状態（RWMutex付き）、ReverseProxyを保持 |
| `pool` | `ServerPool` — バックエンド管理、ラウンドロビン選択、ヘルスチェック実行 |
| `proxy` | 正しいHostヘッダー付きの `httputil.ReverseProxy` を生成 |
| `balancer` | `LoadBalancer` — `http.Handler`を実装し、ServerPoolに委譲 |
| `health` | `Checker` — `time.Ticker`による定期ヘルスチェック用バックグラウンドgoroutine |

---

## 3. Why Round-Robin? / なぜラウンドロビン？

**Q: Why did you choose round-robin? What are its pros and cons?**
**Q: なぜラウンドロビンを選んだのですか？長所と短所は？**

A:

**Pros / 長所:**
- Simple to implement and understand / 実装・理解がシンプル
- Fair distribution when backends have equal capacity / バックエンドの性能が同等の場合、均等に分散できる
- Predictable behavior / 動作が予測可能
- Lock-free implementation possible with atomic counter / アトミックカウンターでロックフリー実装が可能

**Cons / 短所:**
- Doesn't account for server load or response time / サーバー負荷や応答時間を考慮しない
- Not ideal when backends have different capacities / バックエンドの性能が異なる場合は不向き
- Long-running requests can cause uneven load / 長時間リクエストで負荷が偏る可能性がある

**Better alternatives for production / 本番環境向けの代替案:**
- **Weighted Round-Robin** / 重み付きラウンドロビン — backends with more resources get more requests / リソースの多いバックエンドに多くリクエストを送る
- **Least Connections** / 最少接続 — routes to the backend with fewest active connections / アクティブ接続数が最も少ないバックエンドに転送
- **IP Hash** / IPハッシュ — same client always hits the same backend (sticky sessions) / 同一クライアントは常に同じバックエンドにアクセス

---

## 4. Concurrency & Thread Safety / 並行性とスレッドセーフティ

**Q: How do you handle concurrency? Why `sync/atomic` instead of `sync.Mutex`?**
**Q: 並行性はどのように処理していますか？なぜ `sync.Mutex` ではなく `sync/atomic` を使用したのですか？**

A: Two concurrency mechanisms are used:

1. **`atomic.AddUint64`** for the round-robin counter (`pool.go:27`)
   - Lock-free, extremely fast
   - Multiple goroutines (handling concurrent HTTP requests) can safely increment without blocking each other
   - A `Mutex` here would create a bottleneck under high concurrency

2. **`sync.RWMutex`** for each Backend's `Alive` field (`backend.go:16-28`)
   - `RLock` for reads (many concurrent requests checking status) — multiple readers allowed simultaneously
   - `Lock` for writes (health checker updating status) — exclusive access
   - This is optimal because reads are far more frequent than writes

A: 2つの並行性メカニズムを使用しています：

1. **`atomic.AddUint64`** — ラウンドロビンカウンター用（`pool.go:27`）
   - ロックフリーで非常に高速
   - 複数のgoroutine（同時HTTPリクエスト処理）が互いをブロックせず安全にインクリメント可能
   - ここで `Mutex` を使うと高並行性時にボトルネックになる

2. **`sync.RWMutex`** — 各Backendの `Alive` フィールド用（`backend.go:16-28`）
   - `RLock`で読み取り（多数の同時リクエストがステータスを確認）— 複数の読み取りが同時に可能
   - `Lock`で書き込み（ヘルスチェッカーがステータスを更新）— 排他的アクセス
   - 読み取りが書き込みよりはるかに頻繁なため、これが最適

---

## 5. Health Checking / ヘルスチェック

**Q: How does your health check work? Why TCP instead of HTTP?**
**Q: ヘルスチェックはどのように機能しますか？なぜHTTPではなくTCPですか？**

A: The `HealthChecker` runs in a background goroutine using `time.Ticker`. Every N seconds (configurable via YAML), it attempts a TCP connection (`net.DialTimeout`) to each backend with a 5-second timeout.

- **TCP check**: Just verifies the server is reachable and accepting connections
- **HTTP check**: Would verify the application is actually responding correctly (e.g., `GET /health` returning 200)

TCP was chosen for simplicity, but HTTP-level checks would be more robust in production — a server could accept TCP connections but have a crashed application process.

A: `HealthChecker` は `time.Ticker` を使ってバックグラウンドgoroutineで実行されます。N秒ごと（YAMLで設定可能）に、各バックエンドへ5秒タイムアウトでTCP接続（`net.DialTimeout`）を試みます。

- **TCPチェック**: サーバーが到達可能で接続を受け付けているかのみ確認
- **HTTPチェック**: アプリケーションが実際に正しく応答しているか確認（例：`GET /health` が200を返す）

シンプルさのためにTCPを選択しましたが、本番環境ではHTTPレベルのチェックがより堅牢です。TCPは受け付けるがアプリケーションプロセスがクラッシュしている可能性もあります。

**Follow-up: Your config has `health_check_path` but it's unused. Why?**
**追加質問: 設定に `health_check_path` がありますが未使用です。なぜですか？**

A: Good catch. The config struct defines it for future use — the plan is to upgrade from TCP-level to HTTP-level health checks using that path. This is an intentional extensibility point.

A: 良い指摘です。設定構造体は将来の使用のために定義しています。TCPレベルからHTTPレベルのヘルスチェックへアップグレードする計画があり、そのパスを使用する予定です。これは意図的な拡張ポイントです。

---

## 6. Reverse Proxy & Host Header / リバースプロキシとHostヘッダー

**Q: Why do you override the Host header in your reverse proxy?**
**Q: なぜリバースプロキシでHostヘッダーを上書きするのですか？**

```go
rp.Director = func(r *http.Request) {
    originalDirector(r)
    r.Host = target.Host  // This line
}
```

A: Go's `httputil.NewSingleHostReverseProxy` sets `r.URL.Host` but does **not** update `r.Host`. Many backend servers use the Host header for:

- **Virtual hosting** — serving different content based on Host / 仮想ホスティング — Hostに基づいて異なるコンテンツを提供
- **Routing** — internal routing decisions / ルーティング — 内部のルーティング判断
- **SSL/TLS** — certificate validation / SSL/TLS — 証明書の検証
- **Security** — rejecting requests with unexpected Host values / セキュリティ — 予期しないHost値のリクエストを拒否

Without this fix, the backend would receive the load balancer's Host (`localhost:8080`) instead of its own, which could cause routing failures or 404 errors.

この修正がないと、バックエンドはロードバランサーのHost（`localhost:8080`）を自身のHostの代わりに受け取り、ルーティング失敗や404エラーの原因になります。

---

## 7. http.Handler Interface / http.Handlerインターフェース

**Q: Why does LoadBalancer implement `http.Handler`?**
**Q: なぜLoadBalancerは `http.Handler` を実装しているのですか？**

A: `http.Handler` is Go's standard interface for anything that handles HTTP requests:

```go
type Handler interface {
    ServeHTTP(ResponseWriter, *Request)
}
```

By implementing it, the `LoadBalancer` can be passed directly to `http.ListenAndServe()` and is composable with any Go HTTP middleware, routers, or other tooling. This is idiomatic Go — favoring interfaces over inheritance.

A: `http.Handler` はHTTPリクエストを処理するもの全てに対するGoの標準インターフェースです。これを実装することで、`LoadBalancer` を `http.ListenAndServe()` に直接渡すことができ、あらゆるGoのHTTPミドルウェアやルーターと組み合わせ可能になります。これはGoのイディオム的な設計です — 継承よりインターフェースを優先します。

---

## 8. What happens when all backends are down? / 全バックエンドがダウンした場合は？

**Q: What happens if every backend is unhealthy?**
**Q: すべてのバックエンドが不健全な場合、何が起こりますか？**

A: `GetNextValidPeer()` iterates through all backends, finds none alive, and returns `nil`. The `LoadBalancer.ServeHTTP()` then returns **HTTP 503 Service Unavailable** to the client. The health checker continues running in the background, and once a backend recovers, it gets marked alive and traffic resumes automatically.

A: `GetNextValidPeer()` が全バックエンドを走査し、生存しているものが見つからず `nil` を返します。`LoadBalancer.ServeHTTP()` はクライアントに **HTTP 503 Service Unavailable** を返します。ヘルスチェッカーはバックグラウンドで動作し続け、バックエンドが復旧すると自動的にaliveに戻され、トラフィックが再開されます。

---

## 9. Goroutine Leak / goroutineリーク

**Q: Is there a goroutine leak in the health checker? How would you fix it?**
**Q: ヘルスチェッカーにgoroutineリークはありますか？どう修正しますか？**

A: Yes. The `Checker.Start()` spawns a goroutine that runs forever with no way to stop it:

```go
go func() {
    for {
        select {
        case <-ticker.C:
            c.Pool.HealthCheck()
        }
    }
}()
```

To fix this, add a `context.Context` or a `done` channel:

```go
func (c *Checker) Start(ctx context.Context) {
    ticker := time.NewTicker(c.Interval)
    go func() {
        defer ticker.Stop()
        for {
            select {
            case <-ticker.C:
                c.Pool.HealthCheck()
            case <-ctx.Done():
                return
            }
        }
    }()
}
```

This allows graceful shutdown — a critical production concern.

A: はい。`Checker.Start()` は停止する方法がないgoroutineを起動しています。修正するには `context.Context` または `done` チャネルを追加します。これによりグレースフルシャットダウンが可能になります — 本番環境では重要な要件です。

---

## 10. Graceful Shutdown / グレースフルシャットダウン

**Q: How would you implement graceful shutdown?**
**Q: グレースフルシャットダウンをどのように実装しますか？**

A: Currently `http.ListenAndServe` blocks until a fatal error. For graceful shutdown:

```go
srv := &http.Server{Addr: addr, Handler: lb}

// Listen for OS signals
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

go func() {
    if err := srv.ListenAndServe(); err != http.ErrServerClosed {
        log.Fatal(err)
    }
}()

<-quit
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
srv.Shutdown(ctx) // Waits for in-flight requests to finish
```

This ensures in-flight requests complete before the process exits, preventing dropped connections.

A: 現在 `http.ListenAndServe` は致命的エラーまでブロックします。グレースフルシャットダウンには `http.Server` の `Shutdown()` メソッドを使い、OSシグナル（SIGINT, SIGTERM）を待ち受けます。これにより、処理中のリクエストが完了してからプロセスが終了し、接続の切断を防ぎます。

---

## 11. What would you improve? / 改善点は？

**Q: If you had more time, what would you add or change?**
**Q: もっと時間があれば、何を追加・変更しますか？**

| Improvement | Why |
|-------------|-----|
| HTTP-level health checks | TCP only checks connectivity, not application health / TCPは接続性のみ確認、アプリケーションの正常性は未確認 |
| Graceful shutdown with `context.Context` | Clean process termination / クリーンなプロセス終了 |
| Weighted round-robin / Least connections | Handle heterogeneous backend capacities / 異なる性能のバックエンドに対応 |
| Retry logic with circuit breaker | Retry failed requests on another backend / 失敗リクエストを別バックエンドで再試行 |
| Metrics & logging (Prometheus) | Observability for production / 本番環境の可観測性 |
| Rate limiting | Protect backends from overload / バックエンドを過負荷から保護 |
| TLS termination | Handle HTTPS at the load balancer / ロードバランサーでHTTPSを処理 |
| Connection pooling | Reuse backend connections for performance / パフォーマンス向上のため接続再利用 |
| Unit tests | Ensure correctness and prevent regressions / 正確性の保証とリグレッション防止 |

---

## 12. How is this different from Nginx / HAProxy? / Nginx / HAProxyとの違いは？

**Q: How does your load balancer compare to Nginx or HAProxy?**
**Q: あなたのロードバランサーはNginxやHAProxyと比べてどうですか？**

A: This is a learning project that demonstrates core concepts. Production load balancers like Nginx/HAProxy additionally provide:

- Multiple LB algorithms (least-conn, IP hash, weighted, etc.)
- SSL/TLS termination
- Connection pooling and keep-alive management
- Advanced health checks (HTTP, gRPC, custom scripts)
- Request buffering and caching
- Rate limiting and access control
- Hot configuration reload without downtime
- Sticky sessions
- Logging, metrics, and tracing integration

The value of this project is understanding the **fundamentals** — how round-robin works, how reverse proxying works, how concurrent health checking works — which are the building blocks of those production systems.

A: これはコアコンセプトを示す学習プロジェクトです。Nginx/HAProxyなどの本番用ロードバランサーは上記の多くの追加機能を備えています。このプロジェクトの価値は、ラウンドロビンの仕組み、リバースプロキシの仕組み、並行ヘルスチェックの仕組みという**基礎**を理解することにあります。これらは本番システムの構成要素です。

---

## 13. Potential Edge Cases & Bugs / エッジケースとバグの可能性

**Q: Can you identify any bugs or edge cases in this code?**
**Q: このコードにバグやエッジケースはありますか？**

1. **Atomic counter overflow** — `uint64` will eventually wrap around (~18 quintillion). In practice this is not a problem, but modular arithmetic handles it safely.
   **アトミックカウンターのオーバーフロー** — `uint64` はいずれラップアラウンドします（約1800京）。実用上問題ないですが、剰余演算で安全に処理されます。

2. **No error handler on ReverseProxy** — If a backend accepts the connection but then fails mid-response, the default error behavior applies. A custom `ErrorHandler` on the ReverseProxy would allow retry on another backend.
   **ReverseProxyにエラーハンドラがない** — バックエンドが接続を受け入れた後にレスポンス途中で失敗した場合、デフォルトのエラー動作が適用されます。カスタム `ErrorHandler` で別バックエンドへのリトライが可能になります。

3. **Race between health check and request routing** — A backend could be marked alive, then go down between the check and actual request forwarding. This is inherent to distributed systems (the check is always slightly stale).
   **ヘルスチェックとリクエストルーティング間の競合** — バックエンドがaliveと判定された後、チェックと実際のリクエスト転送の間にダウンする可能性。これは分散システムに固有の問題です（チェックは常にわずかに古い情報）。

4. **Health checker goroutine never stops** — As discussed in Q9, no shutdown mechanism.
   **ヘルスチェッカーのgoroutineが停止しない** — Q9で議論した通り、シャットダウンメカニズムがありません。

---

## 14. Design Patterns Used / 使用したデザインパターン

**Q: What design patterns did you use?**
**Q: どのデザインパターンを使用しましたか？**

| Pattern | Where | Why |
|---------|-------|-----|
| **Strategy** | `LoadBalancer` delegates to `ServerPool` for backend selection | Algorithm can be swapped without changing the handler / ハンドラーを変更せずアルゴリズムを交換可能 |
| **Decorator** | `proxy.go` wraps `httputil.ReverseProxy`'s Director | Adds Host header fix without modifying original / 元を変更せずHostヘッダー修正を追加 |
| **Observer** | Health checker monitors backends and updates status | Decouples monitoring from request handling / 監視とリクエスト処理を分離 |
| **Interface-based polymorphism** | `http.Handler` interface | Standard Go composition pattern / 標準的なGo合成パターン |

---

## 15. System Design Follow-ups / システム設計の追加質問

**Q: How would you scale this load balancer itself?**
**Q: このロードバランサー自体をどうスケールしますか？**

A: The load balancer itself is a single point of failure. To scale:

- **DNS-based load balancing** — multiple LB instances behind DNS round-robin
- **Active-Passive failover** — use a floating IP (e.g., keepalived with VRRP)
- **Active-Active** — multiple LB instances with shared state (e.g., via etcd/consul for backend registry)

A: ロードバランサー自体が単一障害点です。スケールするには：
- **DNSベースの負荷分散** — DNS ラウンドロビンの背後に複数のLBインスタンス
- **アクティブ-パッシブフェイルオーバー** — フローティングIP（例：keepalivedとVRRP）を使用
- **アクティブ-アクティブ** — 共有状態を持つ複数のLBインスタンス（例：etcd/consulによるバックエンドレジストリ）

**Q: What's the difference between L4 and L7 load balancing? Which is yours?**
**Q: L4とL7のロードバランシングの違いは？あなたのはどちらですか？**

A:
- **L4 (Transport layer)** — Routes based on IP/TCP info. Faster, but no content awareness. / IP/TCP情報に基づいてルーティング。高速だがコンテンツを認識しない。
- **L7 (Application layer)** — Routes based on HTTP content (URL path, headers, cookies). More flexible. / HTTPコンテンツ（URLパス、ヘッダー、Cookie）に基づいてルーティング。より柔軟。

This project is **L7** — it operates at the HTTP level, inspects requests, and uses `httputil.ReverseProxy` for HTTP-aware forwarding.

このプロジェクトは**L7**です。HTTPレベルで動作し、リクエストを検査し、`httputil.ReverseProxy` でHTTP対応の転送を行います。
