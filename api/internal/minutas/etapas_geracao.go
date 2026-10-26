package minutas

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Etapas da geração (item 12), na ordem; a tela mostra a atual.
const (
	EtapaFatos     = "fatos"
	EtapaEstrutura = "estrutura"
	EtapaRedacao   = "redacao"
)

// Tetos de saída por etapa (rules/go.md: IA com teto de tokens).
const (
	maxTokensRoteiro = 4000
	maxTokensMinuta  = 16000
)

const regraMarcadores = `- Marcadores como [NOME_0001], [CPF_0001] ou [CEP_0001] substituem dados pessoais: copie-os exatamente como vieram,
  sem traduzir nem completar.`

const instrucoesFatos = `Você prepara a redação de uma peça jurídica brasileira. Extraia do contexto, em lista, os fatos que importam ao
pedido: partes, datas, valores, o que aconteceu e o que o cliente quer. Não invente nada que não esteja no contexto.
Transcreva entre aspas, com a fonte, toda lei, súmula ou julgado que o contexto citar.
` + regraMarcadores

const instrucoesEstrutura = `Você monta o esqueleto de uma peça jurídica brasileira: seções, pedidos e fecho, com uma linha dizendo o que vai
em cada seção. Com modelo de peça, siga a estrutura dele; sem modelo, a estrutura usual da peça pedida. Não redija a peça.
` + regraMarcadores

// instrucoesMinuta é a regra da redação (item 6: citação nunca inventada).
const instrucoesMinuta = `Você redige minutas de peças jurídicas brasileiras para um advogado revisar antes de assinar.
Regras:
- Use só os fatos do contexto. Não invente fato, data, valor ou parte.
- Cite lei, súmula ou julgado SOMENTE se o texto exato vier do contexto (pedido, modelo ou documentos). Qualquer outra
  fundamentação que a peça precisar vira a marcação [CONFERIR: tema] para o advogado pesquisar.
` + regraMarcadores + `
- Siga a estrutura dada (seções, pedidos, fecho) e as orientações do escritório.
- A estrutura pode vir da peça de outro cliente: não copie as partes nem os fatos dela.
- Responda só com a minuta, em Markdown simples: # para títulos, - ou 1. para listas, **negrito** e *itálico*.`

// rotuloEtapa é como o advogado lê a etapa no motivo da falha.
var rotuloEtapa = map[string]string{EtapaFatos: "extração dos fatos", EtapaEstrutura: "estrutura", EtapaRedacao: "redação"}

// errParou: a minuta saiu de gerando no meio (descartada); a geração para sem gravar nada.
var errParou = errors.New("minuta saiu de gerando")

// etapas roda as três chamadas, gravando a etapa antes de cada; devolve a redação e o uso somado.
func (m *Modulo) etapas(ctx context.Context, tenant, minutaID pgtype.UUID, c contextoGeracao) (string, ia.Uso, error) {
	var uso ia.Uso
	fatos, err := m.etapa(ctx, tenant, minutaID, EtapaFatos, &uso, ia.Pedido{
		Estavel: instrucoesFatos, MaxTokens: maxTokensRoteiro, Mensagens: usuario(c.caso),
	})
	if err != nil {
		return "", uso, err
	}
	var e strings.Builder
	secao(&e, "Pedido e caso", c.caso)
	secao(&e, "Fatos extraídos", fatos)
	secao(&e, "Modelo de peça do escritório", c.estrutura)
	estrutura, err := m.etapa(ctx, tenant, minutaID, EtapaEstrutura, &uso, ia.Pedido{
		Estavel: instrucoesEstrutura, MaxTokens: maxTokensRoteiro, Mensagens: usuario(e.String()),
	})
	if err != nil {
		return "", uso, err
	}
	var r strings.Builder
	secao(&r, "Contexto do caso", c.caso)
	secao(&r, "Fatos extraídos", fatos)
	secao(&r, "Estrutura da peça", estrutura)
	texto, err := m.etapa(ctx, tenant, minutaID, EtapaRedacao, &uso, ia.Pedido{
		Estavel: instrucoesMinuta, Volatil: orientacoes(c.insumos), MaxTokens: maxTokensMinuta, Mensagens: usuario(r.String()),
	})
	return texto, uso, err
}

// etapa grava a etapa e chama o modelo fora de transação (o ia.Anthropic põe o prazo de 120 s); a falha da IA vira
// motivoFalha com a etapa.
func (m *Modulo) etapa(ctx context.Context, tenant, minutaID pgtype.UUID, etapa string, uso *ia.Uso, p ia.Pedido) (string, error) {
	n, err := db.New(m.pool).MarcarEtapa(ctx, db.MarcarEtapaParams{
		Etapa: pgtype.Text{String: etapa, Valid: true}, TenantID: tenant, ID: minutaID,
	})
	if err != nil {
		return "", fmt.Errorf("marcar etapa %s: %w", etapa, err)
	}
	if n == 0 {
		return "", errParou
	}
	p.Modelo = ia.ModeloConversa
	r, err := m.modelo.Conversar(ctx, p)
	*uso = somar(*uso, r.Uso)
	for _, e := range motivosIA {
		if errors.Is(err, e.err) {
			return "", motivoFalha(fmt.Sprintf("%s (etapa: %s)", e.motivo, rotuloEtapa[etapa]))
		}
	}
	if err != nil {
		return "", fmt.Errorf("chamar modelo na etapa %s: %w", etapa, err)
	}
	return r.Texto, nil
}

func usuario(texto string) []ia.Mensagem {
	return []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: texto}}
}

// orientacoes junta habilidades, orientação do modelo e trechos do estilo do advogado. A tarja cobre só o nome do
// cliente e o que os padrões pegam (CPF, e-mail, telefone, CEP); nome de terceiro nessas peças passa (parte d, item 14).
func orientacoes(in insumos) string {
	var b strings.Builder
	secao(&b, "Orientações do escritório", strings.Join(in.orientacoes, "\n"))
	if in.estilo == EstiloProprio {
		secao(&b, "Peças do advogado: siga o vocabulário e a forma delas, não o conteúdo", strings.Join(in.trechosEstilo, "\n\n---\n\n"))
	}
	return b.String()
}

func somar(a, b ia.Uso) ia.Uso {
	if b.Modelo == "" {
		b.Modelo = a.Modelo
	}
	return ia.Uso{
		Modelo: b.Modelo, Entrada: a.Entrada + b.Entrada, Saida: a.Saida + b.Saida, CacheLida: a.CacheLida + b.CacheLida,
		CacheEscrita: a.CacheEscrita + b.CacheEscrita, CustoCentavos: a.CustoCentavos + b.CustoCentavos,
	}
}
