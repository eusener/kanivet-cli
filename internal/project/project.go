// Package project descobre, pelos arquivos de configuração de um projeto, quais linguagens,
// runtimes e gerenciadores de pacotes ele pede e em qual versão ou faixa.
//
// Scan só lê arquivos (de um fs.FS); Evaluate e Resolve consultam a máquina pelo runner.
package project

import (
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/eusener/kanivet-cli/internal/catalog"
	"github.com/eusener/kanivet-cli/internal/version"
)

// Kind diz o que o projeto declarou para a ferramenta.
type Kind string

const (
	KindVersion Kind = "version" // versão exata ou prefixo ("20", "3.12.2")
	KindAlias   Kind = "alias"   // nome que o gerenciador resolve ("lts", "stable")
	KindRange   Kind = "range"   // faixa (">=20 <23", "~=3.11")
	KindAny     Kind = "any"     // só precisa existir (lockfile)
)

// Rank é a força de uma fonte: quanto menor, mais forte.
const (
	RankMise           = 1 // mise.toml, .mise.toml
	RankToolVersions   = 2 // .tool-versions
	RankIdiomatic      = 3 // .nvmrc, .python-version, rust-toolchain...
	RankManifest       = 4 // package.json engines, pyproject, go.mod...
	RankPackageManager = 5 // packageManager e lockfiles
	RankFramework      = 6 // tabela de frameworks do catálogo
)

// Req é o que o projeto pede para um item do catálogo.
type Req struct {
	Tool string `json:"tool"` // nome como aparece no projeto
	Item string `json:"item"`
	Kind Kind   `json:"kind"`
	// Spec é o que foi pedido, para mostrar (">=20 <23", "20", "lts").
	Spec string `json:"spec"`
	// Want é a versão a instalar quando o projeto a declara (versão, alias, toolchain do go.mod).
	Want       string             `json:"want,omitempty"`
	Constraint version.Constraint `json:"-"`
	Source     string             `json:"source"` // ".nvmrc", "package.json (engines)", "framework: next 15"
	Path       string             `json:"path"`   // relativo ao diretório inicial
	Rank       int                `json:"-"`
	Components []string           `json:"components,omitempty"` // rust-toolchain.toml
	Targets    []string           `json:"targets,omitempty"`

	// Preenchidos por Evaluate e Resolve.
	State    State  `json:"state,omitempty"`
	Active   string `json:"active,omitempty"`   // versão ativa no diretório
	Using    string `json:"using,omitempty"`    // versão instalada que atende (estado installed)
	Install  string `json:"install,omitempty"`  // versão a instalar (estado missing)
	Error    string `json:"error,omitempty"`    // ErrNoMatch | ErrResolve
	Detail   string `json:"detail,omitempty"`   // texto do erro de resolução
	Pinnable bool   `json:"pinnable,omitempty"` // dá para fixar no mise.toml do projeto

	order int // posição de leitura, para desempate estável
}

// Conflict é uma fonte mais fraca que a versão escolhida não satisfaz.
type Conflict struct {
	Item   string `json:"item"`
	Spec   string `json:"spec"`
	Source string `json:"source"`
	Path   string `json:"path"`
	Chosen string `json:"chosen"` // a versão que venceu
}

// Unmanaged é uma ferramenta declarada que o kanivet-cli não instala por versão.
type Unmanaged struct {
	Tool   string `json:"tool"`
	Spec   string `json:"spec,omitempty"`
	Source string `json:"source"`
	Path   string `json:"path"`
}

// WarnKind classifica um aviso de leitura.
type WarnKind string

const (
	WarnParse    WarnKind = "parse"    // arquivo ilegível
	WarnRange    WarnKind = "range"    // faixa que não conseguimos interpretar
	WarnIndirect WarnKind = "indirect" // valor por variável (${java.version})
)

type Warning struct {
	Kind   WarnKind `json:"kind"`
	Path   string   `json:"path"`
	Tool   string   `json:"tool,omitempty"`
	Detail string   `json:"detail"`
}

// Report é o resultado da leitura dos arquivos do projeto.
type Report struct {
	Dir       string      `json:"dir"`
	Root      string      `json:"root,omitempty"` // onde a busca parou (o diretório com .git)
	Reqs      []Req       `json:"requirements"`
	Conflicts []Conflict  `json:"conflicts,omitempty"`
	Unmanaged []Unmanaged `json:"unmanaged,omitempty"`
	Warnings  []Warning   `json:"warnings,omitempty"`
}

// Empty diz se nenhum arquivo reconhecido foi encontrado.
func (r *Report) Empty() bool {
	return len(r.Reqs) == 0 && len(r.Unmanaged) == 0 && len(r.Warnings) == 0
}

// Req devolve o requisito do item, se houver.
func (r *Report) Req(item string) (Req, bool) {
	for _, q := range r.Reqs {
		if q.Item == item {
			return q, true
		}
	}
	return Req{}, false
}

