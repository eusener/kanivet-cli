package catalog_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eusener/kanivet-cli/internal/backend"
	"github.com/eusener/kanivet-cli/internal/catalog"
	"github.com/eusener/kanivet-cli/internal/configs"
	"github.com/eusener/kanivet-cli/internal/detect"
	"github.com/eusener/kanivet-cli/internal/i18n"
	"github.com/eusener/kanivet-cli/internal/plan"
	"github.com/eusener/kanivet-cli/internal/platform"
	"github.com/eusener/kanivet-cli/internal/runner"
)

var baseItems = []string{
	"kitty", "herdr", "herdr-plugins", "nerd-font-jetbrains", "herdr-icon-font", "starship", "zsh",
	"zsh-autosuggestions", "zsh-syntax-highlighting", "direnv", "atuin", "zoxide", "fzf", "eza", "bat",
	"fd", "ripgrep", "dust", "duf", "btop", "procs", "sd", "yazi", "television", "lazygit", "delta", "gh",
	"jj", "jq", "yq", "xh", "just", "hyperfine", "watchexec", "tldr", "mise",
}

func embedded(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestEmbeddedCatalogLints(t *testing.T) {
	c := embedded(t)
	for _, err := range catalog.Lint(c, backend.Names()) {
		t.Error(err)
	}
	for _, id := range baseItems {
		if c.Items[id] == nil {
			t.Errorf("missing item %q", id)
		}
	}
}

var moreItems = []string{
	"node", "pnpm", "bun", "python", "go", "rust", "dotnet", "java", "php", "composer", "homebrew",
	"lerd", "flock", "uv", "ruff", "jupyter", "cuda", "podman", "docker", "lazydocker", "k9s", "kubectl",
	"neovim-bin", "helix", "zed", "vscode", "lazyvim", "astronvim", "nvchad", "kickstart", "neovim-plain",
	"typescript", "typescript-language-server", "vscode-langservers", "tailwindcss-ls", "prettier", "intelephense",
	"blade-formatter", "laravel-ls", "gopls", "goimports", "delve", "csharp-ls", "rust-analyzer", "basedpyright",
	"herdr-app", "laravel-rust", "dbeaver", "terminal-browser", "openspec",
	"claude-code", "codex", "opencode", "spec-kit",
	"tea", "glab",
}

var (
	linuxSystemd = platform.Platform{OS: platform.Linux, Arch: "amd64", Distro: "ubuntu", DistroVersion: "24.04", PkgManager: "apt", Shell: "zsh", Systemd: true, Graphical: true, Home: "/home/dev"}
	macARM       = platform.Platform{OS: platform.MacOS, Arch: "arm64", DistroVersion: "15.2", Shell: "zsh", Graphical: true, Home: "/Users/dev"}
)

// planFor monta o plano de um perfil numa máquina onde nada está instalado.
func planFor(t *testing.T, p platform.Platform, profile string) *plan.Plan {
	t.Helper()
	c := embedded(t)
	f := &runner.FakeRunner{Func: func(ctx context.Context, cmd runner.Cmd) (runner.Result, bool) {
		if strings.HasPrefix(cmd.Shell, "command -v nvidia-smi") {
			return runner.Result{ExitCode: 1}, true
		}
		return runner.Result{ExitCode: 1}, true // nada instalado
	}}
	selected := map[string]bool{}
	for _, pr := range c.Profiles {
		if pr.ID == profile {
			for _, id := range pr.Items {
				selected[id] = true
			}
			for _, id := range pr.ExclusiveByOS[p.OS] {
				selected[id] = true
			}
			for _, id := range pr.Exclusive {
				selected[id] = true
			}
		}
	}
	st := (&detect.Detector{R: f, P: p}).Detect(context.Background(), c, selected)
	pl, err := plan.Build(c, p, st, plan.Selection{Profile: profile})
	if err != nil {
		t.Fatal(err)
	}
	return pl
}

func hasStep(pl *plan.Plan, id string) bool {
	_, ok := pl.Step(id)
	return ok
}

func TestEmbeddedHasAllItemsAndProfiles(t *testing.T) {
	c := embedded(t)
	for _, id := range moreItems {
		if c.Items[id] == nil {
			t.Errorf("missing item %q", id)
		}
	}
	got := map[string]bool{}
	for _, p := range c.Profiles {
		got[p.ID] = true
	}
	for _, id := range []string{"laravel", "web", "ml", "backend", "blank"} {
		if !got[id] {
			t.Errorf("missing profile %q", id)
		}
	}
}

func TestLaravelProfileProvidesPHP(t *testing.T) {
	pl := planFor(t, linuxSystemd, "laravel")
	if hasStep(pl, "install:php") || hasStep(pl, "install:composer") || !hasStep(pl, "install:lerd") || hasStep(pl, "install:flock") {
		t.Fatalf("steps: %v", stepIDs(pl))
	}
}

func TestLaravelMacUsesFlock(t *testing.T) {
	pl := planFor(t, macARM, "laravel")
	if !hasStep(pl, "install:flock") || hasStep(pl, "install:lerd") || hasStep(pl, "install:php") {
		t.Fatalf("steps: %v", stepIDs(pl))
	}
}

func TestLaravelIntelMacInstallsPHP(t *testing.T) {
	intel := macARM
	intel.Arch = "amd64"
	pl := planFor(t, intel, "laravel")
	if hasStep(pl, "install:flock") || !hasStep(pl, "install:php") {
		t.Fatalf("flock unsupported on Intel: php must be installed: %v", stepIDs(pl))
	}
}

func TestBackendProfileHasRust(t *testing.T) {
	pl := planFor(t, linuxSystemd, "backend")
	s, ok := pl.Step("install:rust")
	if !ok || !strings.Contains(s.Cmds[0].String(), "sh.rustup.rs") {
		t.Fatalf("rust step: %+v %v", s, ok)
	}
}

func TestHeadlessSkipsTerminal(t *testing.T) {
	headless := linuxSystemd
	headless.Graphical = false
	pl := planFor(t, headless, "blank")
	if hasStep(pl, "install:kitty") || hasStep(pl, "install:herdr") || !hasStep(pl, "install:fzf") {
		t.Fatalf("steps: %v", stepIDs(pl))
	}
}

func TestLinuxCLIToolsUseMise(t *testing.T) {
	pl := planFor(t, linuxSystemd, "blank")
	s, ok := pl.Step("install:fzf")
	if !ok || s.Backend != "mise" || !hasStep(pl, "install:mise") {
		t.Fatalf("fzf: %+v", s)
	}
	for _, st := range pl.Steps {
		if st.Backend == "brew" {
			t.Fatalf("no brew on Linux: %s", st.ID)
		}
	}
}

func stepIDs(pl *plan.Plan) []string {
	var out []string
	for _, s := range pl.Steps {
		out = append(out, s.ID)
	}
	return out
}

func TestEmbeddedLanguageVersions(t *testing.T) {
	c := embedded(t)
	want := map[string]string{"node": "22", "python": "3.13", "go": "1.25", "java": "temurin-21", "dotnet": "9"}
	for id, first := range want {
		it := c.Items[id]
		if it == nil || len(it.Install) == 0 {
			t.Fatalf("item %q without install", id)
		}
		if got := it.Install[0].Versions; len(got) == 0 || got[0] != first {
			t.Errorf("%s: Versions[0] = %v, want %q", id, got, first)
		}
	}
}

// Helix é o editor padrão: entra em todos os perfis com as configs, e nenhuma distro Neovim vem marcada.
func TestHelixIsDefaultEditor(t *testing.T) {
	lsps := map[string][]string{
		"blank":   nil,
		"web":     {"typescript", "typescript-language-server", "vscode-langservers", "tailwindcss-ls", "prettier"},
		"laravel": {"intelephense", "laravel-ls", "blade-formatter", "typescript-language-server", "vscode-langservers", "tailwindcss-ls", "prettier"},
		"ml":      {"basedpyright"},
		"backend": {"rust-analyzer", "gopls", "goimports", "delve", "csharp-ls"},
	}
	for profile, want := range lsps {
		pl := planFor(t, linuxSystemd, profile)
		for _, id := range []string{"install:helix", "config:helix-config", "config:helix-languages"} {
			if !hasStep(pl, id) {
				t.Errorf("%s: missing %s in %v", profile, id, stepIDs(pl))
			}
		}
		for _, id := range []string{"lazyvim", "astronvim", "nvchad", "kickstart", "neovim-plain", "neovim-bin"} {
			if hasStep(pl, "install:"+id) {
				t.Errorf("%s: %s should not be preselected", profile, id)
			}
		}
		for _, id := range want {
			if !hasStep(pl, "install:"+id) {
				t.Errorf("%s: missing install:%s", profile, id)
			}
		}
	}
}

func TestHelixConfigsRender(t *testing.T) {
	c := embedded(t)
	v := configs.VarsFor(linuxSystemd, map[string]string{})
	for _, cfg := range c.Items["helix"].Configs {
		for _, f := range cfg.Files {
			out, err := configs.Render(c.Files, f.Template, v)
			if err != nil {
				t.Fatalf("%s: %v", f.Template, err)
			}
			if strings.Contains(string(out), "/home/") {
				t.Errorf("%s: absolute home path in template", f.Template)
			}
		}
	}
}

func TestLaravelLSUnsupportedOnLinuxARM(t *testing.T) {
	arm := linuxSystemd
	arm.Arch = "arm64"
	pl := planFor(t, arm, "laravel")
	if hasStep(pl, "install:laravel-ls") || !hasStep(pl, "install:intelephense") {
		t.Fatalf("steps: %v", stepIDs(pl))
	}
}

// newItems são os itens das changes add-new-packages e add-ai-agent-tools: nenhum perfil os marca.
var newItems = []string{"herdr-app", "laravel-rust", "dbeaver", "terminal-browser", "openspec",
	"claude-code", "codex", "opencode", "spec-kit"}

// planWith monta o plano só com os itens pedidos, numa máquina onde nada está instalado.
func planWith(t *testing.T, p platform.Platform, ids ...string) *plan.Plan {
	t.Helper()
	c := embedded(t)
	f := &runner.FakeRunner{Func: func(ctx context.Context, cmd runner.Cmd) (runner.Result, bool) {
		return runner.Result{ExitCode: 1}, true
	}}
	sel := map[string]bool{}
	for _, id := range ids {
		sel[id] = true
	}
	st := (&detect.Detector{R: f, P: p}).Detect(context.Background(), c, sel)
	pl, err := plan.Build(c, p, st, plan.Selection{Add: ids})
	if err != nil {
		t.Fatal(err)
	}
	return pl
}

// detectWith detecta o item id com o comando de detecção respondendo res; o resto falha.
func detectWith(t *testing.T, p platform.Platform, id string, res runner.Result) detect.ItemStatus {
	t.Helper()
	c := embedded(t)
	want := c.Items[id].Detect.Command
	f := &runner.FakeRunner{Func: func(ctx context.Context, cmd runner.Cmd) (runner.Result, bool) {
		if cmd.Shell == want {
			return res, true
		}
		return runner.Result{ExitCode: 1}, true
	}}
	return (&detect.Detector{R: f, P: p}).Detect(context.Background(), c, nil)[id]
}

// chosen devolve o backend e o texto do primeiro comando de instalação do item na plataforma.
func chosen(t *testing.T, p platform.Platform, id string) (string, string) {
	t.Helper()
	it := embedded(t).Items[id]
	m, b, err := backend.Choose(it, p)
	if err != nil {
		t.Fatalf("%s: no method: %v", id, err)
	}
	cmds := b.Install(m, m.Version, p)
	if len(cmds) == 0 {
		t.Fatalf("%s: no install command", id)
	}
	var all []string
	for _, c := range cmds {
		all = append(all, c.String())
	}
	return b.Name(), strings.Join(all, " && ")
}

func unsupported(t *testing.T, p platform.Platform, id string) string {
	t.Helper()
	return detect.Unsupported(embedded(t).Items[id], p)
}

func stepIndex(pl *plan.Plan, id string) int {
	for i, s := range pl.Steps {
		if s.ID == id {
			return i
		}
	}
	return -1
}

var (
	linuxARM = func() platform.Platform { p := linuxSystemd; p.Arch = "arm64"; return p }()
	headless = func() platform.Platform { p := linuxSystemd; p.Graphical = false; return p }()
	macIntel = func() platform.Platform { p := macARM; p.Arch = "amd64"; return p }()
	linuxDnf = func() platform.Platform { p := linuxSystemd; p.Distro = "fedora"; p.PkgManager = "dnf"; return p }()
	linuxPac = func() platform.Platform { p := linuxSystemd; p.Distro = "arch"; p.PkgManager = "pacman"; return p }()
	linuxZyp = func() platform.Platform {
		p := linuxSystemd
		p.Distro = "opensuse-tumbleweed"
		p.PkgManager = "zypper"
		return p
	}()
)

func TestHerdrAppPlatforms(t *testing.T) {
	for name, p := range map[string]platform.Platform{"linux amd64": linuxSystemd, "linux arm64": linuxARM, "mac arm64": macARM} {
		if r := unsupported(t, p, "herdr-app"); r != "" {
			t.Errorf("%s: unsupported: %s", name, r)
		}
		if b, cmd := chosen(t, p, "herdr-app"); b != "script" || !strings.Contains(cmd, "https://releases.herdr.dev/app/install.sh") {
			t.Errorf("%s: %s %s", name, b, cmd)
		}
	}
	if r := unsupported(t, macIntel, "herdr-app"); !strings.Contains(r, "amd64") {
		t.Errorf("mac intel: reason %q", r)
	}
	if r := unsupported(t, headless, "herdr-app"); r == "" {
		t.Error("headless: herdr-app should be unavailable")
	}
}

func TestHerdrAppWithoutHerdr(t *testing.T) {
	pl := planWith(t, linuxSystemd, "herdr-app")
	if !hasStep(pl, "install:herdr-app") || hasStep(pl, "install:herdr") {
		t.Fatalf("steps: %v", stepIDs(pl))
	}
}

func TestLaravelRustPlanOrder(t *testing.T) {
	pl := planWith(t, linuxSystemd, "laravel-rust")
	lr, rust, node := stepIndex(pl, "install:laravel-rust"), stepIndex(pl, "install:rust"), stepIndex(pl, "install:node")
	if lr < 0 || rust < 0 || node < 0 || rust > lr || node > lr {
		t.Fatalf("laravel-rust=%d rust=%d node=%d: %v", lr, rust, node, stepIDs(pl))
	}
	s, _ := pl.Step("install:laravel-rust")
	cmd := s.Cmds[0].String()
	for _, want := range []string{"rustc --version", "1.99", "https://laravel.com/install.sh", "LARAVEL_CLI_NO_MODIFY_PATH=1"} {
		if !strings.Contains(cmd, want) {
			t.Errorf("install command without %q: %s", want, cmd)
		}
	}
}

func TestLaravelRustDetection(t *testing.T) {
	if s := detectWith(t, linuxSystemd, "laravel-rust", runner.Result{ExitCode: 1}); s.Status.Present() {
		t.Errorf("missing binary or Composer installer: %+v", s)
	}
	s := detectWith(t, linuxSystemd, "laravel-rust", runner.Result{Output: "Laravel CLI 0.4.0\n"})
	if !s.Status.Present() || s.Version != "0.4.0" {
		t.Errorf("Laravel CLI 0.4.0: %+v", s)
	}
}

// O comando de detecção roda de verdade: o filtro "Laravel CLI" separa o Laravel Rust do instalador do Composer.
func TestLaravelRustDetectCommandFilters(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sem sh")
	}
	cmd := embedded(t).Items["laravel-rust"].Detect.Command
	run := func(home, out string) error {
		if out != "" {
			bin := filepath.Join(home, ".laravel", "bin")
			if err := os.MkdirAll(bin, 0o755); err != nil {
				t.Fatal(err)
			}
			script := "#!/bin/sh\necho '" + out + "'\n"
			if err := os.WriteFile(filepath.Join(bin, "laravel"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		c := exec.Command("sh", "-c", cmd)
		c.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
		return c.Run()
	}
	if err := run(t.TempDir(), ""); err == nil {
		t.Error("no binary: detect should fail")
	}
	if err := run(t.TempDir(), "Laravel Installer 5.9.0"); err == nil {
		t.Error("Composer installer: detect should fail")
	}
	if err := run(t.TempDir(), "Laravel CLI 0.4.0"); err != nil {
		t.Errorf("Laravel CLI: detect failed: %v", err)
	}
}

// O inline do laravel-rust recusa Rust antigo sem chamar o instalador.
func TestLaravelRustRequiresRust199(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sem sh")
	}
	inline := embedded(t).Items["laravel-rust"].Install[0].Inline
	run := func(rustc string) (string, error) {
		dir := t.TempDir()
		marker := filepath.Join(dir, "curl-called")
		files := map[string]string{
			"rustc": "#!/bin/sh\necho '" + rustc + "'\n",
			"curl":  "#!/bin/sh\ntouch '" + marker + "'\nexit 1\n",
		}
		for name, body := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		c := exec.Command("sh", "-c", inline)
		c.Env = []string{"PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"), "HOME=" + dir}
		out, err := c.CombinedOutput()
		if _, statErr := os.Stat(marker); statErr == nil {
			return string(out) + " [curl called]", err
		}
		return string(out), err
	}
	out, err := run("rustc 1.85.0 (4d91de4e4 2025-02-17)")
	if err == nil || !strings.Contains(out, "Laravel Rust needs Rust 1.99+") || strings.Contains(out, "[curl called]") {
		t.Errorf("rust 1.85: err=%v out=%q", err, out)
	}
	if out, _ := run("rustc 1.99.1 (58cf8f9c3 2026-10-13)"); !strings.Contains(out, "[curl called]") {
		t.Errorf("rust 1.99.1 should reach the installer: %q", out)
	}
	if out, _ := run("rustc 1.100.0 (abc 2027-01-01)"); !strings.Contains(out, "[curl called]") {
		t.Errorf("rust 1.100.0 should reach the installer: %q", out)
	}
}

func TestDBeaverMethods(t *testing.T) {
	cases := []struct {
		name    string
		p       platform.Platform
		backend string
		want    string
	}{
		{"macos", macARM, "brew", "brew install --cask dbeaver-community"},
		{"apt", linuxSystemd, "script", "apt-get install -y dbeaver-ce"},
		{"dnf amd64", linuxDnf, "script", "dbeaver-ce-latest-stable.x86_64.rpm"},
		{"pacman", linuxPac, "system", "pacman -S --needed --noconfirm dbeaver"},
	}
	for _, tc := range cases {
		if r := unsupported(t, tc.p, "dbeaver"); r != "" {
			t.Errorf("%s: unsupported: %s", tc.name, r)
			continue
		}
		if b, cmd := chosen(t, tc.p, "dbeaver"); b != tc.backend || !strings.Contains(cmd, tc.want) {
			t.Errorf("%s: %s %q, want %s with %q", tc.name, b, cmd, tc.backend, tc.want)
		}
	}
	dnfARM := linuxDnf
	dnfARM.Arch = "arm64"
	for name, p := range map[string]platform.Platform{"dnf arm64": dnfARM, "zypper": linuxZyp, "headless": headless} {
		if r := unsupported(t, p, "dbeaver"); r == "" {
			t.Errorf("%s: dbeaver should be unavailable", name)
		}
	}
}

func TestTerminalBrowser(t *testing.T) {
	for name, p := range map[string]platform.Platform{"linux amd64": linuxSystemd, "linux arm64": linuxARM, "mac arm64": macARM, "mac intel": macIntel} {
		if r := unsupported(t, p, "terminal-browser"); r != "" {
			t.Errorf("%s: unsupported: %s", name, r)
		}
		if b, cmd := chosen(t, p, "terminal-browser"); b != "script" || !strings.Contains(cmd, "https://terminal-browser.sh/install") {
			t.Errorf("%s: %s %s", name, b, cmd)
		}
	}
	// o setup do instalador pergunta pela skill (e o AppArmor pede sudo) via /dev/tty:
	// sem ceder o terminal, a tela de instalação fica presa esperando a resposta.
	if m, _, err := backend.Choose(embedded(t).Items["terminal-browser"], linuxSystemd); err != nil || !m.Interactive {
		t.Errorf("terminal-browser must be interactive: %+v %v", m, err)
	}
	s := detectWith(t, linuxSystemd, "terminal-browser", runner.Result{Output: "terminal-browser v0.15.3\n"})
	if !s.Status.Present() || s.Version != "0.15.3" {
		t.Errorf("version: %+v", s)
	}
}

func TestOpenSpec(t *testing.T) {
	if b, cmd := chosen(t, macARM, "openspec"); b != "brew" || !strings.Contains(cmd, "brew install openspec") {
		t.Errorf("macos: %s %s", b, cmd)
	}
	for name, p := range map[string]platform.Platform{"linux amd64": linuxSystemd, "linux arm64": linuxARM} {
		if r := unsupported(t, p, "openspec"); r != "" {
			t.Errorf("%s: unsupported: %s", name, r)
		}
		if b, cmd := chosen(t, p, "openspec"); b != "script" || !strings.Contains(cmd, "https://openspec.dev/cli/install.sh") {
			t.Errorf("%s: %s %s", name, b, cmd)
		}
	}
	if pl := planWith(t, linuxSystemd, "openspec"); !hasStep(pl, "install:openspec") || hasStep(pl, "install:node") {
		t.Errorf("steps: %v", stepIDs(pl))
	}
	s := detectWith(t, linuxSystemd, "openspec", runner.Result{Output: "1.17.0\n"})
	if !s.Status.Present() || s.Version != "1.17.0" {
		t.Errorf("version: %+v", s)
	}
}

func TestProfilesSkipNewItems(t *testing.T) {
	isNew := map[string]bool{}
	for _, id := range newItems {
		isNew[id] = true
	}
	for _, p := range embedded(t).Profiles {
		var refs []string
		refs = append(refs, p.Items...)
		for _, v := range p.Exclusive {
			refs = append(refs, v)
		}
		for _, m := range p.ExclusiveByOS {
			for _, v := range m {
				refs = append(refs, v)
			}
		}
		for _, ids := range p.Extras {
			refs = append(refs, ids...)
		}
		for _, id := range refs {
			if isNew[id] {
				t.Errorf("profile %s references %s", p.ID, id)
			}
		}
	}
}

// As notas que a TUI mostra no detalhe trazem, nos dois idiomas, o que a spec exige.
func TestNewItemNotes(t *testing.T) {
	c := embedded(t)
	want := map[string][]string{
		"herdr-app":        {"herdr-core", "`hc`"},
		"laravel-rust":     {"1.0", "Composer", "which -a laravel", "laravel new app --rust"},
		"terminal-browser": {"kitty", "terminal-browser config set telemetry.usage off", "terminal-browser setup", "libnss3 libgtk-3-0 libasound2t64 libgbm1"},
		"openspec":         {"openspec init"},
	}
	for id, parts := range want {
		notes := c.Items[id].Notes
		for _, lang := range []string{"en", "pt-BR"} {
			n := notes[i18n.Lang(lang)]
			if n == "" {
				t.Errorf("%s: no %s note", id, lang)
				continue
			}
			for _, p := range parts {
				if !strings.Contains(n, p) {
					t.Errorf("%s (%s): note without %q: %s", id, lang, p, n)
				}
			}
		}
	}
	// O instalador roda com LARAVEL_CLI_NO_MODIFY_PATH=1: a nota não fala mais da edição do rc.
	for _, n := range c.Items["laravel-rust"].Notes {
		if strings.Contains(n, "rc") && strings.Contains(n, "shell") {
			t.Errorf("laravel-rust: note still mentions the shell rc edit: %s", n)
		}
	}
}
