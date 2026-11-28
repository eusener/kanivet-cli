package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/eusener/kanivet-cli/internal/catalog"
	"github.com/eusener/kanivet-cli/internal/platform"
	"github.com/eusener/kanivet-cli/internal/project"
	"github.com/eusener/kanivet-cli/internal/runner"
)

// projectSession usa o catálogo embutido e um projeto de verdade em disco (t.TempDir).
func projectSession(t *testing.T, responses map[string]string, files map[string]string) (*Session, string) {
	t.Helper()
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	home := filepath.Join(root, "home")
	dir := filepath.Join(root, "code", "app")
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fake := &runner.FakeRunner{Func: func(_ context.Context, cmd runner.Cmd) (runner.Result, bool) {
		if out, ok := responses[cmd.String()]; ok {
			return runner.Result{Output: out}, true
		}
		return runner.Result{ExitCode: 1}, true
	}}
	s, err := Open(Session{R: fake, Cat: c, StateDir: filepath.Join(home, ".local", "state", "kanivet-cli"),
		P:   platform.Platform{OS: platform.Linux, Arch: "amd64", Distro: "ubuntu", PkgManager: "apt", Shell: "zsh", Home: home},
		Cwd: dir, Getenv: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	return s, dir
}

func TestSessionProjectPlan(t *testing.T) {
	s, dir := projectSession(t, map[string]string{"mise --version": "mise 2026.11.14"}, map[string]string{".nvmrc": "20\n"})
	rep, err := s.Project(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	q, ok := rep.Req("node")
	if !ok || q.State != project.StateMissing || !q.Pinnable {
		t.Fatalf("node = %+v", q)
	}
	pl, err := s.ProjectPlan(context.Background(), rep, PinAll(rep))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := pl.Step("runtime:node@20"); !ok {
		t.Fatalf("sem runtime: %+v", pl.Steps)
	}
	pin, ok := pl.Step("pin:node")
	if !ok || pin.Files[0].Target != filepath.Join(dir, "mise.toml") || pin.Cmds[0].Dir != dir {
		t.Fatalf("pin = %+v", pin)
	}
	if _, ok := pl.Step("install:mise"); ok {
		t.Fatal("mise já presente não entra no plano")
	}
}

func TestSessionProjectPlanWithoutPin(t *testing.T) {
	s, _ := projectSession(t, nil, map[string]string{".nvmrc": "20\n"})
	rep, _ := s.Project(context.Background(), "")
	pl, err := s.ProjectPlan(context.Background(), rep, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := pl.Step("pin:node"); ok {
		t.Fatal("sem pin não grava nada no projeto")
	}
	if _, ok := pl.Step("install:mise"); !ok { // mise ausente
		t.Fatalf("sem mise o plano o instala antes: %+v", pl.Steps)
	}
}

func TestSessionProjectRelativeAndMissingDir(t *testing.T) {
	s, dir := projectSession(t, nil, map[string]string{".nvmrc": "20\n"})
	if err := os.Mkdir(filepath.Join(dir, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	s.Cwd = dir
	rep, err := s.Project(context.Background(), "src")
	if err != nil || rep.Dir != filepath.Join(dir, "src") {
		t.Fatalf("rep=%+v err=%v", rep, err)
	}
	if _, ok := rep.Req("node"); !ok {
		t.Fatal("o .nvmrc do pai vale para o subdiretório")
	}
	if _, err := s.Project(context.Background(), "nao-existe"); !errors.Is(err, ErrNoDir) {
		t.Fatalf("err = %v", err)
	}
}

func TestSessionPinFileUsesExisting(t *testing.T) {
	s, dir := projectSession(t, nil, map[string]string{".mise.toml": "[tools]\n", "package.json": `{"engines":{"node":">=20"}}`})
	rep, _ := s.Project(context.Background(), "")
	if got := s.PinFile(rep); got != filepath.Join(dir, ".mise.toml") {
		t.Fatalf("PinFile = %q", got)
	}
}

func TestSessionProjectInstalledOnlyPins(t *testing.T) {
	s, _ := projectSession(t, map[string]string{
		"mise --version":                    "mise 2026.11.14",
		"mise ls --installed --json python": `[{"version":"3.11.9","installed":true}]`,
	}, map[string]string{".python-version": "3.11\n"})
	rep, _ := s.Project(context.Background(), "")
	pl, _ := s.ProjectPlan(context.Background(), rep, PinAll(rep))
	var got []string
	for _, st := range pl.Steps {
		got = append(got, st.ID)
	}
	if !slices.Equal(got, []string{"pin:python"}) {
		t.Fatalf("versão já instalada: só fixar: %v", got)
	}
	if pin, _ := pl.Step("pin:python"); pin.Cmds[0].Argv[len(pin.Cmds[0].Argv)-1] != "python@3.11.9" {
		t.Fatalf("pin = %+v", pin.Cmds)
	}
}
