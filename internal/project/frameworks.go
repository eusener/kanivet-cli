package project

import (
	"regexp"
	"sort"
	"strings"

	"github.com/eusener/kanivet-cli/internal/version"
)

var firstVersion = regexp.MustCompile(`\d+(\.\d+)*`)

// minVersion devolve a menor versão que uma faixa de dependência permite ("^15.0.0" → "15.0.0",
// "django>=5.1,<6" → "5.1"); vazio quando a faixa não tem piso (`<6`, `*`, `workspace:*`).
func minVersion(spec string) string {
	s := strings.TrimSpace(spec)
	if s == "" || strings.HasPrefix(s, "<") || strings.HasPrefix(s, "!=") {
		return ""
	}
	return firstVersion.FindString(s)
}

// short tira os ".0" do fim para mostrar ("15.0.0" → "15", "5.1.0" → "5.1").
func short(v string) string {
	for strings.HasSuffix(v, ".0") && strings.Count(v, ".") > 0 {
		v = strings.TrimSuffix(v, ".0")
	}
	return v
}

// addFrameworks infere a faixa da linguagem pelos frameworks, só para itens que nenhuma
// outra fonte declarou. Vários frameworks do mesmo item somam as faixas (interseção).
func (p *parser) addFrameworks() {
	declared := map[string]bool{}
	for _, q := range p.reqs {
		declared[q.Item] = true
	}
	type acc struct {
		c     version.Constraint
		names []string
		path  string
		set   bool
	}
	byItem := map[string]*acc{}
	sort.SliceStable(p.deps, func(i, j int) bool { return p.deps[i].pkg < p.deps[j].pkg })
	for _, d := range p.deps {
		for _, fw := range p.data.Frameworks {
			if fw.Ecosystem != d.eco || !strings.EqualFold(fw.Package, d.pkg) {
				continue
			}
			minV := minVersion(d.spec)
			if minV == "" {
				continue
			}
			for _, fv := range fw.Versions {
				r, err := version.ParseNPM(fv.Range)
				if err != nil || !r.Check(minV) {
					continue
				}
				for item, spec := range fv.Requires {
					if declared[item] {
						continue
					}
					c, err := version.ParseNPM(spec)
					if err != nil {
						continue
					}
					a := byItem[item]
					if a == nil {
						a = &acc{path: d.path}
						byItem[item] = a
					}
					if a.set {
						a.c = a.c.And(c)
					} else {
						a.c, a.set = c, true
					}
					a.names = append(a.names, fw.Package+" "+short(minV))
				}
				break // a primeira versão que casa vence
			}
		}
	}
	items := make([]string, 0, len(byItem))
	for id := range byItem {
		items = append(items, id)
	}
	sort.Strings(items)
	for _, id := range items {
		a := byItem[id]
		p.order++
		p.reqs = append(p.reqs, Req{
			Tool: id, Item: id, Kind: KindRange, Spec: a.c.String(), Constraint: a.c,
			Source: "framework: " + strings.Join(a.names, ", "), Path: a.path, Rank: RankFramework, order: p.order,
		})
	}
}
