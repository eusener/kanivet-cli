package version

import (
	"regexp"
	"strings"
)

// opSpace junta o operador à versão (">= 20" → ">=20") para separar os termos por espaço.
var opSpace = regexp.MustCompile(`(>=|<=|~=|===|==|!=|>|<|=|\^|~)\s+`)

// ParseNPM interpreta uma faixa na sintaxe do npm (engines, packageManager):
// ^, ~, >=, >, <, <=, =, x/*, hífen ("1 - 2") e "||".
func ParseNPM(s string) (Constraint, error) {
	raw := strings.TrimSpace(s)
	c := Constraint{Raw: raw}
	if raw == "" {
		return c, invalid(s)
	}
	for _, alt := range strings.Split(raw, "||") {
		alt = strings.TrimSpace(alt)
		var set []comparator
		if alt == "" || alt == "*" || alt == "x" || alt == "X" {
			return Constraint{Raw: raw}, nil // um ramo aceita tudo: a faixa inteira aceita
		}
		if lo, hi, ok := strings.Cut(alt, " - "); ok {
			a, okA := numeric(lo)
			b, okB := numeric(hi)
			if !okA || !okB || len(a) == 0 || len(b) == 0 {
				return c, invalid(s)
			}
			set = append(set, comparator{opGE, join(a)})
			if len(b) == 3 {
				set = append(set, comparator{opLE, join(b)})
			} else {
				set = append(set, comparator{opLT, bump(b, len(b)-1)})
			}
			c.sets = append(c.sets, set)
			continue
		}
		for _, term := range strings.Fields(opSpace.ReplaceAllString(alt, "$1")) {
			cmps, err := npmTerm(term)
			if err != nil {
				return c, invalid(s)
			}
			set = append(set, cmps...)
		}
		if len(set) == 0 {
			return Constraint{Raw: raw}, nil
		}
		c.sets = append(c.sets, set)
	}
	return c, nil
}

func npmTerm(t string) ([]comparator, error) {
	for _, p := range []string{">=", "<=", ">", "<", "=", "^", "~"} {
		if !strings.HasPrefix(t, p) {
			continue
		}
		nums, ok := numeric(t[len(p):])
		if !ok {
			return nil, ErrInvalid
		}
		return opRange(p, nums), nil
	}
	nums, ok := numeric(t)
	if !ok {
		return nil, ErrInvalid
	}
	return partialRange(nums), nil
}

// opRange traduz um operador aplicado a uma versão possivelmente parcial.
func opRange(p string, nums []int) []comparator {
	if len(nums) == 0 { // ">=*", "^x": qualquer versão
		if p == "<" || p == ">" {
			return []comparator{{opLT, "0"}} // nada satisfaz
		}
		return nil
	}
	v := join(nums)
	last := len(nums) - 1
	switch p {
	case ">=":
		return []comparator{{opGE, v}}
	case ">":
		if len(nums) < 3 { // ">1.2" = ">=1.3"
			return []comparator{{opGE, bump(nums, last)}}
		}
		return []comparator{{opGT, v}}
	case "<":
		return []comparator{{opLT, v}}
	case "<=":
		if len(nums) < 3 { // "<=1.2" = "<1.3"
			return []comparator{{opLT, bump(nums, last)}}
		}
		return []comparator{{opLE, v}}
	case "=":
		return partialRange(nums)
	case "~": // ~1.2.3 → <1.3; ~1.2 → <1.3; ~1 → <2
		if len(nums) == 1 {
			return []comparator{{opGE, v}, {opLT, bump(nums, 0)}}
		}
		return []comparator{{opGE, v}, {opLT, bump(nums, 1)}}
	case "^": // o primeiro componente diferente de zero não pode mudar
		i := 0
		for i < last && nums[i] == 0 {
			i++
		}
		return []comparator{{opGE, v}, {opLT, bump(nums, i)}}
	}
	return nil
}

