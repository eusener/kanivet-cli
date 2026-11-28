package project

import (
	"bufio"
	"bytes"
	"encoding/json"
	"regexp"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/eusener/kanivet-cli/internal/catalog"
	"github.com/eusener/kanivet-cli/internal/version"
)

// source é um tipo de arquivo; files são os nomes aceitos, em ordem de preferência no mesmo diretório.
type source struct {
	key   string
	files []string
	parse func(p *parser, data []byte)
}

var sources = []source{
	{"mise", []string{"mise.toml", ".mise.toml"}, parseMiseTOML},
	{"tool-versions", []string{".tool-versions"}, parseToolVersions},
	{"nvmrc", []string{".nvmrc"}, idiomatic("node")},
	{"node-version", []string{".node-version"}, idiomatic("node")},
	{"python-version", []string{".python-version"}, idiomatic("python")},
	{"go-version", []string{".go-version"}, idiomatic("go")},
	{"java-version", []string{".java-version"}, idiomatic("java")},
	{"sdkmanrc", []string{".sdkmanrc"}, parseSdkmanrc},
	{"rust-toolchain", []string{"rust-toolchain.toml", "rust-toolchain"}, parseRustToolchain},
	{"package.json", []string{"package.json"}, parsePackageJSON},
	{"pyproject", []string{"pyproject.toml"}, parsePyproject},
	{"runtime.txt", []string{"runtime.txt"}, parseRuntimeTxt},
	{"go.mod", []string{"go.mod"}, parseGoMod},
	{"global.json", []string{"global.json"}, parseGlobalJSON},
	{"pom.xml", []string{"pom.xml"}, parsePom},
	{"gradle", []string{"build.gradle.kts", "build.gradle"}, parseGradle},
	{"pnpm-lock", []string{"pnpm-lock.yaml"}, lockfile("pnpm")},
	{"bun-lock", []string{"bun.lock", "bun.lockb"}, lockfile("bun")},
	{"uv-lock", []string{"uv.lock"}, lockfile("uv")},
	{"yarn-lock", []string{"yarn.lock"}, lockfile("yarn")},
}

// dep é uma dependência de manifesto, candidata à tabela de frameworks.
type dep struct {
	eco, pkg, spec, path string
}

type parser struct {
	data   catalog.ProjectData
	report *Report
	start  string
	rel    string // caminho do arquivo atual, relativo ao início
	name   string // nome do arquivo atual
	order  int
	reqs   []Req
	deps   []dep
}

// item associa o nome da ferramenta no projeto a um item do catálogo.
func (p *parser) item(tool string) (string, bool) {
	t := strings.ToLower(strings.TrimSpace(tool))
	t = strings.TrimPrefix(t, "core:")
	id, ok := p.data.Aliases[t]
	return id, ok
}

func (p *parser) add(q Req) {
	q.Path = p.rel
	p.order++
	q.order = p.order
	p.reqs = append(p.reqs, q)
}

func (p *parser) unmanaged(tool, spec, src string) {
	p.report.Unmanaged = append(p.report.Unmanaged, Unmanaged{Tool: tool, Spec: spec, Source: src, Path: p.rel})
}

func (p *parser) warn(kind WarnKind, tool, detail string) {
	p.report.Warnings = append(p.report.Warnings, Warning{Kind: kind, Path: p.rel, Tool: tool, Detail: detail})
}

func (p *parser) src(detail string) string {
	if detail == "" {
		return p.name
	}
	return p.name + " (" + detail + ")"
}

// rustChannel diz se v é um canal do rustup em vez de uma versão ("stable", "nightly-2024-05-01").
func rustChannel(v string) bool {
	for _, c := range []string{"stable", "beta", "nightly"} {
		if v == c || strings.HasPrefix(v, c+"-") {
			return true
		}
	}
	return false
}

// declare registra uma versão declarada (exata, prefixo ou alias) de uma ferramenta.
func (p *parser) declare(tool, raw string, rank int, src string) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "system" {
		return
	}
	id, ok := p.item(tool)
	if !ok {
		p.unmanaged(tool, raw, src)
		return
	}
	q := Req{Tool: tool, Item: id, Spec: raw, Source: src, Rank: rank}
	norm := Normalize(raw)
	switch {
	case id == "rust" && rustChannel(raw), norm == "" || !isDigit(norm[0]):
		q.Kind, q.Want, q.Constraint = KindAlias, raw, version.Any()
	default:
		q.Kind, q.Constraint = KindVersion, version.Prefix(norm)
		q.Want = strings.TrimPrefix(raw, "v")
		if id == "java" && isDigit(q.Want[0]) && p.data.JavaVendor != "" {
			q.Want = p.data.JavaVendor + "-" + q.Want
		}
		if id == "go" {
			q.Want = norm
		}
	}
	p.add(q)
}

