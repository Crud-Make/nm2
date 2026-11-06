package tarefa

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// Fórmula do campo personalizado (spec 055-C): números, + - * /, parênteses e {<id do campo>}. Analisada em Go,
// sem eval: a árvore é montada uma vez e calculada a cada leitura.

const tituloFormula = "Fórmula inválida"

// formula é a expressão já analisada.
type formula struct{ raiz *noFormula }

// noFormula: op 'n' é número, 'c' é campo, '~' é o menos de um termo só, e + - * / juntam esq e dir.
type noFormula struct {
	op       byte
	numero   float64
	campo    pgtype.UUID
	esq, dir *noFormula
}

type analisador struct {
	s   string
	pos int
}

// analisarFormula confere a sintaxe e monta a árvore; o erro é o 422 com o motivo no detail.
func analisarFormula(expr string) (formula, error) {
	a := &analisador{s: expr}
	raiz, err := a.soma()
	if err == nil && a.proximo() != 0 {
		err = a.erro("sobra texto")
	}
	if err != nil {
		return formula{}, err
	}
	return formula{raiz: raiz}, nil
}

func (a *analisador) erro(motivo string) error {
	return erroFormula(fmt.Sprintf("%s na posição %d", motivo, a.pos+1))
}

// erroFormula é o 422 da fórmula com o motivo no detail.
func erroFormula(motivo string) error {
	return &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: tituloFormula, Detalhe: motivo}
}

// proximo pula os espaços e devolve o caractere seguinte (0 no fim).
func (a *analisador) proximo() byte {
	for a.pos < len(a.s) && (a.s[a.pos] == ' ' || a.s[a.pos] == '\t' || a.s[a.pos] == '\n') {
		a.pos++
	}
	if a.pos == len(a.s) {
		return 0
	}
	return a.s[a.pos]
}

func (a *analisador) soma() (*noFormula, error) {
	return a.binaria("+-", a.produto)
}

func (a *analisador) produto() (*noFormula, error) {
	return a.binaria("*/", a.fator)
}

// binaria junta à esquerda os operandos ligados pelos operadores dados.
func (a *analisador) binaria(ops string, operando func() (*noFormula, error)) (*noFormula, error) {
	esq, err := operando()
	for err == nil {
		c := a.proximo()
		if c == 0 || !strings.ContainsRune(ops, rune(c)) {
			return esq, nil
		}
		a.pos++
		var dir *noFormula
		dir, err = operando()
		esq = &noFormula{op: c, esq: esq, dir: dir}
	}
	return nil, err
}

func (a *analisador) fator() (*noFormula, error) {
	switch c := a.proximo(); {
	case c == '-':
		a.pos++
		dir, err := a.fator()
		return &noFormula{op: '~', dir: dir}, err
	case c == '(':
		a.pos++
		n, err := a.soma()
		if err == nil && a.proximo() != ')' {
			return nil, a.erro("falta fechar o parêntese")
		}
		a.pos++
		return n, err
	case c == '{':
		return a.campo()
	case c >= '0' && c <= '9' || c == '.':
		return a.numero()
	case c == 0:
		return nil, a.erro("fórmula incompleta")
	default:
		return nil, a.erro("caractere inesperado")
	}
}

func (a *analisador) campo() (*noFormula, error) {
	fim := strings.IndexByte(a.s[a.pos:], '}')
	if fim < 0 {
		return nil, a.erro("falta fechar a chave")
	}
	var id pgtype.UUID
	if id.Scan(a.s[a.pos+1:a.pos+fim]) != nil {
		return nil, a.erro("id de campo inválido")
	}
	a.pos += fim + 1
	return &noFormula{op: 'c', campo: id}, nil
}

func (a *analisador) numero() (*noFormula, error) {
	inicio := a.pos
	for a.pos < len(a.s) && (a.s[a.pos] >= '0' && a.s[a.pos] <= '9' || a.s[a.pos] == '.') {
		a.pos++
	}
	v, err := strconv.ParseFloat(a.s[inicio:a.pos], 64)
	if err != nil {
		a.pos = inicio
		return nil, a.erro("número inválido")
	}
	return &noFormula{op: 'n', numero: v}, nil
}

// citados devolve os campos citados, sem repetir, na ordem em que aparecem.
func (f formula) citados() []pgtype.UUID {
	vistos := map[pgtype.UUID]bool{}
	var ids []pgtype.UUID
	var andar func(n *noFormula)
	andar = func(n *noFormula) {
		if n == nil {
			return
		}
		if n.op == 'c' && !vistos[n.campo] {
			vistos[n.campo] = true
			ids = append(ids, n.campo)
		}
		andar(n.esq)
		andar(n.dir)
	}
	andar(f.raiz)
	return ids
}

// calcular devolve o resultado, ou nil quando um campo citado está vazio, há divisão por zero ou o resultado não é
// um número finito.
func (f formula) calcular(valores map[pgtype.UUID]*float64) *float64 {
	v, ok := f.raiz.valor(valores)
	if !ok || math.IsInf(v, 0) || math.IsNaN(v) {
		return nil
	}
	return &v
}

func (n *noFormula) valor(valores map[pgtype.UUID]*float64) (float64, bool) {
	switch n.op {
	case 'n':
		return n.numero, true
	case 'c':
		v := valores[n.campo]
		if v == nil {
			return 0, false
		}
		return *v, true
	case '~':
		v, ok := n.dir.valor(valores)
		return -v, ok
	}
	esq, ok := n.esq.valor(valores)
	if !ok {
		return 0, false
	}
	dir, ok := n.dir.valor(valores)
	if !ok {
		return 0, false
	}
	return operar(n.op, esq, dir)
}

func operar(op byte, esq, dir float64) (float64, bool) {
	switch op {
	case '+':
		return esq + dir, true
	case '-':
		return esq - dir, true
	case '*':
		return esq * dir, true
	}
	if dir == 0 {
		return 0, false
	}
	return esq / dir, true
}
