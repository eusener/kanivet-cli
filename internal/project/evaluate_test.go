package project

import (
	"context"
	"strings"
	"testing"

	"github.com/eusener/kanivet-cli/internal/catalog"
	"github.com/eusener/kanivet-cli/internal/platform"
	"github.com/eusener/kanivet-cli/internal/runner"
)

var linux = platform.Platform{OS: platform.Linux, Arch: "amd64", Distro: "ubuntu", PkgManager: "apt", Shell: "zsh", Home: home}

// fakeMachine responde comandos por texto exato; o que não estiver lá falha (exit 1).
// Os comandos de detecção no diretório também ficam registrados com o Dir usado.
func fakeMachine(t *testing.T, responses map[string]string) (*Machine, *runner.FakeRunner) {
	t.Helper()
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	f := &runner.FakeRunner{Func: func(_ context.Context, cmd runner.Cmd) (runner.Result, bool) {
		if out, ok := responses[cmd.String()]; ok {
			return runner.Result{Output: out}, true
		}
		return runner.Result{ExitCode: 1, Output: "not found"}, true
	}}
	return &Machine{R: f, P: linux, Cat: c}, f
}

func req(t *testing.T, r *Report, item string) Req {
	t.Helper()
	return mustReq(t, r, item)
}

func evaluated(t *testing.T, responses map[string]string, files map[string]string) (*Report, *runner.FakeRunner) {
	t.Helper()
	m, f := fakeMachine(t, responses)
	r := scan(t, "/w/app", files)
	m.Evaluate(context.Background(), r)
	return r, f
}

func TestEvaluateActiveSatisfies(t *testing.T) {
	r, f := evaluated(t, map[string]string{"node --version": "v22.11.0\n"},
		map[string]string{"/w/app/package.json": `{"engines":{"node":">=20"}}`})
	q := req(t, r, "node")
	if q.State != StateOK || q.Active != "22.11.0" || q.Pinnable {
		t.Fatalf("node = %+v", q)
	}
	ran := false
	for _, c := range f.Calls {
		if c.String() == "node --version" {
			ran = true
			if c.Dir != home || !strings.Contains(strings.Join(c.Env, " "), "MISE_NOT_FOUND_AUTO_INSTALL=false") {
				t.Fatalf("o detect roda fora do projeto e sem auto-install: %+v", c)
			}
		}
	}
	if !ran {
		t.Fatal("o detect do node não rodou")
	}
}

// Nenhum binário de ferramenta roda dentro do projeto (wrappers como o node do lerd instalariam
// a versão do .nvmrc): só o `mise current`, que não instala nada.
func TestEvaluateRunsNothingInsideProject(t *testing.T) {
	_, f := evaluated(t, map[string]string{"node --version": "v26.1.0\n"}, map[string]string{
		"/w/app/.nvmrc": "20", "/w/app/.python-version": "3.12", "/w/app/go.mod": "module x\ngo 1.22\n",
	})
	for _, c := range f.Calls {
		if c.Dir == "/w/app" && !strings.HasPrefix(c.String(), "mise current ") {
			t.Fatalf("comando dentro do projeto: %q", c.String())
		}
	}
}

func TestEvaluateMiseCurrentInstalled(t *testing.T) {
	r, _ := evaluated(t, map[string]string{
		"mise current node":               "20.18.1\n",
		"mise ls --installed --json node": `[{"version":"20.18.1","installed":true},{"version":"26.1.0","installed":true}]`,
		"node --version":                  "v26.1.0\n",
	}, map[string]string{"/w/app/.tool-versions": "nodejs 20\n"})
	if q := req(t, r, "node"); q.State != StateOK || q.Active != "20.18.1" {
		t.Fatalf("o mise.toml/.tool-versions do projeto ativa a 20 instalada: %+v", q)
	}
}

func TestEvaluateMiseCurrentNotInstalled(t *testing.T) {
	r, _ := evaluated(t, map[string]string{
		"mise current node":               "mise WARN  node@19.0.0 not installed\n19.0.0\n",
		"mise ls --installed --json node": `[{"version":"26.1.0","installed":true}]`,
		"node --version":                  "v26.1.0\n",
	}, map[string]string{"/w/app/.tool-versions": "nodejs 19.0.0\n"})
	if q := req(t, r, "node"); q.State != StateMissing || q.Active != "26.1.0" {
		t.Fatalf("pedida e não instalada: vale a global, que não atende: %+v", q)
	}
}

