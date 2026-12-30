package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Importacao é o schema Importacao do contrato; o token nunca volta, só TemToken.
type Importacao struct {
	ID            string `json:"id"`
	Fonte         string `json:"fonte"`
	WorkspaceID   string `json:"workspaceId"`
	WorkspaceNome string `json:"workspaceNome"`
	// EspacoIDs vazio = todos; nunca nulo.
	EspacoIDs []string `json:"espacoIds"`
	// SincronizadaAte é o marco do incremental (spec 102, cenário 3).
	SincronizadaAte *time.Time          `json:"sincronizadaAte,omitempty"`
	Estado          string              `json:"estado"`
	Motivo          string              `json:"motivo,omitempty"`
	TemToken        bool                `json:"temToken"`
	IndexarNoCaco   bool                `json:"indexarNoCaco"`
	Progresso       progressoImportacao `json:"progresso"`
	Previa          json.RawMessage     `json:"previa,omitempty"`
	Relatorio       json.RawMessage     `json:"relatorio,omitempty"`
	CriadaEm        time.Time           `json:"criadaEm"`
	IniciadaEm      *time.Time          `json:"iniciadaEm,omitempty"`
	ConcluidaEm     *time.Time          `json:"concluidaEm,omitempty"`
	// Cobertura só vai no detalhe da concluída.
	Cobertura []coberturaImportacao `json:"cobertura,omitempty"`
	// confirmada diz que a prévia já foi aceita: a rodada grava.
	confirmada bool
}

// coberturaImportacao é o item de Importacao.cobertura: só números, por tipo (spec 102, cenário 19).
type coberturaImportacao struct {
	Tipo     string `json:"tipo"`
	Trazidos int64  `json:"trazidos"`
	Fora     int64  `json:"fora"`
}

// importacaoDe monta o schema; o progresso vazio (na fila, ainda sem rodar) começa na prévia ou, confirmada, na estrutura.
func importacaoDe(l db.ListarImportacoesRow, relatorio []byte) Importacao {
	im := Importacao{
		ID: l.ID.String(), Fonte: l.Fonte, WorkspaceID: l.WorkspaceID, WorkspaceNome: l.WorkspaceNome, Estado: l.Estado,
		Motivo: l.Motivo.String, TemToken: l.TemToken, IndexarNoCaco: l.IndexarNoCaco, CriadaEm: l.CriadaEm.Time, IniciadaEm: Instante(l.IniciadaEm),
		ConcluidaEm: Instante(l.ConcluidaEm), EspacoIDs: l.EspacoIds, SincronizadaAte: Instante(l.SincronizadaAte),
		confirmada: l.Confirmada,
	}
	if im.EspacoIDs == nil {
		im.EspacoIDs = []string{}
	}
	if len(relatorio) > 0 && string(relatorio) != "null" {
		im.Relatorio = relatorio
	}
	_ = json.Unmarshal(l.Progresso, &im.Progresso) // o jsonb é gravado só pelo job; inválido mostra vazio
	if im.Progresso.Fase == "" {
		im.Progresso.Fase = fasePrevia
		if im.confirmada {
			im.Progresso.Fase = faseEstrutura
		}
	}
	if im.Progresso.Tipos == nil {
		im.Progresso.Tipos = map[string]*contagemImportacao{}
	}
	return im
}

// buscarImportacao lê a importação do escritório ou ErrNaoEncontrada.
func buscarImportacao(ctx context.Context, b db.DBTX, tenant, id pgtype.UUID) (Importacao, error) {
	l, err := db.New(b).BuscarImportacao(ctx, db.BuscarImportacaoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Importacao{}, ErrNaoEncontrada
	}
	if err != nil {
		return Importacao{}, fmt.Errorf("buscar importação: %w", err)
	}
	im := importacaoDe(db.ListarImportacoesRow{
		ID: l.ID, Fonte: l.Fonte, WorkspaceID: l.WorkspaceID, WorkspaceNome: l.WorkspaceNome, TemToken: l.TemToken,
		Estado: l.Estado, Motivo: l.Motivo, Progresso: l.Progresso, IniciadaEm: l.IniciadaEm, ConcluidaEm: l.ConcluidaEm,
		CriadaEm: l.CriadaEm, EspacoIds: l.EspacoIds, SincronizadaAte: l.SincronizadaAte,
		Confirmada: l.Confirmada, IndexarNoCaco: l.IndexarNoCaco,
	}, l.Relatorio)
	im.Previa = l.Previa
	return im, nil
}

// verCobertura conta por tipo o que já veio do ClickUp em todas as rodadas e o que ficou de fora na última.
func verCobertura(ctx context.Context, b db.DBTX, tenant, id pgtype.UUID) ([]coberturaImportacao, error) {
	linhas, err := db.New(b).CoberturaImportacao(ctx, db.CoberturaImportacaoParams{TenantID: tenant, ImportacaoID: id,
		FormulaTexto: motivoFormulaTexto, Historico: nomeDoHistorico})
	if err != nil {
		return nil, fmt.Errorf("cobertura da importação: %w", err)
	}
	itens := make([]coberturaImportacao, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, coberturaImportacao(l))
	}
	return itens, nil
}

func (im Importacoes) listarHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	linhas, err := db.New(im.Banco).ListarImportacoes(r.Context(), quem.TenantID)
	if err != nil {
		falharImportacao(w, r, "listar importações", err)
		return
	}
	itens := make([]Importacao, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, importacaoDe(l, nil))
	}
	Responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (im Importacoes) verHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := importacaoDoCaminho(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	imp, err := buscarImportacao(r.Context(), im.Banco, quem.TenantID, id)
	if err == nil && imp.Estado == "concluida" {
		imp.Cobertura, err = verCobertura(r.Context(), im.Banco, quem.TenantID, id)
	}
	if err != nil {
		falharImportacao(w, r, "ver importação", err)
		return
	}
	Responder(w, http.StatusOK, imp)
}

// importacaoDoCaminho lê o {id}; inválido é 404, como o inexistente.
func importacaoDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloImportacaoNaoEncontrada)
		return id, false
	}
	return id, true
}

// falharImportacao responde o erro das rotas de importação: regra com o status dela, 404, 409 da outra ativa e 500
// sem detalhe (o log nunca leva o token: ele não entra em erro nenhum).
func falharImportacao(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if e, ok := errors.AsType[*ErrRegraClickNM](err); ok {
		ProblemaRegra(w, e)
		return
	}
	switch {
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, tituloImportacaoNaoEncontrada)
	case outraAtiva(err):
		ProblemaRegra(w, errOutraAtiva)
	default:
		falhar(w, r, "clicknm: "+onde, err)
	}
}
