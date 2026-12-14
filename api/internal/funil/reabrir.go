package funil

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Reabrir devolve o lead perdido à etapa de onde saiu, ou a "Lead novo" se ela foi desligada (itens 9 e 10); com
// para válido, nessa etapa (item 11). Publica contato.reaberto.v1 na mesma transação.
func Reabrir(ctx context.Context, b Transacional, quem sessao.Identidade, contato, para pgtype.UUID) (Posicao, error) {
	etapas, err := Etapas(ctx, b, quem.TenantID)
	if err != nil {
		return Posicao{}, err
	}
	var pos Posicao
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		s, err := q.SituacaoNoFunil(ctx, db.SituacaoNoFunilParams{TenantID: quem.TenantID, ID: contato})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && s.Triagem.String != "lead") {
			return ErrContatoNaoEncontrado
		}
		if err != nil {
			return fmt.Errorf("ler posição no funil: %w", err)
		}
		destino, err := etapaDaReabertura(etapas, s.EtapaID, para)
		if err != nil {
			return err
		}
		l, err := q.ReabrirLead(ctx, db.ReabrirLeadParams{TenantID: quem.TenantID, ContatoID: contato, Para: destino})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoPerdido
		}
		if err != nil {
			return fmt.Errorf("reabrir lead: %w", err)
		}
		if err := q.RegistrarEtapa(ctx, db.RegistrarEtapaParams{
			TenantID: quem.TenantID, ContatoID: contato, Para: destino, MovidoPor: quem.UsuarioID,
			Motivo: pgtype.Text{String: "reaberto", Valid: true},
		}); err != nil {
			return fmt.Errorf("registrar histórico de etapa: %w", err)
		}
		pos = Posicao{contato.String(), l.EtapaID.String(), l.EtapaDesde.Time}
		dados := eventos.Dados{"contatoId": contato.String(), "paraEtapaId": destino.String()}.
			ComID("reabertoPorId", quem.UsuarioID)
		chave := contato.String() + "|" + l.EtapaDesde.Time.UTC().Format(time.RFC3339Nano)
		return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoReaberto, Chave: chave, Dados: dados})
	})
	return pos, err
}

// etapaDaReabertura: o para pedido precisa estar ligado (422); sem ele, a origem ligada ou "Lead novo" (como Classificar,
// a primeira ligada se o escritório desligou "Lead novo").
func etapaDaReabertura(etapas []Etapa, origem, para pgtype.UUID) (pgtype.UUID, error) {
	ligada := func(id pgtype.UUID) bool {
		return slices.ContainsFunc(etapas, func(e Etapa) bool { return e.Ativa && e.ID == id.String() })
	}
	if para.Valid {
		if !ligada(para) {
			return para, ErrEtapaInvalida
		}
		return para, nil
	}
	if ligada(origem) {
		return origem, nil
	}
	var destino pgtype.UUID
	for _, e := range etapas {
		if e.Ativa && (!destino.Valid || e.Chave == "lead_novo") {
			if err := destino.Scan(e.ID); err != nil {
				return destino, fmt.Errorf("etapa de reabertura: %w", err)
			}
		}
	}
	if !destino.Valid {
		return destino, ErrEtapaInvalida
	}
	return destino, nil
}

func reabrirHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		contato, ok := leadDoCaminho(w, r, b)
		if !ok {
			return
		}
		var para pgtype.UUID
		if v := r.URL.Query().Get("para"); v != "" && para.Scan(v) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Etapa inválida")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		pos, err := Reabrir(r.Context(), b, quem, contato, para)
		if err != nil {
			falhar(w, r, "reabrir lead", err)
			return
		}
		responder(w, http.StatusOK, pos)
	}
}
