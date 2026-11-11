package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

const tituloPosicao = "Posição inválida: o item de referência não é irmão deste"

// Posicao é o schema PosicaoClickNM: DepoisDeID ausente = primeiro.
type Posicao struct {
	DepoisDeID *string `json:"depoisDeId"`
}

// referencia lê o depoisDeId; formato inválido é 422, como o de outro nó.
func (p Posicao) referencia() (pgtype.UUID, error) {
	var id pgtype.UUID
	if p.DepoisDeID != nil && id.Scan(*p.DepoisDeID) != nil {
		return id, regra422(tituloPosicao)
	}
	return id, nil
}

// chaveVizinhos devolve a chave entre os vizinhos; achou falso é o depoisDeId de outro nó (422).
func chaveVizinhos(anterior, seguinte string, achou bool) (string, error) {
	if !achou {
		return "", regra422(tituloPosicao)
	}
	c, err := ChaveEntre(anterior, seguinte)
	if err != nil {
		return "", fmt.Errorf("chave de ordem: %w", err)
	}
	return c, nil
}

func noFim(ultima string, err error) (string, error) {
	if err != nil {
		return "", fmt.Errorf("última ordem: %w", err)
	}
	return chaveVizinhos(ultima, "", true)
}

func ordemNoFimEspaco(ctx context.Context, q *db.Queries, tenant pgtype.UUID) (string, error) {
	return noFim(q.UltimaOrdemEspaco(ctx, tenant))
}

func ordemNoFimPasta(ctx context.Context, q *db.Queries, tenant, espaco pgtype.UUID) (string, error) {
	return noFim(q.UltimaOrdemPasta(ctx, db.UltimaOrdemPastaParams{TenantID: tenant, EspacoID: espaco}))
}

func ordemNoFimLista(ctx context.Context, q *db.Queries, tenant, espaco, pasta pgtype.UUID) (string, error) {
	return noFim(q.UltimaOrdemLista(ctx, db.UltimaOrdemListaParams{TenantID: tenant, EspacoID: espaco, PastaID: pasta}))
}

// ordemEspaco põe o espaço depois do de referência.
func ordemEspaco(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID, pos Posicao) (string, error) {
	ref, err := pos.referencia()
	if err != nil {
		return "", err
	}
	v, err := q.VizinhosEspaco(ctx, db.VizinhosEspacoParams{TenantID: tenant, MoverID: id, DepoisDeID: ref})
	if err != nil {
		return "", fmt.Errorf("vizinhos do espaço: %w", err)
	}
	return chaveVizinhos(v.Anterior, v.Seguinte, v.Achou)
}

// ordemPasta põe a pasta depois da de referência, no mesmo espaço.
func ordemPasta(ctx context.Context, q *db.Queries, tenant, espaco, id pgtype.UUID, pos Posicao) (string, error) {
	ref, err := pos.referencia()
	if err != nil {
		return "", err
	}
	v, err := q.VizinhosPasta(ctx, db.VizinhosPastaParams{TenantID: tenant, EspacoID: espaco, MoverID: id, DepoisDeID: ref})
	if err != nil {
		return "", fmt.Errorf("vizinhos da pasta: %w", err)
	}
	return chaveVizinhos(v.Anterior, v.Seguinte, v.Achou)
}

// ordemLista põe a lista depois da de referência, entre as irmãs (mesmo espaço e mesma pasta).
func ordemLista(ctx context.Context, q *db.Queries, tenant, espaco, pasta, id pgtype.UUID, pos Posicao) (string, error) {
	ref, err := pos.referencia()
	if err != nil {
		return "", err
	}
	v, err := q.VizinhosLista(ctx, db.VizinhosListaParams{
		TenantID: tenant, EspacoID: espaco, PastaID: pasta, MoverID: id, DepoisDeID: ref,
	})
	if err != nil {
		return "", fmt.Errorf("vizinhos da lista: %w", err)
	}
	return chaveVizinhos(v.Anterior, v.Seguinte, v.Achou)
}
