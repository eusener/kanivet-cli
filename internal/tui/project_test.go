package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eusener/kanivet-cli/internal/app"
	"github.com/eusener/kanivet-cli/internal/catalog"
	"github.com/eusener/kanivet-cli/internal/i18n"
	"github.com/eusener/kanivet-cli/internal/plan"
	"github.com/eusener/kanivet-cli/internal/runner"
	"github.com/eusener/kanivet-cli/internal/state"
)

// projectSession: catálogo embutido, projeto com .git fora do home e um runner em que tudo
// falha, menos as respostas dadas (sem mise, sem node: o node 20 do .nvmrc falta).
func projectSession(t *testing.T, files map[string]string, out map[string]string) *app.Session {
	t.Helper()
	i18n.SetLang(i18n.En)
	t.Cleanup(func() { i18n.SetLang(i18n.En) })
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	dir := filepath.Join(root, "app")
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fake := &runner.FakeRunner{Func: func(_ context.Context, cmd runner.Cmd) (runner.Result, bool) {
		if o, ok := out[cmd.String()]; ok {
			return runner.Result{Output: o}, true
		}
		return runner.Result{ExitCode: 1}, true
	}}
	p := linuxSystemd
	p.Home = filepath.Join(root, "home")
	s, err := app.Open(app.Session{R: fake, Cat: c, P: p, StateDir: filepath.Join(p.Home, "state"), Getenv: map[string]string{},
		Cwd: dir, Now: func() time.Time { return time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC) }})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// withProject roda o Init (detecção e leitura do projeto) e entrega as mensagens ao modelo.
func withProject(t *testing.T, m Model) Model {
	t.Helper()
	var msgs []tea.Msg
	var visit func(tea.Cmd)
	visit = func(c tea.Cmd) {
		if c == nil {
			return
		}
		switch r := c().(type) {
		case detectMsg, projectMsg:
			msgs = append(msgs, r)
		case tea.BatchMsg:
			for _, cc := range r {
				visit(cc)
			}
		}
	}
	visit(m.Init())
	return send(m, msgs...)
}

