package whatsapp

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/whatsapp/internal/db"
)

// Numero é um número de WhatsApp conectado, com o rótulo como a pessoa lê (spec 012, item 14).
type Numero struct {
	ID            string `json:"id"`
	NumeroExibido string `json:"numeroExibido"`
}

// Rotas devolve as rotas do envio; o x-limites de cada uma está no contrato.
func (e *Envio) Rotas(v sessao.Validador) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/whatsapp/numeros", Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), e.numerosHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/conexoes/whatsapp/numeros", Handler: limitarCorpoNumero(sessao.Proteger(v, sessao.Admin, limite.Novo(10, time.Minute), e.conectarNumeroHTTP))},
	}
}

// Numeros lista os números conectados do escritório, do mais antigo ao mais novo; nunca nil.
func (e *Envio) Numeros(ctx context.Context, tenantID pgtype.UUID) ([]Numero, error) {
	linhas, err := db.New(e.pool).ListarNumerosWhatsapp(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar números do whatsapp: %w", err)
	}
	numeros := make([]Numero, 0, len(linhas))
	for _, l := range linhas {
		numeros = append(numeros, Numero{ID: l.ID.String(), NumeroExibido: l.NumeroExibido})
	}
	return numeros, nil
}

// numerosHTTP é o GET /v1/whatsapp/numeros.
func (e *Envio) numerosHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	itens, err := e.Numeros(r.Context(), quem.TenantID)
	if err != nil {
		slog.ErrorContext(r.Context(), "números do whatsapp", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	escrever(w, http.StatusOK, "application/json", map[string]any{"itens": itens})
}
