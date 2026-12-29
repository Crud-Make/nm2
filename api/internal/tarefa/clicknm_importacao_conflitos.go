package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

const (
	// maxConflitosLista é o lista-max do contrato.
	maxConflitosLista = 200
	// urlTarefaClickUp abre a tarefa no ClickUp, que confere o acesso de quem clica.
	urlTarefaClickUp            = "https://app.clickup.com/t/"
	tituloConflitoNaoEncontrado = "Conflito não encontrado"
)

// ConflitoImportacao é o schema do contrato; os valores são os de quando a importação leu a tarefa pela última vez.
type ConflitoImportacao struct {
	ID          string          `json:"id"`
	IDExterno   string          `json:"idExterno"`
	TarefaID    string          `json:"tarefaId"`
	Titulo      string          `json:"titulo"`
	ApagadaNoNM bool            `json:"apagadaNoNm"`
	Campos      json.RawMessage `json:"campos"`
	URL         string          `json:"url"`
	DetectadoEm time.Time       `json:"detectadoEm"`
}

// conflitosHTTP lista os conflitos abertos do escritório (spec 102, cenário 10).
func (im Importacoes) conflitosHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	linhas, err := db.New(im.Banco).ListarConflitosImportacao(r.Context(), db.ListarConflitosImportacaoParams{
		TenantID: quem.TenantID, Limite: maxConflitosLista})
	if err != nil {
		falharImportacao(w, r, "listar conflitos", err)
		return
	}
	itens, total := make([]ConflitoImportacao, 0, len(linhas)), int64(0)
	for _, l := range linhas {
		total = l.Total
		itens = append(itens, ConflitoImportacao{ID: l.ID.String(), IDExterno: l.IDExterno, TarefaID: l.TarefaID.String(),
			Titulo: l.Titulo, ApagadaNoNM: l.Apagada, Campos: l.Campos, URL: urlTarefaClickUp + url.PathEscape(l.IDExterno),
			DetectadoEm: l.DetectadoEm.Time})
	}
	Responder(w, http.StatusOK, map[string]any{"itens": itens, "total": total})
}

// resolverConflitoHTTP fecha o conflito sem tocar na tarefa (204, repetir também).
func (im Importacoes) resolverConflitoHTTP(w http.ResponseWriter, r *http.Request) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloConflitoNaoEncontrado)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	if err := im.resolverConflito(r.Context(), quem, id); err != nil {
		falharImportacao(w, r, "resolver conflito", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// resolverConflito grava como nova base o ClickUp do conflito e o NM de agora, com a tarefa travada: a edição que
// chega depois volta a contar como mudança.
func (im Importacoes) resolverConflito(ctx context.Context, quem sessao.Identidade, id pgtype.UUID) error {
	return pgx.BeginFunc(ctx, im.Banco, func(tx pgx.Tx) error {
		q := db.New(tx)
		c, err := q.BuscarConflitoImportacao(ctx, db.BuscarConflitoImportacaoParams{TenantID: quem.TenantID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return &ErrVinculo{tituloConflitoNaoEncontrado}
		}
		if err != nil {
			return fmt.Errorf("buscar conflito: %w", err)
		}
		if c.ResolvidoEm.Valid {
			return nil
		}
		if _, err := travarLinha(ctx, tx, quem.TenantID, c.TarefaID); err != nil && !errors.Is(err, ErrNaoEncontrada) {
			return err
		}
		lados, err := ladosDasTarefas(ctx, q, quem.TenantID, c.IDExterno)
		if err != nil {
			return err
		}
		nm := map[string]string{}
		if l, ok := lados[c.IDExterno]; ok {
			nm = l.atual
		}
		bruto, err := json.Marshal(nm)
		if err != nil {
			return fmt.Errorf("base do conflito: %w", err)
		}
		if err := q.ResolverConflitoImportacao(ctx, db.ResolverConflitoImportacaoParams{TenantID: quem.TenantID, ID: id,
			ResolvidoPor: quem.UsuarioID, Nm: bruto}); err != nil {
			return fmt.Errorf("resolver conflito: %w", err)
		}
		return nil
	})
}
