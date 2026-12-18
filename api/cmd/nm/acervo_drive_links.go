package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
)

// prefixoDrive é o que a importação do Drive põe no nome da fonte (drive.nomeDaFonte).
const prefixoDrive = "Drive · "

// comLinksDoDrive preenche o caminho e o link dos trechos vindos do Drive (spec 089, item 3): uma consulta por
// resposta, só fontes vivas do tenant.
func comLinksDoDrive(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, ts []acervo.Trecho) error {
	var nomes []string
	for _, t := range ts {
		if strings.HasPrefix(t.Fonte, prefixoDrive) {
			nomes = append(nomes, t.Fonte)
		}
	}
	if len(nomes) == 0 {
		return nil
	}
	rows, err := pool.Query(ctx, `SELECT f.nome, a.arquivo_id, coalesce(a.caminho, '')
		FROM drive_arquivos a
		JOIN fontes_conhecimento f ON f.tenant_id = a.tenant_id AND f.id = a.fonte_id
		WHERE a.tenant_id = $1 AND f.nome = ANY($2) AND f.estado <> 'arquivada'`, tenant, nomes)
	if err != nil {
		return fmt.Errorf("links do drive: %w", err)
	}
	defer rows.Close()
	type origem struct{ caminho, link string }
	achadas := map[string]origem{}
	for rows.Next() {
		var nome, arquivo, caminho string
		if err := rows.Scan(&nome, &arquivo, &caminho); err != nil {
			return fmt.Errorf("ler link do drive: %w", err)
		}
		achadas[nome] = origem{caminho: caminho, link: "https://drive.google.com/file/d/" + arquivo + "/view"}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("links do drive: %w", err)
	}
	for i := range ts {
		if o, ok := achadas[ts[i].Fonte]; ok {
			ts[i].Caminho, ts[i].Link = o.caminho, o.link
		}
	}
	return nil
}