func TestEvaluateInstalledNotActive(t *testing.T) {
	r, _ := evaluated(t, map[string]string{
		"python3 --version":                                     "Python 3.13.1\n",
		"mise ls --installed --json python":                     `[{"version":"3.13.1","installed":true},{"version":"3.11.9","installed":true},{"version":"3.11.4","installed":true}]`,
		"mise settings get idiomatic_version_file_enable_tools": "[]",
	}, map[string]string{"/w/app/.python-version": "3.11\n"})
	q := req(t, r, "python")
	if q.State != StateInstalled || q.Using != "3.11.9" || q.Active != "3.13.1" {
		t.Fatalf("python = %+v", q)
	}
	if !q.Pinnable { // .python-version com a leitura idiomática desligada no mise
		t.Fatalf("python devia poder ser fixado: %+v", q)
	}
}

func TestEvaluateMissing(t *testing.T) {
	r, _ := evaluated(t, map[string]string{
		"go version":                    "go version go1.22.5 linux/amd64\n",
		"mise ls --installed --json go": `[{"version":"1.22.5","installed":true}]`,
	}, map[string]string{"/w/app/go.mod": "module x\ngo 1.22\ntoolchain go1.23.4\n"})
	if q := req(t, r, "go"); q.State != StateMissing {
		t.Fatalf("go = %+v", q)
	}
}

func TestEvaluateWithoutMise(t *testing.T) {
	r, _ := evaluated(t, nil, map[string]string{"/w/app/.nvmrc": "20"})
	q := req(t, r, "node")
	if q.State != StateMissing || !q.Pinnable {
		t.Fatalf("node = %+v", q)
	}
}

func TestEvaluateIdiomaticEnabledNotPinnable(t *testing.T) {
	r, _ := evaluated(t, map[string]string{
		"mise settings get idiomatic_version_file_enable_tools": `["node", "python"]`,
	}, map[string]string{"/w/app/.nvmrc": "20"})
	if q := req(t, r, "node"); q.Pinnable {
		t.Fatalf("o mise já lê o .nvmrc: não há o que fixar: %+v", q)
	}
}

func TestEvaluateMiseFilesNotPinnable(t *testing.T) {
	r, _ := evaluated(t, nil, map[string]string{"/w/app/.tool-versions": "nodejs 20\n", "/w/app/mise.toml": "[tools]\npython = \"3.12\"\n"})
	if req(t, r, "node").Pinnable || req(t, r, "python").Pinnable {
		t.Fatalf("origem que o mise lê não se fixa: %+v", r.Reqs)
	}
}

func TestEvaluateRust(t *testing.T) {
	files := map[string]string{"/w/app/rust-toolchain.toml": "[toolchain]\nchannel = \"1.82.0\"\n"}
	r, _ := evaluated(t, map[string]string{"rustup toolchain list": "stable-x86_64-unknown-linux-gnu (default)\n"}, files)
	q := req(t, r, "rust")
	if q.State != StateMissing || q.Pinnable {
		t.Fatalf("rust = %+v", q)
	}
	r, _ = evaluated(t, map[string]string{"rustup toolchain list": "stable-x86_64-unknown-linux-gnu (default)\n1.82.0-x86_64-unknown-linux-gnu\n"}, files)
	if q := req(t, r, "rust"); q.State != StateOK || q.Active != "1.82.0" {
		t.Fatalf("rust = %+v", q)
	}
}

func TestEvaluateAlias(t *testing.T) {
	r, _ := evaluated(t, map[string]string{
		"mise latest node@lts": "24.11.1\n",
		"node --version":       "v24.3.0\n",
	}, map[string]string{"/w/app/.nvmrc": "lts/*"})
	if q := req(t, r, "node"); q.State != StateOK {
		t.Fatalf("node 24 atende lts=24: %+v", q)
	}
}

func TestEvaluateUnmanagedOnPlatform(t *testing.T) {
	m, _ := fakeMachine(t, nil)
	m.Cat.Items["bun"].Platforms = []platform.OS{platform.MacOS}
	r := scan(t, "/w/app", map[string]string{"/w/app/bun.lock": ""})
	m.Evaluate(context.Background(), r)
	noReq(t, r, "bun")
	wantUnmanaged(t, r, "bun")
}

func resolved(t *testing.T, responses map[string]string, files map[string]string) *Report {
	t.Helper()
	m, _ := fakeMachine(t, responses)
	r := scan(t, "/w/app", files)
	m.Evaluate(context.Background(), r)
	m.Resolve(context.Background(), r)
	return r
}

