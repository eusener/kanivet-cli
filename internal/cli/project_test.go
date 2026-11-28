package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eusener/kanivet-cli/internal/catalog"
	"github.com/eusener/kanivet-cli/internal/runner"
)

// projectHarness usa o catálogo embutido (com o project.yaml) e cria um projeto com .git num
// diretório fora do home. out responde comandos exatos; o resto segue o harness (present).
func projectHarness(t *testing.T, files map[string]string, out map[string]string) (*harness, string) {
	t.Helper()
	h := newHarness(t)
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	h.env.Cat = c
	dir := filepath.Join(t.TempDir(), "app")
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h.env.Cwd = dir
	h.present["mise"] = true
	prev := h.fake.Func
	h.fake.Func = func(ctx context.Context, cmd runner.Cmd) (runner.Result, bool) {
		if o, ok := out[cmd.String()]; ok {
			return runner.Result{Output: o}, true
		}
		if len(cmd.Argv) > 1 && cmd.Argv[0] == "mise" && (cmd.Argv[1] == "ls" || cmd.Argv[1] == "latest" || cmd.Argv[1] == "ls-remote" || cmd.Argv[1] == "settings") {
			return runner.Result{ExitCode: 1}, true
		}
		return prev(ctx, cmd)
	}
	return h, dir
}

func TestProjectInstallsMissingVersion(t *testing.T) {
	h, _ := projectHarness(t, map[string]string{".nvmrc": "20\n"}, nil)
	if code := h.run("project", "--yes"); code != 0 {
		t.Fatalf("code %d\n%s%s", code, h.out, h.errOut)
	}
	if !h.ran("mise install node@20") {
		t.Fatalf("node 20 não foi instalado: %v", h.fake.Strings())
	}
	for _, c := range h.fake.Strings() {
		if strings.HasPrefix(c, "mise use") {
			t.Fatalf("sem --pin nada é fixado nem trocado: %s", c)
		}
	}
	out := h.out.String()
	if !strings.Contains(out, "runtime:node@20") || !strings.Contains(out, "mise use node@20") {
		t.Fatalf("o resumo devia mostrar o passo e o comando de ativação:\n%s", out)
	}
}

func TestProjectAllSatisfied(t *testing.T) {
	h, _ := projectHarness(t, map[string]string{".nvmrc": "22\n"}, map[string]string{"node --version": "v22.11.0\n"})
	if code := h.run("project"); code != 0 {
		t.Fatalf("code %d\n%s", code, h.errOut)
	}
	if !strings.Contains(h.out.String(), "Nothing to install") || strings.Contains(h.out.String(), "[y/N]") {
		t.Fatalf("out:\n%s", h.out)
	}
}

func TestProjectNoProjectFiles(t *testing.T) {
	h, dir := projectHarness(t, nil, nil)
	if code := h.run("project", dir); code != 0 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(h.out.String(), "No project requirements found in "+dir) {
		t.Fatalf("out:\n%s", h.out)
	}
}

func TestProjectMissingDir(t *testing.T) {
	h, dir := projectHarness(t, nil, nil)
	if code := h.run("project", "./nao-existe"); code != 1 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(h.errOut.String(), filepath.Join(dir, "nao-existe")) {
		t.Fatalf("erro sem o caminho: %s", h.errOut)
	}
}

func TestProjectNonInteractiveRefuses(t *testing.T) {
	h, _ := projectHarness(t, map[string]string{".nvmrc": "20\n"}, nil)
	h.env.IsTTY = false
	if code := h.run("project"); code != 2 {
		t.Fatalf("code %d", code)
	}
	if h.ran("mise install node@20") {
		t.Fatal("nada roda sem confirmação")
	}
}

