package controladoria

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// CandidatoImportado é a tarefa importada que procura a pasta (spec 100, item 1). Textos: descrição e campos de texto.
type CandidatoImportado struct {
	NomeTarefa, NomeLista string
	Textos                []string
}

// Identificacao diz a pasta achada e por qual regra; ClienteID vazio = dúvida, travado ou nenhum, com o Motivo (sem nome de
// cliente). Travado: um dos candidatos está com o processamento travado.
type Identificacao struct {
	ClienteID  pgtype.UUID
	Regra      string // "documento" | "nomeTarefa" | "nomeLista" | ""
	Motivo     string
	Candidatos int
	Travado    bool
}

// candidato é uma pasta achada; a travada (sem processamento autorizado) é procurada só para nunca ser ligada.
type candidato struct {
	ID      pgtype.UUID
	Travado bool
}

// A pasta arquivada só entra se travada (spec 100, itens 1 e 19). As travadas vêm primeiro: o LIMIT não as esconde.
const (
	candidatosPasta = `SELECT id, NOT processamento_autorizado FROM clientes
		WHERE tenant_id = $1 AND (arquivado_em IS NULL OR NOT processamento_autorizado) AND `
	travadasAntes = ` ORDER BY processamento_autorizado LIMIT 10`
)

var (
	sqlPorDocumento = candidatosPasta + `regexp_replace(coalesce(cpf_cnpj, ''), '\D', '', 'g') = ANY($2::text[])` + travadasAntes
	sqlPorNome      = candidatosPasta + fmt.Sprintf(nomeNormalizado, "nome") + ` = ` + fmt.Sprintf(nomeNormalizado, "$2::text") +
		` AND ` + fmt.Sprintf(nomeNormalizado, "$2::text") + ` LIKE '% %'` + travadasAntes
)

// IdentificarCliente acha a pasta pelo CPF/CNPJ válido, pelo nome da tarefa e pelo nome da lista, nessa ordem.
// Dúvida não liga: dois candidatos, ou documento e nome em pastas diferentes, devolvem ClienteID vazio. Travada também não.
func IdentificarCliente(ctx context.Context, b Banco, tenant pgtype.UUID, c CandidatoImportado) (Identificacao, error) {
	docs := documentosValidos(append([]string{c.NomeTarefa}, c.Textos...))
	var porDoc []candidato
	if len(docs) > 0 {
		var err error
		if porDoc, err = candidatos(ctx, b, sqlPorDocumento, tenant, docs); err != nil {
			return Identificacao{}, err
		}
	}
	if len(porDoc) > 1 {
		return resposta(Identificacao{Motivo: fmt.Sprintf("%d clientes com o mesmo documento", len(porDoc))}, porDoc...), nil
	}
	for _, r := range []struct{ regra, nome string }{{"nomeTarefa", c.NomeTarefa}, {"nomeLista", c.NomeLista}} {
		if len(strings.Fields(r.nome)) < 2 {
			continue
		}
		ids, err := candidatos(ctx, b, sqlPorNome, tenant, r.nome)
		if err != nil {
			return Identificacao{}, err
		}
		switch {
		case len(porDoc) == 1 && len(ids) == 1 && ids[0] != porDoc[0]:
			return resposta(Identificacao{Motivo: "documento e nome apontam clientes diferentes"}, porDoc[0], ids[0]), nil
		case len(porDoc) == 1:
			continue // o documento decide; o nome só serve para achar divergência
		case len(ids) > 1:
			return resposta(Identificacao{Motivo: fmt.Sprintf("%d clientes com o mesmo nome", len(ids))}, ids...), nil
		case len(ids) == 1:
			return resposta(Identificacao{ClienteID: ids[0].ID, Regra: r.regra}, ids...), nil
		}
	}
	if len(porDoc) == 1 {
		return resposta(Identificacao{ClienteID: porDoc[0].ID, Regra: "documento"}, porDoc...), nil
	}
	return Identificacao{Motivo: "nenhum cliente"}, nil
}

// resposta conta os candidatos e, com um travado entre eles, troca o achado ou a dúvida pela trava.
func resposta(id Identificacao, cs ...candidato) Identificacao {
	if slices.ContainsFunc(cs, func(c candidato) bool { return c.Travado }) {
		id = Identificacao{Motivo: "cliente com o processamento travado", Travado: true}
	}
	id.Candidatos = len(cs)
	return id
}

func candidatos(ctx context.Context, b Banco, sql string, tenant pgtype.UUID, arg any) ([]candidato, error) {
	rows, err := b.Query(ctx, sql, tenant, arg)
	if err != nil {
		return nil, fmt.Errorf("candidatos da pasta: %w", err)
	}
	cs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[candidato])
	if err != nil {
		return nil, fmt.Errorf("candidatos da pasta: %w", err)
	}
	return cs, nil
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
