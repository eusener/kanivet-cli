package catalog_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eusener/kanivet-cli/internal/detect"
	"github.com/eusener/kanivet-cli/internal/i18n"
	"github.com/eusener/kanivet-cli/internal/plan"
	"github.com/eusener/kanivet-cli/internal/platform"
	"github.com/eusener/kanivet-cli/internal/runner"
)

// Testes da change add-ai-agent-tools.

// A ordem das categorias segue as páginas do wizard, com managers por último.
func TestCategoryOrderFollowsWizardPages(t *testing.T) {
	want := []string{"terminal", "shell", "replacements", "navigation", "git", "editors", "lsp", "neovim",
		"ai-agents", "languages", "php-local", "python-data", "data-apis", "container-engine", "containers", "managers"}
	cats := embedded(t).Categories
	if len(cats) != len(want) {
		t.Fatalf("got %d categories, want %d", len(cats), len(want))
	}
	for i, c := range cats {
		if c.ID != want[i] {
			t.Errorf("category %d = %q, want %q", i, c.ID, want[i])
		}
	}
}

// agentItems são os itens da categoria ai-agents.
var agentItems = []string{"claude-code", "codex", "opencode", "openspec", "spec-kit"}

func TestAIAgentsCategory(t *testing.T) {
	c := embedded(t)
	var found bool
	for _, cat := range c.Categories {
		if cat.ID == "ai-agents" {
			found = true
			if cat.Exclusive {
				t.Error("ai-agents não deve ser exclusiva")
			}
			if cat.Name[i18n.PtBR] != "Agentes de IA" || cat.Name[i18n.En] != "AI agents" || cat.Description[i18n.PtBR] == "" || cat.Description[i18n.En] == "" {
				t.Errorf("nome: %+v", cat.Name)
			}
		}
	}
	if !found {
		t.Fatal("categoria ai-agents ausente")
	}
	if it := c.Items["openspec"]; it == nil || it.Category != "ai-agents" {
		t.Fatalf("openspec deveria estar em ai-agents")
	}
}

var (
	macs   = map[string]platform.Platform{"macos arm64": macARM, "macos amd64": macIntel}
	linuxs = map[string]platform.Platform{"linux amd64": linuxSystemd, "linux arm64": linuxARM}
)

// expectMethod confere que o item é suportado e que o método escolhido usa o backend e contém cada trecho.
func expectMethod(t *testing.T, ps map[string]platform.Platform, id, backend string, parts ...string) {
	t.Helper()
	for name, p := range ps {
		if r := unsupported(t, p, id); r != "" {
			t.Errorf("%s %s: unsupported: %s", id, name, r)
			continue
		}
		b, cmd := chosen(t, p, id)
		if b != backend {
			t.Errorf("%s %s: backend %s, want %s (%s)", id, name, b, backend, cmd)
		}
		for _, part := range parts {
			if !strings.Contains(cmd, part) {
				t.Errorf("%s %s: comando sem %q: %s", id, name, part, cmd)
			}
		}
	}
}

func expectVersion(t *testing.T, id, out, want string) {
	t.Helper()
	s := detectWith(t, linuxSystemd, id, runner.Result{Output: out})
	if !s.Status.Present() || s.Version != want {
		t.Errorf("%s: saída %q deu %+v, want versão %s", id, out, s, want)
	}
}

func TestClaudeCode(t *testing.T) {
	expectMethod(t, macs, "claude-code", "brew", "brew install --cask claude-code")
	expectMethod(t, linuxs, "claude-code", "script", "https://claude.ai/install.sh")
	expectVersion(t, "claude-code", "2.1.331 (Claude Code)\n", "2.1.331")
}

func TestCodex(t *testing.T) {
	expectMethod(t, macs, "codex", "brew", "brew install --cask codex")
	expectMethod(t, linuxs, "codex", "mise", "aqua:openai/codex")
	pl := planWith(t, linuxSystemd, "codex")
	if i, j := stepIndex(pl, "install:mise"), stepIndex(pl, "install:codex"); i < 0 || j < 0 || i > j || hasStep(pl, "install:node") {
		t.Errorf("steps: %v", stepIDs(pl))
	}
	expectVersion(t, "codex", "codex-cli 0.173.0\n", "0.173.0")
}

