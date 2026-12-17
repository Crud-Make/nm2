package audiencia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	tituloStatus      = "Status da audiência inválido"
	tituloResponsavel = "Responsável não é da equipe do escritório"
)

// opcional separa campo ausente (fica como está) de null (limpa) no PATCH.
type opcional struct {
	presente bool
	valor    *string
}

func (o *opcional) UnmarshalJSON(b []byte) error {
	o.presente = true
	if bytes.Equal(b, []byte("null")) {
		return nil
	}
	return json.Unmarshal(b, &o.valor)
}

func (o opcional) texto() pgtype.Text {
	if o.valor == nil {
		return pgtype.Text{}
	}
	return textoOuNulo(strings.TrimSpace(*o.valor))
}

type corpoEditar struct {
	DataHora      opcional `json:"dataHora"`
	Local         opcional `json:"local"`
	Link          opcional `json:"link"`
	Status        opcional `json:"status"`
	AdvogadoID    opcional `json:"advogadoId"`
	ColaboradorID opcional `json:"colaboradorId"`
	Titulo        opcional `json:"titulo"`
}

// mudanca monta a edição ou devolve o título do erro e o status HTTP (400 formato, 422 regra).
func (c corpoEditar) mudanca(p *db.EditarAudienciaParams) (int, string) {
	if utf8.RuneCountInString(c.Local.texto().String) > 300 || utf8.RuneCountInString(c.Link.texto().String) > 500 ||
		!uuidNulo(c.AdvogadoID, &p.AdvogadoID) || !uuidNulo(c.ColaboradorID, &p.ColaboradorID) {
		return http.StatusBadRequest, "Dados da audiência inválidos"
	}
	p.MudarLocal, p.Local, p.MudarLink, p.Link = c.Local.presente, c.Local.texto(), c.Link.presente, c.Link.texto()
	p.MudarAdvogado, p.MudarColaborador = c.AdvogadoID.presente, c.ColaboradorID.presente
	if p.MudarTitulo, p.Titulo = c.Titulo.presente, c.Titulo.texto(); utf8.RuneCountInString(p.Titulo.String) > tituloMax {
		return http.StatusUnprocessableEntity, tituloTitulo
	}
	if p.MudarStatus = c.Status.presente; p.MudarStatus {
		if c.Status.valor == nil || !status[*c.Status.valor] {
			return http.StatusUnprocessableEntity, tituloStatus
		}
		p.Status = *c.Status.valor
	}
	if p.MudarDataHora = c.DataHora.presente; p.MudarDataHora {
		if c.DataHora.valor == nil {
			return http.StatusUnprocessableEntity, tituloDataHora
		}
		d, err := time.Parse(time.RFC3339, *c.DataHora.valor)
		if err != nil {
			return http.StatusUnprocessableEntity, tituloDataHora
		}
		p.DataHora = pgtype.Timestamptz{Time: d, Valid: true}
	}
	return 0, ""
}

func uuidNulo(o opcional, destino *pgtype.UUID) bool {
	return o.valor == nil || destino.Scan(*o.valor) == nil
}

// Editar muda os campos presentes e devolve a audiência como ficou; vale a última gravação (cenários 12 e 35).
func Editar(ctx context.Context, b Banco, tenantID pgtype.UUID, p db.EditarAudienciaParams) (Detalhe, error) {
	_, err := db.New(b).EditarAudiencia(ctx, p)
	if errors.Is(err, pgx.ErrNoRows) {
		return Detalhe{}, ErrNaoEncontrada
	}
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" {
		return Detalhe{}, ErrForaDoEscritorio
	}
	if err != nil {
		return Detalhe{}, fmt.Errorf("editar audiência: %w", err)
	}
	return Ver(ctx, b, tenantID, p.ID)
}

func editarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, tituloNaoEncontrada)
		if !ok {
			return
		}
		var c corpoEditar
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		p := db.EditarAudienciaParams{TenantID: tenant, ID: id}
		if st, titulo := c.mudanca(&p); titulo != "" {
			sessao.Problema(w, st, titulo)
			return
		}
		d, err := Editar(r.Context(), b, tenant, p)
		switch {
		case errors.Is(err, ErrNaoEncontrada):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		case errors.Is(err, ErrForaDoEscritorio):
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloResponsavel)
		case err != nil:
			falhar(w, r, "editar audiência", err)
		default:
			responder(w, http.StatusOK, d)
		}
	}
}
