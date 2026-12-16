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
	DoAgente    bool      `json:"doAgente"`
	PropostaID  string    `json:"propostaId,omitempty"`
	CacoAcaoID  string    `json:"cacoAcaoId,omitempty"`
	Texto       string    `json:"texto"`
	Tipo        string    `json:"tipo"`
	RespostaA   *Citada   `json:"respostaA,omitempty"`
	Mencionados []string  `json:"mencionados"`
	Reacoes     []Reacao  `json:"reacoes"`
	Anexos      []Anexo   `json:"anexos"`
	CriadaEm    time.Time `json:"criadaEm"`
}

// Reacao é o schema ReacaoChat: o emoji e quem reagiu, na ordem em que reagiu (item 14).
type Reacao struct {
	Emoji      string   `json:"emoji"`
	UsuarioIDs []string `json:"usuarioIds"`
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
	reacoes, err := reacoesDe(ctx, b, tenant, linhas)
	if err != nil {
		return PaginaMensagens{}, err
	}
	anexos, err := anexosDe(ctx, b, tenant, idsDe(linhas))
	if err != nil {
		return PaginaMensagens{}, err
	}
	p.Itens = make([]Mensagem, 0, len(linhas))
	for _, l := range slices.Backward(linhas) {
		m := mensagemDe(conversa, l, achados[l.AutorID])
		m.Reacoes = append(m.Reacoes, reacoes[l.ID]...)
		m.Anexos = append(m.Anexos, anexos[l.ID]...)
		p.Itens = append(p.Itens, m)
	}
	return p, nil
}

// reacoesDe lê numa consulta só as reações da página, por mensagem.
func reacoesDe(ctx context.Context, b Banco, tenant pgtype.UUID, linhas []db.ListarMensagensRow) (map[pgtype.UUID][]Reacao, error) {
	rs, err := db.New(b).ReacoesDasMensagens(ctx, db.ReacoesDasMensagensParams{TenantID: tenant, Mensagens: idsDe(linhas)})
	if err != nil {
		return nil, fmt.Errorf("reações das mensagens: %w", err)
	}
	por := make(map[pgtype.UUID][]Reacao, len(rs))
	for _, r := range rs {
		quem := make([]string, 0, len(r.Usuarios))
		for _, u := range r.Usuarios {
			quem = append(quem, u.String())
		}
		por[r.MensagemID] = append(por[r.MensagemID], Reacao{Emoji: r.Emoji, UsuarioIDs: quem})
	}
	return por, nil
}

func idsDe(linhas []db.ListarMensagensRow) []pgtype.UUID {
	ids := make([]pgtype.UUID, 0, len(linhas))
	for _, l := range linhas {
		ids = append(ids, l.ID)
	}
	return ids
}

func mensagemDe(conversa pgtype.UUID, l db.ListarMensagensRow, autor string) Mensagem {
	m := Mensagem{ID: l.ID.String(), ConversaID: conversa.String(), AutorID: idOuVazio(l.AutorID), AutorNome: autor,
		DoAgente: l.DoAgente, PropostaID: idOuVazio(l.PropostaID), CacoAcaoID: idOuVazio(l.CacoAcaoID), Texto: l.Texto, Tipo: l.Tipo,
		Mencionados: make([]string, 0, len(l.Mencionados)), Reacoes: []Reacao{}, Anexos: []Anexo{}, CriadaEm: l.CriadaEm.Time}
	if l.DoAgente {
		m.AutorNome = nomeAgente
	}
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
