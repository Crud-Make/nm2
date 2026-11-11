package audiencia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Histórico de contatos da testemunha (cenário 17): só se acrescenta, com autor e hora.

var tiposContato = map[string]bool{"whatsapp": true, "ligacao": true, "presencial": true, "email": true, "outro": true}

// ContatoTestemunha é o schema ContatoTestemunha.
type ContatoTestemunha struct {
	ID       string    `json:"id"`
	Tipo     string    `json:"tipo"`
	Resumo   string    `json:"resumo"`
	Autor    Pessoa    `json:"autor"`
	CriadoEm time.Time `json:"criadoEm"`
}

func contato(id pgtype.UUID, tipo, resumo string, em pgtype.Timestamptz, autorID pgtype.UUID, autor string) ContatoTestemunha {
	return ContatoTestemunha{ID: id.String(), Tipo: tipo, Resumo: resumo, Autor: Pessoa{autorID.String(), autor}, CriadoEm: em.Time}
}

// RegistrarContato acrescenta o contato; testemunha de outro escritório é ErrTestemunhaNaoEncontrada (FK composta).
func RegistrarContato(ctx context.Context, b Banco, id sessao.Identidade, testemunhaID pgtype.UUID, tipo, resumo string, chave pgtype.Text) (ContatoTestemunha, error) {
	c, err := db.New(b).CriarContatoTestemunha(ctx, db.CriarContatoTestemunhaParams{
		TenantID: id.TenantID, TestemunhaID: testemunhaID, Tipo: tipo, Resumo: resumo, ChaveIdempotencia: chave, CriadoPor: id.UsuarioID,
	})
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" {
		return ContatoTestemunha{}, ErrTestemunhaNaoEncontrada
	}
	if err != nil {
		return ContatoTestemunha{}, fmt.Errorf("registrar contato da testemunha: %w", err)
	}
	return contato(c.ID, c.Tipo, c.Resumo, c.CriadoEm, c.CriadoPor, c.AutorNome), nil
}

// ListarContatos devolve o histórico do mais novo para o mais antigo.
func ListarContatos(ctx context.Context, b Banco, tenantID, testemunhaID pgtype.UUID) ([]ContatoTestemunha, error) {
	q := db.New(b)
	existe, err := q.TestemunhaExiste(ctx, db.TestemunhaExisteParams{TenantID: tenantID, ID: testemunhaID})
	if err != nil {
		return nil, fmt.Errorf("conferir testemunha: %w", err)
	}
	if !existe {
		return nil, ErrTestemunhaNaoEncontrada
	}
	linhas, err := q.ListarContatosTestemunha(ctx, db.ListarContatosTestemunhaParams{TenantID: tenantID, TestemunhaID: testemunhaID})
	if err != nil {
		return nil, fmt.Errorf("listar contatos da testemunha: %w", err)
	}
	itens := make([]ContatoTestemunha, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, contato(l.ID, l.Tipo, l.Resumo, l.CriadoEm, l.CriadoPor, l.AutorNome))
	}
	return itens, nil
}

func registrarContatoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testemunhaID, ok := idDoCaminho(w, r, tituloTestemunhaNaoEncontrada)
		if !ok {
			return
		}
		chave, ok := chaveIdempotencia(w, r)
		if !ok {
			return
		}
		var c struct {
			Tipo   string `json:"tipo"`
			Resumo string `json:"resumo"`
		}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		resumo := strings.TrimSpace(c.Resumo)
		switch {
		case utf8.RuneCountInString(c.Resumo) > 2000:
			sessao.Problema(w, http.StatusUnprocessableEntity, "Resumo do contato acima de 2000 caracteres")
			return
		case !tiposContato[c.Tipo]:
			sessao.Problema(w, http.StatusUnprocessableEntity, "Tipo de contato inválido")
			return
		case resumo == "":
			sessao.Problema(w, http.StatusUnprocessableEntity, "Informe o resumo do contato")
			return
		}
		id, _ := sessao.Ler(r.Context())
		ct, err := RegistrarContato(r.Context(), b, id, testemunhaID, c.Tipo, resumo, chave)
		responderContato(w, r, http.StatusCreated, ct, err)
	}
}

func listarContatosHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testemunhaID, ok := idDoCaminho(w, r, tituloTestemunhaNaoEncontrada)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		itens, err := ListarContatos(r.Context(), b, tenant, testemunhaID)
		responderContato(w, r, http.StatusOK, map[string]any{"itens": itens}, err)
	}
}

func responderContato(w http.ResponseWriter, r *http.Request, st int, corpo any, err error) {
	switch {
	case errors.Is(err, ErrTestemunhaNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, tituloTestemunhaNaoEncontrada)
	case err != nil:
		falhar(w, r, "contatos da testemunha", err)
	default:
		responder(w, st, corpo)
	}
}
