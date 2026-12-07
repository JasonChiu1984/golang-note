# 06. 併發程式設計

Go 的招牌能力是併發。重點不是「開很多 goroutine」，而是「清楚管理生命週期、資料所有權與取消」。

## goroutine

```go
go func() {
	fmt.Println("run in background")
}()
```

goroutine 很便宜，但不是免費。大量 goroutine 仍然要有邊界。

## channel

```go
jobs := make(chan int)

go func() {
	jobs <- 1
	close(jobs)
}()

for job := range jobs {
	fmt.Println(job)
}
```

| Channel 類型 | 說明 |
|---|---|
| unbuffered | 傳送與接收同步 |
| buffered | 容量內可暫存 |
| receive-only | `<-chan T` |
| send-only | `chan<- T` |

## select

等待一筆工作或取消。關閉且排空的通道也能立即接收，但會回傳元素零值和 `ok == false`；如果不檢查 `ok`，就可能把假的 `0` 當工作處理。

```go
// 本片段需匯入 context 和 errors。
var errJobsClosed = errors.New("jobs channel closed")

func handleNext(ctx context.Context, jobs <-chan int, handle func(int)) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case job, ok := <-jobs:
		if !ok {
			return errJobsClosed
		}
		handle(job)
		return nil
	}
}
```

```mermaid
flowchart TD
  A["select 等待"] -->|取消| B["取消錯誤"]
  A -->|接收| C{"ok？"}
  C -->|是| D["處理"]
  C -->|否| E["已關閉"]
```

- `ok == true`：收到傳送端送出的值，包含合法的 `0`，也包含關閉後尚未排空的資料。
- `ok == false`：通道已關閉且排空，不呼叫 `handle`。
- 工作和取消同時就緒時，`select` 不會優先處理寫在前面的分支。這段程式未承諾取消優先，也不會自動中斷已開始的 `handle`。

