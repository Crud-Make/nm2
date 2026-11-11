package marketing

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/marketing/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// EventoIndicacao é publicado ao registrar a indicação (spec 037-A): só ids e o tipo; nenhum webhook nem automação
// o assina (cenário 9).
var EventoIndicacao = eventos.Declarar("indicacao.registrada.v1")

// tiposDeIndicador é o TipoIndicador do contrato (cenário 6); o CHECK da 0084 bate com ele.
var tiposDeIndicador = map[string]bool{"cliente": true, "familiar": true, "profissional": true, "sindicato": true, "outro": true}

// Títulos do 409 e dos 422 da indicação (cenários 7, 10 e 22).
const (
	tituloJaIndicado      = "Este contato já tem indicação registrada"
	tituloQuemIndicou     = "Diga quem indicou"
	tituloMesmoContato    = "Quem indicou não pode ser o próprio contato indicado"
	tituloContatoNaoExist = "Contato não encontrado"
	tituloTipoIndicador   = "Tipo de indicador inválido"
	tituloNomeIndicador   = "Nome de quem indicou deve ter até 120 caracteres"
)

// ErrJaIndicado vira 409: o contato já tem indicação (cenário 7).
var ErrJaIndicado = errors.New("contato já indicado")

// Indicacao é o schema Indicacao do contrato.
type Indicacao struct {
	ID                   string    `json:"id"`
	IndicadoContatoID    string    `json:"indicadoContatoId"`
	IndicadoNome         string    `json:"indicadoNome"`
	IndicadorContatoID   string    `json:"indicadorContatoId,omitempty"`
	IndicadorNome        string    `json:"indicadorNome"`
	TipoIndicador        string    `json:"tipoIndicador"`
	Observacao           string    `json:"observacao,omitempty"`
	RegistradoPorID      string    `json:"registradoPorId,omitempty"`
	RegistradoPeloAgente bool      `json:"registradoPeloAgente"`
	RegistradoEm         time.Time `json:"registradoEm"`
}

func indicacaoDe(l db.ListarIndicacoesRow) Indicacao {
	return Indicacao{
		ID: l.ID.String(), IndicadoContatoID: l.IndicadoContatoID.String(), IndicadoNome: l.IndicadoNome,
		IndicadorContatoID: idOuVazio(l.IndicadorContatoID), IndicadorNome: l.IndicadorNome, TipoIndicador: l.TipoIndicador,
		Observacao: l.Observacao.String, RegistradoPorID: idOuVazio(l.RegistradoPor),
		RegistradoPeloAgente: l.RegistradoPeloAgente, RegistradoEm: l.RegistradoEm.Time,
	}
}

// NovaIndicacao é quem foi indicado e quem indicou: um contato ou um nome livre (cenário 6).
type NovaIndicacao struct {
	Indicado      pgtype.UUID
	Indicador     pgtype.UUID
	IndicadorNome string
	Tipo          string
	Observacao    string
}

func (n NovaIndicacao) aparar() NovaIndicacao {
	n.IndicadorNome, n.Observacao = strings.TrimSpace(n.IndicadorNome), strings.TrimSpace(n.Observacao)
	return n
}

// conferir devolve o título do 422 ou "" (cenários 7 e 22).
func (n NovaIndicacao) conferir() string {
	switch {
	case !n.Indicador.Valid && n.IndicadorNome == "":
		return tituloQuemIndicou
	case n.Indicador.Valid && n.Indicador == n.Indicado:
		return tituloMesmoContato
	case !tiposDeIndicador[n.Tipo]:
		return tituloTipoIndicador
	case utf8.RuneCountInString(n.IndicadorNome) > 120 || temNUL(n.IndicadorNome):
		return tituloNomeIndicador
	case utf8.RuneCountInString(n.Observacao) > 500 || temNUL(n.Observacao):
		return tituloObservacao
	}
	return ""
}

// VerIndicacao devolve a indicação do tenant.
func VerIndicacao(ctx context.Context, b Banco, tenant, id pgtype.UUID) (Indicacao, error) {
	l, err := db.New(b).ListarIndicacoes(ctx, db.ListarIndicacoesParams{TenantID: tenant, ID: id, Limite: 1})
	if err != nil {
		return Indicacao{}, fmt.Errorf("ver indicação: %w", err)
	}
	if len(l) == 0 {
		return Indicacao{}, fmt.Errorf("ver indicação: %w", pgx.ErrNoRows)
	}
	return indicacaoDe(l[0]), nil
}
