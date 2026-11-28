package project

import (
	"context"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/eusener/kanivet-cli/internal/backend"
	"github.com/eusener/kanivet-cli/internal/catalog"
	"github.com/eusener/kanivet-cli/internal/detect"
	"github.com/eusener/kanivet-cli/internal/platform"
	"github.com/eusener/kanivet-cli/internal/runner"
	"github.com/eusener/kanivet-cli/internal/version"
)

// State é a situação de um requisito na máquina.
type State string

const (
	StateOK        State = "ok"        // a versão ativa no diretório atende
	StateInstalled State = "installed" // uma versão instalada atende, mas não está ativa
	StateMissing   State = "missing"   // nenhuma versão presente atende
)

// Códigos de erro de resolução (Req.Error).
const (
	ErrNoMatch = "no_match" // nenhuma versão disponível satisfaz a faixa
	ErrResolve = "resolve"  // a consulta ao gerenciador falhou
)

// Timeouts das consultas: a detecção é local; a resolução pode ir à rede.
const (
	DetectTimeout  = detect.DefaultTimeout
	ResolveTimeout = 30 * time.Second
)

// Machine é o acesso à máquina usado por Evaluate e Resolve.
type Machine struct {
	R   runner.Runner
	P   platform.Platform
	Cat *catalog.Catalog

	mu    sync.Mutex
	cache map[string]cached // consultas ao gerenciador, por sessão
}

type cached struct {
	v   string
	vs  []string
	err error
}

func (m *Machine) memo(key string, fn func() cached) cached {
	m.mu.Lock()
	if m.cache == nil {
		m.cache = map[string]cached{}
	}
	c, ok := m.cache[key]
	m.mu.Unlock()
	if ok {
		return c
	}
	c = fn()
	m.mu.Lock()
	m.cache[key] = c
	m.mu.Unlock()
	return c
}

func (m *Machine) latest(ctx context.Context, meth catalog.Method, vb backend.Versioned, line string) (string, error) {
	c := m.memo("latest "+meth.Package+"@"+line, func() cached {
		cctx, cancel := context.WithTimeout(ctx, ResolveTimeout)
		defer cancel()
		v, err := vb.LatestOf(cctx, m.R, meth, line)
		return cached{v: v, err: err}
	})
	return c.v, c.err
}

func (m *Machine) remote(ctx context.Context, meth catalog.Method, vb backend.Versioned) ([]string, error) {
	c := m.memo("remote "+meth.Package, func() cached {
		cctx, cancel := context.WithTimeout(ctx, ResolveTimeout)
		defer cancel()
		vs, err := vb.Remote(cctx, m.R, meth)
		return cached{vs: vs, err: err}
	})
	return c.vs, c.err
}

func (m *Machine) installed(ctx context.Context, meth catalog.Method, vb backend.Versioned) []string {
	c := m.memo("installed "+meth.Package, func() cached {
		cctx, cancel := context.WithTimeout(ctx, DetectTimeout)
		defer cancel()
		vs, err := vb.Installed(cctx, m.R, meth)
		return cached{vs: vs, err: err}
	})
	return c.vs
}

// Method devolve o método e o backend de versões do item nesta plataforma.
func (m *Machine) Method(item string) (catalog.Method, backend.Versioned, bool) {
	it := m.Cat.Items[item]
	if it == nil || detect.Unsupported(it, m.P) != "" {
		return catalog.Method{}, nil, false
	}
	meth, vb, err := backend.ChooseVersioned(it, m.P)
	return meth, vb, err == nil
}

// Evaluate preenche o estado de cada requisito. Só consulta a máquina localmente: o comando de
// detecção do item no diretório do projeto e as versões instaladas pelo gerenciador.
// Requisitos cujo item não é instalado por versão nesta plataforma vão para Unmanaged.
func (m *Machine) Evaluate(ctx context.Context, rep *Report) {
	idiom := m.idiomaticTools(ctx)
	var kept []Req
	for _, q := range rep.Reqs {
		meth, vb, ok := m.Method(q.Item)
		if !ok {
			rep.Unmanaged = append(rep.Unmanaged, Unmanaged{Tool: q.Tool, Spec: q.Spec, Source: q.Source, Path: q.Path})
			continue
		}
		m.evaluate(ctx, rep.Dir, &q, meth, vb)
		q.Pinnable = q.State != StateOK && pinnable(q, meth, vb, idiom)
		kept = append(kept, q)
	}
	rep.Reqs = kept
}

