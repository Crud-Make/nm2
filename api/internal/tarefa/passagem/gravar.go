// Package passagem grava no histórico da tarefa por quais status ela passou no ClickUp, com a data original (spec 102,
// cenário 14).
package passagem

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// maxNome é o corte do nome do status no NM (nomeDoStatus, no importador).
const maxNome = 40

// Gravar põe no histórico as passagens das tarefas da lista, por id do ClickUp, e devolve quantas entraram e, delas,
// quantas são de status que a lista não tem mais: essas ficam com o nome no lugar do id, que a tela mostra como (removido).
func Gravar(ctx context.Context, q *db.Queries, tenant, lista pgtype.UUID, externas map[string][]clickup.Passagem) (novas, removidas int, err error) {
	if len(externas) == 0 {
		return 0, 0, nil
	}
	linhas, err := q.StatusEmVigorDaLista(ctx, db.StatusEmVigorDaListaParams{TenantID: tenant, ListaID: lista})
	if err != nil {
		return 0, 0, fmt.Errorf("status da lista: %w", err)
	}
	status := make(map[string]string, len(linhas))
	for _, l := range linhas {
		status[chave(l.Nome)] = l.ID.String()
	}
	p, semPar := db.ImportarPassagensParams{TenantID: tenant}, map[pgtype.UUID]bool{}
	for externo, passagens := range externas {
		for _, ps := range passagens {
			id := idDa(externo, ps)
			depois, ok := status[chave(ps.Status)]
			if !ok {
				depois, semPar[id] = ps.Status, true
			}
			p.Ids, p.Externos, p.Depois = append(p.Ids, id), append(p.Externos, externo), append(p.Depois, depois)
			p.Ems = append(p.Ems, pgtype.Timestamptz{Time: ps.Desde, Valid: true})
		}
	}
	gravadas, err := q.ImportarPassagens(ctx, p)
	if err != nil {
		return 0, 0, fmt.Errorf("gravar passagens: %w", err)
	}
	for _, id := range gravadas {
		if semPar[id] {
			removidas++
		}
	}
	return len(gravadas), removidas, nil
}

// chave iguala o nome do ClickUp ao do NM, que vem aparado e cortado; maiúscula não separa status.
func chave(nome string) string {
	r := []rune(strings.TrimSpace(nome))
	return strings.ToLower(strings.TrimSpace(string(r[:min(len(r), maxNome)])))
}

// idDa é determinístico por tarefa, status e data: um UUID v8 tirado do SHA-256 dos três.
func idDa(externo string, p clickup.Passagem) pgtype.UUID {
	h := sha256.Sum256(fmt.Appendf(nil, "%s|%s|%d", externo, chave(p.Status), p.Desde.UnixMilli()))
	id := pgtype.UUID{Bytes: [16]byte(h[:16]), Valid: true}
	id.Bytes[6] = id.Bytes[6]&0x0f | 0x80
	id.Bytes[8] = id.Bytes[8]&0x3f | 0x80
	return id
}
