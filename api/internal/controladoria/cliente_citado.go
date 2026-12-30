package controladoria

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/citado"
)

// Citado é um nome dito no texto e os clientes ativos do escritório a que ele serve; mais de um = não identifica ninguém.
type Citado struct {
	IDs   []pgtype.UUID
	Curto bool // só o primeiro nome (spec 116, item 6)
}

// NomesDaEquipe diz os nomes da equipe que têm alguma das palavras, sem acento e em minúscula. Quem os lê é o módulo usuario.
type NomesDaEquipe func(ctx context.Context, b Banco, tenant pgtype.UUID, palavras []string) ([]string, error)

// ClientesCitados devolve os nomes de cliente citados no texto. O nome começa pela primeira palavra do nome do cliente, em
// ordem, sem ligar para acento e maiúscula; o do meio pode faltar. Sem nenhum assim, vale o primeiro nome sozinho (citado.Curtos),
// menos o que também é da equipe; equipe nil ou fora do ar o desliga.
func ClientesCitados(ctx context.Context, b Banco, tenant pgtype.UUID, texto string, equipe NomesDaEquipe) ([]Citado, error) {
	ditas := citado.Palavras(texto)
	if len(ditas) == 0 {
		return nil, nil
	}
	rows, err := b.Query(ctx, `SELECT id, nome, length(regexp_replace(coalesce(cpf_cnpj, ''), '\D', '', 'g')) = 14 FROM clientes
		WHERE tenant_id = $1 AND arquivado_em IS NULL
		AND split_part(`+fmt.Sprintf(nomeNormalizado, "nome")+`, ' ', 1) = ANY($2)`, tenant, ditas)
	if err != nil {
		return nil, fmt.Errorf("clientes citados: %w", err)
	}
	clientes, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (citado.Cliente, error) {
		var id pgtype.UUID
		var nome string
		var cnpj bool
		err := r.Scan(&id, &nome, &cnpj)
		return citado.NovoCliente(id, nome, cnpj), err
	})
	if err != nil {
		return nil, fmt.Errorf("clientes citados: %w", err)
	}
	var out []Citado
	for _, ids := range citado.Inteiros(texto, clientes) {
		out = append(out, Citado{IDs: ids})
	}
	if len(out) == 0 && equipe != nil {
		return foraDaEquipe(ctx, b, tenant, citado.Curtos(texto, clientes), equipe), nil
	}
	return out, nil
}

// foraDaEquipe tira o nome que também é de alguém da equipe e não veio com tratamento de cliente; sem saber quem é da
// equipe, nenhum curto vale.
func foraDaEquipe(ctx context.Context, b Banco, tenant pgtype.UUID, cs []citado.Curto, equipe NomesDaEquipe) []Citado {
	if len(cs) == 0 {
		return nil
	}
	ditas := make([]string, len(cs))
	for i, c := range cs {
		ditas[i] = c.Palavra
	}
	nomes, err := equipe(ctx, b, tenant, ditas)
	if err != nil {
		slog.WarnContext(ctx, "controladoria.nomes_da_equipe", "tenant_id", tenant.String(), "erro", err)
		return nil
	}
	daEquipe := citado.Palavras(strings.Join(nomes, " "))
	var out []Citado
	for _, c := range cs {
		if c.Tratado || !slices.Contains(daEquipe, c.Palavra) {
			out = append(out, Citado{IDs: c.IDs, Curto: true})
		}
	}
	return out
}
