package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/eusener/kanivet-cli/internal/plan"
	"github.com/eusener/kanivet-cli/internal/project"
)

// ErrNoDir indica que o diretório do projeto não existe.
var ErrNoDir = errors.New("project directory not found")

func (s *Session) machine() *project.Machine {
	if s.mach == nil {
		s.mach = &project.Machine{R: s.R, P: s.P, Cat: s.Cat}
	}
	return s.mach
}

func (s *Session) rootFS() fs.FS {
	if s.FS != nil {
		return s.FS
	}
	return os.DirFS("/")
}

// ProjectDir resolve dir (relativo ao Cwd da sessão; vazio = Cwd) num caminho absoluto existente.
func (s *Session) ProjectDir(dir string) (string, error) {
	if dir == "" {
		dir = s.Cwd
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(s.Cwd, dir)
	}
	dir = filepath.Clean(dir)
	fi, err := fs.Stat(s.rootFS(), trimRoot(dir))
	if err != nil || !fi.IsDir() {
		return dir, fmt.Errorf("%w: %s", ErrNoDir, dir)
	}
	return dir, nil
}

func trimRoot(abs string) string {
	if abs == "/" {
		return "."
	}
	return abs[1:]
}

// Project lê os arquivos do projeto em dir e avalia cada requisito na máquina. Só faz
// consultas locais (sem rede).
func (s *Session) Project(ctx context.Context, dir string) (*project.Report, error) {
	dir, err := s.ProjectDir(dir)
	if err != nil {
		return nil, err
	}
	rep := project.Scan(s.rootFS(), dir, s.P.Home, s.Cat.Project)
	s.machine().Evaluate(ctx, rep)
	return rep, nil
}

// ResolveProject escolhe a versão a instalar dos requisitos faltando (pode ir à rede).
func (s *Session) ResolveProject(ctx context.Context, rep *project.Report) {
	s.machine().Resolve(ctx, rep)
}

// ProjectRoot é onde ficam os passos de fixar: o diretório com .git ou, sem ele, o inicial.
func ProjectRoot(rep *project.Report) string {
	if rep.Root != "" {
		return rep.Root
	}
	return rep.Dir
}

// PinFile é o arquivo de config do mise que recebe as versões fixadas: o que já existe na
// raiz do projeto (mise.toml ou .mise.toml) ou um mise.toml novo.
func (s *Session) PinFile(rep *project.Report) string {
	root := ProjectRoot(rep)
	for _, name := range []string{"mise.toml", ".mise.toml"} {
		p := filepath.Join(root, name)
		if _, err := fs.Stat(s.rootFS(), trimRoot(p)); err == nil {
			return p
		}
	}
	return filepath.Join(root, "mise.toml")
}

// ProjectSelection transforma o relatório na seleção do plano: os requisitos faltando viram
// instalações e, para os itens marcados em pin (e que podem ser fixados), um passo de fixar.
func (s *Session) ProjectSelection(rep *project.Report, pin map[string]bool) *plan.ProjectSelection {
	ps := &plan.ProjectSelection{Dir: ProjectRoot(rep), PinFile: s.PinFile(rep)}
	for _, q := range rep.Reqs {
		r := plan.ProjectReq{Item: q.Item, Source: q.Source, Components: q.Components, Targets: q.Targets}
		switch q.State {
		case project.StateMissing:
			if q.Install == "" {
				continue // erro de resolução: aparece no relatório, sem passo
			}
			r.Version = q.Install
			if pin[q.Item] && q.Pinnable {
				r.Pin = q.Install
			}
		case project.StateInstalled:
			if !pin[q.Item] || !q.Pinnable {
				continue
			}
			r.Pin = q.Using
		default:
			continue
		}
		ps.Reqs = append(ps.Reqs, r)
	}
	return ps
}

// ProjectPlan resolve as faixas e monta o plano do projeto.
func (s *Session) ProjectPlan(ctx context.Context, rep *project.Report, pin map[string]bool) (*plan.Plan, error) {
	s.ResolveProject(ctx, rep)
	pl, _, err := s.Plan(ctx, plan.Selection{Project: s.ProjectSelection(rep, pin)})
	return pl, err
}

// PinAll marca para fixar todos os requisitos que podem ser fixados (o --pin da CLI).
func PinAll(rep *project.Report) map[string]bool {
	out := map[string]bool{}
	for _, q := range rep.Reqs {
		if q.Pinnable {
			out[q.Item] = true
		}
	}
	return out
}
