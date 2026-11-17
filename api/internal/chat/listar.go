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

// Conversa é o schema ConversaChat do contrato, do ponto de vista de quem pediu.
type Conversa struct {
	ID             string          `json:"id"`
	Tipo           string          `json:"tipo"`
	Nome           string          `json:"nome"`
	Descricao      string          `json:"descricao,omitempty"`
	Publico        bool            `json:"publico"`
	Prioridade     string          `json:"prioridade"`
	ClienteID      string          `json:"clienteId,omitempty"`
	ProcessoID     string          `json:"processoId,omitempty"`
	OutroUsuarioID string          `json:"outroUsuarioId,omitempty"`
	EncerraEm      *time.Time      `json:"encerraEm,omitempty"`
	Arquivada      bool            `json:"arquivada"`
	Silenciado     bool            `json:"silenciado"`
	Admin          bool            `json:"admin"`
	NaoLidas       int64           `json:"naoLidas"`
	TemCapa        bool            `json:"temCapa"`
	UltimaMensagem *UltimaMensagem `json:"ultimaMensagem,omitempty"`
	CriadaEm       time.Time       `json:"criadaEm"`
	AtualizadaEm   time.Time       `json:"atualizadaEm"`
}

// UltimaMensagem é a prévia da lista; só quem participa a recebe.
type UltimaMensagem struct {
	ID       string    `json:"id"`
	Texto    string    `json:"texto"`
	Tipo     string    `json:"tipo"`
	AutorID  string    `json:"autorId,omitempty"`
	CriadaEm time.Time `json:"criadaEm"`
}

// filtros da lista (ChatPage.tsx:36-45); o tipo da conversa que cada um mantém, vazio = todos.
var filtros = map[string]string{"todas": "", "nao_lidas": "", "grupos": "grupo", "diretas": "direta", "canais": "canal"}

// Listar devolve as conversas de quem pediu, mais recentes primeiro, com o nome exibido (itens 1 a 3).
func Listar(ctx context.Context, b Banco, nomes Nomes, quem sessao.Identidade, filtro, busca string) ([]Conversa, error) {
	linhas, err := db.New(b).ConversasDoUsuario(ctx, db.ConversasDoUsuarioParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("listar conversas do chat: %w", err)
	}
	todas, err := montar(ctx, nomes, quem.TenantID, linhas)
	if err != nil {
		return nil, err
	}
	return filtrar(todas, filtro, busca), nil
}

// Ver devolve uma conversa de quem participa, arquivada ou não; quem não participa recebe ErrNaoEncontrada.
func Ver(ctx context.Context, b Banco, nomes Nomes, quem sessao.Identidade, id pgtype.UUID) (Conversa, error) {
	linhas, err := db.New(b).ConversasDoUsuario(ctx, db.ConversasDoUsuarioParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID, ConversaID: id})
	if err != nil {
		return Conversa{}, fmt.Errorf("ver conversa do chat: %w", err)
	}
	if len(linhas) == 0 {
		return Conversa{}, ErrNaoEncontrada
	}
	c, err := montar(ctx, nomes, quem.TenantID, linhas)
	if err != nil {
		return Conversa{}, err
	}
	return c[0], nil
}

// montar resolve numa chamada só o nome do outro participante de cada direta (item 2).
func montar(ctx context.Context, nomes Nomes, tenant pgtype.UUID, linhas []db.ConversasDoUsuarioRow) ([]Conversa, error) {
	var outros []pgtype.UUID
	for _, l := range linhas {
		if l.OutroUsuarioID.Valid {
			outros = append(outros, l.OutroUsuarioID)
		}
	}
	achados, err := nomes(ctx, tenant, outros)
	if err != nil {
		return nil, fmt.Errorf("nomes das diretas: %w", err)
	}
	out := make([]Conversa, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, conversaDe(l, achados[l.OutroUsuarioID]))
	}
	return out, nil
}

func conversaDe(l db.ConversasDoUsuarioRow, nomeDoOutro string) Conversa {
	c := Conversa{
		ID: l.ID.String(), Tipo: l.Tipo, Nome: nomeExibido(l.Tipo, l.Nome.String, nomeDoOutro), Descricao: l.Descricao.String,
		Publico: l.Publico, Prioridade: l.Prioridade, ClienteID: idOuVazio(l.ClienteID), ProcessoID: idOuVazio(l.ProcessoID),
		OutroUsuarioID: idOuVazio(l.OutroUsuarioID), EncerraEm: instante(l.EncerraEm), Arquivada: l.Arquivada,
		Silenciado: l.Silenciado, Admin: l.Admin, NaoLidas: l.NaoLidas, TemCapa: l.TemCapa,
		CriadaEm: l.CriadaEm.Time, AtualizadaEm: l.AtualizadaEm.Time,
	}
	if l.UltimaID.Valid {
		c.UltimaMensagem = &UltimaMensagem{ID: l.UltimaID.String(), Texto: l.UltimaTexto, Tipo: l.UltimaTipo,
			AutorID: idOuVazio(l.UltimaAutorID), CriadaEm: l.UltimaCriadaEm.Time}
	}
	return c
}

// nomeExibido segue useChat.ts:121-127: direta mostra o outro; grupo e canal sem nome mostram o tipo; a do agente, o nome dele.
func nomeExibido(tipo, nome, nomeDoOutro string) string {
	switch {
	case tipo == tipoAgente:
		return nomeAgente
	case tipo == "direta" && nomeDoOutro != "":
		return nomeDoOutro
	case tipo == "direta":
		return "Colaborador"
	case nome != "":
		return nome
	case tipo == "canal":
		return "Canal"
	}
	return "Grupo"
}

// filtrar aplica o filtro e a busca por nome exibido, sem diferenciar maiúsculas.
func filtrar(todas []Conversa, filtro, busca string) []Conversa {
	busca = strings.ToLower(strings.TrimSpace(busca))
	out := make([]Conversa, 0, len(todas))
	for _, c := range todas {
		if tipo := filtros[filtro]; tipo != "" && c.Tipo != tipo {
			continue
		}
		if filtro == "nao_lidas" && c.NaoLidas == 0 {
			continue
		}
		if busca != "" && !strings.Contains(strings.ToLower(c.Nome), busca) {
			continue
		}
		out = append(out, c)
	}
	return out
}

func listarHTTP(b Banco, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		filtro := q.Get("filtro")
		if filtro == "" {
			filtro = "todas"
		}
		if _, ok := filtros[filtro]; !ok || len(q.Get("busca")) > 120 {
			sessao.Problema(w, http.StatusBadRequest, "Filtro do chat inválido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		lista, err := Listar(r.Context(), b, nomes, quem, filtro, q.Get("busca"))
		if err != nil {
			falhar(w, r, "listar conversas", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": lista})
	}
}