func TestOpencode(t *testing.T) {
	expectMethod(t, map[string]platform.Platform{"macos arm64": macARM}, "opencode", "brew", "brew install opencode")
	expectMethod(t, linuxs, "opencode", "script", "https://opencode.ai/v2/install", "--no-modify-path")
	expectMethod(t, map[string]platform.Platform{"macos amd64": macIntel}, "opencode", "script", "https://opencode.ai/v2/install", "--no-modify-path")
	expectVersion(t, "opencode", "2.4.3\n", "2.4.3")
}

// O detect do opencode roda de verdade em sh, com binários falsos.
func TestOpencodeDetectCommand(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sem sh")
	}
	cmd := embedded(t).Items["opencode"].Detect.Command
	fake := func(dir, body string) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "opencode"), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// home: conteúdo do ~/.opencode/bin/opencode; path: conteúdo do opencode no PATH ("" = ausente).
	run := func(home, path string) (string, error) {
		h, p := t.TempDir(), t.TempDir()
		if home != "" {
			fake(filepath.Join(h, ".opencode", "bin"), home)
		}
		if path != "" {
			fake(p, path)
		}
		c := exec.Command("sh", "-c", cmd)
		c.Env = []string{"HOME=" + h, "PATH=" + p + ":/usr/bin:/bin"}
		out, err := c.Output()
		return strings.TrimSpace(string(out)), err
	}
	if out, err := run("echo 2.4.3", ""); err != nil || out != "2.4.3" {
		t.Errorf("só ~/.opencode/bin: %q %v", out, err)
	}
	if _, err := run("", ""); err == nil {
		t.Error("nenhuma cópia: detect deveria falhar")
	}
	if out, err := run("echo 2.4.3", "echo 2.3.0"); err != nil || out != "2.4.3" {
		t.Errorf("duas cópias: %q %v, want 2.4.3", out, err)
	}
	if out, err := run("exit 1", "echo 2.3.0"); err != nil || out != "2.3.0" {
		t.Errorf("cópia de ~/.opencode/bin quebrada: %q %v, want 2.3.0", out, err)
	}
}

func TestSpecKit(t *testing.T) {
	all := map[string]platform.Platform{"macos arm64": macARM, "linux amd64": linuxSystemd, "linux arm64": linuxARM}
	expectMethod(t, all, "spec-kit", "script", "uv tool install --upgrade specify-cli")
	for name, p := range map[string]platform.Platform{"linux": linuxSystemd, "macos": macARM} {
		pl := planWith(t, p, "spec-kit")
		if i, j := stepIndex(pl, "install:uv"), stepIndex(pl, "install:spec-kit"); i < 0 || j < 0 || i > j || hasStep(pl, "install:node") {
			t.Errorf("%s steps: %v", name, stepIDs(pl))
		}
	}
	expectVersion(t, "spec-kit", "specify 1.4.7\n", "1.4.7")
}

// planStatus monta o plano com sel numa máquina vazia, exceto pelos status de over.
func planStatus(t *testing.T, p platform.Platform, sel plan.Selection, over map[string]detect.Status) *plan.Plan {
	t.Helper()
	c := embedded(t)
	f := &runner.FakeRunner{Func: func(ctx context.Context, cmd runner.Cmd) (runner.Result, bool) {
		return runner.Result{ExitCode: 1}, true
	}}
	st := (&detect.Detector{R: f, P: p}).Detect(context.Background(), c, nil)
	for id, s := range over {
		st[id] = detect.ItemStatus{ID: id, Status: s, Version: "0.0.1"}
	}
	pl, err := plan.Build(c, p, st, sel)
	if err != nil {
		t.Fatal(err)
	}
	return pl
}

// stepCmd devolve o backend e os comandos do passo id.
func stepCmd(t *testing.T, pl *plan.Plan, id string) (string, string) {
	t.Helper()
	st, ok := pl.Step(id)
	if !ok {
		t.Fatalf("sem passo %s: %v", id, stepIDs(pl))
	}
	var all []string
	for _, c := range st.Cmds {
		all = append(all, c.String())
	}
	return st.Backend, strings.Join(all, " && ")
}