func (m *Machine) evaluate(ctx context.Context, dir string, q *Req, meth catalog.Method, vb backend.Versioned) {
	c := q.Constraint
	// Alias do mise ("lts", "latest"): vale a linha major da versão que ele resolve.
	if q.Kind == KindAlias && meth.Backend == "mise" {
		if v, err := m.latest(ctx, meth, vb, q.Want); err == nil {
			if parts := strings.SplitN(Normalize(v), ".", 2); parts[0] != "" {
				c = version.Prefix(parts[0])
			}
		}
	}
	installed := m.installed(ctx, meth, vb)

	// O rustup ativa o toolchain do rust-toolchain.toml sozinho: instalado é o mesmo que ativo.
	if meth.Backend == "rustup" {
		for _, tc := range installed {
			if tc == q.Want || (q.Kind == KindVersion && version.MatchesPrefix(Normalize(q.Want), tc) && isDigit(tc[0])) {
				q.State, q.Active = StateOK, tc
				return
			}
		}
		if q.Kind == KindAny && len(installed) > 0 {
			q.State, q.Active = StateOK, installed[0]
			return
		}
		q.State = StateMissing
		return
	}

	if v := m.active(ctx, dir, q.Item, meth, vb, installed); v != "" {
		q.Active = v
		if c.Check(v) {
			q.State = StateOK
			return
		}
	}
	var best string
	for _, v := range installed {
		if c.Check(Normalize(v)) && (best == "" || version.Compare(Normalize(v), Normalize(best)) > 0) {
			best = v
		}
	}
	if best != "" {
		q.State, q.Using = StateInstalled, best
		return
	}
	q.State = StateMissing
}

// active é a versão em uso no projeto. Nenhum binário da ferramenta roda dentro do projeto:
// wrappers como o node do lerd instalam a versão do .nvmrc só de serem chamados ali.
//  1. o gerenciador diz o que pede para o diretório (`mise current`, sem instalar) e vale se
//     essa versão está instalada;
//  2. senão, o comando de detecção do item roda fora do projeto (no home): é a versão global,
//     que também é a do projeto quando ele não fixa nenhuma.
func (m *Machine) active(ctx context.Context, dir, item string, meth catalog.Method, vb backend.Versioned, installed []string) string {
	cctx, cancel := context.WithTimeout(ctx, DetectTimeout)
	defer cancel()
	if v, ok := vb.Current(cctx, m.R, meth, dir); ok && v != "" {
		for _, inst := range installed {
			if inst == v || version.MatchesPrefix(Normalize(v), Normalize(inst)) {
				return Normalize(inst)
			}
		}
	}
	it := m.Cat.Items[item]
	if it.Detect.Command == "" {
		return ""
	}
	res := m.R.Run(cctx, runner.Cmd{Shell: it.Detect.Command, Dir: m.outside(), Env: vb.DetectEnv()}, io.Discard)
	if !res.OK() || cctx.Err() != nil {
		return ""
	}
	if it.Detect.VersionRegex == "" {
		return "0"
	}
	v, _ := version.Extract(res.Output, it.Detect.VersionRegex)
	return v
}

// outside é um diretório fora de qualquer projeto para rodar a detecção: o home (ou a raiz).
func (m *Machine) outside() string {
	if m.P.Home != "" {
		return m.P.Home
	}
	return "/"
}

// idiomaticTools lê no mise quais ferramentas têm os arquivos idiomáticos ligados
// (`idiomatic_version_file_enable_tools`, ex.: ["node", "python"]). Sem mise, nenhuma.
func (m *Machine) idiomaticTools(ctx context.Context) map[string]bool {
	cctx, cancel := context.WithTimeout(ctx, DetectTimeout)
	defer cancel()
	res := m.R.Run(cctx, runner.Cmd{Argv: []string{"mise", "settings", "get", "idiomatic_version_file_enable_tools"}}, io.Discard)
	out := map[string]bool{}
	if !res.OK() {
		return out
	}
	s := strings.Trim(strings.TrimSpace(res.Output), "[]")
	for _, t := range strings.Split(s, ",") {
		if t = strings.Trim(strings.TrimSpace(t), `"'`); t != "" {
			out[t] = true
		}
	}
	return out
}