參考：[Go 規格：select](https://go.dev/ref/spec#Select_statements) 與 [通道接收](https://go.dev/ref/spec#Receive_operator)。

## sync primitives

| 工具 | 用途 |
|---|---|
| `sync.WaitGroup` | 等一組 goroutine 完成 |
| `sync.Mutex` / `RWMutex` | 保護共享資料（多讀少寫用 RWMutex） |
| `sync.Once` | 保證只執行一次（如 singleton 初始化） |
| `sync.OnceValues` | (Go 1.21+) 只執行一次並回傳值/錯誤 |
| `sync.Map` | 併發安全的 map（適合讀多寫少，如快取） |
| `sync.Pool` | 物件池，減輕 GC 壓力（Chapter 10 詳述） |
| `sync/atomic` | 低階無鎖 (Lock-free) 原子操作 |

### `sync.OnceValues` (Go 1.21+)

實務上初始化常會回傳結果或錯誤，過去需要 `sync.Once` 搭配外部變數，現在更簡潔：

```go
var loadConfig = sync.OnceValues(func() (*Config, error) {
	// 讀取檔案、解析 JSON 等耗時且只需一次的操作
	return parseConfig()
})

// 任何 goroutine 呼叫，都只會執行一次
cfg, err := loadConfig()
```

### `sync.Map` vs `map` + `sync.Mutex`

| 比較 | 一般 `map` + `Mutex` | `sync.Map` |
|---|---|---|
| 寫入效能 | 寫入很快 | 寫入較慢（底層設計複雜） |
| 讀取效能 | 有 lock 競爭 | 讀取極快（特定情況無鎖） |
| 型別安全 | 強型別（如 `map[string]int`） | 弱型別（`any`，需斷言） |
| 最佳場景 | **大部分情況** | **讀多寫少**（如 cache）、key 不重疊的併發寫入 |

### `sync/atomic` (無鎖操作)

當只需要保護單一數字或指標時，用 atomic 比 Mutex 輕量非常多。Go 1.19+ 引入了泛型風格的 atomic，更好用：

```go
var counter atomic.Int64 // Go 1.19+ 語法

// 併發安全的加法
counter.Add(1)

// 安全的讀取
fmt.Println(counter.Load())
```

## Worker pool

```go
func worker(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		results <- job * 2
	}
}
```

```mermaid
flowchart LR
  A["jobs"] --> B["worker 1"]
  A --> C["worker 2"]
  A --> D["worker 3"]
  B --> E["results"]
  C --> E
  D --> E
```

## context cancellation

```go
// 1. 建立帶有 timeout 的 context
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel() // 重要：離開作用域時提早釋放資源

// 2. 傳給會耗時的操作（如 HTTP 請求、DB 查詢）
req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
```

### Context Tree (取消的傳遞)

箭頭由父層指向衍生的子層。父層取消會往下傳，子層取消不會往上傳。即使 `WithValue` 本身不回傳取消函式，也會沿用父層的取消訊號。

```mermaid
flowchart TD
  A["A：Background()"] --> B["B：WithTimeout(A)"]
  B --> C["C：WithValue(B)"]
  C --> D["D：WithCancel(C)"]
  D --> E["E：WithDeadline(D)"]
  style B stroke:#f66,stroke-width:2px
  style D stroke:#f66,stroke-width:2px
  style E stroke:#f66,stroke-width:2px
```

- **B 逾時**：C、D、E 都沿父子關係收到取消，A 不受影響。
- **先手動取消 D**：只有 D 與其子層 E 取消，A、B、C 不受影響。
- **E 要求較晚的期限**：不能延長 B 的期限；若 E 要求較早的期限，E 可以先逾時。
- **例外是 `WithoutCancel`**：保留父層的值，但不繼承期限或取消訊號；有需要時重新設定逾時。

參考：[Go 標準庫 `context` 的取消、期限與值](https://pkg.go.dev/context)。

### Context 的四大核心 API (Go 1.7+)

| API | 用途 | 說明 |
|---|---|---|
| `WithCancel` | 手動取消 | 回傳 `cancel` func，呼叫即取消該 ctx 及其子節點 |
| `WithTimeout` | 超時取消 | 相對時間（例如：3 秒後取消） |
| `WithDeadline` | 定時取消 | 絕對時間（例如：晚上 12 點取消） |
| `WithValue` | 傳遞請求範圍資料 | 例如 TraceID、User Token。**絕對不要用來傳遞可選參數！** |

### Context 現代進階 API (Go 1.20+)

隨著 Go 發展，Context 生態系加入了兩個極度重要的功能，解決了過去的痛點：

| API | 版本 | 解決的痛點 |
|---|---|---|
| `WithCancelCause` | **1.20** | **取消原因追蹤**：以前只知道 `context canceled`，現在可以附帶具體的 `error`。<br>透過 `context.Cause(ctx)` 取得。 |
| `WithoutCancel` | **1.21** | **剝離取消信號**：保留原 ctx 的 Value，但移除 Cancel/Timeout。<br>背景任務仍須另設 timeout、錯誤處理與服務關機等待；重要工作應使用持久化 queue。 |

```go
// 1. context.Cause 範例 (Go 1.20+)
ctx, cancel := context.WithCancelCause(context.Background())
cancel(errors.New("db connection failed"))

fmt.Println(ctx.Err())           // "context canceled" (相容舊版)
fmt.Println(context.Cause(ctx))  // "db connection failed" (精確原因)

// 2. context.WithoutCancel 範例 (Go 1.21+)
func handleRequest(w http.ResponseWriter, r *http.Request) {
	// r.Context() 會在 request 結束時被自動 cancel
	
	// 若想在背景寫入 audit log，不能直接傳 r.Context()
	// 舊解法：傳 context.Background() (會遺失 TraceID 等 Value)
	// 新解法：WithoutCancel 保留 Value 但不受 HTTP 結束影響
	bgCtx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 3*time.Second)
	go func() {
		defer cancel()
		writeAuditLog(bgCtx, "user_login")
	}() // 教學簡例；正式 audit 工作應有可靠 queue 與 shutdown 管理
	w.Write([]byte("ok"))
}
```

> **工程經驗：WithValue Anti-Pattern**
> 新手常把參數塞進 context.Value，導致函式簽章看不出依賴，且失去編譯期型別檢查。
> **正確做法**：`WithValue` 只用來放「即使沒有也不影響核心業務邏輯」的資料，如 TraceID、Logger、Auth 狀態。

## Goroutine 排程模型：GMP

Go runtime 用 GMP 模型排程 goroutine，這是理解併發效能的基礎。

```mermaid
flowchart TD
  subgraph "OS"
    M1["M: OS Thread 1"]
    M2["M: OS Thread 2"]
  end
  subgraph "Go Runtime"
    P1["P: Processor 1"]
    P2["P: Processor 2"]
    P1 --> M1
    P2 --> M2
    G1["G: goroutine"] --> P1
    G2["G: goroutine"] --> P1
    G3["G: goroutine"] --> P2
    G4["G: goroutine"] --> P2
  end
  GQ["Global Run Queue"] -.-> P1
  GQ -.-> P2
```

| 元件 | 全名 | 說明 |
|---|---|---|
| **G** | Goroutine | 使用者的併發單位，初始 stack 僅 2-8 KB |
| **M** | Machine | 對應 OS thread，執行 goroutine 的實體 |
| **P** | Processor | 邏輯處理器，數量 = `GOMAXPROCS`；Linux 的容器感知規則見下方小節 |

| 關鍵行為 | 說明 |
|---|---|
| Work stealing | P 的 local queue 空了，會從其他 P 偷任務 |
| Preemptive scheduling | Go 1.14+ 支持非合作式搶占 |
| Goroutine stack growth | 初始小 stack，需要時自動擴展（連續 stack） |
| `runtime.Gosched()` | 手動讓出 CPU 時間片 |

## Channel 進階模式

### Fan-out / Fan-in

```mermaid
flowchart TD
  SRC["輸入"] --> W1["W1"]
  SRC --> W2["W2"]
  SRC --> W3["W3"]
  W1 --> MERGE["合併"]
  W2 --> MERGE
  W3 --> MERGE
  MERGE --> OUT["輸出"]
```

```go
// Fan-out：沿用前面 Worker pool 小節的 worker；workers 須大於 0。
func fanOut(in <-chan int, workers int) []<-chan int {
	outs := make([]<-chan int, workers)
	for i := 0; i < workers; i++ {
		out := make(chan int)
		outs[i] = out
		go func(id int, out chan<- int) {
			defer close(out)
			worker(id, in, out)
		}(i, out)
	}
	return outs
}

// Fan-in：把多個 channel 合併成一個
func fanIn(channels ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}(ch)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
```

圖中 W1 至 W3 是三個 worker。上例每個 worker 讀取同一個輸入，但各自寫入、關閉自己的輸出。用 `fanIn(fanOut(in, 3)...)` 同時合併並讀取三路輸出；哪個 worker 先完成不保證，因此不能依賴合併後的跨通道順序。

這裡的 `fanIn` 是**必須讀到輸出關閉**的最小版本：呼叫端要持續讀取 `out`，所有上游則要在送完後關閉各自的輸入。若呼叫端只取一筆就離開，仍有資料時，轉送 goroutine 會卡在 `out <- v`，等候它的關閉 goroutine 也無法完成。

如果需求允許提早停止，請改用 [Go 官方的可取消 pipeline](https://go.dev/blog/pipelines#explicit-cancellation)。使用同一個取消訊號，讓可能等待輸入或輸出的每一層都能退出，再由唯一的關閉者等轉送者結束後關閉 `out`。不要用固定緩衝大小掩蓋未讀完的資料，也不要由消費者關閉 `out`。

### Pipeline

每個 stage 是獨立 goroutine，透過 channel 串接：

```go
func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

// 使用：generate → square → 消費
for v := range square(generate(1, 2, 3)) {
	fmt.Println(v) // 1, 4, 9
}
```

### Done Channel Pattern

用關閉 channel 廣播取消信號。接收端仍要檢查工作通道的 `ok`，不能把關閉後讀到的零值當成新工作：

```go
done := make(chan struct{})

go func() {
	defer close(done)
	// 觸發取消的邏輯
}()

// 多個 goroutine 監聽
select {
case <-done:
	return
case result, ok := <-work:
	if !ok {
		return // work 已關閉且排空
	}
	process(result)
}
```

只有擁有 `done` 的一方負責關閉它一次；監聽者只接收。工作已就緒時，取消不保證先被選中。

### Semaphore（限制併發數）

```go
sem := make(chan struct{}, 10) // 最多 10 個併發

for _, task := range tasks {
	sem <- struct{}{} // 獲取 token
	go func(t Task) {
		defer func() { <-sem }() // 釋放 token
		process(t)
	}(task)
}
```

## `errgroup`：首錯傳遞與合作式取消

`golang.org/x/sync/errgroup` 是獨立 module，不是標準庫。`Wait()` 等所有已啟動工作返回，回傳第一個非 nil error，不會彙整全部錯誤。

```go
import "golang.org/x/sync/errgroup"

g, ctx := errgroup.WithContext(context.Background())

for _, url := range urls {
	g.Go(func() error {
		return fetch(ctx, url)
	})
}

if err := g.Wait(); err != nil {
	log.Fatal(err) // 回傳第一個錯誤
}
```

| 比較 | `sync.WaitGroup` | `errgroup.Group` |
|---|---|---|
| 錯誤處理 | 需要額外 channel 或 mutex | 內建，回傳第一個 error |
| Context 取消 | 手動管理 | `WithContext` 取消衍生 context；工作須配合才能結束 |
| 限制併發 | 手動實作 semaphore | `g.SetLimit(n)` |
| 適合場景 | 不需要錯誤回報 | 需要知道是否有任一 goroutine 失敗 |

`WithContext` 的衍生 context 也會在 `Wait()` 成功返回時被取消，不要拿它做下一階段工作。`SetLimit` 額滿時會阻塞 `Go` 呼叫，取消不會自動解除這個等待。需要全部錯誤時請自行儲存並用 `errors.Join`。

> **2026-11-11 增補（Go 1.27.4）**：完整的首錯、取消、所有錯誤收集、`WaitGroup.Go`、`synctest`、timer 與 leak profile 說明，見 [康乃爾併發筆記](../康乃爾筆記法/06-併發程式設計.md)與[可執行新版範例](../examples/go127/README.md)。

## 效能考量

| 問題 | 建議 |
|---|---|
| Channel vs Mutex 怎麼選？ | 傳遞資料所有權 → channel；保護共享狀態 → mutex |
| Goroutine stack 多大？ | 初始 2-8 KB，自動增長到 GB 級。但大量 goroutine 仍需注意記憶體 |
| Buffered channel 容量多少？ | 不確定就用 unbuffered；有明確批次大小才用 buffered |
| `GOMAXPROCS` 要設嗎？ | 先確認執行檔的相容預設與實際值；不要單看編譯器版本。若已啟用容器感知，通常先觀察再調整 |

### Go 1.25+ 的 container-aware `GOMAXPROCS`

Go 1.25 導入容器感知的 `GOMAXPROCS`。在 Linux 啟用時，runtime 會綜合邏輯 CPU 數、CPU affinity 和 cgroup CPU quota。這裡用的是 **CPU limit（quota）**，不是 Kubernetes 的 CPU request；`GOMAXPROCS` 也不是程序內所有 OS 執行緒的數量上限。

| 情境 | 行為與建議 |
|---|---|
| 工具鏈支援，主模組宣告 `go 1.25` 以上 | 未覆寫時，採用容器感知預設並定期重算。仍應在同一個工作負載量測 `runtime.GOMAXPROCS(0)`、延遲和 CPU throttling。 |
| 同一工具鏈，主模組仍宣告 `go 1.24` 或更早 | 相容預設為 `containermaxprocs=0`、`updatemaxprocs=0`。單純換新版編譯器重編，不會自動啟用這兩項行為。 |
| 已用環境變數或 `runtime.GOMAXPROCS(n)` 明確指定正值 | 手動值會停用自動更新。Go 1.25+ 可用 `runtime.SetDefaultGOMAXPROCS()` 回到 runtime 預設規則；`GODEBUG` 的開關仍適用。 |

本庫根目錄的 `go.mod` 仍宣告 `go 1.22`；`production-api-worker` 為取得修補後的依賴，獨立宣告 `go 1.26.11`，其 Docker builder 也以 Go 1.26.11 建置；`examples/go127` 宣告 `go 1.27.0`。判斷容器感知預設時，請看各自的主模組版本，不要只看建置工具鏈。

可從本庫根目錄檢查教學執行檔的編譯期預設，再到實際部署環境核對環境覆寫、CPU quota 與執行時設定：

```bash
go list -f '{{.DefaultGODEBUG}}' ./examples
(cd production-api-worker && go list -f '{{.DefaultGODEBUG}}' ./cmd/api-worker)
```

這兩條指令只顯示編譯期相容設定，不會量到容器 CPU quota。參考 [Go runtime：GOMAXPROCS](https://pkg.go.dev/runtime#GOMAXPROCS) 和 [GODEBUG 相容規則](https://go.dev/doc/godebug)。

## Goroutine Leak 偵測

Goroutine leak 是生產環境最常見的併發 bug 之一。

```go
// 監控方式：定期觀察 goroutine 數量
fmt.Println("goroutines:", runtime.NumGoroutine())
```

| 常見 leak 原因 | 解法 |
|---|---|
| Channel 沒有 receiver | 確保每個 send 都有對應的 receive |
| 忘記 `close(ch)` | 由 sender 負責 close |
| 沒有監聽 `ctx.Done()` | 每個長期運行的 goroutine 都要有退出路徑 |
| 等待永遠不會就緒的事件，且無退出路徑 | 加上取消或其他可證明會完成的路徑；不要用 default 忙等 |

```go
// 測試中使用 goleak 偵測
import "go.uber.org/goleak"

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}
```

## 常見錯誤

| 錯誤 | 原因 | 修正 |
|---|---|---|
| goroutine leak | channel 沒關或沒監聽 cancel | 每個 goroutine 都能因 context 結束 |
| 對 closed channel send | 關閉者不清楚 | 由 sender 負責 close |
| map concurrent write | map 非 thread-safe | 加 mutex 或集中到單一 goroutine |
| worker 無上限 | 流量一高就爆 | 用 worker pool 或 semaphore |
| loop variable capture | 閉包共用由迴圈反覆賦值的同一個變數 | 採用 Go 1.22+ 語言版本且在迴圈用 `:=` 宣告時，每輪有獨立變數。若用 `=` 重用外部變數，或套件仍採用舊語言版本，改以參數傳入當輪的值。 |

單純更新工具鏈不會改變套件的語言版本。以同一個 slice 的 `10、20、30` 為例，等迴圈結束後再執行閉包：Go 1.22+ 語言模式下，`for _, v := range values` 得 `10、20、30`，但 `var v int; for _, v = range values` 得 `30、30、30`。新規則也不會把指標所指的資料複製一份。參見[語言規格](https://go.dev/ref/spec#For_statements)與[可重跑測試](../examples/loop_capture_test.go)。

## 小練習

1. 開 3 個 worker 處理 10 個 job。
2. 加上 `context.WithTimeout`，超時就停止。
3. 用 `sync.Mutex` 保護一個計數器。
4. 實作一個 3 stage 的 pipeline：生成數字 → 平方 → 過濾偶數。
5. 用 `errgroup` 並行 fetch 3 個 URL，任一失敗就取消全部。
6. 觀察 `runtime.NumGoroutine()` 趨勢並檢查 goroutine profile；數量相同不代表沒有 leak。Go 1.27 可搭配 `goroutineleak` profile。
