package backend

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"

	"github.com/eusener/kanivet-cli/internal/catalog"
	"github.com/eusener/kanivet-cli/internal/i18n"
	"github.com/eusener/kanivet-cli/internal/platform"
	"github.com/eusener/kanivet-cli/internal/runner"
)

// VersionExtra são os acréscimos de um toolchain do rustup (rust-toolchain.toml).
type VersionExtra struct {
	Components, Targets []string
}

// Versioned é um backend que instala uma versão escolhida ao lado das outras, sem trocar a
// padrão. É o que o `kanivet-cli project` usa.
type Versioned interface {
	Backend
	// InstallVersion instala v sem mudar a versão global.
	InstallVersion(m catalog.Method, v string, x VersionExtra) []runner.Cmd
	// Current devolve a versão que o gerenciador pede para dir (pela config do projeto ou a
	// global), sem instalar nada e sem executar a ferramenta; ok=false quando não sabe dizer.
	// A versão pode não estar instalada: quem chama confere com Installed.
	Current(ctx context.Context, r runner.Runner, m catalog.Method, dir string) (v string, ok bool)
	// Installed lista as versões instaladas pelo gerenciador.
	Installed(ctx context.Context, r runner.Runner, m catalog.Method) ([]string, error)
	// Latest resolve uma linha ou alias ("22", "lts") na versão mais nova que o gerenciador conhece.
	LatestOf(ctx context.Context, r runner.Runner, m catalog.Method, line string) (string, error)
	// Remote lista as versões disponíveis para instalar.
	Remote(ctx context.Context, r runner.Runner, m catalog.Method) ([]string, error)
	// PinCmd grava v no arquivo de config do projeto; ok=false quando o gerenciador não fixa assim.
	PinCmd(m catalog.Method, v, file string) (c runner.Cmd, ok bool)
	// DetectEnv são as variáveis que impedem o gerenciador de instalar algo durante a detecção.
	DetectEnv() []string
}

// ErrUnsupported indica uma consulta que o gerenciador não oferece.
var ErrUnsupported = errors.New("not supported by this backend")

// ChooseVersioned devolve o primeiro método do item, compatível com a plataforma, cujo backend
// instala versões escolhidas (o uv no macOS sai pelo mise, não pelo brew).
func ChooseVersioned(it *catalog.Item, p platform.Platform) (catalog.Method, Versioned, error) {
	for _, m := range it.Install {
		b, ok := Get(m.Backend)
		if !ok || !whenMatches(m.When, p) || !b.Supports(m, p) {
			continue
		}
		if v, ok := b.(Versioned); ok {
			return m, v, nil
		}
	}
	return catalog.Method{}, nil, errors.New(i18n.T("err.no_versioned_method", it.ID))
}

// --- mise ---

func (mise) InstallVersion(m catalog.Method, v string, _ VersionExtra) []runner.Cmd {
	return []runner.Cmd{withGoToolchain(m, argv("mise", "mise", "install", m.Package+"@"+v))}
}

func (mise) Current(ctx context.Context, r runner.Runner, m catalog.Method, dir string) (string, bool) {
	c := argv("", "mise", "current", m.Package)
	c.Dir = dir
	res := r.Run(ctx, c, io.Discard)
	if !res.OK() {
		return "", false
	}
	// stdout e stderr vêm juntos: os avisos ("mise WARN ... does not have a version set") ficam de fora
	for _, line := range strings.Split(res.Output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "mise ") {
			continue
		}
		return strings.Fields(line)[0], true
	}
	return "", false
}

func (mise) Installed(ctx context.Context, r runner.Runner, m catalog.Method) ([]string, error) {
	res := r.Run(ctx, argv("", "mise", "ls", "--installed", "--json", m.Package), io.Discard)
	if !res.OK() {
		return nil, errors.New(strings.TrimSpace(res.Output))
	}
	var rows []struct {
		Version   string `json:"version"`
		Installed bool   `json:"installed"`
	}
	if err := json.Unmarshal([]byte(res.Output), &rows); err != nil {
		return nil, err
	}
	var out []string
	for _, row := range rows {
		if row.Installed {
			out = append(out, row.Version)
		}
	}
	return out, nil
}