// pinnable diz se faz sentido gravar a versão no mise.toml do projeto: só quando a origem é
// algo que o mise não lê sozinho nesta máquina.
func pinnable(q Req, meth catalog.Method, vb backend.Versioned, idiom map[string]bool) bool {
	if _, ok := vb.PinCmd(meth, "x", "x"); !ok {
		return false
	}
	switch q.Rank {
	case RankMise, RankToolVersions:
		return false
	case RankIdiomatic:
		return !idiom[meth.Package]
	}
	return true
}

// Resolve escolhe a versão a instalar de cada requisito missing. Pode consultar a rede
// (`mise latest`, `mise ls-remote`).
func (m *Machine) Resolve(ctx context.Context, rep *Report) {
	for i := range rep.Reqs {
		q := &rep.Reqs[i]
		if q.State != StateMissing {
			continue
		}
		meth, vb, ok := m.Method(q.Item)
		if !ok {
			continue
		}
		m.resolve(ctx, q, meth, vb)
	}
}

func (m *Machine) resolve(ctx context.Context, q *Req, meth catalog.Method, vb backend.Versioned) {
	q.Error, q.Detail = "", ""
	switch {
	case q.Want != "":
		q.Install = q.Want
		return
	case q.Kind == KindAny:
		q.Install = meth.Version
		if q.Install == "" {
			q.Install = "latest"
		}
		return
	}
	lines := meth.Versions
	if len(lines) == 0 && meth.Version != "" {
		lines = []string{meth.Version}
	}
	var lastErr error
	for _, line := range lines {
		v, err := m.latest(ctx, meth, vb, line)
		if err != nil {
			lastErr = err
			// Sem resposta do gerenciador (ainda não instalado, ele entra no plano; ou sem rede):
			// vale a linha se o topo dela satisfaz, e o `mise install <pkg>@<linha>` resolve o patch.
			if lineTopSatisfies(q.Constraint, line) {
				q.Install = line
				return
			}
			continue
		}
		if q.Constraint.Check(Normalize(v)) {
			q.Install = line
			return
		}
	}
	remote, err := m.remote(ctx, meth, vb)
	if err != nil {
		if lastErr == nil {
			lastErr = err
		}
		q.Error, q.Detail = ErrResolve, errText(lastErr)
		return
	}
	prefix := ""
	if q.Item == "java" && m.Cat.Project.JavaVendor != "" {
		prefix = m.Cat.Project.JavaVendor + "-"
	}
	var cands []string
	for _, v := range remote {
		if prefix != "" && !strings.HasPrefix(v, prefix) {
			continue
		}
		if prerelease(v) || !q.Constraint.Check(Normalize(v)) {
			continue
		}
		cands = append(cands, v)
	}
	if len(cands) == 0 {
		q.Error = ErrNoMatch
		return
	}
	sort.SliceStable(cands, func(i, j int) bool { return version.Compare(Normalize(cands[i]), Normalize(cands[j])) > 0 })
	q.Install = cands[0]
}

// lineTopSatisfies diz se a versão mais nova possível da linha ("22" → 22.99999.99999)
// satisfaz a faixa: o equivalente offline de "a versão mais nova da linha satisfaz".
func lineTopSatisfies(c version.Constraint, line string) bool {
	n := Normalize(line)
	if n == "" || !isDigit(n[0]) {
		return false
	}
	return c.Check(n + ".99999.99999")
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// prerelease diz se a versão é pré-release ("22.0.0-rc.1", "3.14.0a1", "1.24rc2").
func prerelease(v string) bool {
	n := strings.ToLower(Normalize(v))
	if i := strings.Index(n, "+"); i >= 0 { // metadados de build não contam ("21.0.5+11")
		n = n[:i]
	}
	for _, mark := range []string{"-", "a", "b", "rc", "dev", "alpha", "beta", "pre", "ea"} {
		if strings.Contains(n, mark) {
			return true
		}
	}
	return false
}
