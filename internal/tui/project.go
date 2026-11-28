package tui

import (
	"context"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eusener/kanivet-cli/internal/app"
	"github.com/eusener/kanivet-cli/internal/i18n"
	"github.com/eusener/kanivet-cli/internal/project"
)

// projectMsg entrega a leitura do projeto do diretório atual (nil: nenhum projeto ou erro).
type projectMsg struct{ rep *project.Report }

// projectState é a tela de projeto: o que o diretório atual pede e o que o usuário quer fixar.
type projectState struct {
	scan bool            // ler o projeto ao abrir (só fora da retomada)
	rep  *project.Report // o relatório (resolvido depois do primeiro plano)
	next Screen          // o fluxo normal: wizard ou painel
	pins map[string]bool // itens marcados para fixar no mise.toml
	ran  bool            // o último run foi o do projeto: o resumo mostra as dicas
}

func (m Model) projectCmd() tea.Cmd {
	s := m.s
	return func() tea.Msg {
		rep, err := s.Project(context.Background(), "")
		if err != nil {
			return projectMsg{}
		}
		return projectMsg{rep: rep}
	}
}

// onProject abre a tela de projeto se falta alguma versão e o usuário ainda não saiu da tela
// inicial; senão a TUI segue como antes.
func (m Model) onProject(msg projectMsg) Model {
	if msg.rep == nil || app.Missing(msg.rep) == 0 || m.touched {
		return m
	}
	if m.screen != ScreenWelcome && m.screen != ScreenDashboard {
		return m
	}
	m.proj.rep, m.proj.next, m.proj.pins = msg.rep, m.screen, map[string]bool{}
	m.screen = ScreenProject
	return m
}

func (m Model) updateProject(km tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(km, m.keys.Enter):
		return m.beginProjectReview()
	case key.Matches(km, m.keys.Back), key.Matches(km, m.keys.NextTab):
		return m.leaveProject()
	}
	return m, nil
}

// leaveProject segue para o fluxo normal, sem nada do projeto pré-selecionado.
func (m Model) leaveProject() (Model, tea.Cmd) {
	if m.proj.next == ScreenDashboard {
		return m.enterDashboard()
	}
	m.screen = m.proj.next
	return m, nil
}

// cloneReport copia o relatório para a resolução rodar fora do modelo.
func cloneReport(r *project.Report) *project.Report {
	cp := *r
	cp.Reqs = append([]project.Req(nil), r.Reqs...)
	return &cp
}

// beginProjectReview abre a revisão do plano do projeto (resolver as faixas pode ir à rede).
func (m Model) beginProjectReview() (Model, tea.Cmd) {
	m.screen = ScreenReview
	m.planSeq++
	req := m.planSeq
	m.review = reviewState{caller: ScreenProject, loading: true, req: req, project: true}
	s := m.s
	rep := cloneReport(m.proj.rep)
	pins := make(map[string]bool, len(m.proj.pins))
	for k, v := range m.proj.pins {
		pins[k] = v
	}
	return m, func() tea.Msg {
		pl, err := s.ProjectPlan(context.Background(), rep, pins)
		var groups []app.Group
		if err == nil {
			groups = s.GroupPlan(pl)
		}
		return planMsg{pl: pl, groups: groups, err: err, req: req, rep: rep}
	}
}

// pinOptions são as linhas de fixar no mise.toml, uma por item que pode ser fixado.
func (m Model) pinOptions() []reviewRow {
	rep := m.proj.rep
	if rep == nil {
		return nil
	}
	var rows []reviewRow
	for _, q := range rep.Reqs {
		v := q.Install
		if q.State == project.StateInstalled {
			v = q.Using
		}
		if !q.Pinnable || v == "" || q.State == project.StateOK {
			continue
		}
		box := "[ ]"
		if m.proj.pins[q.Item] {
			box = "[x]"
		}
		text := "  " + box + " " + i18n.T("tui.project.pin_row", q.Item, v, app.ReqSource(q.Source, q.Path))
		rows = append(rows, reviewRow{text: text, pinItem: q.Item})
	}
	if len(rows) == 0 {
		return nil
	}
	head := []reviewRow{
		{text: i18n.T("tui.review.tag.pin"), style: rowTitle, kind: app.GroupPin},
		{text: "  " + i18n.T("tui.project.pin_hint"), style: rowSubtle},
	}
	return append(append(head, rows...), reviewRow{})
}