// rangeReq registra uma faixa já interpretada.
func (p *parser) rangeReq(tool string, c version.Constraint, want string, rank int, src string) {
	id, ok := p.item(tool)
	if !ok {
		p.unmanaged(tool, c.String(), src)
		return
	}
	p.add(Req{Tool: tool, Item: id, Kind: KindRange, Spec: c.String(), Want: want, Constraint: c, Source: src, Rank: rank})
}

// firstLine devolve a primeira linha não vazia que não é comentário.
func firstLine(data []byte) string {
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if i := strings.Index(line, "#"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if line != "" {
			return line
		}
	}
	return ""
}

func idiomatic(tool string) func(*parser, []byte) {
	return func(p *parser, data []byte) {
		v := firstLine(data)
		if tool == "node" {
			switch {
			case v == "lts/*":
				v = "lts"
			case v == "node" || v == "stable":
				v = "latest"
			}
		}
		p.declare(tool, v, RankIdiomatic, p.src(""))
	}
}

func parseToolVersions(p *parser, data []byte) {
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := sc.Text()
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		if strings.HasPrefix(f[1], "ref:") || strings.HasPrefix(f[1], "path:") {
			p.unmanaged(f[0], f[1], p.src(""))
			continue
		}
		p.declare(f[0], f[1], RankToolVersions, p.src(""))
	}
}

func parseMiseTOML(p *parser, data []byte) {
	var doc struct {
		Tools map[string]any `toml:"tools"`
	}
	if _, err := toml.Decode(string(data), &doc); err != nil {
		p.warn(WarnParse, "", err.Error())
		return
	}
	for _, tool := range sortedAny(doc.Tools) {
		var v string
		switch x := doc.Tools[tool].(type) {
		case string:
			v = x
		case []any:
			if len(x) > 0 {
				v, _ = x[0].(string)
			}
		case map[string]any:
			v, _ = x["version"].(string)
		}
		p.declare(tool, v, RankMise, p.src(""))
	}
}

func parseSdkmanrc(p *parser, data []byte) {
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if k != "java" {
			p.unmanaged(k, v, p.src(""))
			continue
		}
		// "21.0.2-tem": o fornecedor do SDKMAN não é o nome do mise; vale só a versão.
		if i := strings.Index(v, "-"); i > 0 {
			v = v[:i]
		}
		p.declare("java", v, RankIdiomatic, p.src(""))
	}
}

func parseRustToolchain(p *parser, data []byte) {
	text := string(data)
	var channel string
	var tc struct {
		Toolchain struct {
			Channel    string   `toml:"channel"`
			Components []string `toml:"components"`
			Targets    []string `toml:"targets"`
		} `toml:"toolchain"`
	}
	if p.name == "rust-toolchain.toml" || strings.Contains(text, "[toolchain]") {
		if _, err := toml.Decode(text, &tc); err != nil {
			p.warn(WarnParse, "rust", err.Error())
			return
		}
		channel = tc.Toolchain.Channel
	} else {
		channel = firstLine(data)
	}
	if channel == "" {
		return
	}
	before := len(p.reqs)
	p.declare("rust", channel, RankIdiomatic, p.src(""))
	if len(p.reqs) > before {
		p.reqs[len(p.reqs)-1].Components = tc.Toolchain.Components
		p.reqs[len(p.reqs)-1].Targets = tc.Toolchain.Targets
	}
}

