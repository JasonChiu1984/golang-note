import { readFileSync, mkdtempSync, writeFileSync, rmSync } from "node:fs";
import { runInNewContext } from "node:vm";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { spawnSync } from "node:child_process";

const html = readFileSync(process.argv[2] ?? new URL("../docs/index.html", import.meta.url), "utf8");
const start = html.indexOf("    function buildSyntaxExamples(");
const end = html.indexOf("\n    const examples200", start);
const groupsStart = html.indexOf("    const syntaxExampleGroups = [");
const groupsEnd = html.indexOf("    const caseCategories", groupsStart);
if (start < 0 || end < 0 || groupsStart < 0 || groupsEnd < 0) {
  throw new Error("Worker example generator not found");
}
const selectExample = process.env.CHECK_OLD_HELPER === "1"
  ? 'workerPoolRateLimitCode("102", "rate limiter ticker", 1);'
  : 'buildSyntaxExamples().find(item => item.title === "rate limit ticker").code;';
const displayedCode = runInNewContext(
  html.slice(groupsStart, groupsEnd) + html.slice(start, end) + "\n" + selectExample,
  {}, { timeout: 1000 },
);
const goExample = displayedCode.replace(/RunCase\d+/g, "RunCase102");
const src = `package review
import ("context"; "errors"; "fmt"; "testing"; "time")

type Job func(context.Context) error
func handleJob(ctx context.Context, job Job) error { return job(ctx) }

${goExample}

func TestIdleCancel(t *testing.T) {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    jobs := make(chan Job)
    defer close(jobs)
    out := make(chan error, 1)
    go func(){out <- RunCase102(ctx, jobs, time.Hour)}()
    cancel()
    select {
    case err := <-out:
        if !errors.Is(err, context.Canceled) { t.Fatalf("got %v, want context.Canceled", err) }
    case <-time.After(150 * time.Millisecond):
        t.Fatal("idle queue ignores cancellation")
    }
}

func TestCancelAfterReceive(t *testing.T) {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    jobs := make(chan Job)
    defer close(jobs)
    out := make(chan error, 1)
    go func(){out <- RunCase102(ctx,jobs,time.Hour)}()
    called := make(chan struct{},1)
    select {
    case jobs <- func(context.Context) error {called <- struct{}{};return nil}:
    case <-time.After(time.Second): t.Fatal("did not receive work")
    }
    cancel()
    select {
    case err := <-out: if !errors.Is(err, context.Canceled) { t.Fatalf("got %v",err) }
    case <-time.After(time.Second): t.Fatal("did not cancel while waiting for tick")
    }
    if len(called) != 0 {t.Fatal("called handler after cancellation")}
}

func TestClosedAndBufferedInput(t *testing.T) {
    q := make(chan Job, 1)
    count := 0
    q <- func(context.Context) error {count++;return nil}
    close(q)
    if err := RunCase102(context.Background(),q,time.Nanosecond); err != nil || count != 1 {
        t.Fatalf("count=%d err=%v",count,err)
    }
    if err := RunCase102(context.Background(),q,time.Hour); err != nil || count != 1 {
        t.Fatalf("closed queue processed a zero value job: count=%d err=%v",count,err)
    }
}

func TestInvalidInterval(t *testing.T) {
    if err := RunCase102(context.Background(),nil,0); err == nil { t.Fatal("missing configuration error") }
}

func TestHandlerError(t *testing.T) {
    q := make(chan Job,1)
    want := errors.New("handler failed")
    q <- func(context.Context) error {return want}
    close(q)
    if err := RunCase102(context.Background(),q,time.Nanosecond); !errors.Is(err,want) {
        t.Fatalf("handler error was not wrapped: %v",err)
    }
}
`;

const dir = mkdtempSync(join(tmpdir(), "worker-ticker-"));
try {
  writeFileSync(join(dir, "ticker_test.go"), src);
  const result = spawnSync(process.env.GO_BINARY ?? "go",
    ["test", "-race", "-count=10", "-timeout=15s", "-run", process.env.GO_TEST_FILTER ?? ".", "ticker_test.go"],
    { cwd: dir, timeout: 180000, stdio: "inherit",
      env: { ...process.env, GOTOOLCHAIN: "local", GO111MODULE: "off", GOFLAGS: "", GOWORK: "off" } });
  if (result.error) throw result.error;
  process.exitCode = result.status ?? 1;
} finally {
  rmSync(dir, { recursive: true, force: true });
}
