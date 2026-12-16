package visualprioritysnippets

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

func TestPublishedPriorityOrder(t *testing.T) {
	pages := []string{"docs/index.html", "圖解筆記3-4整合/index.html", "圖解筆記3-4整合/golang-complete-visual-course.html"}
	template := regexp.MustCompile("`(// Case #\\$\\{caseID\\}: [^`]*type Case\\$\\{caseID\\}PriorityJob[^`]*)`")
	dir := t.TempDir()
	write := func(name, source string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module snippet.test/priority\n\ngo 1.22\n")
	write("job.go", "package priority\ntype Job struct{}\n")
	for i, page := range pages {
		raw, err := os.ReadFile(filepath.Join("..", "..", page))
		if err != nil {
			t.Fatal(err)
		}
		match := template.FindStringSubmatch(string(raw))
		if len(match) != 2 {
			t.Fatalf("%s: priority snippet missing", page)
		}
		id := fmt.Sprint(i + 1)
		source := strings.NewReplacer(`\n`, "\n", `\t`, "\t", "${caseID}", id, "${title}", `"priority fixture"`, "${caseTitle}", `"priority fixture"`).Replace(match[1])
		write("guide"+id+".go", "package priority\nimport \"slices\"\n"+source)
		write("guide"+id+"_test.go", fmt.Sprintf(`package priority
import ("math"; "slices"; "testing")
func TestPage%[1]s(t *testing.T) {
	jobs := []Case%[1]sPriorityJob{
		{Priority: math.MinInt}, {Priority: 0},
		{Priority: math.MaxInt}, {Priority: math.MaxInt},
	}
	out := RunCase%[1]s(jobs)
	got := []int{out[0].Priority, out[1].Priority, out[2].Priority, out[3].Priority}
	if want := []int{math.MaxInt, math.MaxInt, 0, math.MinInt}; !slices.Equal(got, want) {
		t.Fatalf("descending priorities: got %%v; want %%v", got, want)
	}
}
`, id))
	}
	name := "go"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	cmd := exec.Command(filepath.Join(runtime.GOROOT(), "bin", name), "test", "-count=1", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off", "GOFLAGS=-buildvcs=false")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("published priority snippets failed (pages in test order: %v): %v\n%s", pages, err, out)
	}
}
