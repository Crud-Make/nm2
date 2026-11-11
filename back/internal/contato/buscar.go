package contato

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/contato/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Limites da busca pelo nome, iguais aos do contrato.
const (
	buscaMinima = 2
	buscaMaxima = 80
)

// Achado é um contato devolvido pela busca.
type Achado struct {
	ID    pgtype.UUID
	Nome  string
	Canal string
}

// escaparLike tira o sentido de %, _ e \ no ILIKE: a pessoa procura o texto, não um padrão.
var escaparLike = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Buscar traz até 10 contatos do tenant cujo nome contém o texto, sem diferenciar maiúscula.
func Buscar(ctx context.Context, b Banco, tenantID pgtype.UUID, texto string) ([]Achado, error) {
	linhas, err := db.New(b).BuscarPorNome(ctx, db.BuscarPorNomeParams{TenantID: tenantID, Busca: escaparLike.Replace(texto)})
	if err != nil {
		return nil, fmt.Errorf("buscar contatos: %w", err)
	}
	achados := make([]Achado, len(linhas))
	for i, l := range linhas {
		achados[i] = Achado{ID: l.ID, Nome: l.Nome, Canal: l.Canal}
	}
	return achados, nil
}

type achadoJSON struct {
	ID    string `json:"id"`
	Nome  string `json:"nome"`
	Canal string `json:"canal"`
}

// Rotas entrega o GET /v1/contatos, o GET de opções e o POST de desbloquear, protegidos por sessão, papel e limite por sessão.
func Rotas(v sessao.Validador, pool *pgxpool.Pool) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(240, time.Minute), func(w http.ResponseWriter, r *http.Request) {
		buscarHTTP(w, r, pool)
	})
	return []rota.Rota{{Metodo: http.MethodGet, Caminho: "/v1/contatos", Handler: h}, rotaOpcoes(v, pool), rotaDesbloquear(v, pool)}
}

func buscarHTTP(w http.ResponseWriter, r *http.Request, pool Banco) {
	texto := strings.TrimSpace(r.URL.Query().Get("busca"))
	if n := utf8.RuneCountInString(texto); n < buscaMinima || n > buscaMaxima {
		sessao.Problema(w, http.StatusBadRequest, "busca invalida")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	achados, err := Buscar(r.Context(), pool, tenant, texto)
	if err != nil {
		slog.ErrorContext(r.Context(), "contatos: buscar", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	itens := make([]achadoJSON, len(achados))
	for i, a := range achados {
		itens[i] = achadoJSON{ID: a.ID.String(), Nome: a.Nome, Canal: a.Canal}
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{"itens": itens}); err != nil {
		slog.Warn("contatos: escrever resposta", "erro", err) // cliente que já foi embora
	}
}
