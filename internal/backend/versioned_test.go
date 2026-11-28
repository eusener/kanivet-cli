package backend

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/eusener/kanivet-cli/internal/catalog"
	"github.com/eusener/kanivet-cli/internal/runner"
)

func versioned(t *testing.T, name string) Versioned {
	t.Helper()
	v, ok := get(t, name).(Versioned)
	if !ok {
		t.Fatalf("%s devia implementar Versioned", name)
	}
	return v
}

func TestInstallVersionNeverTouchesDefault(t *testing.T) {
	m := versioned(t, "mise")
	eq(t, "mise node", m.InstallVersion(catalog.Method{Backend: "mise", Package: "node"}, "20", VersionExtra{}), "mise install node@20")
	got := m.InstallVersion(catalog.Method{Backend: "mise", Package: "go:golang.org/x/tools/gopls"}, "0.17.0", VersionExtra{})
	if len(got) != 1 || len(got[0].Env) != 1 || got[0].Env[0] != "GOTOOLCHAIN=auto" {
		t.Fatalf("pacote go: sem GOTOOLCHAIN=auto: %+v", got)
	}
	r := versioned(t, "rustup")
	eq(t, "rustup", r.InstallVersion(catalog.Method{Backend: "rustup"}, "1.82.0",
		VersionExtra{Components: []string{"clippy", "rustfmt"}, Targets: []string{"wasm32-unknown-unknown"}}),
		"rustup toolchain install 1.82.0 --component clippy --component rustfmt --target wasm32-unknown-unknown")
	for _, b := range []Versioned{m, r} {
		for _, c := range b.InstallVersion(catalog.Method{Package: "node"}, "20", VersionExtra{}) {
			s := " " + c.String() + " "
			if strings.Contains(s, " -g ") || strings.Contains(s, " default ") || strings.Contains(s, " use ") {
				t.Fatalf("%s troca a versão padrão: %s", b.Name(), c.String())
			}
		}
	}
}

func TestMiseQueries(t *testing.T) {
	m := versioned(t, "mise")
	meth := catalog.Method{Backend: "mise", Package: "node"}
	f := &runner.FakeRunner{Responses: map[string]runner.Result{
		"mise ls --installed --json node": {Output: `[{"version":"22.11.0","installed":true},{"version":"24.1.0","installed":false}]`},
		"mise latest node@22":             {Output: "22.11.0\n"},
		"mise ls-remote node":             {Output: "20.0.0\n22.11.0\n"},
	}}
	ctx := context.Background()
	if vs, err := m.Installed(ctx, f, meth); err != nil || strings.Join(vs, ",") != "22.11.0" {
		t.Fatalf("Installed = %v, %v", vs, err)
	}
	if v, err := m.LatestOf(ctx, f, meth, "22"); err != nil || v != "22.11.0" {
		t.Fatalf("LatestOf = %q, %v", v, err)
	}
	if vs, err := m.Remote(ctx, f, meth); err != nil || len(vs) != 2 {
		t.Fatalf("Remote = %v, %v", vs, err)
	}
	if _, err := m.LatestOf(ctx, f, meth, "99"); err == nil {
		t.Fatal("LatestOf sem resposta devia falhar")
	}
	c, ok := m.PinCmd(meth, "22", "/w/app/mise.toml")
	if !ok || c.String() != "mise use --path /w/app/mise.toml node@22" {
		t.Fatalf("PinCmd = %q, %v", c.String(), ok)
	}
}

func TestRustupQueries(t *testing.T) {
	r := versioned(t, "rustup")
	f := &runner.FakeRunner{Responses: map[string]runner.Result{
		"rustup toolchain list": {Output: "stable-x86_64-unknown-linux-gnu (active, default)\n1.82.0-aarch64-apple-darwin\nnightly-2024-05-01-x86_64-unknown-linux-gnu\n"},
	}}
	vs, err := r.Installed(context.Background(), f, catalog.Method{})
	if err != nil || strings.Join(vs, ",") != "stable,1.82.0,nightly-2024-05-01" {
		t.Fatalf("Installed = %v, %v", vs, err)
	}
	if _, ok := r.PinCmd(catalog.Method{}, "1.82.0", "x"); ok {
		t.Fatal("rustup lê o rust-toolchain.toml: não fixa")
	}
	if _, err := r.LatestOf(context.Background(), f, catalog.Method{}, "1"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("LatestOf err = %v", err)
	}
}

func TestChooseVersioned(t *testing.T) {
	uv := &catalog.Item{ID: "uv", Platforms: nil, Install: []catalog.Method{
		{Backend: "brew", Package: "uv", When: &catalog.When{OS: "macos"}},
		{Backend: "mise", Package: "aqua:astral-sh/uv"},
	}}
	m, b, err := ChooseVersioned(uv, mac)
	if err != nil || b.Name() != "mise" || m.Package != "aqua:astral-sh/uv" {
		t.Fatalf("no macOS o uv por versão sai pelo mise: %+v %v %v", m, b, err)
	}
	php := &catalog.Item{ID: "php", Install: []catalog.Method{{Backend: "script", Inline: "true"}}}
	if _, _, err := ChooseVersioned(php, ubuntu); err == nil {
		t.Fatal("php sem mise/rustup devia falhar")
	}
}

func TestMiseCurrent(t *testing.T) {
	m := versioned(t, "mise")
	meth := catalog.Method{Backend: "mise", Package: "node"}
	f := &runner.FakeRunner{Responses: map[string]runner.Result{
		"mise current node":   {Output: "mise WARN  something\n20.18.1\n"},
		"mise current python": {Output: "mise WARN  Plugin python does not have a version set\n"},
	}}
	v, ok := m.Current(context.Background(), f, meth, "/w/app")
	if !ok || v != "20.18.1" || f.Calls[0].Dir != "/w/app" {
		t.Fatalf("Current = %q, %v (dir %q)", v, ok, f.Calls[0].Dir)
	}
	if v, ok := m.Current(context.Background(), f, catalog.Method{Package: "python"}, "/w/app"); ok || v != "" {
		t.Fatalf("sem versão definida: %q, %v", v, ok)
	}
	if _, ok := versioned(t, "rustup").Current(context.Background(), f, catalog.Method{}, "/w/app"); ok {
		t.Fatal("rustup não responde Current")
	}
}
