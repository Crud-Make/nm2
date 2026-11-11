package marketing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/marketing/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// RegistrarIndicacao grava a indicação com o autor da sessão e publica indicacao.registrada.v1 na mesma transação;
// a mesma chave devolve a já registrada sem publicar de novo (cenários 6, 7, 9, 10 e 21). Nada é enviado a ninguém.
func RegistrarIndicacao(ctx context.Context, b Transacional, quem sessao.Identidade, n NovaIndicacao, chave pgtype.UUID) (Indicacao, error) {
	n = n.aparar()
	if titulo := n.conferir(); titulo != "" {
		return Indicacao{}, &ErrRegra{titulo}
	}
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var nova bool
		var err error
		if id, nova, err = inserirIndicacao(ctx, db.New(tx), quem, n, chave); err != nil || !nova {
			return err
		}
		dados := eventos.Dados{"indicacaoId": id.String(), "tipo": n.Tipo}.ComID("registradoPorId", quem.UsuarioID)
		return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoIndicacao, Chave: id.String(), Dados: dados})
	})
	if err != nil {
		return Indicacao{}, err
	}
	// Medição da spec ("Valor e medição"): sem dado pessoal, só o tipo e quem registrou.
	slog.InfoContext(ctx, "indicacao_registrada", "tipo", n.Tipo, "pelo_agente", false)
	return VerIndicacao(ctx, b, quem.TenantID, id)
}

// inserirIndicacao devolve o id e se é nova; 0 linhas é a chave repetida (a já registrada) ou o contato já indicado.
func inserirIndicacao(ctx context.Context, q *db.Queries, quem sessao.Identidade, n NovaIndicacao, chave pgtype.UUID) (pgtype.UUID, bool, error) {
	id, err := q.RegistrarIndicacao(ctx, db.RegistrarIndicacaoParams{
		TenantID: quem.TenantID, IndicadoContatoID: n.Indicado, IndicadorContatoID: n.Indicador,
		IndicadorNome: textoOuNulo(n.IndicadorNome), TipoIndicador: n.Tipo, Observacao: textoOuNulo(n.Observacao),
		RegistradoPor: quem.UsuarioID, ChaveIdempotencia: chave,
	})
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" {
		return id, false, &ErrRegra{tituloContatoNaoExist} // inexistente ou de outro escritório (FK composta)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		if err != nil {
			return id, false, fmt.Errorf("registrar indicação: %w", err)
		}
		return id, true, nil
	}
	if !chave.Valid {
		return id, false, ErrJaIndicado
	}
	id, err = q.IndicacaoDaChave(ctx, db.IndicacaoDaChaveParams{TenantID: quem.TenantID, Chave: chave})
	if errors.Is(err, pgx.ErrNoRows) {
		return id, false, ErrJaIndicado
	}
	if err != nil {
		return id, false, fmt.Errorf("indicação da chave: %w", err)
	}
	return id, false, nil
}

type corpoIndicacao struct {
	IndicadoContatoID  string  `json:"indicadoContatoId"`
	IndicadorContatoID *string `json:"indicadorContatoId"`
	IndicadorNome      string  `json:"indicadorNome"`
	TipoIndicador      *string `json:"tipoIndicador"`
	Observacao         string  `json:"observacao"`
}

// nova converte o corpo; id que não é UUID devolve false (400, fora do schema).
func (c corpoIndicacao) nova() (NovaIndicacao, bool) {
	n := NovaIndicacao{IndicadorNome: c.IndicadorNome, Tipo: "cliente", Observacao: c.Observacao}
	if c.TipoIndicador != nil {
		n.Tipo = *c.TipoIndicador
	}
	if n.Indicado.Scan(c.IndicadoContatoID) != nil {
		return n, false
	}
	if c.IndicadorContatoID != nil && n.Indicador.Scan(*c.IndicadorContatoID) != nil {
		return n, false
	}
	return n, true
}

func registrarIndicacaoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var chave pgtype.UUID
		if h := r.Header.Get("Idempotency-Key"); h != "" && chave.Scan(h) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key inválida")
			return
		}
		var c corpoIndicacao
		err := lerCorpo(r, &c)
		if errors.Is(err, errCorpoGrande) {
			recusarCorpo(w, err)
			return
		}
		n, ok := c.nova()
		if err != nil || !ok {
			sessao.Problema(w, http.StatusBadRequest, "Dados da indicação inválidos")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		ind, err := RegistrarIndicacao(r.Context(), b, quem, n, chave)
		if err != nil {
			falhar(w, r, "registrar indicação", err)
			return
		}
		responder(w, http.StatusCreated, ind)
	}
}
