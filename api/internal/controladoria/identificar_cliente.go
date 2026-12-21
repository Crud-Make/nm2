package controladoria

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// CandidatoImportado é a tarefa importada que procura a pasta (spec 096, item 1). Textos: descrição e campos de texto.
type CandidatoImportado struct {
	NomeTarefa, NomeLista string
	Textos                []string
}

// Identificacao diz a pasta achada e por qual regra; ClienteID vazio = dúvida ou nenhum, com o Motivo (sem nome de cliente).
type Identificacao struct {
	ClienteID  pgtype.UUID
	Regra      string // "documento" | "nomeTarefa" | "nomeLista" | ""
	Motivo     string
	Candidatos int
}

// candidatosPasta: só pastas ativas e com processamento autorizado entram (spec 096, itens 1 e 19).
const candidatosPasta = `SELECT id FROM clientes WHERE tenant_id = $1 AND arquivado_em IS NULL AND processamento_autorizado AND `

var (
	sqlPorDocumento = candidatosPasta + `regexp_replace(coalesce(cpf_cnpj, ''), '\D', '', 'g') = ANY($2::text[]) LIMIT 10`
	sqlPorNome      = candidatosPasta + fmt.Sprintf(nomeNormalizado, "nome") + ` = ` + fmt.Sprintf(nomeNormalizado, "$2::text") +
		` AND ` + fmt.Sprintf(nomeNormalizado, "$2::text") + ` LIKE '% %' LIMIT 10`
)

// IdentificarCliente acha a pasta pelo CPF/CNPJ válido, pelo nome da tarefa e pelo nome da lista, nessa ordem.
// Dúvida não liga: dois candidatos, ou documento e nome em pastas diferentes, devolvem ClienteID vazio.
func IdentificarCliente(ctx context.Context, b Banco, tenant pgtype.UUID, c CandidatoImportado) (Identificacao, error) {
	docs := documentosValidos(append([]string{c.NomeTarefa}, c.Textos...))
	var porDoc []pgtype.UUID
	if len(docs) > 0 {
		var err error
		if porDoc, err = idsPasta(ctx, b, sqlPorDocumento, tenant, docs); err != nil {
			return Identificacao{}, err
		}
	}
	if len(porDoc) > 1 {
		return Identificacao{Motivo: fmt.Sprintf("%d clientes com o mesmo documento", len(porDoc)), Candidatos: len(porDoc)}, nil
	}
	for _, r := range []struct{ regra, nome string }{{"nomeTarefa", c.NomeTarefa}, {"nomeLista", c.NomeLista}} {
		if len(strings.Fields(r.nome)) < 2 {
			continue
		}
		ids, err := idsPasta(ctx, b, sqlPorNome, tenant, r.nome)
		if err != nil {
			return Identificacao{}, err
		}
		switch {
		case len(porDoc) == 1 && len(ids) == 1 && ids[0] != porDoc[0]:
			return Identificacao{Motivo: "documento e nome apontam clientes diferentes", Candidatos: 2}, nil
		case len(porDoc) == 1:
			continue // o documento decide; o nome só serve para achar divergência
		case len(ids) > 1:
			return Identificacao{Motivo: fmt.Sprintf("%d clientes com o mesmo nome", len(ids)), Candidatos: len(ids)}, nil
		case len(ids) == 1:
			return Identificacao{ClienteID: ids[0], Regra: r.regra, Candidatos: 1}, nil
		}
	}
	if len(porDoc) == 1 {
		return Identificacao{ClienteID: porDoc[0], Regra: "documento", Candidatos: 1}, nil
	}
	return Identificacao{Motivo: "nenhum cliente"}, nil
}

func idsPasta(ctx context.Context, b Banco, sql string, tenant pgtype.UUID, arg any) ([]pgtype.UUID, error) {
	rows, err := b.Query(ctx, sql, tenant, arg)
	if err != nil {
		return nil, fmt.Errorf("candidatos da pasta: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[pgtype.UUID])
	if err != nil {
		return nil, fmt.Errorf("candidatos da pasta: %w", err)
	}
	return ids, nil
}

// documentosValidos tira dos textos os CPFs (11 dígitos) e CNPJs (14) com dígito verificador certo, formatados ou não.
// Um trecho é uma sequência de dígitos com '.', '-' ou '/' no meio; datas e telefones não fecham 11 ou 14 dígitos válidos.
func documentosValidos(textos []string) []string {
	visto := map[string]bool{}
	var docs []string
	for _, t := range textos {
		for _, trecho := range strings.FieldsFunc(t, func(r rune) bool {
			return (r < '0' || r > '9') && r != '.' && r != '-' && r != '/'
		}) {
			d := strings.Map(func(r rune) rune {
				if r >= '0' && r <= '9' {
					return r
				}
				return -1
			}, trecho)
			if (cpfValido(d) || cnpjValido(d)) && !visto[d] {
				visto[d] = true
				docs = append(docs, d)
			}
		}
	}
	return docs
}

func cpfValido(d string) bool {
	if len(d) != 11 || strings.Count(d, d[:1]) == 11 {
		return false
	}
	return dvCPF(d[:9], 10) == d[9] && dvCPF(d[:10], 11) == d[10]
}

// dvCPF é o dígito do módulo 11 do CPF: pesos decrescentes a partir de peso.
func dvCPF(d string, peso int) byte {
	soma := 0
	for i := range len(d) {
		soma += int(d[i]-'0') * (peso - i)
	}
	r := soma * 10 % 11
	if r == 10 {
		r = 0
	}
	return byte('0' + r)
}

func cnpjValido(d string) bool {
	if len(d) != 14 || strings.Count(d, d[:1]) == 14 {
		return false
	}
	pesos := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	return dvCNPJ(d[:12], pesos[1:]) == d[12] && dvCNPJ(d[:13], pesos) == d[13]
}

func dvCNPJ(d string, pesos []int) byte {
	soma := 0
	for i := range len(d) {
		soma += int(d[i]-'0') * pesos[i]
	}
	r := soma % 11
	if r < 2 {
		return '0'
	}
	return byte('0' + 11 - r)
}