func (mise) LatestOf(ctx context.Context, r runner.Runner, m catalog.Method, line string) (string, error) {
	res := r.Run(ctx, argv("", "mise", "latest", m.Package+"@"+line), io.Discard)
	v := strings.TrimSpace(res.Output)
	if !res.OK() || v == "" {
		return "", runErr(res, "mise latest "+m.Package+"@"+line)
	}
	return lastLine(v), nil
}

func (mise) Remote(ctx context.Context, r runner.Runner, m catalog.Method) ([]string, error) {
	res := r.Run(ctx, argv("", "mise", "ls-remote", m.Package), io.Discard)
	if !res.OK() {
		return nil, runErr(res, "mise ls-remote "+m.Package)
	}
	return strings.Fields(res.Output), nil
}

func (mise) PinCmd(m catalog.Method, v, file string) (runner.Cmd, bool) {
	return argv("mise", "mise", "use", "--path", file, m.Package+"@"+v), true
}

func (mise) DetectEnv() []string {
	return []string{"MISE_NOT_FOUND_AUTO_INSTALL=false", "MISE_AUTO_INSTALL=false", "MISE_EXEC_AUTO_INSTALL=false"}
}

// --- rustup ---

func (rustup) InstallVersion(_ catalog.Method, v string, x VersionExtra) []runner.Cmd {
	args := []string{"rustup", "toolchain", "install", v}
	for _, c := range x.Components {
		args = append(args, "--component", c)
	}
	for _, t := range x.Targets {
		args = append(args, "--target", t)
	}
	return []runner.Cmd{argv("rustup", args...)}
}

// hostTriple é o sufixo de plataforma dos nomes do rustup ("1.82.0-x86_64-unknown-linux-gnu").
var hostTriple = regexp.MustCompile(`-(x86_64|aarch64|arm64|i686|armv7)-.*$`)

func (rustup) Installed(ctx context.Context, r runner.Runner, _ catalog.Method) ([]string, error) {
	res := r.Run(ctx, argv("", "rustup", "toolchain", "list"), io.Discard)
	if !res.OK() {
		return nil, errors.New(strings.TrimSpace(res.Output))
	}
	var out []string
	for _, line := range strings.Split(res.Output, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "no") && len(f) > 1 { // "no installed toolchains"
			continue
		}
		out = append(out, hostTriple.ReplaceAllString(f[0], ""))
	}
	return out, nil
}

// O rustup resolve o rust-toolchain.toml sozinho; o estado vem da lista de toolchains.
func (rustup) Current(context.Context, runner.Runner, catalog.Method, string) (string, bool) {
	return "", false
}

func (rustup) LatestOf(context.Context, runner.Runner, catalog.Method, string) (string, error) {
	return "", ErrUnsupported
}

func (rustup) Remote(context.Context, runner.Runner, catalog.Method) ([]string, error) {
	return nil, ErrUnsupported
}

// O rustup já lê o rust-toolchain.toml: não há o que fixar.
func (rustup) PinCmd(catalog.Method, string, string) (runner.Cmd, bool) { return runner.Cmd{}, false }

func (rustup) DetectEnv() []string { return []string{"RUSTUP_AUTO_INSTALL=0"} }

// runErr descreve a falha de uma consulta: a saída, o erro de execução (mise ausente) ou o comando.
func runErr(res runner.Result, cmd string) error {
	if out := strings.TrimSpace(res.Output); out != "" {
		return errors.New(lastLine(out))
	}
	if res.Err != nil {
		return res.Err
	}
	return errors.New(cmd + " failed")
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