func parsePackageJSON(p *parser, data []byte) {
	var pj struct {
		Engines         map[string]any    `json:"engines"`
		PackageManager  string            `json:"packageManager"`
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(data, &pj); err != nil {
		p.warn(WarnParse, "", err.Error())
		return
	}
	for _, tool := range sortedAny(pj.Engines) {
		spec, ok := pj.Engines[tool].(string)
		if !ok {
			continue
		}
		c, err := version.ParseNPM(spec)
		if err != nil {
			p.warn(WarnRange, tool, spec)
			continue
		}
		p.rangeReq(tool, c, "", RankManifest, p.src("engines"))
	}
	if pm := strings.TrimSpace(pj.PackageManager); pm != "" {
		name, v, _ := strings.Cut(pm, "@")
		if i := strings.Index(v, "+"); i >= 0 {
			v = v[:i]
		}
		p.declare(name, v, RankPackageManager, p.src("packageManager"))
	}
	for _, deps := range []map[string]string{pj.Dependencies, pj.DevDependencies} {
		for name, spec := range deps {
			p.deps = append(p.deps, dep{eco: "npm", pkg: name, spec: spec, path: p.rel})
		}
	}
}

// pep508Name separa o nome de um requisito PEP 508 ("Django[argon2]>=5.1; python_version>'3'").
var pep508Name = regexp.MustCompile(`^\s*([A-Za-z0-9][A-Za-z0-9._-]*)\s*(\[[^\]]*\])?\s*(.*)$`)

func parsePyproject(p *parser, data []byte) {
	var pp struct {
		Project struct {
			RequiresPython string   `toml:"requires-python"`
			Dependencies   []string `toml:"dependencies"`
		} `toml:"project"`
		Tool struct {
			Poetry struct {
				Dependencies map[string]any `toml:"dependencies"`
			} `toml:"poetry"`
		} `toml:"tool"`
	}
	if _, err := toml.Decode(string(data), &pp); err != nil {
		p.warn(WarnParse, "", err.Error())
		return
	}
	pyRange := func(spec, detail string) {
		c, err := version.ParsePEP440(spec)
		if err != nil {
			p.warn(WarnRange, "python", spec)
			return
		}
		p.rangeReq("python", c, "", RankManifest, p.src(detail))
	}
	if s := strings.TrimSpace(pp.Project.RequiresPython); s != "" {
		pyRange(s, "requires-python")
	}
	for _, name := range sortedAny(pp.Tool.Poetry.Dependencies) {
		var spec string
		switch x := pp.Tool.Poetry.Dependencies[name].(type) {
		case string:
			spec = x
		case map[string]any:
			spec, _ = x["version"].(string)
		}
		if strings.EqualFold(name, "python") {
			if spec != "" {
				pyRange(spec, "tool.poetry")
			}
			continue
		}
		p.deps = append(p.deps, dep{eco: "pypi", pkg: strings.ToLower(name), spec: spec, path: p.rel})
	}
	for _, d := range pp.Project.Dependencies {
		m := pep508Name.FindStringSubmatch(d)
		if m == nil {
			continue
		}
		spec := m[3]
		if i := strings.Index(spec, ";"); i >= 0 {
			spec = spec[:i]
		}
		p.deps = append(p.deps, dep{eco: "pypi", pkg: strings.ToLower(m[1]), spec: strings.TrimSpace(spec), path: p.rel})
	}
}

func parseRuntimeTxt(p *parser, data []byte) {
	v := firstLine(data)
	if !strings.HasPrefix(v, "python-") {
		p.warn(WarnRange, "python", v)
		return
	}
	p.declare("python", strings.TrimPrefix(v, "python-"), RankManifest, p.src(""))
}

func parseGoMod(p *parser, data []byte) {
	var goV, toolchain string
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		switch f[0] {
		case "go":
			goV = f[1]
		case "toolchain":
			toolchain = strings.TrimPrefix(f[1], "go")
		}
	}
	if toolchain == "default" {
		toolchain = ""
	}
	minV := goV
	if toolchain != "" {
		minV = toolchain
	}
	if minV == "" {
		return
	}
	p.rangeReq("go", version.Min(minV), toolchain, RankManifest, p.src(""))
}

func parseGlobalJSON(p *parser, data []byte) {
	var g struct {
		SDK struct {
			Version     string `json:"version"`
			RollForward string `json:"rollForward"`
		} `json:"sdk"`
	}
	if err := json.Unmarshal(data, &g); err != nil {
		p.warn(WarnParse, "", err.Error())
		return
	}
	if g.SDK.Version == "" {
		return
	}
	if strings.EqualFold(g.SDK.RollForward, "disable") {
		p.declare("dotnet", g.SDK.Version, RankManifest, p.src("sdk"))
		return
	}
	c, err := version.RollForward(g.SDK.Version, g.SDK.RollForward)
	if err != nil {
		p.warn(WarnRange, "dotnet", g.SDK.Version+" "+g.SDK.RollForward)
		return
	}
	p.rangeReq("dotnet", c, "", RankManifest, p.src("sdk"))
}

var pomProps = []*regexp.Regexp{
	regexp.MustCompile(`<maven\.compiler\.release>\s*([^<]+?)\s*</`),
	regexp.MustCompile(`<java\.version>\s*([^<]+?)\s*</`),
}

func parsePom(p *parser, data []byte) {
	for _, re := range pomProps {
		if m := re.FindSubmatch(data); m != nil {
			p.javaMin(string(m[1]))
			return
		}
	}
}

var gradleToolchain = regexp.MustCompile(`JavaLanguageVersion\.of\(\s*([^)]+?)\s*\)`)

func parseGradle(p *parser, data []byte) {
	if m := gradleToolchain.FindSubmatch(data); m != nil {
		p.javaMin(strings.Trim(string(m[1]), `"'`))
	}
}

// javaMin registra o mínimo de Java de um build Maven ou Gradle ("1.8" vale 8).
func (p *parser) javaMin(v string) {
	v = strings.TrimPrefix(v, "1.")
	if v == "" || !isDigit(v[0]) || strings.ContainsAny(v, "${}") {
		p.warn(WarnIndirect, "java", v)
		return
	}
	p.rangeReq("java", version.Min(v), "", RankManifest, p.src(""))
}

func lockfile(tool string) func(*parser, []byte) {
	return func(p *parser, _ []byte) {
		id, ok := p.item(tool)
		if !ok {
			p.unmanaged(tool, "", p.src(""))
			return
		}
		p.add(Req{Tool: tool, Item: id, Kind: KindAny, Spec: "*", Constraint: version.Any(), Source: p.src(""), Rank: RankPackageManager})
	}
}

func sortedAny(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
