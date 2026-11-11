package minutas

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Estados da alteração proposta pelo chat do documento (contrato, AlteracaoMinuta.estado).
const (
	AlteracaoPendente = "pendente"
	AlteracaoAceita   = "aceita"
	AlteracaoRecusada = "recusada"
	AlteracaoVencida  = "vencida"
)

// EventoAlteracaoAceita sai quando o advogado aceita uma alteração do chat do documento; a chave é a alteração (spec 056, item 22).
var EventoAlteracaoAceita = eventos.Declarar("minuta.alteracao_aceita.v1")

// AlteracaoMinuta é a alteração como sai na API.
type AlteracaoMinuta struct {
	ID         string    `json:"id"`
	MensagemID string    `json:"mensagemId"`
	VersaoBase int32     `json:"versaoBase"`
	Paragrafo  int32     `json:"paragrafo,omitempty"`
	Antes      string    `json:"antes"`
	Depois     string    `json:"depois"`
	Estado     string    `json:"estado"`
	CriadaEm   time.Time `json:"criadaEm"`
}

// alteracaoDe converte a linha; a pendente de versão que já mudou sai vencida antes de alguém tentar decidir.
func alteracaoDe(a db.AlteracoesMinutum, versaoAtual int32) AlteracaoMinuta {
	estado := a.Estado
	if estado == AlteracaoPendente && a.VersaoBase != versaoAtual {
		estado = AlteracaoVencida
	}
	return AlteracaoMinuta{
		ID: a.ID.String(), MensagemID: a.MensagemID.String(), VersaoBase: a.VersaoBase, Paragrafo: a.Paragrafo,
		Antes: a.Antes, Depois: a.Depois, Estado: estado, CriadaEm: a.CriadaEm.Time,
	}
}

// gravarAlteracoes grava as propostas da resposta como pendentes sobre a versão lida, na transação da resposta.
func gravarAlteracoes(ctx context.Context, q *db.Queries, mi db.Minuta, mensagemID pgtype.UUID, alteracoes []alteracaoProposta) error {
	if len(alteracoes) == 0 {
		return nil
	}
	p := db.InserirAlteracoesParams{TenantID: mi.TenantID, MinutaID: mi.ID, MensagemID: mensagemID, VersaoBase: mi.VersaoAtual}
	for _, a := range alteracoes {
		p.Paragrafos = append(p.Paragrafos, int32(a.Paragrafo)) //nolint:gosec // validado contra o número de parágrafos
		p.Antes, p.Depois = append(p.Antes, a.Antes), append(p.Depois, a.Depois)
	}
	if _, err := q.InserirAlteracoes(ctx, p); err != nil {
		return fmt.Errorf("gravar alterações: %w", err)
	}
	return nil
}

// ListarAlteracoes devolve as alterações da minuta, da mais nova para trás; de outro tenant ou sigilosa alheia dá
// ErrNaoEncontrada.
func (m *Modulo) ListarAlteracoes(ctx context.Context, quem Quem, id pgtype.UUID) ([]AlteracaoMinuta, error) {
	mi, err := m.acharPara(ctx, quem, id)
	if err != nil {
		return nil, err
	}
	linhas, err := m.alteracoesDa(ctx, mi)
	if err != nil {
		return nil, err
	}
	saida := make([]AlteracaoMinuta, 0, len(linhas))
	for _, a := range linhas {
		saida = append(saida, alteracaoDe(a, mi.VersaoAtual))
	}
	return saida, nil
}

func (m *Modulo) alteracoesDa(ctx context.Context, mi db.Minuta) ([]db.AlteracoesMinutum, error) {
	linhas, err := db.New(m.pool).ListarAlteracoesMinuta(ctx, db.ListarAlteracoesMinutaParams{TenantID: mi.TenantID, MinutaID: mi.ID})
	if err != nil {
		return nil, fmt.Errorf("listar alterações: %w", err)
	}
	return linhas, nil
}

// alteracoesPorMensagem agrupa as alterações pela resposta que as propôs, para a conversa.
func (m *Modulo) alteracoesPorMensagem(ctx context.Context, mi db.Minuta) (map[pgtype.UUID][]AlteracaoMinuta, error) {
	if mi.Modo == ModoChat {
		return nil, nil
	}
	linhas, err := m.alteracoesDa(ctx, mi)
	if err != nil {
		return nil, err
	}
	por := map[pgtype.UUID][]AlteracaoMinuta{}
	for _, a := range linhas { // as de uma resposta nascem juntas e saem na ordem em que a IA propôs
		por[a.MensagemID] = append(por[a.MensagemID], alteracaoDe(a, mi.VersaoAtual))
	}
	return por, nil
}
