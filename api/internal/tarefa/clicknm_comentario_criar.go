package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Limites do comentário no contrato.
const (
	corpoMaxComentario  = 65536
	textoComentarioMax  = 10000
	mencionadosMax      = 50
	anexosPorComentario = 10
)

// NovoComentario é o corpo do POST; Chave inválida (zero) = sem repetição protegida.
type NovoComentario struct {
	Texto       string
	PaiID       pgtype.UUID
	Mencionados []pgtype.UUID
	AtribuidoA  pgtype.UUID
	AnexoIDs    []pgtype.UUID
	Chave       pgtype.UUID
}

// CriarComentario grava o comentário (a resposta à resposta vira resposta ao pai), liga os anexos soltos, publica
// tarefa.comentada.v1 e avisa na Central quem foi mencionado ou atribuído, tudo na mesma transação.
func CriarComentario(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, tarefa pgtype.UUID, n NovoComentario) (ComentarioTarefa, error) {
	acesso, err := tarefaVisivel(ctx, b, quem, tarefa)
	if err != nil {
		return ComentarioTarefa{}, err
	}
	if id, ok, err := comentarioDaChave(ctx, b, quem.TenantID, tarefa, n.Chave); err != nil || ok {
		if err != nil {
			return ComentarioTarefa{}, err
		}
		return verComentario(ctx, b, d, quem, id)
	}
	nomes, err := conferirEquipe(ctx, d, quem.TenantID, n.Mencionados, n.AtribuidoA)
	if err != nil {
		return ComentarioTarefa{}, err
	}
	var id pgtype.UUID
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		id, err = gravarComentario(ctx, tx, quem, tarefa, n)
		if err != nil {
			return err
		}
		aviso := avisoDoComentario{tarefa: tarefa, comentario: id, nomes: nomes}
		return publicarComentario(ctx, tx, quem, acesso, aviso, n.Mencionados, n.AtribuidoA)
	})
	if errors.Is(err, errChaveRepetidaComentario) {
		id, _, err = comentarioDaChave(ctx, b, quem.TenantID, tarefa, n.Chave)
	}
	if err != nil {
		return ComentarioTarefa{}, err
	}
	return verComentario(ctx, b, d, quem, id)
}

// errChaveRepetidaComentario desfaz a transação quando outro POST com a mesma chave chegou antes.
var errChaveRepetidaComentario = errors.New("idempotency-key repetida")

func gravarComentario(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tarefa pgtype.UUID, n NovoComentario) (pgtype.UUID, error) {
	q := db.New(tx)
	c, err := q.CriarComentario(ctx, db.CriarComentarioParams{TenantID: quem.TenantID, TarefaID: tarefa, PaiID: n.PaiID,
		AutorID: quem.UsuarioID, Texto: n.Texto, Mencionados: semNulo(n.Mencionados), AtribuidoA: n.AtribuidoA,
		ChaveIdempotencia: n.Chave})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, errChaveRepetidaComentario
	}
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" {
		return pgtype.UUID{}, recusaDoCampo("Comentário pai não é desta tarefa", "paiId")
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("criar comentário: %w", err)
	}
	if len(n.AnexoIDs) == 0 {
		return c.ID, nil
	}
	ligados, err := q.LigarAnexosAoComentario(ctx, db.LigarAnexosAoComentarioParams{ComentarioID: c.ID, TenantID: quem.TenantID,
		TarefaID: tarefa, AnexoIds: n.AnexoIDs})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("ligar anexos: %w", err)
	}
	if ligados != int64(len(n.AnexoIDs)) {
		return pgtype.UUID{}, recusaDoCampo("Anexo não é desta tarefa ou já está em outro comentário", "anexoIds")
	}
	return c.ID, nil
}

// publicarComentario publica tarefa.comentada.v1, abre os avisos e manda o clicknm.mudou.v1 da lista.
func publicarComentario(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, acesso db.AcessoDaTarefaRow, a avisoDoComentario, mencionados []pgtype.UUID, atribuido pgtype.UUID) error {
	dados := eventos.Dados{"tarefaId": a.tarefa.String(), "comentarioId": a.comentario.String()}
	ev := eventos.Evento{Nome: EventoComentada, Chave: a.comentario.String(), Dados: dados}
	if err := eventos.Publicar(ctx, tx, quem.TenantID, ev); err != nil {
		return fmt.Errorf("publicar tarefa comentada: %w", err)
	}
	if err := avisarComentario(ctx, tx, quem.TenantID, a, mencionados, atribuido); err != nil {
		return err
	}
	return avisarListaDaTarefa(ctx, tx, quem.TenantID, acesso)
}

