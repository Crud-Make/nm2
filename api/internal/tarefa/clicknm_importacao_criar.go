package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// corpoImportacao é o corpo de criar; EspacoIDs vazio importa todos os espaços.
type corpoImportacao struct {
	Token       string   `json:"token"`
	WorkspaceID string   `json:"workspaceId"`
	EspacoIDs   []string `json:"espacoIds"`
}

// valido confere os limites do contrato: ids de 1 a 64 bytes, até 100 espaços sem repetição.
func (c corpoImportacao) valido() bool {
	for _, id := range c.EspacoIDs {
		if !idClickUpValido(id) {
			return false
		}
	}
	return tokenValido(c.Token) && idClickUpValido(c.WorkspaceID) && len(c.EspacoIDs) <= maxEspacosImportacao &&
		len(unicosTexto(c.EspacoIDs)) == len(c.EspacoIDs)
}

func idClickUpValido(id string) bool {
	return id != "" && len(id) <= 64 && !strings.ContainsFunc(id, unicode.IsControl)
}

// tokenValido confere o tamanho do contrato (1 a 200) e recusa caractere de controle.
func tokenValido(t string) bool {
	t = strings.TrimSpace(t)
	return t != "" && len(t) <= 200 && !strings.ContainsFunc(t, unicode.IsControl)
}

// workspacesHTTP confere o token e lista os workspaces; não guarda nada.
func (im Importacoes) workspacesHTTP(w http.ResponseWriter, r *http.Request) {
	var c struct {
		Token string `json:"token"`
	}
	if err := lerCorpo(r, &c); err != nil || !tokenValido(c.Token) {
		recusarCorpo(w, err)
		return
	}
	ws, err := im.Cliente(strings.TrimSpace(c.Token)).Workspaces(r.Context())
	if err != nil {
		falharImportacao(w, r, "workspaces do ClickUp", erroDoClickUp(err))
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": limitarListaWorkspaces(ws)})
}

// criarHTTP cria a importação com o token cifrado e enfileira o job (202); a mesma Idempotency-Key devolve a criada.
func (im Importacoes) criarHTTP(w http.ResponseWriter, r *http.Request) {
	chave, ok := chaveValidaOuRecusa(w, r)
	if !ok {
		return
	}
	var c corpoImportacao
	if err := lerCorpo(r, &c); err != nil || !c.valido() {
		recusarCorpo(w, err)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	c.Token = strings.TrimSpace(c.Token)
	imp, err := im.criar(r.Context(), quem, chave, c)
	if err != nil {
		falharImportacao(w, r, "criar importação", err)
		return
	}
	responder(w, http.StatusAccepted, imp)
}

func (im Importacoes) criar(ctx context.Context, quem sessao.Identidade, chave pgtype.UUID, c corpoImportacao) (Importacao, error) {
	q := db.New(im.Banco)
	if chave.Valid {
		if id, err := q.ImportacaoPorChave(ctx, db.ImportacaoPorChaveParams{TenantID: quem.TenantID, Chave: chave}); err == nil {
			return buscarImportacao(ctx, im.Banco, quem.TenantID, id)
		}
	}
	if _, err := q.ImportacaoAtiva(ctx, quem.TenantID); err == nil {
		return Importacao{}, errOutraAtiva
	}
	ws, err := im.workspaceDoToken(ctx, c.Token, c.WorkspaceID)
	if err != nil {
		return Importacao{}, err
	}
	if err := im.conferirEspacos(ctx, c); err != nil {
		return Importacao{}, err
	}
	cifrado, err := im.Cifra.Cifrar([]byte(c.Token), quem.TenantID.Bytes[:])
	if err != nil {
		return Importacao{}, fmt.Errorf("cifrar token: %w", err)
	}
	var id pgtype.UUID
	err = pgx.BeginFunc(ctx, im.Banco, func(tx pgx.Tx) error {
		qt := db.New(tx)
		id, err = qt.CriarImportacao(ctx, db.CriarImportacaoParams{
			TenantID: quem.TenantID, Fonte: FonteClickUp, WorkspaceID: c.WorkspaceID, WorkspaceNome: ws.Nome,
			TokenCifrado: cifrado, CriadaPor: quem.UsuarioID, Chave: chave, EspacoIds: c.EspacoIDs,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			id, err = qt.ImportacaoPorChave(ctx, db.ImportacaoPorChaveParams{TenantID: quem.TenantID, Chave: chave})
			return err
		}
		if err != nil {
			return err
		}
		return im.enfileirar(ctx, tx, quem.TenantID.String(), id.String())
	})
	if err != nil {
		return Importacao{}, err
	}
	return buscarImportacao(ctx, im.Banco, quem.TenantID, id)
}
