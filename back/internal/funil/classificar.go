package funil

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// maxMotivo é o maxLength do motivo da triagem (cenário 36).
const maxMotivo = 500

// ErrMotivoLongo vira 422: motivo acima de 500 caracteres (cenário 36).
var ErrMotivoLongo = errors.New("motivo acima de 500 caracteres")

// Triagem é o schema TriagemContato: a decisão que vale para o contato.
type Triagem struct {
	ContatoID string `json:"contatoId"`
	Triagem   string `json:"triagem"`
	EtapaID   string `json:"etapaId,omitempty"`
}

// Classificar decide "lead" ou "nao_lead" (item 16). A primeira decisão vale: repetir devolve o estado atual sem
// trocar quem decidiu (item 20). "lead" entra em "Lead novo".
func Classificar(ctx context.Context, b Banco, quem sessao.Identidade, contato pgtype.UUID, decisao, motivo string) (Triagem, error) {
	if utf8.RuneCountInString(motivo) > maxMotivo {
		return Triagem{}, ErrMotivoLongo
	}
	return classificar(ctx, b, db.ClassificarParams{
		Triagem: decisao, TriadoPor: quem.UsuarioID, Motivo: pgtype.Text{String: motivo, Valid: motivo != ""},
		TenantID: quem.TenantID, ContatoID: contato,
	})
}

// EntrarComoLead põe o contato da captação (011) direto em "Lead novo", sem passar pela fila (item 19). Roda na
// transação de quem chama; contato já decidido fica como está.
func EntrarComoLead(ctx context.Context, b Banco, tenant, contato pgtype.UUID) error {
	_, err := classificar(ctx, b, db.ClassificarParams{Triagem: "lead", PeloSistema: true, TenantID: tenant, ContatoID: contato})
	return err
}

func classificar(ctx context.Context, b Banco, p db.ClassificarParams) (Triagem, error) {
	q := db.New(b)
	if err := q.SemearEtapas(ctx, p.TenantID); err != nil {
		return Triagem{}, fmt.Errorf("semear etapas: %w", err)
	}
	l, err := q.Classificar(ctx, p)
	if errors.Is(err, pgx.ErrNoRows) {
		return triagemAtual(ctx, q, p.TenantID, p.ContatoID)
	}
	if err != nil {
		return Triagem{}, fmt.Errorf("classificar contato: %w", err)
	}
	// Medição (spec 036, "Valor e medição"): só a decisão e quem decidiu, sem dado pessoal.
	slog.InfoContext(ctx, "contato_triado", "tenant_id", p.TenantID.String(), "decisao", p.Triagem, "pelo_sistema", p.PeloSistema)
	return triagemDe(p.ContatoID, l.Triagem, l.EtapaID), nil
}

// triagemAtual lê a decisão que já vale; contato que não é do escritório é 404.
func triagemAtual(ctx context.Context, q *db.Queries, tenant, contato pgtype.UUID) (Triagem, error) {
	s, err := q.SituacaoNoFunil(ctx, db.SituacaoNoFunilParams{TenantID: tenant, ID: contato})
	if errors.Is(err, pgx.ErrNoRows) {
		return Triagem{}, ErrContatoNaoEncontrado
	}
	if err != nil {
		return Triagem{}, fmt.Errorf("ler triagem: %w", err)
	}
	t := s.Triagem.String
	if !s.Triagem.Valid {
		t = "pendente"
	}
	return triagemDe(contato, t, s.EtapaID), nil
}

func triagemDe(contato pgtype.UUID, triagem string, etapa pgtype.UUID) Triagem {
	t := Triagem{ContatoID: contato.String(), Triagem: triagem}
	if etapa.Valid {
		t.EtapaID = etapa.String()
	}
	return t
}

// contatoDoCaminho lê o {id} e confere que é do escritório antes do corpo: o contato do B é 404, nunca 400.
func contatoDoCaminho(w http.ResponseWriter, r *http.Request, b Banco) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloContato)
		return id, false
	}
	tenant, _ := sessao.TenantID(r.Context())
	if _, err := triagemAtual(r.Context(), db.New(b), tenant, id); err != nil {
		falhar(w, r, "ler contato", err)
		return id, false
	}
	return id, true
}

func classificarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		contato, ok := contatoDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c struct {
			Decisao string `json:"decisao"`
			Motivo  string `json:"motivo"`
		}
		if err := lerCorpo(r, &c); err != nil || (c.Decisao != "lead" && c.Decisao != "nao_lead") {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		t, err := Classificar(r.Context(), b, quem, contato, c.Decisao, c.Motivo)
		if err != nil {
			falhar(w, r, "classificar contato", err)
			return
		}
		responder(w, http.StatusOK, t)
	}
}
