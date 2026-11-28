package version

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Constraint é uma faixa de versões: OR de conjuntos, cada conjunto um AND de comparadores.
// Uma Constraint vazia (sem conjuntos) aceita qualquer versão.
type Constraint struct {
	Raw  string
	sets [][]comparator
}

type op int

const (
	opGE op = iota
	opGT
	opLT
	opLE
	opEQ
	opNE
	opPrefix    // versão começa com os componentes de v
	opNotPrefix // versão não começa com os componentes de v
)

type comparator struct {
	op op
	v  string
}

// ErrInvalid indica uma faixa que não conseguimos interpretar.
var ErrInvalid = errors.New("invalid version constraint")

func invalid(s string) error { return fmt.Errorf("%w: %q", ErrInvalid, s) }

// Any aceita qualquer versão.
func Any() Constraint { return Constraint{Raw: "*"} }

// Min aceita versões >= v (o `go` do go.mod).
func Min(v string) Constraint {
	return Constraint{Raw: ">=" + v, sets: [][]comparator{{{opGE, v}}}}
}

// Prefix aceita versões que começam com os componentes de v ("20" casa "20.11.1").
func Prefix(v string) Constraint {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	return Constraint{Raw: v, sets: [][]comparator{{{opPrefix, v}}}}
}

// IsAny diz se a faixa aceita qualquer versão.
func (c Constraint) IsAny() bool { return len(c.sets) == 0 }

func (c Constraint) String() string { return c.Raw }

// Check diz se v satisfaz a faixa. Sufixos de pré-release são ignorados na comparação.
func (c Constraint) Check(v string) bool {
	if len(c.sets) == 0 {
		return true
	}
	for _, set := range c.sets {
		ok := true
		for _, cmp := range set {
			if !cmp.check(v) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// And devolve a interseção das duas faixas.
func (c Constraint) And(o Constraint) Constraint {
	switch {
	case c.IsAny():
		return o
	case o.IsAny():
		return c
	}
	out := Constraint{Raw: c.Raw + " " + o.Raw}
	for _, a := range c.sets {
		for _, b := range o.sets {
			out.sets = append(out.sets, append(append([]comparator{}, a...), b...))
		}
	}
	return out
}

func (cmp comparator) check(v string) bool {
	switch cmp.op {
	case opGE:
		return Compare(v, cmp.v) >= 0
	case opGT:
		return Compare(v, cmp.v) > 0
	case opLT:
		return Compare(v, cmp.v) < 0
	case opLE:
		return Compare(v, cmp.v) <= 0
	case opEQ:
		return Compare(v, cmp.v) == 0
	case opNE:
		return Compare(v, cmp.v) != 0
	case opPrefix:
		return MatchesPrefix(cmp.v, v)
	case opNotPrefix:
		return !MatchesPrefix(cmp.v, v)
	}
	return false
}

// MatchesPrefix diz se v começa com os componentes de prefix ("3.12" casa "3.12.4", não "3.1").
func MatchesPrefix(prefix, v string) bool {
	pp, pv := parts(prefix), parts(v)
	if len(pv) < len(pp) {
		pv = append(pv, make([]int, len(pp)-len(pv))...)
	}
	for i, n := range pp {
		if pv[i] != n {
			return false
		}
	}
	return true
}

// numeric devolve os componentes de uma versão parcial ("1.2", "1.x", "*"): os números até o
// primeiro curinga. ok é falso quando algum componente não é número nem curinga.
func numeric(s string) (nums []int, ok bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	if s == "" {
		return nil, false
	}
	if i := strings.IndexAny(s, "-+"); i >= 0 {
		s = s[:i]
	}
	for _, p := range strings.Split(s, ".") {
		if p == "x" || p == "X" || p == "*" {
			return nums, true
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil, false
		}
		nums = append(nums, n)
	}
	return nums, true
}

func join(nums []int) string {
	ss := make([]string, len(nums))
	for i, n := range nums {
		ss[i] = strconv.Itoa(n)
	}
	return strings.Join(ss, ".")
}

// bump incrementa o componente i e descarta os seguintes ([1,2,3], 1 → "1.3").
func bump(nums []int, i int) string {
	out := append([]int{}, nums[:i+1]...)
	out[i]++
	return join(out)
}

// partialRange é a faixa de uma versão parcial: "1.2" → >=1.2 <1.3; "1" → >=1 <2; "" → qualquer.
func partialRange(nums []int) []comparator {
	if len(nums) == 0 {
		return nil
	}
	return []comparator{{opGE, join(nums)}, {opLT, bump(nums, len(nums)-1)}}
}
