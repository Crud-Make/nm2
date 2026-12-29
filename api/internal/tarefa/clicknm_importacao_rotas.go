package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

// corpo-max do contrato nas rotas de importação; criar leva até 100 ids de espaço.
const (
	corpoMaxImportacao      = 1024
	corpoMaxCriarImportacao = 8192
)

// Erros das rotas de importação; o detail leva o código que a tela usa (token_invalido, clickup_fora...).
var (
	errTokenRecusado = &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: "O ClickUp recusou o token", Detalhe: motivoTokenInvalido}
	errClickUpFora   = &ErrRegraClickNM{Status: http.StatusBadGateway, Titulo: "O ClickUp não respondeu", Detalhe: motivoClickUpFora}
	errOutraAtiva    = &ErrRegraClickNM{Status: http.StatusConflict, Titulo: "Já há uma importação na fila ou rodando"}
	errSemToken      = &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: "A importação está sem token: cole um novo", Detalhe: "sem_token"}
	// errSemCadastro: o pedido veio sem token e o administrador não cadastrou nenhum (spec 102, cenário 12).
	errSemCadastro     = &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: "Nenhum token do ClickUp cadastrado", Detalhe: "sem_token"}
	errRemoverComAtiva = &ErrRegraClickNM{Status: http.StatusConflict, Titulo: "Há uma importação na fila ou rodando: espere acabar para remover o token"}
	errSemWorkspace    = &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: "O token não vê esse workspace", Detalhe: "workspace"}
	errSemEspaco       = &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: "O token não vê um dos espaços escolhidos", Detalhe: "espaco"}
)

// tituloImportacaoNaoEncontrada é o 404 de importação inexistente ou de outro escritório.
const tituloImportacaoNaoEncontrada = "Importação não encontrada"

// Importacoes junta o que as rotas de importação usam: o banco, a fila do job, a cifra do token e o cliente do ClickUp.
type Importacoes struct {
	Banco   Transacional
	Fila    *river.Client[pgx.Tx]
	Cifra   *cifra.Cifra
	Cliente NovoClienteClickUp
}

// RotasClickNMImportacoes entrega as rotas de Importar do ClickUp (spec 055-K), todas de gestor, menos cadastrar e
// remover o token, que são do administrador.
func RotasClickNMImportacoes(v sessao.Validador, im Importacoes) []rota.Rota {
	gestor := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Gestor, limite.Novo(porMinuto, time.Minute), h)
	}
	base := "/v1/clicknm/importacoes"
	return append(rotasConexaoClickUp(v, im, base+"/conexao"), []rota.Rota{
		{Metodo: http.MethodPost, Caminho: base + "/workspaces", Handler: LimitarCorpo(corpoMaxImportacao, gestor(10, im.workspacesHTTP))},
		{Metodo: http.MethodPost, Caminho: base + "/espacos", Handler: LimitarCorpo(corpoMaxImportacao, gestor(10, im.espacosHTTP))},
		{Metodo: http.MethodGet, Caminho: base, Handler: gestor(60, im.listarHTTP)},
		{Metodo: http.MethodPost, Caminho: base, Handler: LimitarCorpo(corpoMaxCriarImportacao, gestor(5, im.criarHTTP))},
		{Metodo: http.MethodGet, Caminho: base + "/conflitos", Handler: gestor(60, im.conflitosHTTP)},
		{Metodo: http.MethodPost, Caminho: base + "/conflitos/{id}/resolver", Handler: LimitarCorpo(corpoMaxImportacao, gestor(60, im.resolverConflitoHTTP))},
		{Metodo: http.MethodGet, Caminho: base + "/{id}", Handler: gestor(120, im.verHTTP)},
		{Metodo: http.MethodPost, Caminho: base + "/{id}/retomar", Handler: LimitarCorpo(corpoMaxImportacao, gestor(5, im.retomarHTTP))},
		{Metodo: http.MethodPost, Caminho: base + "/{id}/confirmar", Handler: LimitarCorpo(corpoMaxImportacao, gestor(5, im.confirmarHTTP))},
		{Metodo: http.MethodGet, Caminho: base + "/{id}/bloqueios", Handler: gestor(60, im.bloqueiosHTTP)},
		{Metodo: http.MethodDelete, Caminho: base + "/{id}/token", Handler: gestor(30, im.apagarTokenHTTP)},
	}...)
}

// workspaceDoToken confere o token no ClickUp (fora de transação) e devolve o workspace pedido, ou o erro da rota.
func (im Importacoes) workspaceDoToken(ctx context.Context, token, workspaceID string) (clickup.Workspace, error) {
	ws, err := im.Cliente(token).Workspaces(ctx)
	if err != nil {
		return clickup.Workspace{}, erroDoClickUp(err)
	}
	for _, w := range ws {
		if string(w.ID) == workspaceID {
			return w, nil
		}
	}
	return clickup.Workspace{}, errSemWorkspace
}

// erroDoClickUp traduz o erro do cliente para a rota: token recusado é 422, o resto (fora, 429, 4xx) é 502.
func erroDoClickUp(err error) error {
	if errors.Is(err, clickup.ErrTokenInvalido) {
		return errTokenRecusado
	}
	return fmt.Errorf("%w: %w", errClickUpFora, err)
}

// enfileirar põe o job da importação na fila, na transação que a criou ou retomou.
func (im Importacoes) enfileirar(ctx context.Context, tx pgx.Tx, tenant, id string) error {
	if _, err := im.Fila.InsertTx(ctx, tx, ImportarClickUpArgs{TenantID: tenant, ImportacaoID: id}, nil); err != nil {
		return fmt.Errorf("enfileirar importação: %w", err)
	}
	return nil
}

// outraAtiva diz se o erro é o índice de uma ativa por escritório.
func outraAtiva(err error) bool {
	pe, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pe.Code == "23505" && pe.ConstraintName == "uq_importacoes_ativa"
}

// limitarListaWorkspaces respeita o lista-max do contrato.
func limitarListaWorkspaces(ws []clickup.Workspace) []WorkspaceClickUp {
	itens := make([]WorkspaceClickUp, 0, min(len(ws), 100))
	for _, w := range ws[:min(len(ws), 100)] {
		itens = append(itens, WorkspaceClickUp{ID: string(w.ID), Nome: w.Nome, Membros: len(w.Membros)})
	}
	return itens
}

// WorkspaceClickUp é o schema WorkspaceClickUp do contrato.
type WorkspaceClickUp struct {
	ID      string `json:"id"`
	Nome    string `json:"nome"`
	Membros int    `json:"membros"`
}
