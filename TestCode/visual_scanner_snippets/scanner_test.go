package visualscannersnippets

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// Exercise the snippets actually rendered by the standard-library visual cards.
func TestPublishedScannerErrors(t *testing.T) {
	pages := []string{
		"docs/index.html",
		"圖解筆記3/golang-visual-course.html",
		"圖解筆記3-4整合/index.html",
		"圖解筆記3-4整合/golang-complete-visual-course.html",
	}
	template := regexp.MustCompile("`(func ScanLines\\(r io.Reader\\) error [^`]*)`")
	dir := t.TempDir()
	write := func(name, source string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module snippet.test/scanner\n\ngo 1.22\n")
	for i, page := range pages {
		data, err := os.ReadFile(filepath.Join("..", "..", page))
		if err != nil {
			t.Fatal(err)
		}
		matches := template.FindAllStringSubmatch(string(data), -1)
		if len(matches) != 1 {
			t.Fatalf("%s: expected unique ScanLines snippet", page)
		}
		id := fmt.Sprint(i)
		code := strings.NewReplacer(`\n`, "\n", `\t`, "\t", "func ScanLines(", "func ScanLines"+id+"(").Replace(matches[0][1])
		write("guide"+id+".go", "package scanner\nimport (\"bufio\"; \"fmt\"; \"io\")\n"+code+"\n")
	}
	write("scanner_test.go", `package scanner
import ("bufio";"errors";"io";"os";"strings";"testing")
var readerFault = errors.New("synthetic reader fault")
type failingReader struct{}
func (failingReader) Read([]byte)(int,error) { return 0,readerFault }

func capture(t *testing.T, run func() error) (string,error) {
 t.Helper()
 file,e:=os.CreateTemp(t.TempDir(),"stdout"); if e!=nil { t.Fatal(e) }; defer file.Close()
 old:=os.Stdout;os.Stdout=file
 err:=func()error{defer func(){os.Stdout=old}();return run()}()
 if _,e:=file.Seek(0,0);e!=nil{t.Fatal(e)}
 raw,e:=io.ReadAll(file);if e!=nil{t.Fatal(e)}
 return string(raw),err
}
func TestPages(t *testing.T) {
 for i,scan:=range []func(io.Reader)error{ScanLines0,ScanLines1,ScanLines2,ScanLines3} {
  for _,tc:=range []struct{name string; reader func()io.Reader; want string; wantErr error}{
   {"empty",func()io.Reader{return strings.NewReader("")},"",nil},
   {"eof",func()io.Reader{return strings.NewReader("first\nlast\n")},"first\nlast\n",nil},
   {"unterminated",func()io.Reader{return strings.NewReader("first\nlast")},"first\nlast\n",nil},
   {"oversize",func()io.Reader{return strings.NewReader("first\n"+strings.Repeat("x",70*1024)+"\nlast\n")},"first\n",bufio.ErrTooLong},
   {"reader_fault",func()io.Reader{return io.MultiReader(strings.NewReader("first\n"),failingReader{})},"first\n",readerFault},
   {"immediate_fault",func()io.Reader{return failingReader{}},"",readerFault},
  } {
   got,err:=capture(t,func()error{return scan(tc.reader())})
   if got!=tc.want || !errors.Is(err,tc.wantErr) { t.Fatalf("page %d %s output %q error %v want %q / %v",i,tc.name,got,err,tc.want,tc.wantErr) }
   if tc.wantErr!=nil && !strings.Contains(err.Error(),"scan lines:") {t.Fatalf("page %d %s needs operation context: %v",i,tc.name,err)}
  }
 }
}
`)
	name := "go"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	cmd := exec.Command(filepath.Join(runtime.GOROOT(), "bin", name), "test", "-count=1", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GO111MODULE=on", "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off", "GOFLAGS=-buildvcs=false")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("published scanner snippets failed: %v\n%s", err, out)
	}
}