func TestProjectCheckMissing(t *testing.T) {
	h, _ := projectHarness(t, map[string]string{"go.mod": "module x\ngo 1.22\ntoolchain go1.23.4\n"}, nil)
	h.env.IsTTY = false // --check não precisa de terminal
	if code := h.run("project", "--check"); code != ExitProjectMissing {
		t.Fatalf("code %d\n%s", code, h.out)
	}
	if !strings.Contains(h.out.String(), "go") || !strings.Contains(h.out.String(), "missing") {
		t.Fatalf("out:\n%s", h.out)
	}
	for _, c := range h.fake.Strings() {
		if strings.HasPrefix(c, "mise install") || strings.HasPrefix(c, "mise latest") {
			t.Fatalf("--check não instala nem vai à rede: %s", c)
		}
	}
}

func TestProjectCheckInstalledNotActive(t *testing.T) {
	h, _ := projectHarness(t, map[string]string{".python-version": "3.11\n"}, map[string]string{
		"mise ls --installed --json python": `[{"version":"3.11.9","installed":true}]`,
	})
	if code := h.run("project", "--check"); code != 0 {
		t.Fatalf("code %d\n%s", code, h.out)
	}
	if !strings.Contains(h.out.String(), "--pin") {
		t.Fatalf("devia sugerir --pin:\n%s", h.out)
	}
}

func TestProjectCheckPortuguese(t *testing.T) {
	h, _ := projectHarness(t, map[string]string{".nvmrc": "20\n"}, nil)
	h.env.Getenv["LANG"] = "pt_BR.UTF-8"
	h.run("project", "--check")
	out := h.out.String()
	if !strings.Contains(out, "20") || !strings.Contains(out, ".nvmrc") || !strings.Contains(out, "faltando") {
		t.Fatalf("out:\n%s", out)
	}
}

func TestProjectJSON(t *testing.T) {
	h, _ := projectHarness(t, map[string]string{".nvmrc": "20\n"}, nil)
	h.env.IsTTY = false
	if code := h.run("project", "--json"); code != 0 {
		t.Fatalf("code %d\n%s", code, h.errOut)
	}
	var got struct {
		Report struct {
			Requirements []struct{ Item, Source, State, Install string }
		}
		Plan struct{ Steps []struct{ ID string } }
	}
	if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, h.out)
	}
	if len(got.Report.Requirements) != 1 || got.Report.Requirements[0].Item != "node" || got.Report.Requirements[0].Source != ".nvmrc" || got.Report.Requirements[0].State != "missing" {
		t.Fatalf("report = %+v", got.Report)
	}
	if len(got.Plan.Steps) != 1 || got.Plan.Steps[0].ID != "runtime:node@20" {
		t.Fatalf("plan = %+v", got.Plan)
	}
	if h.ran("mise install node@20") {
		t.Fatal("--json não executa")
	}
}

func TestProjectPinRange(t *testing.T) {
	h, dir := projectHarness(t, map[string]string{"package.json": `{"engines":{"node":">=20 <23"}}`},
		map[string]string{"mise latest node@22": "22.11.0\n"})
	if code := h.run("project", "--pin", "--yes"); code != 0 {
		t.Fatalf("code %d\n%s%s", code, h.out, h.errOut)
	}
	if !h.ran("mise install node@22") || !h.ran("mise use --path "+filepath.Join(dir, "mise.toml")+" node@22") {
		t.Fatalf("cmds: %v", h.fake.Strings())
	}
}

func TestProjectNoMatchShowsError(t *testing.T) {
	h, _ := projectHarness(t, map[string]string{"package.json": `{"engines":{"node":">=99"}}`},
		map[string]string{"mise latest node@22": "22.11.0", "mise latest node@24": "24.1.0", "mise latest node@20": "20.1.0", "mise ls-remote node": "20.1.0\n22.11.0\n"})
	if code := h.run("project", "--yes"); code != 0 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(h.out.String(), "no version satisfies >=99") || h.ran("mise install node@99") {
		t.Fatalf("out:\n%s", h.out)
	}
}
