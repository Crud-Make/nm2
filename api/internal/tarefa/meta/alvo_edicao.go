package meta

import (
	"errors"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// EdicaoAlvoMeta é o corpo do PATCH do alvo; o tipo não muda e campo de outro tipo é 422.
type EdicaoAlvoMeta struct {
	Nome      *string        `json:"nome"`
	Ordem     *int32         `json:"ordem"`
	Inicio    *float64       `json:"inicio"`
	Alvo      *float64       `json:"alvo"`
	Unidade   *string        `json:"unidade"`
	ListaID   *pgtype.UUID   `json:"listaId"`
	TarefaIDs *[]pgtype.UUID `json:"tarefaIds"`
}

// AtualizacaoAlvoMeta é o corpo do atualizarAlvoMeta: atual em numero e moeda, feito em sim_nao.
type AtualizacaoAlvoMeta struct {
	Atual *float64 `json:"atual"`
	Feito *bool    `json:"feito"`
	Nota  *string  `json:"nota"`
	// Chave é a Idempotency-Key do POST (nula = sem repetição protegida).
	Chave pgtype.UUID `json:"-"`
}

// errCorpoVazioMeta é o PATCH sem campo (minProperties: 1), 400.
var errCorpoVazioMeta = errors.New("corpo sem campo")

func (e EdicaoAlvoMeta) vazia() bool {
	return e.Nome == nil && e.Ordem == nil && e.Inicio == nil && e.Alvo == nil && e.Unidade == nil && e.ListaID == nil && e.TarefaIDs == nil
}

// conferir valida a edição contra o tipo do alvo.
func (e *EdicaoAlvoMeta) conferir(tipo string) error {
	if e.vazia() {
		return errCorpoVazioMeta
	}
	if e.Nome != nil && conferirTextoMeta(e.Nome, "nome", 1, 120) != nil {
		return regraCampoMeta("Nome do alvo inválido", "nome")
	}
	if e.Ordem != nil && *e.Ordem < 0 {
		return regraCampoMeta("Ordem inválida", "ordem")
	}
	valores := []campoPresente{{"inicio", e.Inicio != nil}, {"alvo", e.Alvo != nil}, {"unidade", e.Unidade != nil}}
	tarefas := []campoPresente{{"listaId", e.ListaID != nil}, {"tarefaIds", e.TarefaIDs != nil}}
	switch tipo {
	case tarefa.AlvoNumero, tarefa.AlvoMoeda:
		if err := campoDeOutroTipo(tarefas...); err != nil {
			return err
		}
		return conferirUnidade(tipo, e.Unidade)
	case tarefa.AlvoSimNao:
		return campoDeOutroTipo(append(valores, tarefas...)...)
	default:
		if err := campoDeOutroTipo(valores...); err != nil {
			return err
		}
		return conferirFormaTarefas(e.ListaID, e.TarefaIDs, false)
	}
}

// conferir valida a atualização manual contra o tipo do alvo; o alvo Tarefas se atualiza sozinho (422).
func (a *AtualizacaoAlvoMeta) conferir(tipo string) error {
	if a.Atual == nil && a.Feito == nil && a.Nota == nil {
		return errCorpoVazioMeta
	}
	if err := conferirTextoMeta(a.Nota, "nota", 0, maxNotaAlvo); err != nil {
		return err
	}
	switch tipo {
	case tarefa.AlvoNumero, tarefa.AlvoMoeda:
		if a.Feito != nil {
			return regraCampoMeta("Campo de outro tipo de alvo", "feito")
		}
		if a.Atual == nil {
			return regraCampoMeta("Informe o valor atual", "atual")
		}
	case tarefa.AlvoSimNao:
		if a.Atual != nil {
			return regraCampoMeta("Campo de outro tipo de alvo", "atual")
		}
		if a.Feito == nil {
			return regraCampoMeta("Informe se está feito", "feito")
		}
	default:
		return regraCampoMeta("O alvo Tarefas se atualiza sozinho", "tipo")
	}
	return nil
}