// togglePin liga ou desliga o fixar do item da linha do cursor e refaz o plano.
func (m Model) togglePin() (Model, tea.Cmd) {
	r := m.review
	if r.cursor < 0 || r.cursor >= len(r.rows) || r.rows[r.cursor].pinItem == "" {
		return m, nil
	}
	item := r.rows[r.cursor].pinItem
	if m.proj.pins == nil {
		m.proj.pins = map[string]bool{}
	}
	m.proj.pins[item] = !m.proj.pins[item]
	cursor := r.cursor
	nm, cmd := m.beginProjectReview()
	nm.review.keepCursor = cursor
	return nm, cmd
}

// projectLines desenha o relatório do projeto e o que cada tecla faz.
func (m Model) projectLines(height int) []string {
	cw := m.contentWidth()
	rep := m.proj.rep
	out := []string{""}
	if rep == nil {
		return out
	}
	row := func(s string) string { return ansi.Truncate(s, cw, "…") }
	out = append(out, row(m.th.Subtle.Render(i18n.T("tui.project.dir", rep.Dir))), "")

	cols := make([][4]string, 0, len(rep.Reqs))
	var wid [3]int
	for _, q := range rep.Reqs {
		c := [4]string{q.Item, q.Spec, app.ReqSource(q.Source, q.Path), app.ReqState(q)}
		for i := 0; i < 3; i++ {
			wid[i] = max(wid[i], lipgloss.Width(c[i]))
		}
		cols = append(cols, c)
	}
	strong := m.th.Ink(colInkStrong).Bold(true)
	for i, c := range cols {
		state := c[3]
		switch rep.Reqs[i].State {
		case project.StateMissing:
			state = m.th.Warn.Render(state)
		case project.StateInstalled:
			state = m.th.Ink(colSky).Render(state)
		default:
			state = m.th.Ink(colMint).Render(state)
		}
		line := "  " + strong.Render(padTo(c[0], wid[0])) + "  " + padTo(c[1], wid[1]) + "  " +
			m.th.Subtle.Render(padTo(c[2], wid[2])) + "  " + state
		out = append(out, row(line))
	}
	section := func(title string, lines []string) {
		if len(lines) == 0 {
			return
		}
		out = append(out, "", row(m.th.Subtle.Render(title)))
		for _, l := range lines {
			out = append(out, row("  "+l))
		}
	}
	var conflicts, unmanaged, warnings []string
	for _, c := range rep.Conflicts {
		conflicts = append(conflicts, m.th.Warn.Render("! ")+app.ConflictText(c))
	}
	for _, u := range rep.Unmanaged {
		unmanaged = append(unmanaged, app.UnmanagedText(u))
	}
	for _, w := range rep.Warnings {
		warnings = append(warnings, m.th.Warn.Render("! ")+app.WarningText(w))
	}
	section(i18n.T("project.conflicts"), conflicts)
	section(i18n.T("project.unmanaged"), unmanaged)
	section(i18n.T("project.warnings"), warnings)

	next := i18n.T("tui.project.next_wizard")
	if m.proj.next == ScreenDashboard {
		next = i18n.T("tui.project.next_dashboard")
	}
	out = append(out, "")
	for _, l := range strings.Split(ansi.Wrap(i18n.T("tui.project.hint", next), cw, ""), "\n") {
		out = append(out, m.th.Help.Render(l))
	}
	if len(out) > height {
		out = append(out[:max(height-1, 0)], "…")
	}
	return out
}

func (m Model) projectBindings() []key.Binding {
	enter := m.keys.Enter
	enter.SetHelp("enter", i18n.T("tui.primary.review_project"))
	back := m.keys.Back
	back.SetHelp("esc", i18n.T("tui.key.continue"))
	return []key.Binding{enter, back, m.keys.Help, m.keys.Quit}
}