// avisarListaDaTarefa manda o clicknm.mudou.v1 da lista da tarefa; a tarefa da 045 sem lista não tem tela do ClickNM.
func avisarListaDaTarefa(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, acesso db.AcessoDaTarefaRow) error {
	if !acesso.ListaID.Valid {
		return nil
	}
	return avisarClickNM(ctx, db.New(tx), tenant, acesso.EspacoID, acesso.ListaID)
}

func comentarioDaChave(ctx context.Context, b Banco, tenant, tarefa, chave pgtype.UUID) (pgtype.UUID, bool, error) {
	if !chave.Valid {
		return pgtype.UUID{}, false, nil
	}
	id, err := db.New(b).ComentarioPorChave(ctx, db.ComentarioPorChaveParams{TenantID: tenant, TarefaID: tarefa, ChaveIdempotencia: chave})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, false, nil
	}
	if err != nil {
		return pgtype.UUID{}, false, fmt.Errorf("comentário pela chave: %w", err)
	}
	return id, true, nil
}

// conferirEquipe confere que mencionados e atribuído são da equipe (422) e devolve os nomes, para o aviso.
func conferirEquipe(ctx context.Context, d Donos, tenant pgtype.UUID, mencionados []pgtype.UUID, atribuido pgtype.UUID) (map[pgtype.UUID]string, error) {
	nomes, err := d.Nomes(ctx, tenant, validos(append(append([]pgtype.UUID{}, mencionados...), atribuido)))
	if err != nil {
		return nil, fmt.Errorf("conferir equipe: %w", err)
	}
	for _, m := range mencionados {
		if _, ok := nomes[m]; !ok {
			return nil, recusaDoCampo("Mencionado não é da equipe", "mencionados")
		}
	}
	if _, ok := nomes[atribuido]; atribuido.Valid && !ok {
		return nil, recusaDoCampo("Atribuído não é da equipe", "atribuidoA")
	}
	return nomes, nil
}

func semNulo(ids []pgtype.UUID) []pgtype.UUID {
	if ids == nil {
		return []pgtype.UUID{}
	}
	return ids
}

// recusaDoCampo é o 422 com o campo do corpo no detail.
func recusaDoCampo(titulo, campo string) error {
	return &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: titulo, Detalhe: campo}
}

func textoComentarioValido(s string) bool {
	n := utf8.RuneCountInString(s)
	return strings.TrimSpace(s) != "" && n >= 1 && n <= textoComentarioMax && !temNUL(s)
}

type corpoComentario struct {
	Texto       *string  `json:"texto"`
	PaiID       *string  `json:"paiId"`
	Mencionados []string `json:"mencionados"`
	AtribuidoA  *string  `json:"atribuidoA"`
	AnexoIDs    []string `json:"anexoIds"`
}

// novo confere o formato do corpo (400) e o texto (422).
func (c corpoComentario) novo() (NovoComentario, int) {
	var n NovoComentario
	var ok1, ok2 bool
	n.Mencionados, ok1 = uuidsUnicos(c.Mencionados, mencionadosMax)
	n.AnexoIDs, ok2 = uuidsUnicos(c.AnexoIDs, anexosPorComentario)
	if c.Texto == nil || !ok1 || !ok2 || !uuidOpcional(c.PaiID, &n.PaiID) || !uuidOpcional(c.AtribuidoA, &n.AtribuidoA) {
		return n, http.StatusBadRequest
	}
	if n.Texto = *c.Texto; !textoComentarioValido(n.Texto) {
		return n, http.StatusUnprocessableEntity
	}
	return n, 0
}

// uuidsUnicos lê a lista de ids (uniqueItems e maxItems do contrato); ausente é lista vazia.
func uuidsUnicos(ss []string, maximo int) ([]pgtype.UUID, bool) {
	if len(ss) > maximo {
		return nil, false
	}
	ids := make([]pgtype.UUID, 0, len(ss))
	vistos := map[pgtype.UUID]bool{}
	for _, s := range ss {
		var id pgtype.UUID
		if id.Scan(s) != nil || vistos[id] {
			return nil, false
		}
		vistos[id] = true
		ids = append(ids, id)
	}
	return ids, true
}

func criarComentarioHTTP(b Transacional, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaVisivelDoCaminho(w, r, b)
		if !ok {
			return
		}
		chave, ok := chaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		var c corpoComentario
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		n, status := c.novo()
		if status != 0 {
			sessao.Problema(w, status, "Comentário deve ter de 1 a 10000 caracteres")
			return
		}
		n.Chave = chave
		quem, _ := sessao.Ler(r.Context())
		com, err := CriarComentario(r.Context(), b, d, quem, id, n)
		if err != nil {
			falharConversa(w, r, "criar comentário", err)
			return
		}
		responder(w, http.StatusCreated, com)
	}
}
