package tarefa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Fonte diz quem fez a mudança registrada no histórico (spec 055, item 17).
type Fonte string

// Fontes do histórico; o CHECK da 0135 bate com elas.
const (
	FontePessoa    Fonte = "pessoa"
	FonteAgente    Fonte = "agente"
	FonteAutomacao Fonte = "automacao"
	FonteSistema   Fonte = "sistema"
)

// Mudanca é uma linha do histórico: o campo com o nome do contrato e os valores antes e depois (nil = vazio).
type Mudanca struct {
	Campo  string
	Antes  any
	Depois any
}

// fonteDe separa a pessoa do agente (identidadeDoAgente não tem usuário).
func fonteDe(quem sessao.Identidade) Fonte {
	if !quem.UsuarioID.Valid {
		return FonteAgente
	}
	return FontePessoa
}

// gravarHistorico grava uma linha por campo mudado, na transação de quem escreveu; a mudança sem diferença é pulada.
func gravarHistorico(ctx context.Context, tx db.DBTX, tenant, tarefa, autor pgtype.UUID, fonte Fonte, ms ...Mudanca) error {
	p := db.InserirHistoricoParams{TenantID: tenant, TarefaID: tarefa, AutorID: autor, Fonte: string(fonte)}
	for _, m := range ms {
		antes, err := jsonOuNulo(m.Antes)
		if err != nil {
			return err
		}
		depois, err := jsonOuNulo(m.Depois)
		if err != nil {
			return err
		}
		if bytes.Equal(antes, depois) {
			continue
		}
		p.Campos, p.Antes, p.Depois = append(p.Campos, m.Campo), append(p.Antes, antes), append(p.Depois, depois)
	}
	if len(p.Campos) == 0 {
		return nil
	}
	if _, err := db.New(tx).InserirHistorico(ctx, p); err != nil {
		return fmt.Errorf("gravar histórico: %w", err)
	}
	return nil
}

// jsonOuNulo devolve nil (NULL no banco) para o vazio: nil, ponteiro nulo, texto vazio e id inválido.
func jsonOuNulo(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("histórico: %w", err)
	}
	switch string(b) {
	case "null", `""`:
		return nil, nil
	}
	return b, nil
}
