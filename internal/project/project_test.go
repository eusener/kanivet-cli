package project

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/eusener/kanivet-cli/internal/catalog"
)

const home = "/home/u"

func projectData(t *testing.T) catalog.ProjectData {
	t.Helper()
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	return c.Project
}

// mapfs monta um fstest.MapFS com caminhos absolutos ("/home/u/app/.nvmrc").
func mapfs(files map[string]string) fstest.MapFS {
	m := fstest.MapFS{}
	for p, data := range files {
		m[strings.TrimPrefix(p, "/")] = &fstest.MapFile{Data: []byte(data)}
	}
	return m
}

func scan(t *testing.T, start string, files map[string]string) *Report {
	t.Helper()
	return Scan(mapfs(files), start, home, projectData(t))
}

func mustReq(t *testing.T, r *Report, item string) Req {
	t.Helper()
	q, ok := r.Req(item)
	if !ok {
		t.Fatalf("sem requisito de %s; reqs=%+v unmanaged=%+v warnings=%+v", item, r.Reqs, r.Unmanaged, r.Warnings)
	}
	return q
}

func noReq(t *testing.T, r *Report, item string) {
	t.Helper()
	if q, ok := r.Req(item); ok {
		t.Fatalf("requisito inesperado de %s: %+v", item, q)
	}
}

func wantUnmanaged(t *testing.T, r *Report, tool string) {
	t.Helper()
	for _, u := range r.Unmanaged {
		if u.Tool == tool {
			return
		}
	}
	t.Fatalf("%s devia estar em Unmanaged: %+v", tool, r.Unmanaged)
}

func wantWarning(t *testing.T, r *Report, kind WarnKind, path string) {
	t.Helper()
	for _, w := range r.Warnings {
		if w.Kind == kind && w.Path == path {
			return
		}
	}
	t.Fatalf("sem aviso %s em %s: %+v", kind, path, r.Warnings)
}

// --- Busca dos arquivos do projeto ---

func TestScanSubdirectoryStopsAtGit(t *testing.T) {
	r := scan(t, "/home/u/code/app/src", map[string]string{
		"/home/u/code/app/.git/HEAD": "ref",
		"/home/u/code/app/.nvmrc":    "20\n",
		"/home/u/code/.nvmrc":        "18\n",
	})
	q := mustReq(t, r, "node")
	if q.Spec != "20" || q.Path != "../.nvmrc" || q.Source != ".nvmrc" {
		t.Fatalf("node = %+v", q)
	}
	if r.Root != "/home/u/code/app" {
		t.Fatalf("Root = %q", r.Root)
	}
}

func TestScanHomeIsNotProject(t *testing.T) {
	r := scan(t, home, map[string]string{"/home/u/.tool-versions": "nodejs 20\n"})
	if !r.Empty() {
		t.Fatalf("home não é projeto: %+v", r)
	}
}

func TestScanStopsBeforeHome(t *testing.T) {
	r := scan(t, "/home/u/app", map[string]string{"/home/u/.tool-versions": "nodejs 20\n"})
	if !r.Empty() {
		t.Fatalf("arquivo do home não conta: %+v", r)
	}
}

func TestScanNearestFilePerSource(t *testing.T) {
	r := scan(t, "/home/u/mono/web", map[string]string{
		"/home/u/mono/.git/HEAD":        "",
		"/home/u/mono/web/package.json": `{"engines":{"node":">=20"}}`,
		"/home/u/mono/package.json":     `{"engines":{"node":">=18"}}`,
	})
	if q := mustReq(t, r, "node"); q.Spec != ">=20" || q.Path != "package.json" {
		t.Fatalf("node = %+v", q)
	}
}

// --- Arquivos de versão ---

func TestNvmrcPrefix(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/.nvmrc": "v20\n"})
	q := mustReq(t, r, "node")
	if q.Kind != KindVersion || q.Want != "20" || q.Source != ".nvmrc" {
		t.Fatalf("node = %+v", q)
	}
	if !q.Constraint.Check("20.11.1") || q.Constraint.Check("21.0.0") {
		t.Fatalf("prefixo 20 devia casar só 20.x")
	}
}

