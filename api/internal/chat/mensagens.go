package chat

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// porPagina é o lista-max do contrato: as 50 mais recentes e "carregar anteriores" pelo cursor (item 5).
const porPagina = 50

// Mensagem é o schema MensagemChat do contrato.
type Mensagem struct {
	ID          string    `json:"id"`
	ConversaID  string    `json:"conversaId"`
	AutorID     string    `json:"autorId,omitempty"`
	AutorNome   string    `json:"autorNome,omitempty"`
	Texto       string    `json:"texto"`
	Tipo        string    `json:"tipo"`
	RespostaA   *Citada   `json:"respostaA,omitempty"`
	Mencionados []string  `json:"mencionados"`
	CriadaEm    time.Time `json:"criadaEm"`
}

// Citada é a mensagem respondida, com o texto e o autor (item 13).
type Citada struct {
	ID      string `json:"id"`
	Texto   string `json:"texto"`
	AutorID string `json:"autorId,omitempty"`
}

// PaginaMensagens vem em ordem de envio; Anteriores é o cursor da página mais antiga, ausente no começo da conversa.
type PaginaMensagens struct {
	Itens      []Mensagem `json:"itens"`
	Anteriores string     `json:"anteriores,omitempty"`
}

// LerMensagens devolve a página antes do cursor (vazio = as mais recentes); quem chama já conferiu a participação.
func LerMensagens(ctx context.Context, b Banco, nomes Nomes, tenant, conversa, antes pgtype.UUID) (PaginaMensagens, error) {
	linhas, err := db.New(b).ListarMensagens(ctx, db.ListarMensagensParams{TenantID: tenant, ConversaID: conversa, Antes: antes, Limite: porPagina + 1})
	if err != nil {
		return PaginaMensagens{}, fmt.Errorf("ler mensagens do chat: %w", err)
	}
	var p PaginaMensagens
	if len(linhas) > porPagina {
		linhas = linhas[:porPagina]
		p.Anteriores = linhas[porPagina-1].ID.String()
	}
	autores := make([]pgtype.UUID, 0, len(linhas))
	for _, l := range linhas {
		if l.AutorID.Valid {
			autores = append(autores, l.AutorID)
		}
	}
	achados, err := nomes(ctx, tenant, autores)
	if err != nil {
		return PaginaMensagens{}, fmt.Errorf("nomes dos autores: %w", err)
	}
	p.Itens = make([]Mensagem, 0, len(linhas))
	for _, l := range slices.Backward(linhas) {
		p.Itens = append(p.Itens, mensagemDe(conversa, l, achados[l.AutorID]))
	}
	return p, nil
}

func mensagemDe(conversa pgtype.UUID, l db.ListarMensagensRow, autor string) Mensagem {
	m := Mensagem{ID: l.ID.String(), ConversaID: conversa.String(), AutorID: idOuVazio(l.AutorID), AutorNome: autor,
		Texto: l.Texto, Tipo: l.Tipo, Mencionados: make([]string, 0, len(l.Mencionados)), CriadaEm: l.CriadaEm.Time}
	for _, id := range l.Mencionados {
		m.Mencionados = append(m.Mencionados, id.String())
	}
	if l.RespostaAID.Valid {
		m.RespostaA = &Citada{ID: l.RespostaAID.String(), Texto: l.RespostaTexto.String, AutorID: idOuVazio(l.RespostaAutorID)}
	}
	return m
}

func mensagensHTTP(b Banco, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, quem, ok := conversaDoCaminho(w, r, b)
		if !ok {
			return
		}
		var antes pgtype.UUID
		if s := r.URL.Query().Get("antes"); s != "" && antes.Scan(s) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Cursor inválido")
			return
		}
		p, err := LerMensagens(r.Context(), b, nomes, quem.TenantID, id, antes)
		if err != nil {
			falhar(w, r, "ler mensagens", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