func TestResolveCatalogLine(t *testing.T) {
	r := resolved(t, map[string]string{
		"mise latest node@22": "22.11.0", "mise latest node@24": "24.11.1", "mise latest node@20": "20.18.1",
	}, map[string]string{"/w/app/package.json": `{"engines":{"node":">=20 <23"}}`})
	if q := req(t, r, "node"); q.Install != "22" {
		t.Fatalf("node = %+v", q)
	}
}

func TestResolveLaterCatalogLine(t *testing.T) {
	r := resolved(t, map[string]string{
		"mise latest node@22": "22.11.0", "mise latest node@24": "24.11.1",
	}, map[string]string{"/w/app/package.json": `{"engines":{"node":">=24"}}`})
	if q := req(t, r, "node"); q.Install != "24" {
		t.Fatalf("node = %+v", q)
	}
}

func TestResolveFallbackRemote(t *testing.T) {
	r := resolved(t, map[string]string{
		"mise latest python@3.13": "3.13.1", "mise latest python@3.12": "3.12.8", "mise latest python@3.11": "3.11.11",
		"mise ls-remote python": "3.8.20\n3.9.0\n3.9.21\n3.9.22rc1\n3.10.16\n3.13.1\n",
	}, map[string]string{"/w/app/pyproject.toml": "[project]\nrequires-python = \">=3.9,<3.10\"\n"})
	if q := req(t, r, "python"); q.Install != "3.9.21" {
		t.Fatalf("python = %+v", q)
	}
}

func TestResolveNoMatch(t *testing.T) {
	r := resolved(t, map[string]string{
		"mise latest node@22": "22.11.0", "mise ls-remote node": "20.0.0\n22.11.0\n",
	}, map[string]string{"/w/app/package.json": `{"engines":{"node":">=99"}}`})
	if q := req(t, r, "node"); q.Install != "" || q.Error != ErrNoMatch {
		t.Fatalf("node = %+v", q)
	}
}

// Sem mise (ele entra no plano) ou sem rede: vale a primeira linha cujo topo satisfaz.
func TestResolveWithoutManager(t *testing.T) {
	r := resolved(t, nil, map[string]string{"/w/app/pyproject.toml": "[project]\nrequires-python = \">=3.11,<3.13\"\n"})
	if q := req(t, r, "python"); q.Install != "3.12" || q.Error != "" {
		t.Fatalf("python = %+v", q)
	}
	r = resolved(t, nil, map[string]string{"/w/app/package.json": `{"engines":{"node":">=20 <23"}}`})
	if q := req(t, r, "node"); q.Install != "22" {
		t.Fatalf("node = %+v", q)
	}
}

func TestResolveOfflineNoLine(t *testing.T) {
	r := resolved(t, nil, map[string]string{"/w/app/package.json": `{"engines":{"node":">=99"}}`})
	q := req(t, r, "node")
	if q.Install != "" || q.Error != ErrResolve || q.Detail == "" {
		t.Fatalf("sem linha e sem mise: erro com detalhe: %+v", q)
	}
}

func TestResolveExactAndAny(t *testing.T) {
	r := resolved(t, nil, map[string]string{"/w/app/.tool-versions": "nodejs 20.11.1\n", "/w/app/uv.lock": ""})
	if q := req(t, r, "node"); q.Install != "20.11.1" {
		t.Fatalf("node = %+v", q)
	}
	if q := req(t, r, "uv"); q.Install != "latest" { // o uv do catálogo não fixa linha
		t.Fatalf("uv = %+v", q)
	}
}

func TestResolveGoToolchain(t *testing.T) {
	r := resolved(t, nil, map[string]string{"/w/app/go.mod": "module x\ngo 1.22\ntoolchain go1.23.4\n"})
	if q := req(t, r, "go"); q.Install != "1.23.4" {
		t.Fatalf("go = %+v", q)
	}
}

func TestResolveJavaVendor(t *testing.T) {
	r := resolved(t, map[string]string{
		"mise latest java@temurin-21": "temurin-21.0.5+11.0.LTS",
	}, map[string]string{"/w/app/pom.xml": "<java.version>17</java.version>"})
	if q := req(t, r, "java"); q.Install != "temurin-21" {
		t.Fatalf("java = %+v", q)
	}
}

func TestPrerelease(t *testing.T) {
	for v, want := range map[string]bool{"22.0.0": false, "22.0.0-rc.1": true, "3.14.0a1": true, "1.24rc2": true, "temurin-21.0.5+11.0.LTS": false} {
		if got := prerelease(v); got != want {
			t.Errorf("prerelease(%q) = %v", v, got)
		}
	}
}
