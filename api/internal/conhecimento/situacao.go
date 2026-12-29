package conhecimento

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"time"
	_ "time/tzdata" // o "hoje" não pode depender do contêiner

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Situações da fonte (spec 106). A automática é a falta de marca: quem decide é a view situacoes_fontes.
const (
	situacaoAutomatica    = "automatica"
	situacaoOficial       = "oficial"
	situacaoHistorica     = "historica"
	situacaoNaoValidada   = "nao_validada"
	FraseHistorica        = "histórica" // o começo da FraseDaSituacao do que já não vale
	formatoData           = "2006-01-02"
	formatoDataBrasileiro = "02/01/2006"
)

var fusoSP = func() *time.Location {
	l, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(err)
	}
	return l
}()

var frasesDaSituacao = map[string]string{situacaoOficial: "oficial", situacaoHistorica: FraseHistorica, situacaoNaoValidada: "não validada"}

// FraseDaSituacao é a situação como o Caco a lê junto do trecho: "histórica, valeu até 10/03/2026".
func FraseDaSituacao(situacao string, valeAte pgtype.Date) string {
	frase := frasesDaSituacao[situacao]
	switch {
	case !valeAte.Valid:
		return frase
	case situacao == situacaoHistorica:
		return frase + ", valeu até " + valeAte.Time.Format(formatoDataBrasileiro)
	}
	return frase + ", vale até " + valeAte.Time.Format(formatoDataBrasileiro)
}

// MarcarSituacao grava a marca da direção (automatica a tira) e publica a mudança, com quem, de que e para quê. Não
// reindexa: vale na pergunta seguinte.
func (s *Servico) MarcarSituacao(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, situacao string, valeAte pgtype.Date) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		antes, err := db.New(tx).MarcarSituacao(ctx, db.MarcarSituacaoParams{TenantID: quem.TenantID, ID: id, Por: quem.UsuarioID, ValeAte: valeAte,
			Situacao: pgtype.Text{String: situacao, Valid: situacao != situacaoAutomatica}})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("marcar situação da fonte: %w", err)
		}
		dados := eventos.Dados{"fonteId": id.String(), "usuarioId": quem.UsuarioID.String(),
			"de": cmp.Or(antes.Situacao.String, situacaoAutomatica), "para": situacao}
		if antes.ValeAte.Valid {
			dados["valiaAte"] = antes.ValeAte.Time.Format(formatoData)
		}
		if valeAte.Valid {
			dados["valeAte"] = valeAte.Time.Format(formatoData)
		}
		if err := eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: eventoSituacao, Chave: antes.MudancaID.String(), Dados: dados}); err != nil {
			return err
		}
		slog.InfoContext(ctx, EventoSituacao, "tenant_id", quem.TenantID.String(), "dados", dados)
		return nil
	})
}

// lerSituacao confere a situação e a data do PATCH; a frase do erro vai para a tela.
func lerSituacao(situacao string, valeAte *string, agora time.Time) (pgtype.Date, string) {
	if valeAte == nil {
		return pgtype.Date{}, ""
	}
	if situacao != situacaoOficial && situacao != situacaoHistorica {
		return pgtype.Date{}, "Só material oficial ou histórico tem data de validade."
	}
	dia, err := time.Parse(formatoData, *valeAte)
	if err != nil {
		return pgtype.Date{}, "Data inválida."
	}
	if situacao == situacaoHistorica && *valeAte > agora.In(fusoSP).Format(formatoData) {
		return pgtype.Date{}, "Material histórico já deixou de valer: a data não pode ser futura."
	}
	return pgtype.Date{Time: dia, Valid: true}, ""
}

// comSituacao diz ao Caco a situação da fonte de cada trecho escolhido, numa consulta só (spec 106, item 5). O mesmo texto
// em duas fontes volta uma vez: se uma delas é a oficial, é ela que o trecho cita.
func (s *Servico) comSituacao(ctx context.Context, b *busca, r Resultado) (Resultado, error) {
	if b.agente.Valid || len(r.Itens) == 0 { // o atendimento externo não usa a situação
		return r, nil
	}
	linhas, err := db.New(s.pool).SituacoesDasFontes(ctx, db.SituacoesDasFontesParams{TenantID: b.tenant, FonteIds: slices.Collect(maps.Values(b.fonteDe))})
	if err != nil {
		return Resultado{}, fmt.Errorf("situação das fontes: %w", err)
	}
	de := make(map[pgtype.UUID]db.SituacoesDasFontesRow, len(linhas))
	for _, l := range linhas {
		de[l.FonteID] = l
	}
	oficial := map[string]string{}
	for _, t := range slices.Concat(b.porSentido, b.porPalavra, b.mencoes) {
		if de[b.fonteDe[t.Fonte]].Situacao == situacaoOficial {
			oficial[chaveDo(t)] = t.Fonte
		}
	}
	for i := range r.Itens {
		t := &r.Itens[i]
		if fonte := oficial[chaveDo(*t)]; fonte != "" && de[b.fonteDe[t.Fonte]].Situacao != situacaoOficial {
			t.Fonte = fonte
		}
		l := de[b.fonteDe[t.Fonte]]
		t.Situacao = FraseDaSituacao(l.Situacao, l.ValeAte)
	}
	return r, nil
}