// fsPath converte um caminho absoluto no caminho do fs.FS montado na raiz ("/a/b" → "a/b").
func fsPath(abs string) string {
	p := strings.TrimPrefix(path.Clean(abs), "/")
	if p == "" {
		return "."
	}
	return p
}

func exists(fsys fs.FS, abs string) bool {
	_, err := fs.Stat(fsys, fsPath(abs))
	return err == nil
}

// Scan lê os arquivos do projeto a partir de start (absoluto), subindo pelos pais até o
// primeiro diretório com .git (inclusive), parando antes de home. fsys é a raiz "/" do
// sistema (os.DirFS("/") ou um fstest.MapFS com os mesmos caminhos sem a barra inicial).
func Scan(fsys fs.FS, start, home string, data catalog.ProjectData) *Report {
	start, home = path.Clean(start), path.Clean(home)
	r := &Report{Dir: start}
	found := map[string]bool{} // chave da fonte → já achou o arquivo mais próximo
	var files []foundFile
	for dir := start; ; dir = path.Dir(dir) {
		if home != "" && dir == home {
			break
		}
		for _, src := range sources {
			if found[src.key] {
				continue
			}
			for _, name := range src.files {
				abs := path.Join(dir, name)
				data, err := fs.ReadFile(fsys, fsPath(abs))
				if err != nil {
					continue
				}
				found[src.key] = true
				files = append(files, foundFile{src: src, name: name, abs: abs, data: data})
				break
			}
		}
		if exists(fsys, path.Join(dir, ".git")) {
			r.Root = dir
			break
		}
		if dir == "/" {
			break
		}
	}

	p := &parser{data: data, report: r, start: start}
	for i, f := range files {
		p.order = i * 100
		p.rel = rel(start, f.abs)
		p.name = f.name
		f.src.parse(p, f.data)
	}
	p.addFrameworks()
	p.consolidate()
	r.Unmanaged = dedupUnmanaged(r.Unmanaged)
	return r
}

// dedupUnmanaged deixa uma linha por ferramenta, a primeira que traz versão.
func dedupUnmanaged(us []Unmanaged) []Unmanaged {
	idx := map[string]int{}
	var out []Unmanaged
	for _, u := range us {
		i, seen := idx[u.Tool]
		switch {
		case !seen:
			idx[u.Tool] = len(out)
			out = append(out, u)
		case out[i].Spec == "" && u.Spec != "":
			out[i] = u
		}
	}
	return out
}

type foundFile struct {
	src  source
	name string
	abs  string
	data []byte
}

// rel devolve abs relativo a start; abs fica em start ou num dos pais dele.
func rel(start, abs string) string {
	dir := path.Dir(abs)
	ups := ""
	for d := start; d != dir; d = path.Dir(d) {
		if d == "/" || d == "." {
			return abs
		}
		ups += "../"
	}
	return ups + path.Base(abs)
}

// consolidate escolhe o requisito vencedor por item e lista os conflitos.
func (p *parser) consolidate() {
	byItem := map[string][]Req{}
	for _, q := range p.reqs {
		byItem[q.Item] = append(byItem[q.Item], q)
	}
	items := make([]string, 0, len(byItem))
	for id := range byItem {
		items = append(items, id)
	}
	sort.Strings(items)
	for _, id := range items {
		qs := byItem[id]
		sort.SliceStable(qs, func(i, j int) bool {
			if qs[i].Rank != qs[j].Rank {
				return qs[i].Rank < qs[j].Rank
			}
			return qs[i].order < qs[j].order
		})
		win := qs[0]
		p.report.Reqs = append(p.report.Reqs, win)
		if win.Kind != KindVersion {
			continue
		}
		want := Normalize(win.Want)
		for _, q := range qs[1:] {
			if q.Kind == KindAny || q.Kind == KindAlias || q.Constraint.IsAny() {
				continue
			}
			// "20" satisfaz "^20.11" se alguma 20.x satisfizer: testa o início e o fim da linha.
			if q.Constraint.Check(want) || q.Constraint.Check(want+".99999.99999") {
				continue
			}
			p.report.Conflicts = append(p.report.Conflicts, Conflict{
				Item: id, Spec: q.Spec, Source: q.Source, Path: q.Path, Chosen: win.Spec,
			})
		}
	}
}

// Normalize tira o "v", o "go" e o fornecedor de uma versão
// ("temurin-21.0.2" → "21.0.2", "v20" → "20", "go1.23.4" → "1.23.4", "python-3.11" → "3.11").
func Normalize(v string) string {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	v = strings.TrimPrefix(v, "go")
	if v == "" || isDigit(v[0]) {
		return v
	}
	if i := strings.Index(v, "-"); i > 0 && i+1 < len(v) && isDigit(v[i+1]) {
		return v[i+1:]
	}
	return v
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }
