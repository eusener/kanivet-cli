package catalog_test

import (
	"strings"
	"testing"

	"github.com/eusener/kanivet-cli/internal/i18n"
)

// Testes da change catalog-ai-git-clis: CLIs de forge na categoria git.

func TestForgeCLIsInGitCategory(t *testing.T) {
	c := embedded(t)
	for _, id := range []string{"gh", "tea", "glab"} {
		it := c.Items[id]
		if it == nil {
			t.Errorf("item %q ausente", id)
			continue
		}
		if it.Category != "git" {
			t.Errorf("%s: categoria %q, want git", id, it.Category)
		}
		if it.Homepage == "" || it.Description[i18n.En] == "" || it.Description[i18n.PtBR] == "" {
			t.Errorf("%s: precisa de homepage e descrição em en e pt-BR", id)
		}
	}
	for id, cmd := range map[string]string{"tea": "tea login add", "glab": "glab auth login"} {
		n := c.Items[id].Notes
		if !strings.Contains(n[i18n.En], cmd) || !strings.Contains(n[i18n.PtBR], cmd) {
			t.Errorf("%s: a nota deve citar %q nos dois idiomas", id, cmd)
		}
	}
}

func TestGlab(t *testing.T) {
	expectMethod(t, macs, "glab", "brew", "brew install glab")
	expectMethod(t, linuxs, "glab", "mise", "gitlab:gitlab-org/cli")
	expectVersion(t, "glab", "glab 1.140.0 (2026-12-01)\n", "1.140.0")
	expectVersion(t, "glab", "glab version 1.36.0 (2024-01-18)\n", "1.36.0")
}

func TestTea(t *testing.T) {
	expectMethod(t, macs, "tea", "brew", "brew install tea")
	expectMethod(t, linuxs, "tea", "script", "uname -m", "dl.gitea.com/tea/", ".sha256", "$HOME/.local/bin/tea")
	// Saída real do tea 0.16.0: a versão vem em negrito (ANSI) mesmo fora de terminal.
	expectVersion(t, "tea", "Version: \x1b[1m0.16.0\x1b[0m\tgolang: 1.26.6\tgo-sdk: v1.2.0\n", "0.16.0")
	for name, p := range linuxs {
		if _, cmd := chosen(t, p, "tea"); strings.Contains(cmd, "sudo") {
			t.Errorf("tea %s: o script não pode usar sudo", name)
		}
	}
}

// tea e glab não entram em perfis; o gh continua no backend.
func TestForgeCLIsNotInProfiles(t *testing.T) {
	c := embedded(t)
	for _, pr := range c.Profiles {
		refs := append([]string{}, pr.Items...)
		for _, v := range pr.Exclusive {
			refs = append(refs, v)
		}
		for _, m := range pr.ExclusiveByOS {
			for _, v := range m {
				refs = append(refs, v)
			}
		}
		for _, id := range refs {
			if id == "tea" || id == "glab" {
				t.Errorf("perfil %s não deve trazer %s", pr.ID, id)
			}
		}
	}
	pl := planFor(t, linuxSystemd, "backend")
	if !hasStep(pl, "install:gh") || hasStep(pl, "install:tea") || hasStep(pl, "install:glab") {
		t.Fatalf("backend: %v", stepIDs(pl))
	}
}
