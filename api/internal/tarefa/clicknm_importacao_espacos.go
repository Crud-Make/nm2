package tarefa

import (
	"context"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// maxEspacosImportacao é o lista-max da rota de espaços e o teto de espacoIds (0245).
const maxEspacosImportacao = 100

// nomeEspacoPrivado esconde o nome de quem não tem acesso ao espaço no ClickUp.
const nomeEspacoPrivado = "Espaço privado"

// EspacoClickUp é o schema EspacoClickUp do contrato.
type EspacoClickUp struct {
	ID      string `json:"id"`
	Nome    string `json:"nome"`
	Privado bool   `json:"privado"`
}

// espacosHTTP confere o token e o workspace e lista os espaços para escolher (spec 102, cenário 1); não guarda nada.
func (im Importacoes) espacosHTTP(w http.ResponseWriter, r *http.Request) {
	var c struct {
		Token       *string `json:"token"`
		WorkspaceID string  `json:"workspaceId"`
	}
	if err := LerCorpo(r, &c); err != nil || !tokenOpcionalValido(c.Token) || !idClickUpValido(c.WorkspaceID) {
		RecusarCorpo(w, err)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	token, err := im.escolherToken(r.Context(), quem.TenantID, c.Token)
	if err == nil {
		_, err = im.workspaceDoToken(r.Context(), token.texto, c.WorkspaceID)
	}
	var es []clickup.Espaco
	if err == nil {
		es, err = im.espacosDoToken(r.Context(), token.texto, c.WorkspaceID)
	}
	if err != nil {
		falharImportacao(w, r, "espaços do ClickUp", err)
		return
	}
	equipe, err := equipePorEmail(r.Context(), db.New(im.Banco), quem.TenantID)
	if err != nil {
		falharImportacao(w, r, "equipe da importação", err)
		return
	}
	Responder(w, http.StatusOK, map[string]any{"itens": espacosParaEscolher(es, equipe, quem.UsuarioID)})
}

// espacosParaEscolher troca o nome do espaço privado de que quem pede não é membro no ClickUp (spec 102, cenário 9).
func espacosParaEscolher(es []clickup.Espaco, equipe map[string]pgtype.UUID, quem pgtype.UUID) []EspacoClickUp {
	es = es[:min(len(es), maxEspacosImportacao)]
	itens := make([]EspacoClickUp, 0, len(es))
	for _, e := range es {
		nome := e.Nome
		if e.Privado && !slices.ContainsFunc(e.Membros, func(m clickup.Membro) bool {
			id, ok := equipe[emailChave(m.Usuario.Email)]
			return ok && id == quem
		}) {
			nome = nomeEspacoPrivado
		}
		if e.Arquivado { // só na escolha (spec 102, cenário 27)
			nome += " (arquivado)"
		}
		itens = append(itens, EspacoClickUp{ID: string(e.ID), Nome: nome, Privado: e.Privado})
	}
	return itens
}

func (im Importacoes) espacosDoToken(ctx context.Context, token, workspaceID string) ([]clickup.Espaco, error) {
	es, err := im.Cliente(token).Espacos(ctx, workspaceID)
	if err != nil {
		return nil, erroDoClickUp(err)
	}
	return es, nil
}

// conferirEspacos recusa o espaço escolhido que o token não vê; sem escolha não chama o ClickUp.
func (im Importacoes) conferirEspacos(ctx context.Context, token string, c corpoImportacao) error {
	if len(c.EspacoIDs) == 0 {
		return nil
	}
	es, err := im.espacosDoToken(ctx, token, c.WorkspaceID)
	if err != nil {
		return err
	}
	for _, id := range c.EspacoIDs {
		if !slices.ContainsFunc(es, func(e clickup.Espaco) bool { return string(e.ID) == id }) {
			return errSemEspaco
		}
	}
	return nil
}