func projectModel(t *testing.T, s *app.Session) Model {
	t.Helper()
	m, err := initialModel(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	return withProject(t, send(m, size(100, 30)))
}

func TestProjectScreenOpensWhenMissing(t *testing.T) {
	m := projectModel(t, projectSession(t, map[string]string{".nvmrc": "20\n"}, nil))
	if m.screen != ScreenProject || m.proj.next != ScreenWelcome {
		t.Fatalf("screen = %v next = %v, want projeto antes do wizard", m.screen, m.proj.next)
	}
	v := m.View()
	if !strings.Contains(v, "node") || !strings.Contains(v, "missing") || !strings.Contains(v, ".nvmrc") {
		t.Fatalf("a tela devia listar node 20 como faltando:\n%s", v)
	}
}

func TestProjectScreenContinueToWizard(t *testing.T) {
	m := projectModel(t, projectSession(t, map[string]string{".nvmrc": "20\n"}, nil))
	m = send(m, esc())
	if m.screen != ScreenWelcome {
		t.Fatalf("screen = %v, want welcome", m.screen)
	}
	if m.sel != nil {
		if i, _, _ := m.sel.Pending(); i != 0 {
			t.Fatalf("nada do projeto pré-selecionado: %d pendentes", i)
		}
	}
}

func TestProjectScreenContinueToDashboard(t *testing.T) {
	s := projectSession(t, map[string]string{".nvmrc": "20\n"}, nil)
	s.St.Items = map[string]state.InstalledItem{"fzf": {}} // já usou o kanivet-cli: abre o painel
	m := projectModel(t, s)
	if m.screen != ScreenProject || m.proj.next != ScreenDashboard {
		t.Fatalf("screen = %v next = %v", m.screen, m.proj.next)
	}
	nm, cmd := m.Update(esc())
	m = nm.(Model)
	if m.screen != ScreenDashboard || cmd == nil {
		t.Fatalf("screen = %v, want painel (com nova detecção)", m.screen)
	}
}

func TestProjectScreenReviewAndPin(t *testing.T) {
	m := projectModel(t, projectSession(t, map[string]string{".nvmrc": "20\n"}, nil))
	nm, cmd := m.Update(enter())
	m = deliverPlan(t, nm.(Model), cmd)
	if m.screen != ScreenReview || !m.review.project || m.review.pl == nil {
		t.Fatalf("screen = %v project=%v pl=%v err=%v", m.screen, m.review.project, m.review.pl, m.review.err)
	}
	if _, ok := m.review.pl.Step("runtime:node@20"); !ok {
		t.Fatalf("sem runtime: %+v", m.review.pl.Steps)
	}
	if _, ok := m.review.pl.Step("pin:node"); ok {
		t.Fatal("fixar vem desligado")
	}
	// o cursor vai à linha de opção do node e o p liga o fixar
	idx := -1
	for i, r := range m.review.rows {
		if r.pinItem == "node" {
			idx = i
		}
	}
	if idx < 0 || !strings.Contains(m.review.rows[idx].text, "[ ]") {
		t.Fatalf("sem a opção de fixar desmarcada: %+v", m.review.rows)
	}
	m = m.moveCursor(idx - m.review.cursor)
	nm, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	m = deliverPlan(t, nm.(Model), cmd)
	if _, ok := m.review.pl.Step("pin:node"); !ok {
		t.Fatalf("o p devia ligar o fixar: %+v", m.review.pl.Steps)
	}
	if m.review.cursor != idx || !strings.Contains(m.review.rows[idx].text, "[x]") {
		t.Fatalf("cursor = %d (want %d) row = %q", m.review.cursor, idx, m.review.rows[idx].text)
	}
	m = send(m, esc())
	if m.screen != ScreenProject {
		t.Fatalf("esc da revisão volta para a tela de projeto: %v", m.screen)
	}
}

func TestProjectScreenNotShownWhenSatisfied(t *testing.T) {
	m := projectModel(t, projectSession(t, map[string]string{".nvmrc": "22\n"}, map[string]string{"node --version": "v22.11.0\n"}))
	if m.screen != ScreenWelcome {
		t.Fatalf("screen = %v, want welcome", m.screen)
	}
}

func TestProjectScreenOutsideProject(t *testing.T) {
	s := projectSession(t, nil, nil)
	s.Cwd = s.P.Home
	if err := os.MkdirAll(s.Cwd, 0o755); err != nil {
		t.Fatal(err)
	}
	if m := projectModel(t, s); m.screen != ScreenWelcome {
		t.Fatalf("screen = %v, want welcome", m.screen)
	}
}

func TestProjectScreenAfterKeyPress(t *testing.T) {
	s := projectSession(t, map[string]string{".nvmrc": "20\n"}, nil)
	m, _ := initialModel(s, nil)
	m = send(m, size(100, 30), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	m = send(m, m.projectCmd()())
	if m.screen == ScreenProject {
		t.Fatal("depois de o usuário mexer, a tela de projeto não toma a frente")
	}
}

func TestProjectScreenResumeHasPriority(t *testing.T) {
	s := projectSession(t, map[string]string{".nvmrc": "20\n"}, nil)
	data, err := (&plan.Plan{Steps: []plan.Step{{ID: "install:fzf", ItemID: "fzf", Kind: plan.KindInstall}}}).MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := state.NewJournal(s.StateDir, s.Now(), data); err != nil {
		t.Fatal(err)
	}
	m, err := initialModel(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	if m.proj.scan || m.screen != ScreenReview || !m.review.resume {
		t.Fatalf("screen = %v scan = %v: a retomada vem primeiro", m.screen, m.proj.scan)
	}
}

func TestProjectGoldens(t *testing.T) {
	// com o mise presente o plano não traz o passo de shell (que mostraria o caminho do home temporário)
	s := projectSession(t, map[string]string{".nvmrc": "20\n", "package.json": `{"packageManager":"yarn@4.5.0"}`},
		map[string]string{"mise --version": "mise 2026.11.14"})
	m := projectModel(t, s)
	m.th = NewTheme(map[string]string{"NO_COLOR": "1"}, false)
	m.proj.rep.Dir = "/home/dev/code/app"
	golden(t, "project.golden", trimView(m.View()))

	nm, cmd := m.Update(enter())
	m = deliverPlan(t, nm.(Model), cmd)
	golden(t, "project_review.golden", trimView(m.View()))

	// resumo de um run do projeto: o runtime conta como instalado e as dicas aparecem
	m.plan = m.review.pl
	m.proj.ran = true
	m.runRep.Done = []string{"runtime:node@20"}
	m.runJ = &state.Journal{Dir: "/state/runs/R1"}
	m.screen = ScreenSummary
	m = m.layoutSummary()
	golden(t, "project_summary.golden", trimView(m.View()))
}
