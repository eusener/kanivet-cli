package app

import (
	"path"
	"strings"

	"github.com/eusener/kanivet-cli/internal/i18n"
	"github.com/eusener/kanivet-cli/internal/project"
)

// ReqSource é a origem do requisito com o caminho relativo quando o arquivo está num diretório
// pai (".nvmrc" → "../.nvmrc").
func ReqSource(src, rel string) string {
	if rel == "" || path.Base(rel) == rel {
		return src
	}
	return strings.Replace(src, path.Base(rel), rel, 1)
}

// ReqState descreve o estado do requisito ("ok (22.11.0)", "faltando → instalar 22").
func ReqState(q project.Req) string {
	switch {
	case q.Error == project.ErrNoMatch:
		return i18n.T("project.err.no_match", q.Spec)
	case q.Error == project.ErrResolve:
		return i18n.T("project.err.resolve", q.Detail)
	case q.State == project.StateOK && q.Active != "" && q.Active != "0":
		return i18n.T("project.state.ok_v", q.Active)
	case q.State == project.StateOK:
		return i18n.T("project.state.ok")
	case q.State == project.StateInstalled:
		return i18n.T("project.state.installed", q.Using)
	case q.Install != "":
		return i18n.T("project.state.missing_install", q.Install)
	}
	return i18n.T("project.state.missing")
}

// ConflictText descreve uma fonte que a versão escolhida não satisfaz.
func ConflictText(c project.Conflict) string {
	return i18n.T("project.conflict", c.Item, ReqSource(c.Source, c.Path), c.Spec, c.Chosen)
}

// UnmanagedText descreve uma ferramenta que o kanivet-cli não instala por versão.
func UnmanagedText(u project.Unmanaged) string {
	s := u.Tool
	if u.Spec != "" {
		s += " " + u.Spec
	}
	return s + "  (" + ReqSource(u.Source, u.Path) + ")"
}

// WarningText descreve um aviso de leitura.
func WarningText(w project.Warning) string {
	switch w.Kind {
	case project.WarnRange:
		return i18n.T("project.warn.range", w.Path, w.Tool, w.Detail)
	case project.WarnIndirect:
		return i18n.T("project.warn.indirect", w.Path, w.Tool, w.Detail)
	}
	return i18n.T("project.warn.parse", w.Path, w.Detail)
}

// Missing conta os requisitos faltando.
func Missing(rep *project.Report) int {
	n := 0
	for _, q := range rep.Reqs {
		if q.State == project.StateMissing {
			n++
		}
	}
	return n
}

// ProjectHints são as dicas do fim: como ativar no diretório o que não foi fixado e o aviso de
// que um item sem nenhuma versão ativa só existe para o projeto. pinned são os itens fixados.
func ProjectHints(rep *project.Report, pinned map[string]bool) []string {
	var out []string
	for _, q := range rep.Reqs {
		v := q.Install
		if v == "" {
			v = q.Using
		}
		if v == "" || q.State == project.StateOK {
			continue
		}
		if q.Pinnable && !pinned[q.Item] {
			out = append(out, i18n.T("project.hint_activate", q.Item, q.Item, v))
		}
		if q.Active == "" && q.State == project.StateMissing {
			out = append(out, i18n.T("project.hint_global", q.Item, q.Item))
		}
	}
	return out
}