func TestNvmrcAlias(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/.nvmrc": "lts/*\n"})
	if q := mustReq(t, r, "node"); q.Kind != KindAlias || q.Want != "lts" {
		t.Fatalf("node = %+v", q)
	}
}

func TestToolVersionsSeveralTools(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/.tool-versions": "# ferramentas\nnodejs 20.11.1\npython 3.12.2 3.11.9\n"})
	n, py := mustReq(t, r, "node"), mustReq(t, r, "python")
	if n.Want != "20.11.1" || n.Source != ".tool-versions" || py.Want != "3.12.2" || py.Source != ".tool-versions" {
		t.Fatalf("node=%+v python=%+v", n, py)
	}
}

func TestMiseTOML(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/mise.toml": `
[tools]
node = "22"
python = ["3.12", "3.11"]
go = { version = "1.23.4" }
erlang = "27"
`})
	if mustReq(t, r, "node").Want != "22" || mustReq(t, r, "python").Want != "3.12" || mustReq(t, r, "go").Want != "1.23.4" {
		t.Fatalf("reqs = %+v", r.Reqs)
	}
	wantUnmanaged(t, r, "erlang")
}

func TestMiseTOMLInvalid(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/mise.toml": "[tools\nnode = 2", "/w/app/.nvmrc": "20"})
	wantWarning(t, r, WarnParse, "mise.toml")
	mustReq(t, r, "node")
}

func TestJavaVersionGetsVendor(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/.java-version": "21\n"})
	q := mustReq(t, r, "java")
	if q.Want != "temurin-21" || !q.Constraint.Check("21.0.5") {
		t.Fatalf("java = %+v", q)
	}
	r = scan(t, "/w/app", map[string]string{"/w/app/.tool-versions": "java zulu-17.0.9\n"})
	if q := mustReq(t, r, "java"); q.Want != "zulu-17.0.9" || !q.Constraint.Check("17.0.9") {
		t.Fatalf("java = %+v", q)
	}
}

func TestSdkmanrc(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/.sdkmanrc": "java=21.0.2-tem\nmaven=3.9.6\n"})
	if q := mustReq(t, r, "java"); q.Want != "temurin-21.0.2" {
		t.Fatalf("java = %+v", q)
	}
	wantUnmanaged(t, r, "maven")
}

func TestRustToolchainTOML(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/rust-toolchain.toml": "[toolchain]\nchannel = \"1.82.0\"\ncomponents = [\"clippy\"]\ntargets = [\"wasm32-unknown-unknown\"]\n"})
	q := mustReq(t, r, "rust")
	if q.Kind != KindVersion || q.Want != "1.82.0" || len(q.Components) != 1 || q.Components[0] != "clippy" || q.Targets[0] != "wasm32-unknown-unknown" {
		t.Fatalf("rust = %+v", q)
	}
}

func TestRustToolchainPlainChannel(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/rust-toolchain": "nightly-2024-05-01\n"})
	if q := mustReq(t, r, "rust"); q.Kind != KindAlias || q.Want != "nightly-2024-05-01" {
		t.Fatalf("rust = %+v", q)
	}
}

func TestOtherIdiomaticFiles(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{
		"/w/app/.python-version": "3.12.2\n",
		"/w/app/.go-version":     "1.23.4\n",
		"/w/app/.node-version":   "22.11.0\n",
	})
	if mustReq(t, r, "python").Want != "3.12.2" || mustReq(t, r, "go").Want != "1.23.4" || mustReq(t, r, "node").Want != "22.11.0" {
		t.Fatalf("reqs = %+v", r.Reqs)
	}
}

// --- Mapeamento ---

func TestAliasGolang(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/.tool-versions": "golang 1.23.4\n"})
	if q := mustReq(t, r, "go"); q.Tool != "golang" {
		t.Fatalf("go = %+v", q)
	}
}

func TestOutOfScopeLanguages(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/.tool-versions": "ruby 3.3.0\nphp 8.3.0\n"})
	if len(r.Reqs) != 0 {
		t.Fatalf("ruby e php não viram requisito: %+v", r.Reqs)
	}
	wantUnmanaged(t, r, "ruby")
	wantUnmanaged(t, r, "php")
}

// --- Manifestos ---

func TestEnginesNode(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/package.json": `{"engines": {"node": ">=20 <23"}}`})
	q := mustReq(t, r, "node")
	if q.Kind != KindRange || q.Spec != ">=20 <23" || q.Source != "package.json (engines)" {
		t.Fatalf("node = %+v", q)
	}
}

func TestEnginesInvalidRange(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/package.json": `{"engines": {"node": "node, qualquer uma"}}`})
	noReq(t, r, "node")
	wantWarning(t, r, WarnRange, "package.json")
}

func TestPackageJSONInvalid(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/package.json": `{"engines":`, "/w/app/.python-version": "3.12"})
	wantWarning(t, r, WarnParse, "package.json")
	mustReq(t, r, "python")
}

func TestRequiresPython(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/pyproject.toml": "[project]\nname = \"x\"\nrequires-python = \">=3.11,<3.13\"\n"})
	q := mustReq(t, r, "python")
	if q.Spec != ">=3.11,<3.13" || q.Source != "pyproject.toml (requires-python)" || !q.Constraint.Check("3.12.1") {
		t.Fatalf("python = %+v", q)
	}
}

func TestPoetryPython(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/pyproject.toml": "[tool.poetry.dependencies]\npython = \"^3.11\"\n"})
	if q := mustReq(t, r, "python"); q.Source != "pyproject.toml (tool.poetry)" || q.Constraint.Check("4.0.0") {
		t.Fatalf("python = %+v", q)
	}
}

func TestRuntimeTxt(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/runtime.txt": "python-3.11.4\n"})
	if q := mustReq(t, r, "python"); q.Want != "3.11.4" {
		t.Fatalf("python = %+v", q)
	}
}

func TestGoModToolchain(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/go.mod": "module x\n\ngo 1.22\n\ntoolchain go1.23.4\n"})
	q := mustReq(t, r, "go")
	if q.Spec != ">=1.23.4" || q.Want != "1.23.4" || q.Kind != KindRange {
		t.Fatalf("go = %+v", q)
	}
}

func TestGoModWithoutToolchain(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/go.mod": "module x\n\ngo 1.22\n"})
	if q := mustReq(t, r, "go"); q.Spec != ">=1.22" || q.Want != "" {
		t.Fatalf("go = %+v", q)
	}
}

func TestGlobalJSON(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/global.json": `{"sdk": {"version": "8.0.100", "rollForward": "latestFeature"}}`})
	q := mustReq(t, r, "dotnet")
	if q.Spec != ">=8.0.100 <8.1" || !q.Constraint.Check("8.0.404") || q.Constraint.Check("9.0.100") {
		t.Fatalf("dotnet = %+v", q)
	}
}

func TestPomAndGradle(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/pom.xml": "<project><properties><java.version>17</java.version></properties></project>"})
	if q := mustReq(t, r, "java"); q.Spec != ">=17" {
		t.Fatalf("java = %+v", q)
	}
	r = scan(t, "/w/app", map[string]string{"/w/app/pom.xml": "<properties><maven.compiler.release>1.8</maven.compiler.release></properties>"})
	if q := mustReq(t, r, "java"); q.Spec != ">=8" {
		t.Fatalf("java = %+v", q)
	}
	r = scan(t, "/w/app", map[string]string{"/w/app/build.gradle.kts": "java { toolchain { languageVersion = JavaLanguageVersion.of(21) } }"})
	if q := mustReq(t, r, "java"); q.Spec != ">=21" || q.Source != "build.gradle.kts" {
		t.Fatalf("java = %+v", q)
	}
}

func TestPomIndirect(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/pom.xml": "<java.version>${jdk.level}</java.version>"})
	noReq(t, r, "java")
	wantWarning(t, r, WarnIndirect, "pom.xml")
}

// --- Gerenciador de pacotes ---

func TestPackageManagerField(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/package.json": `{"packageManager": "pnpm@9.12.0+sha512.abc"}`})
	q := mustReq(t, r, "pnpm")
	if q.Want != "9.12.0" || q.Source != "package.json (packageManager)" {
		t.Fatalf("pnpm = %+v", q)
	}
}

func TestLockfileOnly(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/uv.lock": "version = 1\n"})
	q := mustReq(t, r, "uv")
	if q.Kind != KindAny || q.Source != "uv.lock" {
		t.Fatalf("uv = %+v", q)
	}
}

func TestYarnUnmanaged(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/package.json": `{"packageManager": "yarn@4.5.0"}`, "/w/app/yarn.lock": ""})
	wantUnmanaged(t, r, "yarn")
	noReq(t, r, "yarn")
}

// --- Frameworks ---

func TestFrameworkNext(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/package.json": `{"dependencies": {"next": "^15.0.0", "react": "^19"}}`})
	q := mustReq(t, r, "node")
	if q.Source != "framework: next 15" || q.Rank != RankFramework || !q.Constraint.Check("18.18.0") || q.Constraint.Check("18.17.0") {
		t.Fatalf("node = %+v", q)
	}
}

func TestFrameworkIgnoredWhenDeclared(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{
		"/w/app/package.json": `{"dependencies": {"next": "^15.0.0"}}`,
		"/w/app/.nvmrc":       "22",
	})
	if q := mustReq(t, r, "node"); q.Spec != "22" || q.Source != ".nvmrc" {
		t.Fatalf("node = %+v", q)
	}
}

func TestFrameworkDjango(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/pyproject.toml": "[project]\ndependencies = [\"Django[argon2]>=5.1; python_version>'3'\", \"requests\"]\n"})
	q := mustReq(t, r, "python")
	if q.Source != "framework: django 5.1" || !q.Constraint.Check("3.10.0") || q.Constraint.Check("3.9.9") {
		t.Fatalf("python = %+v", q)
	}
}

func TestSeveralFrameworksIntersect(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/package.json": `{"devDependencies": {"vite": "^7.1.0", "astro": "^6.0.0"}}`})
	q := mustReq(t, r, "node")
	if q.Source != "framework: astro 6, vite 7.1" || q.Constraint.Check("20.19.0") || !q.Constraint.Check("22.12.0") {
		t.Fatalf("node = %+v", q)
	}
}

// --- Precedência ---

func TestPrecedenceAgree(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{"/w/app/.nvmrc": "20", "/w/app/package.json": `{"engines":{"node":">=18"}}`})
	if q := mustReq(t, r, "node"); q.Spec != "20" {
		t.Fatalf("node = %+v", q)
	}
	if len(r.Conflicts) != 0 {
		t.Fatalf("sem conflito: %+v", r.Conflicts)
	}
}

func TestPrecedenceConflict(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{
		"/w/app/.python-version": "3.10",
		"/w/app/pyproject.toml":  "[project]\nrequires-python = \">=3.11\"\n",
	})
	if q := mustReq(t, r, "python"); q.Spec != "3.10" {
		t.Fatalf("python = %+v", q)
	}
	if len(r.Conflicts) != 1 || r.Conflicts[0].Spec != ">=3.11" || r.Conflicts[0].Source != "pyproject.toml (requires-python)" {
		t.Fatalf("conflitos = %+v", r.Conflicts)
	}
}

func TestPrecedenceOrder(t *testing.T) {
	r := scan(t, "/w/app", map[string]string{
		"/w/app/mise.toml":      "[tools]\nnode = \"24\"\n",
		"/w/app/.tool-versions": "nodejs 22\n",
		"/w/app/.nvmrc":         "20",
	})
	if q := mustReq(t, r, "node"); q.Spec != "24" || q.Source != "mise.toml" {
		t.Fatalf("node = %+v", q)
	}
	// As fontes mais fracas com outra versão aparecem como conflito.
	if len(r.Conflicts) != 2 || r.Conflicts[0].Source != ".tool-versions" || r.Conflicts[1].Source != ".nvmrc" {
		t.Fatalf("conflitos = %+v", r.Conflicts)
	}
}

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{
		"temurin-21.0.2": "21.0.2", "v20": "20", "go1.23.4": "1.23.4", "python-3.11": "3.11", "lts": "lts", "pypy3.10": "pypy3.10",
	} {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}