// update de um agente instalado pelo kanivet-cli usa o método que o instalou.
func TestAgentUpdates(t *testing.T) {
	cases := []struct {
		id      string
		p       platform.Platform
		backend string
		parts   []string
	}{
		{"codex", linuxSystemd, "mise", []string{"aqua:openai/codex"}},
		{"opencode", linuxSystemd, "script", []string{"https://opencode.ai/v2/install", "--no-modify-path"}},
		{"claude-code", macARM, "brew", []string{"brew upgrade", "claude-code"}},
		{"spec-kit", linuxSystemd, "script", []string{"uv tool install --upgrade specify-cli"}},
		{"claude-code", linuxSystemd, "script", []string{"https://claude.ai/install.sh"}},
	}
	for _, tc := range cases {
		pl := planStatus(t, tc.p, plan.Selection{Update: []string{tc.id}}, map[string]detect.Status{tc.id: detect.StatusInstalled})
		b, cmd := stepCmd(t, pl, "update:"+tc.id)
		if b != tc.backend {
			t.Errorf("%s: backend %s, want %s (%s)", tc.id, b, tc.backend, cmd)
		}
		for _, part := range tc.parts {
			if !strings.Contains(cmd, part) {
				t.Errorf("%s: update sem %q: %s", tc.id, part, cmd)
			}
		}
	}
}

// Agentes instalados por fora não ganham passo de instalação nem de atualização.
func TestExternalAgentsLeftAlone(t *testing.T) {
	i18n.SetLang(i18n.En)
	pl := planStatus(t, linuxSystemd, plan.Selection{Add: []string{"codex"}}, map[string]detect.Status{"codex": detect.StatusExternal})
	if hasStep(pl, "install:codex") || hasStep(pl, "update:codex") {
		t.Errorf("codex externo: steps %v", stepIDs(pl))
	}
	pl = planStatus(t, linuxSystemd, plan.Selection{Update: []string{"spec-kit"}}, map[string]detect.Status{"spec-kit": detect.StatusExternal})
	if hasStep(pl, "update:spec-kit") || hasStep(pl, "install:spec-kit") {
		t.Errorf("spec-kit externo: steps %v", stepIDs(pl))
	}
	want := i18n.T("warn.not_owned", "spec-kit")
	found := false
	for _, w := range pl.Warnings {
		found = found || w == want
	}
	if !found {
		t.Errorf("sem aviso %q: %v", want, pl.Warnings)
	}
}

// Os cinco agentes juntos não puxam Node, no Linux nem no macOS.
func TestAgentsWithoutNode(t *testing.T) {
	for name, p := range map[string]platform.Platform{"linux": linuxSystemd, "macos": macARM, "macos amd64": macIntel} {
		pl := planWith(t, p, agentItems...)
		if hasStep(pl, "install:node") {
			t.Errorf("%s: plano com node: %v", name, stepIDs(pl))
		}
		for _, id := range agentItems {
			if !hasStep(pl, "install:"+id) {
				t.Errorf("%s: sem install:%s: %v", name, id, stepIDs(pl))
			}
		}
	}
}

// Cada agente tem descrição e nota em en e pt-BR, e a nota cita o comando que a spec pede.
func TestAgentTexts(t *testing.T) {
	c := embedded(t)
	mention := map[string]string{"claude-code": "claude", "codex": "codex", "opencode": "opencode auth login", "openspec": "openspec init", "spec-kit": "specify init"}
	for _, id := range agentItems {
		it := c.Items[id]
		if it == nil {
			t.Fatalf("sem item %s", id)
		}
		if it.Category != "ai-agents" {
			t.Errorf("%s na categoria %s", id, it.Category)
		}
		for _, l := range []i18n.Lang{i18n.En, i18n.PtBR} {
			if it.Description[l] == "" || it.Notes[l] == "" {
				t.Errorf("%s: descrição ou nota vazia em %s", id, l)
			}
			if !strings.Contains(it.Notes[l], mention[id]) {
				t.Errorf("%s: nota em %s sem %q", id, l, mention[id])
			}
		}
	}
}
