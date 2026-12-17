package audiencia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Detalhe é o cabeçalho e a aba Preparação (schema AudienciaDetalhe).
type Detalhe struct {
	Audiencia
	Tribunal       string       `json:"tribunal,omitempty"`
	Vara           string       `json:"vara,omitempty"`
	Sistema        string       `json:"sistema,omitempty"`
	PosicaoCliente string       `json:"posicaoCliente,omitempty"`
	Barema         []Item       `json:"barema"`
	Acordo         Acordo       `json:"acordo"`
	PosAudiencia   PosAudiencia `json:"posAudiencia"`
}

// Item é um passo do barema (schema ItemBaremaAudiencia).
type Item struct {
	ID          string     `json:"id"`
	Categoria   string     `json:"categoria"`
	Rotulo      string     `json:"rotulo"`
	Ordem       int32      `json:"ordem"`
	Status      string     `json:"status"`
	Responsavel *Pessoa    `json:"responsavel,omitempty"`
	ConcluidoEm *time.Time `json:"concluidoEm,omitempty"`
	Observacao  string     `json:"observacao,omitempty"`
}

// Ver devolve a audiência com o barema; outro escritório é ErrNaoEncontrada (cenários 7, 12 e 13).
func Ver(ctx context.Context, b Banco, tenantID, id pgtype.UUID) (Detalhe, error) {
	q := db.New(b)
	l, err := q.VerAudiencia(ctx, db.VerAudienciaParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Detalhe{}, ErrNaoEncontrada
	}
	if err != nil {
		return Detalhe{}, fmt.Errorf("ver audiência: %w", err)
	}
	itens, err := q.ListarBarema(ctx, db.ListarBaremaParams{TenantID: tenantID, AudienciaID: id})
	if err != nil {
		return Detalhe{}, fmt.Errorf("barema da audiência: %w", err)
	}
	d := Detalhe{
		Audiencia: linha{
			ID: l.ID, ClienteID: l.ClienteID, ProcessoID: l.ProcessoID, AdvogadoID: l.AdvogadoID, ColaboradorID: l.ColaboradorID,
			ClienteNome: l.ClienteNome, Tipo: l.Tipo, Status: l.Status, NumeroManual: l.NumeroProcessoManual,
			NumeroCnj: l.ProcessoNumeroCnj, Local: l.Local, Link: l.Link, Titulo: l.Titulo, AdvogadoNome: l.AdvogadoNome,
			ColaboradorNome: l.ColaboradorNome, DataHora: l.DataHora, DataHoraFim: l.DataHoraFim, TotalItens: l.TotalItens, ItensFeitos: l.ItensFeitos,
			TestemunhasPendentes: l.TestemunhasPendentes, ClienteCientePendente: l.ClienteCientePendente,
		}.audiencia(time.Now()),
		Tribunal: l.Tribunal.String, Vara: l.Vara.String, Sistema: l.Sistema.String, PosicaoCliente: l.PosicaoCliente.String,
		Barema: make([]Item, 0, len(itens)),
		Acordo: Acordo{ptrBool(l.PossuiPropostaAcordo), ptrBool(l.ClienteAutorizaNegociacao), l.ValorMinimoAcordo,
			l.ValorMaximoAcordo, ptrTexto(l.ObservacoesAcordo)},
		PosAudiencia: posAudiencia(l.Resultado, l.HouveAcordo, l.ProximaProvidencia, l.PrazoProximaProvidencia, l.ObservacoesPos),
	}
	for _, i := range itens {
		d.Barema = append(d.Barema, item(db.VerItemBaremaRow(i)))
	}
	return d, nil
}

func item(i db.VerItemBaremaRow) Item {
	it := Item{ID: i.ID.String(), Categoria: i.Categoria, Rotulo: i.Rotulo, Ordem: i.Ordem, Status: i.Status,
		Responsavel: pessoa(i.ResponsavelID, i.ResponsavelNome), Observacao: i.Observacao.String}
	if i.ConcluidoEm.Valid {
		it.ConcluidoEm = &i.ConcluidoEm.Time
	}
	return it
}

func verHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, tituloNaoEncontrada)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		d, err := Ver(r.Context(), b, tenant, id)
		switch {
		case errors.Is(err, ErrNaoEncontrada):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		case err != nil:
			falhar(w, r, "ver audiência", err)
		default:
			responder(w, http.StatusOK, d)
		}
	}
}
