package tui

import (
	"reflect"
	"strings"
	"testing"

	"github.com/eusener/kanivet-cli/internal/i18n"
)

// As seis páginas do wizard, na ordem da spec wizard-pages.
func TestWizardPages(t *testing.T) {
	want := [][]string{
		{"terminal", "shell"},
		{"replacements", "navigation", "git"},
		{"editors", "lsp", "neovim"},
		{"ai-agents"},
		{"languages", "php-local", "python-data"},
		{"data-apis", "container-engine", "containers"},
	}
	if !reflect.DeepEqual(categoryPages, want) {
		t.Fatalf("categoryPages = %v", categoryPages)
	}
}

// pageAt abre o wizard no idioma lang e avança até a página de índice i.
func pageAt(t *testing.T, lang i18n.Lang, i int) Model {
	t.Helper()
	m := newModel(t, linuxSystemd)
	i18n.SetLang(lang)
	t.Cleanup(func() { i18n.SetLang(i18n.En) })
	m = detected(t, m)
	m = send(m, enter(), enter())
	for range i {
		m = send(m, enter())
	}
	if m.screen != ScreenCategories || m.page != i {
		t.Fatalf("screen=%v page=%d, want page %d", m.screen, m.page, i)
	}
	return m
}

func TestWizardPageTitlesPtBR(t *testing.T) {
	if v := strings.ToUpper(pageAt(t, i18n.PtBR, 0).View()); !strings.Contains(v, "CATEGORIA 1 DE 6") {
		t.Errorf("subtítulo da primeira página:\n%s", v)
	}
	m := pageAt(t, i18n.PtBR, 3)
	v := m.View()
	if !strings.Contains(strings.ToUpper(v), "AGENTES DE IA") {
		t.Errorf("título da quarta página:\n%s", v)
	}
	// A página de agentes mostra todos os itens da categoria ai-agents.
	for _, it := range m.s.Cat.Items {
		if it.Category == "ai-agents" && !strings.Contains(strings.ToUpper(v), strings.ToUpper(it.Name.Get())) {
			t.Errorf("item %s fora da página de agentes:\n%s", it.ID, v)
		}
	}
}

func TestWizardPageTitlesEn(t *testing.T) {
	if v := strings.ToUpper(pageAt(t, i18n.En, 5).View()); !strings.Contains(v, "DATA AND INFRASTRUCTURE") || !strings.Contains(v, "CATEGORY 6 OF 6") {
		t.Errorf("sexta página:\n%s", v)
	}
}
