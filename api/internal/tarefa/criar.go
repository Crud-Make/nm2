package tarefa

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Títulos do 422 (cenário 20) e do 400 da chave.
const (
	tituloDescricao  = "Descrição deve ter de 1 a 500 caracteres"
	tituloPrioridade = "Prioridade inválida"
	tituloPrazo      = "Prazo inválido"
	tituloChave      = "Idempotency-Key inválida"
)

// Nova é a tarefa criada por uma pessoa, já conferida; Chave vazia = sem repetição protegida.
type Nova struct {
	Descricao, Prioridade, Chave string
	ResponsavelID                pgtype.UUID
	Prazo                        pgtype.Timestamptz
	Vinculos
	Evento
	NovaClickNM
}

// Criar confere responsável e vínculos nos módulos donos e grava; a mesma chave devolve a já criada (cenários 1 e 6).
func Criar(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, n Nova) (Tarefa, error) {
	return criarComOrigem(ctx, b, d, quem, n, OrigemPessoa, "")
}

func criarComOrigem(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, n Nova, origem, motivo string) (Tarefa, error) {
	if err := d.conferirPessoas(ctx, quem.TenantID, []pgtype.UUID{n.ResponsavelID}, n.ResponsavelIDs, n.ObservadorIDs); err != nil {
		return Tarefa{}, err
	}
	if err := n.conferir(ctx, b, quem.TenantID); err != nil {
		return Tarefa{}, err
	}
	p := db.CriarTarefaParams{
		TenantID: quem.TenantID, Descricao: n.Descricao, ResponsavelID: n.ResponsavelID, Prioridade: n.Prioridade,
		Prazo: n.Prazo, ClienteID: n.ClienteID, ProcessoID: n.ProcessoID, AudienciaID: n.AudienciaID,
		MovimentacaoID: n.MovimentacaoID, TestemunhaID: n.TestemunhaID, Origem: origem, ChaveOrigem: textoOuNulo(n.Chave), CriadaPor: quem.UsuarioID,
	}
	p.Motivo = textoOuNulo(motivo)
	comEvento(&p, n.Evento)
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		id, err = criarNova(ctx, tx, d, quem, p, n.NovaClickNM)
		return err
	})
	if err != nil {
		return Tarefa{}, err
	}
	return Ver(ctx, b, quem.TenantID, id)
}

type corpoCriar struct {
	Descricao      string  `json:"descricao"`
	ResponsavelID  *string `json:"responsavelId"`
	Prioridade     *string `json:"prioridade"`
	Prazo          *string `json:"prazo"`
	ClienteID      *string `json:"clienteId"`
	ProcessoID     *string `json:"processoId"`
	AudienciaID    *string `json:"audienciaId"`
	MovimentacaoID *string `json:"movimentacaoId"`
	TestemunhaID   *string `json:"testemunhaId"`
	corpoEvento
	corpoCriarClickNM
}

// nova devolve a tarefa conferida ou o status e o título do erro (400 formato, 422 regra).
func (c corpoCriar) nova() (Nova, int, string) {
	n := Nova{Descricao: strings.TrimSpace(c.Descricao), Prioridade: "media"}
	if !uuidOpcional(c.ResponsavelID, &n.ResponsavelID) || !uuidOpcional(c.ClienteID, &n.ClienteID) ||
		!uuidOpcional(c.ProcessoID, &n.ProcessoID) || !uuidOpcional(c.AudienciaID, &n.AudienciaID) ||
		!uuidOpcional(c.MovimentacaoID, &n.MovimentacaoID) || !uuidOpcional(c.TestemunhaID, &n.TestemunhaID) {
		return n, http.StatusBadRequest, "Dados da tarefa inválidos"
	}
	if titulo := descricaoInvalida(n.Descricao); titulo != "" {
		return n, http.StatusUnprocessableEntity, titulo
	}
	if c.Prioridade != nil {
		if !prioridades[*c.Prioridade] {
			return n, http.StatusUnprocessableEntity, tituloPrioridade
		}
		n.Prioridade = *c.Prioridade
	}
	if c.Prazo != nil && !prazoDe(*c.Prazo, &n.Prazo) {
		return n, http.StatusUnprocessableEntity, tituloPrazo
	}
	var st int
	var titulo string
	if n.Evento, st, titulo = c.evento(); titulo != "" {
		return n, st, titulo
	}
	n, st, titulo = n.comClickNM(c.corpoCriarClickNM, c.ResponsavelID != nil)
	n.prioridadeEscolhida = c.Prioridade != nil
	return n, st, titulo
}

// comClickNM junta os campos da 055-B: responsavelIds e responsavelId juntos é 400; o primeiro vira o responsável.
func (n Nova) comClickNM(c corpoCriarClickNM, temResponsavel bool) (Nova, int, string) {
	var st int
	var titulo string
	if n.NovaClickNM, st, titulo = c.clicknm(); titulo != "" {
		return n, st, titulo
	}
	if n.ResponsavelIDs != nil {
		if temResponsavel {
			return n, http.StatusBadRequest, "Mande responsavelIds ou responsavelId, não os dois"
		}
		n.ResponsavelID = primeiroDe(n.ResponsavelIDs)
	}
	if titulo := conferirDatasETipo(n.Inicio, n.Prazo, n.Tipo, n.TipoID); titulo != "" {
		return n, http.StatusUnprocessableEntity, titulo
	}
	return n, 0, ""
}

func descricaoInvalida(s string) string {
	if n := utf8.RuneCountInString(s); n < 1 || n > 500 || temNUL(s) {
		return tituloDescricao
	}
	return ""
}

// temNUL acusa o byte 0, que o Postgres recusa em text: vira 422 na borda, não 500.
func temNUL(s string) bool { return strings.IndexByte(s, 0) >= 0 }

func prazoDe(s string, destino *pgtype.Timestamptz) bool {
	t, err := time.Parse(time.RFC3339, s)
	*destino = pgtype.Timestamptz{Time: t, Valid: err == nil}
	return err == nil
}

func uuidOpcional(s *string, destino *pgtype.UUID) bool {
	return s == nil || destino.Scan(*s) == nil
}

func criarHTTP(b Transacional, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var chave pgtype.UUID
		if h := r.Header.Get("Idempotency-Key"); h != "" && chave.Scan(h) != nil {
			sessao.Problema(w, http.StatusBadRequest, tituloChave)
			return
		}
		var c corpoCriar
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		n, st, titulo := c.nova()
		if titulo != "" {
			sessao.Problema(w, st, titulo)
			return
		}
		n.Chave = idOuVazio(chave)
		quem, _ := sessao.Ler(r.Context())
		t, err := Criar(r.Context(), b, d, quem, n)
		if err != nil {
			falhar(w, r, "criar tarefa", err)
			return
		}
		responder(w, http.StatusCreated, t)
	}
}
