package agente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// porPagina é o tamanho da página de atendimentos (spec 024, cenário 2).
const porPagina = 50

// ResultadoEmAndamento é o turno sem terminado_em (spec 024, cenário 4).
const ResultadoEmAndamento = "em_andamento"

// ContatoRemovido aparece no lugar do nome quando a conversa ou o contato sumiu (spec 024, cenário 12).
const ContatoRemovido = "contato removido"

// ErrFiltroInvalido vira 400: resultado fora da lista.
var ErrFiltroInvalido = errors.New("filtro inválido")

// Atendimento é um turno do agente como a aba Atendimentos mostra, sem tokens nem custo (Thiago, 25/10).
type Atendimento struct {
	ID, Conversa pgtype.UUID
	Contato      string
	Inicio, Fim  time.Time // Fim zero: em andamento
	Resultado    string
	Motivo       string
	Versao       int32 // 0: turno de antes da spec 024
	Vetos        []string
	Ferramentas  []string
}

// FiltroAtendimentos são os filtros da lista; zero = sem filtro.
type FiltroAtendimentos struct {
	Resultado string
	Conversa  pgtype.UUID
	Agente    pgtype.UUID // só os turnos em que esse agente criado respondeu (spec 029)
	Depois    string      // cursor da página anterior
}

// PaginaAtendimentos é uma página; Proximo vazio = última.
type PaginaAtendimentos struct {
	Itens   []Atendimento
	Proximo string
}

var resultadosDoFiltro = map[string]bool{
	"": true, resultadoRespondeu: true, resultadoPassou: true, resultadoFiltrado: true, resultadoFalhou: true,
}

// ListarAtendimentos devolve os atendimentos do escritório, o mais novo primeiro (spec 024, cenários 2-4).
func (m *Modulo) ListarAtendimentos(ctx context.Context, tenant pgtype.UUID, f FiltroAtendimentos) (PaginaAtendimentos, error) {
	if !resultadosDoFiltro[f.Resultado] {
		return PaginaAtendimentos{}, ErrFiltroInvalido
	}
	antesEm, antesID, err := lerCursor(f.Depois)
	if err != nil {
		return PaginaAtendimentos{}, err
	}
	linhas, err := db.New(m.pool).ListarAtendimentos(ctx, db.ListarAtendimentosParams{
		TenantID: tenant, Resultado: pgtype.Text{String: f.Resultado, Valid: f.Resultado != ""}, ConversaID: f.Conversa,
		Agente: f.Agente, AntesEm: antesEm, AntesID: antesID, Limite: porPagina + 1,
	})
	if err != nil {
		return PaginaAtendimentos{}, fmt.Errorf("listar atendimentos: %w", err)
	}
	var p PaginaAtendimentos
	if len(linhas) > porPagina {
		linhas = linhas[:porPagina]
		ultima := linhas[porPagina-1]
		p.Proximo = novoCursor(ultima.IniciadoEm.Time, ultima.ID)
	}
	p.Itens = make([]Atendimento, 0, len(linhas))
	for _, l := range linhas {
		a, err := atendimentoDe(linhaAtendimento(l))
		if err != nil {
			return PaginaAtendimentos{}, err
		}
		p.Itens = append(p.Itens, a)
	}
	return p, m.nomearContatos(ctx, tenant, p.Itens)
}

// nomearContatos põe o nome do contato em cada atendimento numa consulta só, pelo módulo conversa.
func (m *Modulo) nomearContatos(ctx context.Context, tenant pgtype.UUID, itens []Atendimento) error {
	ids := make([]pgtype.UUID, 0, len(itens))
	for _, a := range itens {
		ids = append(ids, a.Conversa)
	}
	nomes, err := conversa.ContatosDasConversas(ctx, m.pool, tenant, ids)
	if err != nil {
		return err
	}
	for i := range itens {
		nome, ok := nomes[itens[i].Conversa]
		if !ok {
			nome = ContatoRemovido
		}
		itens[i].Contato = nome
	}
	return nil
}

// linhaAtendimento são as colunas que a lista e o detalhe leem do turno; a linha da lista converte direto.
type linhaAtendimento struct {
	ID, ConversaID          pgtype.UUID
	Resultado               pgtype.Text
	Motivo                  string
	Vetos, Ferramentas      []byte
	Versao                  pgtype.Int4
	IniciadoEm, TerminadoEm pgtype.Timestamptz
}

func atendimentoDe(l linhaAtendimento) (Atendimento, error) {
	a := Atendimento{
		ID: l.ID, Conversa: l.ConversaID, Inicio: l.IniciadoEm.Time, Fim: l.TerminadoEm.Time,
		Resultado: l.Resultado.String, Motivo: l.Motivo, Versao: l.Versao.Int32,
	}
	if !l.Resultado.Valid {
		a.Resultado = ResultadoEmAndamento
	}
	if err := json.Unmarshal(l.Vetos, &a.Vetos); err != nil {
		return Atendimento{}, fmt.Errorf("vetos do atendimento: %w", err)
	}
	if err := json.Unmarshal(l.Ferramentas, &a.Ferramentas); err != nil {
		return Atendimento{}, fmt.Errorf("ferramentas do atendimento: %w", err)
	}
	a.Vetos, a.Ferramentas = naoNulo(a.Vetos), naoNulo(a.Ferramentas)
	return a, nil
}
