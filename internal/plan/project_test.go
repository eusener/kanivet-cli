package plan

import (
	"slices"
	"strings"
	"testing"

	"github.com/eusener/kanivet-cli/internal/catalog"
	"github.com/eusener/kanivet-cli/internal/detect"
)

func projectCatalog() *catalog.Catalog {
	c := testCatalog()
	rust := mk("rust", "languages")
	rust.Install = []catalog.Method{{Backend: "rustup", Version: "stable"}}
	c.Items["rust"] = rust
	c.Items["mise"].Shell.Init = map[string]string{"any": `eval "$(mise activate {{shell}})"`}
	return c
}

func projectSel(reqs ...ProjectReq) Selection {
	return Selection{Project: &ProjectSelection{Dir: "/w/app", PinFile: "/w/app/mise.toml", Reqs: reqs}}
}

func withStatus(st map[string]detect.ItemStatus, s detect.Status, items ...string) map[string]detect.ItemStatus {
	for _, id := range items {
		st[id] = detect.ItemStatus{ID: id, Status: s}
	}
	return st
}

func cmdStrings(s Step) []string {
	var out []string
	for _, c := range s.Cmds {
		out = append(out, c.String())
	}
	return out
}

func TestProjectRuntimeKeepsGlobal(t *testing.T) {
	c := projectCatalog()
	st := withStatus(absent(c), detect.StatusInstalled, "mise", "node")
	p, err := Build(c, linux, st, projectSel(ProjectReq{Item: "node", Version: "20", Source: ".nvmrc"}))
	if err != nil {
		t.Fatal(err)
	}
	s := step(t, p, "runtime:node@20")
	if s.Kind != KindRuntime || strings.Join(cmdStrings(s), ";") != "mise install node@20" || s.Note != ".nvmrc" {
		t.Fatalf("passo = %+v", s)
	}
	if got := ids(p); len(got) != 1 {
		t.Fatalf("só o passo do projeto (sem install global, sem shell): %v", got)
	}
}

func TestProjectRuntimeWithNodeAbsentInstallsNoGlobal(t *testing.T) {
	c := projectCatalog()
	st := withStatus(absent(c), detect.StatusInstalled, "mise")
	p, _ := Build(c, linux, st, projectSel(ProjectReq{Item: "node", Version: "20"}))
	if slices.Contains(ids(p), "install:node") {
		t.Fatalf("o projeto não instala a linha global: %v", ids(p))
	}
	step(t, p, "runtime:node@20")
}

func TestProjectInstallsMiseFirst(t *testing.T) {
	c := projectCatalog()
	p, err := Build(c, linux, absent(c), projectSel(ProjectReq{Item: "node", Version: "20"}))
	if err != nil {
		t.Fatal(err)
	}
	step(t, p, "install:mise")
	s := step(t, p, "runtime:node@20")
	if !slices.Contains(s.DependsOn, "install:mise") {
		t.Fatalf("runtime devia depender do mise: %+v", s.DependsOn)
	}
	step(t, p, ShellStepID) // o mise novo entra no shell init
	if slices.Contains(ids(p), "install:node") {
		t.Fatalf("sem install:node: %v", ids(p))
	}
}

func TestProjectRust(t *testing.T) {
	c := projectCatalog()
	st := withStatus(absent(c), detect.StatusExternal, "rust")
	p, _ := Build(c, linux, st, projectSel(ProjectReq{Item: "rust", Version: "1.82.0", Components: []string{"clippy"}}))
	s := step(t, p, "runtime:rust@1.82.0")
	if strings.Join(cmdStrings(s), ";") != "rustup toolchain install 1.82.0 --component clippy" || len(s.DependsOn) != 0 {
		t.Fatalf("passo = %+v", s)
	}
	// sem rustup: o item rust (rustup + stable) vem antes
	p, _ = Build(c, linux, absent(c), projectSel(ProjectReq{Item: "rust", Version: "1.82.0"}))
	if s := step(t, p, "runtime:rust@1.82.0"); !slices.Contains(s.DependsOn, "install:rust") {
		t.Fatalf("runtime devia depender do install:rust: %+v", s)
	}
}

func TestProjectPin(t *testing.T) {
	c := projectCatalog()
	st := withStatus(absent(c), detect.StatusInstalled, "mise")
	p, _ := Build(c, linux, st, projectSel(ProjectReq{Item: "node", Version: "22", Pin: "22"}))
	s := step(t, p, "pin:node")
	if s.Kind != KindPin || strings.Join(cmdStrings(s), ";") != "mise use --path /w/app/mise.toml node@22" || s.Cmds[0].Dir != "/w/app" {
		t.Fatalf("pin = %+v", s)
	}
	if len(s.Files) != 1 || s.Files[0].Target != "/w/app/mise.toml" || !slices.Contains(s.DependsOn, "runtime:node@22") {
		t.Fatalf("pin sem backup do arquivo ou sem depender do runtime: %+v", s)
	}
}

func TestProjectPinOnlyAlreadyInstalled(t *testing.T) {
	c := projectCatalog()
	st := withStatus(absent(c), detect.StatusInstalled, "mise")
	p, _ := Build(c, linux, st, projectSel(ProjectReq{Item: "node", Pin: "20.18.1"}))
	if got := ids(p); len(got) != 1 || got[0] != "pin:node" {
		t.Fatalf("só o pin: %v", got)
	}
}

func TestProjectRustNotPinned(t *testing.T) {
	c := projectCatalog()
	p, _ := Build(c, linux, withStatus(absent(c), detect.StatusExternal, "rust"), projectSel(ProjectReq{Item: "rust", Version: "1.82.0", Pin: "1.82.0"}))
	if slices.Contains(ids(p), "pin:rust") {
		t.Fatalf("rustup não fixa no mise.toml: %v", ids(p))
	}
}

func TestProjectUnversionedItemSkipped(t *testing.T) {
	c := projectCatalog()
	c.Items["php"].Install = []catalog.Method{{Backend: "script", Inline: "true"}}
	p, _ := Build(c, linux, absent(c), projectSel(ProjectReq{Item: "php", Version: "8.3"}))
	if len(p.Skipped) != 1 || p.Skipped[0].ItemID != "php" {
		t.Fatalf("skipped = %+v", p.Skipped)
	}
}
