package usuario

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/usuario/internal/db"
)

// prefixoLink é o caminho da tela de aceite; o token vai depois do #, que o navegador nunca manda a servidor nem a log.
const prefixoLink = "/convite#"

type pedidoConvite struct {
	Nome  string `json:"nome"`
	Email string `json:"email"`
	Papel string `json:"papel"`
}

// respostaConvite é o schema Convite do contrato; Link só vem quando o convite acabou de nascer (spec 040, item 8).
type respostaConvite struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Papel    string `json:"papel"`
	ExpiraEm string `json:"expiraEm"`
	Link     string `json:"link,omitempty"`
}

// convidar responde POST /v1/convites: só admin chega aqui (Proteger); o limite é por escritório.
func (m *Modulo) convidar(w http.ResponseWriter, r *http.Request) {
	id, _ := sessao.Ler(r.Context())
	var p pedidoConvite
	if !lerJSON(w, r, &p) {
		return
	}
	if msg := validarConvite(&p); msg != "" {
		sessao.Problema(w, http.StatusUnprocessableEntity, msg)
		return
	}
	if esgotado, espera := m.limiteCnv.Tentar(id.TenantID.String()); esgotado {
		w.Header().Set("Retry-After", fmt.Sprint(int(espera.Seconds())+1))
		sessao.Problema(w, http.StatusTooManyRequests, "Muitos convites seguidos; tente daqui a pouco.")
		return
	}
	c, err := criarConvite(r.Context(), m.pool, id.TenantID, id.UsuarioID, p)
	if errors.Is(err, ErrEmailEmUso) {
		sessao.Problema(w, http.StatusConflict, "Já existe uma conta com esse email")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "convite: criar", "erro", err, "tenant_id", id.TenantID.String())
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	status := http.StatusOK // repetição: o convite vivo, sem o link (cenário 14)
	if c.Link != "" {
		status = http.StatusCreated
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(c) // cliente que já foi embora não é erro
}

// validarConvite normaliza o pedido e devolve a mensagem da tela (NovoColaboradorModal) ou "" quando serve.
func validarConvite(p *pedidoConvite) string {
	p.Nome = strings.TrimSpace(p.Nome)
	p.Email = normalizarEmail(p.Email)
	if p.Papel == "" {
		p.Papel = string(sessao.Atendente)
	}
	switch {
	case p.Nome == "" || utf8.RuneCountInString(p.Nome) > 120:
		return "Informe o nome"
	case !strings.Contains(p.Email, "@") || len(p.Email) > 254:
		return "Informe um email válido"
	case !sessao.Papel(p.Papel).Alcanca(sessao.Atendente):
		return "Papel inválido"
	}
	return ""
}

// criarConvite grava o convite com o hash de um token novo; e-mail com conta dá ErrEmailEmUso e convite vivo
// para o mesmo e-mail volta como está, sem link, porque o token cru dele já não existe.
func criarConvite(ctx context.Context, pool *pgxpool.Pool, tenantID, criadoPor pgtype.UUID, p pedidoConvite) (respostaConvite, error) {
	token := novoToken()
	var c respostaConvite
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		temConta, err := q.EmailTemConta(ctx, p.Email)
		if err != nil {
			return fmt.Errorf("conferir e-mail: %w", err)
		}
		if temConta {
			return ErrEmailEmUso
		}
		if err := q.ApagarConviteVencido(ctx, db.ApagarConviteVencidoParams{TenantID: tenantID, Email: p.Email}); err != nil {
			return fmt.Errorf("apagar convite vencido: %w", err)
		}
		novo, err := q.CriarConvite(ctx, db.CriarConviteParams{
			TenantID: tenantID, Nome: p.Nome, Email: p.Email, Papel: p.Papel,
			TokenHash: sessao.HashToken(token), CriadoPor: criadoPor,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return lerConviteVivo(ctx, q, tenantID, p.Email, &c)
		}
		if err != nil {
			return fmt.Errorf("criar convite: %w", err)
		}
		c = respostaConvite{ID: novo.ID.String(), Email: novo.Email, Papel: novo.Papel,
			ExpiraEm: novo.ExpiraEm.Time.UTC().Format(time.RFC3339), Link: prefixoLink + token}
		return nil
	})
	return c, err
}

func lerConviteVivo(ctx context.Context, q *db.Queries, tenantID pgtype.UUID, email string, c *respostaConvite) error {
	vivo, err := q.BuscarConviteVivo(ctx, db.BuscarConviteVivoParams{TenantID: tenantID, Email: email})
	if err != nil {
		return fmt.Errorf("ler convite vivo: %w", err)
	}
	*c = respostaConvite{ID: vivo.ID.String(), Email: vivo.Email, Papel: vivo.Papel,
		ExpiraEm: vivo.ExpiraEm.Time.UTC().Format(time.RFC3339)}
	return nil
}
