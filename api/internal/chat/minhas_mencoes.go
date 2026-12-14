package chat

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// maxTrecho é o começo do texto que vai no item (maxLength do contrato).
const maxTrecho = 140

// Marcacoes é a resposta de GET /v1/chat/mencoes: o total para o sino e as 30 mais novas.
type Marcacoes struct {
	Total int64      `json:"total"`
	Itens []Marcacao `json:"itens"`
}

// Marcacao é uma mensagem que marcou quem pediu e que ele ainda não leu.
type Marcacao struct {
	MensagemID string    `json:"mensagemId"`
	ConversaID string    `json:"conversaId"`
	Conversa   string    `json:"conversa"`
	ClienteID  string    `json:"clienteId,omitempty"`
	Autor      Pessoa    `json:"autor"`
	Trecho     string    `json:"trecho"`
	CriadaEm   time.Time `json:"criadaEm"`
}

// Pessoa é o schema Responsavel do contrato.
type Pessoa struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// MinhasMencoes lista as marcações não lidas de quem pediu (spec 074, cenário 10); ler a conversa zera as dela.
func MinhasMencoes(ctx context.Context, b Banco, nomes Nomes, quem sessao.Identidade) (Marcacoes, error) {
	linhas, err := db.New(b).MinhasMencoes(ctx, db.MinhasMencoesParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID})
	if err != nil {
		return Marcacoes{}, fmt.Errorf("listar marcações do chat: %w", err)
	}
	autores := make([]pgtype.UUID, 0, len(linhas))
	for _, l := range linhas {
		autores = append(autores, l.AutorID)
	}
	achados, err := nomes(ctx, quem.TenantID, autores)
	if err != nil {
		return Marcacoes{}, fmt.Errorf("nomes de quem marcou: %w", err)
	}
	out := Marcacoes{Itens: make([]Marcacao, 0, len(linhas))}
	for _, l := range linhas {
		out.Total = l.Total
		autor := achados[l.AutorID]
		out.Itens = append(out.Itens, Marcacao{MensagemID: l.ID.String(), ConversaID: l.ConversaID.String(),
			Conversa: nomeExibido(l.Tipo, l.Nome.String, autor), ClienteID: idOuVazio(l.ClienteID),
			Autor: Pessoa{ID: l.AutorID.String(), Nome: autor}, Trecho: trecho(l.Texto), CriadaEm: l.CriadaEm.Time})
	}
	return out, nil
}

// trecho corta o texto em maxTrecho runas; o que passa termina em reticências dentro do limite.
func trecho(texto string) string {
	r := []rune(strings.TrimSpace(texto))
	if len(r) <= maxTrecho {
		return string(r)
	}
	return strings.TrimSpace(string(r[:maxTrecho-1])) + "…"
}

func mencoesHTTP(b Banco, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		m, err := MinhasMencoes(r.Context(), b, nomes, quem)
		if err != nil {
			falhar(w, r, "marcações", err)
			return
		}
		responder(w, http.StatusOK, m)
	}
}
