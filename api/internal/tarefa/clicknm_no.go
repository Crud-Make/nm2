package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Helpers compartilhados do ClickNM (hierarquia e status): carregar o nó com a regra do espaço privado, o aviso de
// tempo real e o mapa de erro para HTTP.

// ErrNoNaoEncontrado vira 404: o nó não existe, é de outro tenant ou é de espaço privado de que a pessoa não é membro.
var ErrNoNaoEncontrado = errors.New("item do ClickNM não encontrado")

const tituloNoNaoEncontrado = "Item não encontrado"

// ErrRegraClickNM é a recusa de regra com o status (422 ou 409), o título, o detail (opcional), os itens que faltam
// (status sem destino no ajuste, campos obrigatórios na criação) e o campo personalizado recusado (055-C).
type ErrRegraClickNM struct {
	Status  int
	Titulo  string
	Detalhe string
	Faltam  []string
	CampoID string
}

func (e *ErrRegraClickNM) Error() string { return e.Titulo }

func regra422(titulo string) error {
	return &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: titulo}
}

// identidadeDoAgente é como o agente lê o ClickNM: sem usuário e vendo todo espaço do tenant.
func identidadeDoAgente(tenant pgtype.UUID) sessao.Identidade {
	return sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}
}

// podeVerPrivado: admin e gestor veem todos os espaços; os outros só os públicos e os de que são membros.
func podeVerPrivado(p sessao.Papel) bool { return p == sessao.Gestor || p == sessao.Admin }

func visivel(quem sessao.Identidade, privado, membro bool) bool {
	return !privado || membro || podeVerPrivado(quem.Papel)
}

// espacoVisivel carrega o espaço ou ErrNoNaoEncontrado (privado sem acesso também, para não revelar que existe).
func espacoVisivel(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.BuscarEspacoRow, error) {
	e, err := q.BuscarEspaco(ctx, db.BuscarEspacoParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !visivel(quem, e.Privado, e.Membro)) {
		return e, ErrNoNaoEncontrado
	}
	if err != nil {
		return e, fmt.Errorf("buscar espaço: %w", err)
	}
	return e, nil
}

// pastaVisivel carrega a pasta com a regra do espaço dono.
func pastaVisivel(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.BuscarPastaRow, error) {
	p, err := q.BuscarPasta(ctx, db.BuscarPastaParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !visivel(quem, p.EspacoPrivado, p.Membro)) {
		return p, ErrNoNaoEncontrado
	}
	if err != nil {
		return p, fmt.Errorf("buscar pasta: %w", err)
	}
	return p, nil
}

// listaVisivel carrega a lista com a regra do espaço dono.
func listaVisivel(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.BuscarListaRow, error) {
	l, err := q.BuscarLista(ctx, db.BuscarListaParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !visivel(quem, l.EspacoPrivado, l.Membro)) {
		return l, ErrNoNaoEncontrado
	}
	if err != nil {
		return l, fmt.Errorf("buscar lista: %w", err)
	}
	return l, nil
}

// travarArvore serializa as escritas do ClickNM no tenant até o fim da transação (status, lugar, troca de pasta e
// primeira execução): quem trava a árvore faz isso antes de travar qualquer linha, para não cruzar travas.
func travarArvore(ctx context.Context, q *db.Queries, tenant pgtype.UUID) error {
	if err := q.TravarArvore(ctx, tenant); err != nil {
		return fmt.Errorf("travar árvore: %w", err)
	}
	return nil
}

// avisarClickNM manda o clicknm.mudou.v1 na transação de quem escreveu: sai no commit, junto com a mudança.
func avisarClickNM(ctx context.Context, q *db.Queries, tenant, espacoID, listaID pgtype.UUID) error {
	err := q.AvisarClickNM(ctx, db.AvisarClickNMParams{TenantID: tenant, EspacoID: espacoID, ListaID: listaID})
	if err != nil {
		return fmt.Errorf("avisar clicknm: %w", err)
	}
	return nil
}

// noDoCaminho lê o {id}; inválido é 404, como o inexistente.
func noDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloNoNaoEncontrado)
		return id, false
	}
	return id, true
}

// falharClickNM responde ao erro do caso de uso: regra com o status dela, 404 do nó, 400 do pedido, 422 de
// referência de outro tenant (FK composta), 409 da corrida e cai no falhar do módulo no resto.
func falharClickNM(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if e, ok := errors.AsType[*ErrRegraClickNM](err); ok {
		ProblemaRegra(w, e)
		return
	}
	if errors.Is(err, ErrNoNaoEncontrado) {
		sessao.Problema(w, http.StatusNotFound, tituloNoNaoEncontrado)
		return
	}
	if errors.Is(err, ErrPedidoInvalido) {
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
		return
	}
	pe, _ := errors.AsType[*pgconn.PgError](err)
	switch {
	case pe != nil && pe.Code == "23503":
		sessao.Problema(w, http.StatusUnprocessableEntity, "Referência inválida")
	case pe != nil && (pe.Code == "40001" || pe.Code == "40P01"):
		sessao.Problema(w, http.StatusConflict, "A tarefa mudou ao mesmo tempo; tente de novo")
	default:
		falhar(w, r, "clicknm: "+onde, err)
	}
}

// ProblemaRegra responde a recusa de regra do ClickNM com o status, o título e os detalhes dela (problem+json).
func ProblemaRegra(w http.ResponseWriter, e *ErrRegraClickNM) {
	corpo := map[string]any{"type": "about:blank", "title": e.Titulo, "status": e.Status}
	if e.Detalhe != "" {
		corpo["detail"] = e.Detalhe
	}
	if len(e.Faltam) > 0 {
		corpo["faltam"] = e.Faltam
	}
	if e.CampoID != "" {
		corpo["campoId"] = e.CampoID
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(e.Status)
	_ = json.NewEncoder(w).Encode(corpo) // cliente que já foi embora
}

// espacoUnico relê um espaço já montado (resposta do POST e do PATCH).
func espacoUnico(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (EspacoClickNM, error) {
	es, err := montarArvore(ctx, q, quem, id, true)
	if err != nil {
		return EspacoClickNM{}, err
	}
	if len(es) == 0 {
		return EspacoClickNM{}, ErrNoNaoEncontrado
	}
	return es[0], nil
}

// acharLista procura a lista na árvore do espaço (resposta do POST e do PATCH de lista).
func acharLista(e EspacoClickNM, id string) (ListaClickNM, error) {
	todas := e.Listas
	for _, p := range e.Pastas {
		todas = append(todas, p.Listas...)
	}
	for _, l := range todas {
		if l.ID == id {
			return l, nil
		}
	}
	return ListaClickNM{}, ErrNoNaoEncontrado
}

// semLinha trata o INSERT ... DO NOTHING sem linha de volta como "já existia".
func semLinha(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
