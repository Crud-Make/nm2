package meta

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// EntradaAlvoMeta é o corpo do POST do alvo (EntradaAlvoMeta).
type EntradaAlvoMeta struct {
	Nome      *string        `json:"nome"`
	Tipo      *string        `json:"tipo"`
	Inicio    *float64       `json:"inicio"`
	Alvo      *float64       `json:"alvo"`
	Atual     *float64       `json:"atual"`
	Unidade   *string        `json:"unidade"`
	Feito     *bool          `json:"feito"`
	ListaID   *pgtype.UUID   `json:"listaId"`
	TarefaIDs *[]pgtype.UUID `json:"tarefaIds"`
	// Chave é a Idempotency-Key do POST (nula = sem repetição protegida).
	Chave pgtype.UUID `json:"-"`
}

// campoPresente é um campo do corpo e se ele veio.
type campoPresente struct {
	nome     string
	presente bool
}

// campoDeOutroTipo devolve o 422 do primeiro campo que veio e não é do tipo do alvo.
func campoDeOutroTipo(campos ...campoPresente) error {
	for _, c := range campos {
		if c.presente {
			return regraCampoMeta("Campo de outro tipo de alvo", c.nome)
		}
	}
	return nil
}

// conferir valida a entrada pelo tipo e preenche os padrões (inicio 0, atual = inicio, moeda BRL, feito false).
func (e *EntradaAlvoMeta) conferir() error {
	if err := conferirTextoMeta(e.Nome, "nome", 1, 120); err != nil || e.Nome == nil {
		return regraCampoMeta("Nome do alvo inválido", "nome")
	}
	if e.Tipo == nil {
		return regraCampoMeta("Tipo do alvo inválido", "tipo")
	}
	valores := []campoPresente{{"inicio", e.Inicio != nil}, {"alvo", e.Alvo != nil}, {"atual", e.Atual != nil}, {"unidade", e.Unidade != nil}}
	feito := campoPresente{"feito", e.Feito != nil}
	tarefas := []campoPresente{{"listaId", e.ListaID != nil}, {"tarefaIds", e.TarefaIDs != nil}}
	switch *e.Tipo {
	case tarefa.AlvoNumero, tarefa.AlvoMoeda:
		return e.conferirValor(append(tarefas, feito)...)
	case tarefa.AlvoSimNao:
		if err := campoDeOutroTipo(append(valores, tarefas...)...); err != nil {
			return err
		}
		e.Feito = ptrOu(e.Feito, false)
		return nil
	case tarefa.AlvoTarefas:
		if err := campoDeOutroTipo(append(valores, feito)...); err != nil {
			return err
		}
		return conferirFormaTarefas(e.ListaID, e.TarefaIDs, true)
	}
	return regraCampoMeta("Tipo do alvo inválido", "tipo")
}

func (e *EntradaAlvoMeta) conferirValor(outros ...campoPresente) error {
	if err := campoDeOutroTipo(outros...); err != nil {
		return err
	}
	if e.Alvo == nil {
		return regraCampoMeta("Informe o alvo", "alvo")
	}
	e.Inicio = ptrOu(e.Inicio, 0)
	e.Atual = ptrOu(e.Atual, *e.Inicio)
	if e.Unidade == nil && *e.Tipo == tarefa.AlvoMoeda {
		u := moedaPadraoMeta
		e.Unidade = &u
	}
	return conferirUnidade(*e.Tipo, e.Unidade)
}

// conferirUnidade: até 20 caracteres; na moeda, o código ISO.
func conferirUnidade(tipo string, u *string) error {
	if u == nil {
		return nil
	}
	if conferirTextoMeta(u, "unidade", 0, 20) != nil || (tipo == tarefa.AlvoMoeda && !tarefa.PadraoMoeda.MatchString(*u)) {
		return regraCampoMeta("Unidade inválida", "unidade")
	}
	return nil
}

// conferirFormaTarefas: o alvo Tarefas tem a lista ou as tarefas, nunca os dois; no POST, um deles é obrigatório.
func conferirFormaTarefas(lista *pgtype.UUID, tarefas *[]pgtype.UUID, obrigatorio bool) error {
	if lista != nil && tarefas != nil {
		return regraCampoMeta("Use a lista ou as tarefas, não os dois", "tarefaIds")
	}
	if lista != nil && !lista.Valid {
		return regraCampoMeta("Lista inválida", "listaId")
	}
	if tarefas == nil {
		if obrigatorio && lista == nil {
			return regraCampoMeta("Informe a lista ou as tarefas", "listaId")
		}
		return nil
	}
	ids := *tarefas
	if len(ids) < 1 || len(ids) > maxTarefasAlvo {
		return regraCampoMeta("O alvo leva de 1 a 500 tarefas", "tarefaIds")
	}
	vistos := make(map[pgtype.UUID]bool, len(ids))
	for _, id := range ids {
		if !id.Valid || vistos[id] {
			return regraCampoMeta("Tarefa repetida ou inválida", "tarefaIds")
		}
		vistos[id] = true
	}
	return nil
}

// conferirTextoMeta tira os espaços das pontas e confere o tamanho em caracteres e o NUL; nil passa.
func conferirTextoMeta(s *string, campo string, minimo, maximo int) error {
	if s == nil {
		return nil
	}
	*s = strings.TrimSpace(*s)
	if n := utf8.RuneCountInString(*s); n < minimo || n > maximo || tarefa.TemNUL(*s) {
		return regraCampoMeta("Texto inválido", campo)
	}
	return nil
}

// numericMeta grava o número do corpo; nil é nulo.
func numericMeta(f *float64) pgtype.Numeric {
	var n pgtype.Numeric
	if f != nil {
		_ = n.Scan(strconv.FormatFloat(*f, 'f', -1, 64)) // o float finito do JSON sempre vira numeric
	}
	return n
}

func ptrOu[T any](v *T, padrao T) *T {
	if v == nil {
		return &padrao
	}
	return v
}
