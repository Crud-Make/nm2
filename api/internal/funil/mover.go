package funil

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Posicao é o schema PosicaoNoFunil: onde o contato ficou depois de mover.
type Posicao struct {
	ContatoID  string    `json:"contatoId"`
	EtapaID    string    `json:"etapaId"`
	EtapaDesde time.Time `json:"etapaDesde"`
}

// Mover troca a etapa do lead se a de origem ainda é a atual (item 11) e publica contato.etapa_mudou.v1 na mesma
// transação. Soltar na mesma coluna (item 6) e repetir o pedido que já valeu (cenário 35) devolvem a posição atual.
func Mover(ctx context.Context, b Transacional, quem sessao.Identidade, contato, de, para pgtype.UUID) (Posicao, error) {
	var pos Posicao
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		ativa, err := q.EtapaAtiva(ctx, db.EtapaAtivaParams{TenantID: quem.TenantID, ID: para})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !ativa) {
			return ErrEtapaInvalida
		}
		if err != nil {
			return fmt.Errorf("ler etapa de destino: %w", err)
		}
		if de == para {
			pos, err = posicaoAtual(ctx, q, quem.TenantID, contato, para)
			return err
		}
		l, err := q.MoverEtapa(ctx, db.MoverEtapaParams{TenantID: quem.TenantID, ContatoID: contato, De: de, Para: para})
		if errors.Is(err, pgx.ErrNoRows) {
			pos, err = posicaoAtual(ctx, q, quem.TenantID, contato, para)
			return err
		}
		if err != nil {
			return fmt.Errorf("mover etapa: %w", err)
		}
		if err := q.RegistrarEtapa(ctx, db.RegistrarEtapaParams{TenantID: quem.TenantID, ContatoID: contato, De: de, Para: para, MovidoPor: quem.UsuarioID}); err != nil {
			return fmt.Errorf("registrar histórico de etapa: %w", err)
		}
		pos = Posicao{contato.String(), l.EtapaID.String(), l.EtapaDesde.Time}
		dados := eventos.Dados{"contatoId": contato.String(), "deEtapaId": de.String(), "paraEtapaId": para.String()}.
			ComID("movidoPorId", quem.UsuarioID)
		chave := contato.String() + "|" + l.EtapaDesde.Time.UTC().Format(time.RFC3339Nano)
		return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoEtapaMudou, Chave: chave, Dados: dados, Extra: publico(dados, l.EtapaDesde.Time)})
	})
	return pos, err
}

// posicaoAtual devolve o contato já na etapa pedida; perdido ou em outra etapa é 409, fora do funil é 404.
func posicaoAtual(ctx context.Context, q *db.Queries, tenant, contato, para pgtype.UUID) (Posicao, error) {
	s, err := q.SituacaoNoFunil(ctx, db.SituacaoNoFunilParams{TenantID: tenant, ID: contato})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && s.Triagem.String != "lead") {
		return Posicao{}, ErrContatoNaoEncontrado
	}
	if err != nil {
		return Posicao{}, fmt.Errorf("ler posição no funil: %w", err)
	}
	if s.PerdidoEm.Valid {
		return Posicao{}, ErrLeadPerdido
	}
	if s.EtapaID != para {
		return Posicao{}, ErrEtapaMudou
	}
	return Posicao{contato.String(), s.EtapaID.String(), s.EtapaDesde.Time}, nil
}

// leadDoCaminho lê o {id} e confere que é lead do tenant antes do corpo: o contato do B é 404, nunca 400.
func leadDoCaminho(w http.ResponseWriter, r *http.Request, b Banco) (pgtype.UUID, bool) {
	var id pgtype.UUID
	tenant, _ := sessao.TenantID(r.Context())
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloContato)
		return id, false
	}
	s, err := db.New(b).SituacaoNoFunil(r.Context(), db.SituacaoNoFunilParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && s.Triagem.String != "lead") {
		err = ErrContatoNaoEncontrado
	}
	if err != nil {
		falhar(w, r, "ler contato do funil", err)
		return id, false
	}
	return id, true
}

func moverHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		contato, ok := leadDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c struct {
			De   *pgtype.UUID `json:"de"`
			Para *pgtype.UUID `json:"para"`
		}
		if err := lerCorpo(r, &c); err != nil || c.De == nil || c.Para == nil || !c.De.Valid || !c.Para.Valid {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		pos, err := Mover(r.Context(), b, quem, contato, *c.De, *c.Para)
		if err != nil {
			falhar(w, r, "mover etapa", err)
			return
		}
		responder(w, http.StatusOK, pos)
	}
}

// publico é o corpo do webhook de saída: só ids e o instante, nada de dado pessoal.
func publico(d eventos.Dados, em time.Time) map[string]any {
	out := map[string]any{"movidoEm": em.UTC()}
	for k, v := range d {
		out[k] = v
	}
	return out
}
