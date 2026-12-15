package visualretrysnippets

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

var temporarySnippet = regexp.MustCompile("`(type temporary interface .*?retry exhausted: %w.*?})`")

func snippet(src string, pattern *regexp.Regexp, t *testing.T) string {
	t.Helper()
	found := pattern.FindStringSubmatch(src)
	if len(found) != 2 {
		t.Fatal("retry template missing")
	}
	return strings.NewReplacer(
		`\n`, "\n", `\t`, "\t", "${caseID}", "1", "${title}", "retry fixture", "${caseTitle}", `"retry fixture"`,
	).Replace(found[1])
}

func TestVisualRetrySnippets(t *testing.T) {
	paths := []string{"docs/index.html", "圖解筆記3/golang-visual-course.html", "圖解筆記3-4整合/index.html", "圖解筆記3-4整合/golang-complete-visual-course.html"}
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for i, path := range paths {
		raw, err := os.ReadFile(filepath.Join("..", "..", path))
		if err != nil {
			t.Fatal(err)
		}
		temp := snippet(string(raw), temporarySnippet, t)
		if i == 0 {
			write("guide.go", "package retry\nimport(\"context\";\"errors\";\"fmt\";\"time\")\n"+temp)
		} else {
			published, err := os.ReadFile(filepath.Join(dir, "guide.go"))
			if err != nil || !strings.HasSuffix(string(published), "\n"+temp) {
				t.Fatalf("%s has a divergent retry snippet", path)
			}
		}
	}
	write("go.mod", "module snippet.test/retry\n\ngo 1.22\n")
	write("guide_test.go", `package retry
import ("context";"errors";"strings";"testing")
type transient struct{}
func (transient) Error() string {return "busy"}
func (transient) Temporary() bool {return true}
func TestRetry(t *testing.T) {
 for name, retry := range map[string]func(context.Context,int,func(context.Context)error)error{
   "temporary":RetryTemporary,
 } {
  t.Run(name,func(t *testing.T){
   n:=0
   run:=func(context.Context)error{n++;return nil}
   if err:=retry(context.Background(),0,run);err==nil||!strings.Contains(err.Error(),"必須大於 0")||n!=0{t.Errorf("zero budget: %v, calls=%d",err,n)}
   ctx,cancel:=context.WithCancel(context.Background());cancel()
   if err:=retry(ctx,2,run);!errors.Is(err,context.Canceled)||n!=0{t.Errorf("pre-canceled: %v, calls=%d",err,n)}
   n=0
   ctx,cancel=context.WithCancel(context.Background());defer cancel()
   if err:=retry(ctx,1,func(context.Context)error{n++;cancel();return transient{}});!errors.Is(err,transient{})||n!=1{
    t.Errorf("last failure must not enter backoff: %v, calls=%d",err,n)
   }
   n=0
   ctx,cancel=context.WithCancel(context.Background());defer cancel()
   if err:=retry(ctx,2,func(context.Context)error{n++;cancel();return transient{}});!errors.Is(err,context.Canceled)||n!=1{
    t.Errorf("cancel between attempts: %v, calls=%d",err,n)
   }
   n=0
   if err:=retry(context.Background(),2,func(context.Context)error{n++;if n==1{return transient{}};return nil});err!=nil||n!=2{
    t.Fatalf("recovery: %v, calls=%d",err,n)
   }
  })
 }
 permanent:=errors.New("permanent")
 calls:=0
 if err:=RetryTemporary(context.Background(),2,func(context.Context)error{calls++;return permanent});!errors.Is(err,permanent)||calls!=1{
  t.Fatalf("permanent: %v, calls=%d",err,calls)
 }
}
`)
	goName := "go"
	if runtime.GOOS == "windows" {
		goName = "go.exe"
	}
	cmd := exec.Command(filepath.Join(runtime.GOROOT(), "bin", goName), "test", "-count=1", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off", "GOFLAGS=-buildvcs=false")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("published retry examples failed: %v\n%s", err, out)
	}
}