// ParsePEP440 interpreta os especificadores do Python (requires-python, dependências):
// >=, >, <, <=, ==, ==X.*, !=, ~=, === e vírgula como E. Aceita também as formas do Poetry
// (^, ~ e "||") usadas em tool.poetry.dependencies.python.
func ParsePEP440(s string) (Constraint, error) {
	raw := strings.TrimSpace(s)
	c := Constraint{Raw: raw}
	if raw == "" {
		return c, invalid(s)
	}
	if raw == "*" {
		return c, nil
	}
	for _, alt := range strings.Split(raw, "||") {
		var set []comparator
		alt = opSpace.ReplaceAllString(alt, "$1")
		for _, term := range strings.FieldsFunc(alt, func(r rune) bool { return r == ',' || r == ' ' }) {
			cmps, err := pepTerm(term)
			if err != nil {
				return c, invalid(s)
			}
			set = append(set, cmps...)
		}
		if len(set) == 0 {
			return Constraint{Raw: raw}, nil
		}
		c.sets = append(c.sets, set)
	}
	return c, nil
}

func pepTerm(t string) ([]comparator, error) {
	switch {
	case strings.HasPrefix(t, "~="): // ~=3.11 → >=3.11 <4; ~=3.11.2 → >=3.11.2 <3.12
		nums, ok := numeric(t[2:])
		if !ok || len(nums) < 2 {
			return nil, ErrInvalid
		}
		return []comparator{{opGE, join(nums)}, {opLT, bump(nums, len(nums)-2)}}, nil
	case strings.HasPrefix(t, "==="):
		if t[3:] == "" {
			return nil, ErrInvalid
		}
		return []comparator{{opEQ, t[3:]}}, nil
	case strings.HasPrefix(t, "=="), strings.HasPrefix(t, "!="):
		neg := t[0] == '!'
		v := t[2:]
		wild := strings.HasSuffix(v, ".*")
		nums, ok := numeric(strings.TrimSuffix(v, ".*"))
		if !ok || len(nums) == 0 {
			return nil, ErrInvalid
		}
		switch {
		case wild && neg:
			return []comparator{{opNotPrefix, join(nums)}}, nil
		case wild:
			return []comparator{{opPrefix, join(nums)}}, nil
		case neg:
			return []comparator{{opNE, join(nums)}}, nil
		}
		return []comparator{{opEQ, join(nums)}}, nil
	}
	for _, p := range []string{">=", "<=", ">", "<"} {
		if strings.HasPrefix(t, p) {
			nums, ok := numeric(t[len(p):])
			if !ok || len(nums) == 0 {
				return nil, ErrInvalid
			}
			// No PEP 440, ">3.11" exclui só 3.11 (não 3.11.x): compara a versão completa.
			switch p {
			case ">=":
				return []comparator{{opGE, join(nums)}}, nil
			case ">":
				return []comparator{{opGT, join(nums)}}, nil
			case "<":
				return []comparator{{opLT, join(nums)}}, nil
			}
			return []comparator{{opLE, join(nums)}}, nil
		}
	}
	if strings.HasPrefix(t, "^") || strings.HasPrefix(t, "~") { // Poetry
		nums, ok := numeric(t[1:])
		if !ok {
			return nil, ErrInvalid
		}
		return opRange(t[:1], nums), nil
	}
	nums, ok := numeric(t) // Poetry: "3.11" ou "3.11.*"
	if !ok {
		return nil, ErrInvalid
	}
	return partialRange(nums), nil
}

// RollForward traduz o sdk.version + rollForward do global.json numa faixa.
// O SDK do .NET é major.minor.FNN (F = feature band, NN = patch).
func RollForward(v, policy string) (Constraint, error) {
	nums, ok := numeric(v)
	if !ok || len(nums) != 3 {
		return Constraint{}, invalid(v)
	}
	ge := comparator{opGE, join(nums)}
	raw := ">=" + join(nums)
	var set []comparator
	switch strings.ToLower(policy) {
	case "", "patch", "latestpatch": // mesma feature band
		band := nums[2] / 100
		hi := join([]int{nums[0], nums[1], (band + 1) * 100})
		set, raw = []comparator{ge, {opLT, hi}}, raw+" <"+hi
	case "feature", "latestfeature":
		hi := bump(nums, 1)
		set, raw = []comparator{ge, {opLT, hi}}, raw+" <"+hi
	case "minor", "latestminor":
		hi := bump(nums, 0)
		set, raw = []comparator{ge, {opLT, hi}}, raw+" <"+hi
	case "major", "latestmajor":
		set = []comparator{ge}
	case "disable":
		set, raw = []comparator{{opEQ, join(nums)}}, join(nums)
	default:
		return Constraint{}, invalid(policy)
	}
	return Constraint{Raw: raw, sets: [][]comparator{set}}, nil
}
