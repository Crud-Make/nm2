package audiencia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const formatoData = "2006-01-02"

// PosAudiencia é a aba Pós-Audiência (schema PosAudiencia).
type PosAudiencia struct {
	Resultado               *string `json:"resultado"`
	HouveAcordo             *bool   `json:"houveAcordo"`
	ProximaProvidencia      *string `json:"proximaProvidencia"`
	PrazoProximaProvidencia *string `json:"prazoProximaProvidencia"`
	Observacoes             *string `json:"observacoes"`
}

// validar devolve o título do 422 ou "" (tamanhos do contrato; prazo em AAAA-MM-DD).
func (p PosAudiencia) validar() (pgtype.Date, string) {
	for _, c := range []struct {
		v   *string
		max int
	}{{p.Resultado, 2000}, {p.ProximaProvidencia, 2000}, {p.Observacoes, 4000}} {
		if c.v != nil && len(*c.v) > c.max {
			return pgtype.Date{}, "Texto longo demais"
		}
	}
	if p.PrazoProximaProvidencia == nil {
		return pgtype.Date{}, ""
	}
	d, err := time.Parse(formatoData, *p.PrazoProximaProvidencia)
	if err != nil {
		return pgtype.Date{}, "Prazo inválido"
	}
	return pgtype.Date{Time: d, Valid: true}, ""
}

// SalvarPosAudiencia grava o pós inteiro e não muda o status (A DEFINIR 2). Outro escritório é ErrNaoEncontrada.
func SalvarPosAudiencia(ctx context.Context, b Banco, tenantID, id pgtype.UUID, p PosAudiencia, prazo pgtype.Date) (PosAudiencia, error) {
	l, err := db.New(b).SalvarPosAudiencia(ctx, db.SalvarPosAudienciaParams{
		Resultado: textoPtr(p.Resultado), HouveAcordo: boolOuNulo(p.HouveAcordo),
		ProximaProvidencia: textoPtr(p.ProximaProvidencia), Prazo: prazo, Observacoes: textoPtr(p.Observacoes),
		TenantID: tenantID, ID: id,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return PosAudiencia{}, ErrNaoEncontrada
	}
	if err != nil {
		return PosAudiencia{}, fmt.Errorf("salvar pós-audiência: %w", err)
	}
	return posAudiencia(l.Resultado, l.HouveAcordo, l.ProximaProvidencia, l.PrazoProximaProvidencia, l.ObservacoesPos), nil
}

func posAudiencia(res pgtype.Text, houve pgtype.Bool, prox pgtype.Text, prazo pgtype.Date, obs pgtype.Text) PosAudiencia {
	p := PosAudiencia{Resultado: ptrTexto(res), HouveAcordo: ptrBool(houve), ProximaProvidencia: ptrTexto(prox),
		Observacoes: ptrTexto(obs)}
	if prazo.Valid {
		s := prazo.Time.Format(formatoData)
		p.PrazoProximaProvidencia = &s
	}
	return p
}

func salvarPosAudienciaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, tituloNaoEncontrada)
		if !ok {
			return
		}
		if !daSessao(w, r, b, id) {
			return
		}
		var p PosAudiencia
		if err := lerCorpo(r, &p); err != nil {
			recusarCorpo(w, err)
			return
		}
		prazo, titulo := p.validar()
		if titulo != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, titulo)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		salvo, err := SalvarPosAudiencia(r.Context(), b, tenant, id, p, prazo)
		switch {
		case errors.Is(err, ErrNaoEncontrada):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		case err != nil:
			falhar(w, r, "salvar pós-audiência", err)
		default:
			responder(w, http.StatusOK, salvo)
		}
	}
}
