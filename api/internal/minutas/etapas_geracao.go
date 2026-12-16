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

// instrucoesEstruturaFlexivel: na aderência Flexível a estrutura sai do caso e do pedido; o modelo dá só o estilo.
const instrucoesEstruturaFlexivel = `Você monta o esqueleto de uma peça jurídica brasileira: seções, pedidos e fecho, com uma linha dizendo o que vai
em cada seção. Monte a estrutura a partir do caso e do pedido; o modelo de peça do escritório é só referência de estilo
(tom, vocabulário, forma), não de estrutura. Não redija a peça.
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

// plano é como a geração roda: o perfil do esforço, o tamanho e, na Planejada, o roteiro (spec 056, itens 7 a 9).
type plano struct {
	perfil    perfil
	tamanho   string
	planejada bool
	flexivel  bool          // aderência Flexível: o modelo é só referência de estilo (spec 056, item 13)
	aprovado  []ItemRoteiro // roteiro aprovado: a geração pula fatos e estrutura e só redige
	web       *pesquisa     // pesquisa web pedida (spec 056, item 19): só a redação usa
}

// pedido monta a chamada com o modelo e o esforço do perfil.
func (pl plano) pedido(estavel, volatil string, maxTokens int, texto string) ia.Pedido {
	return ia.Pedido{
		Modelo: pl.perfil.modelo, Esforco: pl.perfil.esforco, Estavel: estavel, Volatil: volatil, MaxTokens: maxTokens,
		Mensagens: usuario(texto),
	}
}

// gerado é a redação ou, na Planejada antes de aprovar, o roteiro (ainda com os marcadores).
type gerado struct {
	texto   string
	roteiro string
}

// etapas roda fatos, estrutura e a redação (ou o roteiro, na Planejada), gravando a etapa antes de cada chamada.
func (m *Modulo) etapas(ctx context.Context, tenant, minutaID pgtype.UUID, c contextoGeracao, pl plano) (gerado, ia.Uso, error) {
	var uso ia.Uso
	var r strings.Builder
	secao(&r, "Contexto do caso", c.caso)
	if pl.aprovado != nil {
		secao(&r, "Roteiro aprovado pelo advogado: siga estes itens, nesta ordem", c.anon.tarjar(textoRoteiro(pl.aprovado)))
		texto, err := m.redigir(ctx, tenant, minutaID, c, pl, &uso, r.String())
		return gerado{texto: texto}, uso, err
	}
	fatos, estrutura, err := m.planejar(ctx, tenant, minutaID, c, pl, &uso)
	if err != nil {
		return gerado{}, uso, err
	}
	secao(&r, "Fatos extraídos", fatos)
	secao(&r, "Estrutura da peça", estrutura)
	if pl.planejada {
		roteiro, err := m.etapa(ctx, tenant, minutaID, EtapaEstrutura, &uso, pl.pedido(instrucoesRoteiro, "", maxTokensMinuta, r.String()))
		return gerado{roteiro: roteiro}, uso, err
	}
	texto, err := m.redigir(ctx, tenant, minutaID, c, pl, &uso, r.String())
	return gerado{texto: texto}, uso, err
}

// planejar extrai os fatos e monta a estrutura da peça.
func (m *Modulo) planejar(ctx context.Context, tenant, minutaID pgtype.UUID, c contextoGeracao, pl plano, uso *ia.Uso) (string, string, error) {
	fatos, err := m.etapa(ctx, tenant, minutaID, EtapaFatos, uso, pl.pedido(instrucoesFatos, "", maxTokensRoteiro, c.caso))
	if err != nil {
		return "", "", err
	}
	var e strings.Builder
	secao(&e, "Pedido e caso", c.caso)
	secao(&e, "Fatos extraídos", fatos)
	instrucoes, titulo := instrucoesEstrutura, "Modelo de peça do escritório"
	if pl.flexivel {
		instrucoes, titulo = instrucoesEstruturaFlexivel, "Modelo de peça do escritório (só referência de estilo)"
	}
	secao(&e, titulo, c.estrutura)
	estrutura, err := m.etapa(ctx, tenant, minutaID, EtapaEstrutura, uso, pl.pedido(instrucoes, "", maxTokensRoteiro, e.String()))
	return fatos, estrutura, err
}

// redigir escreve a minuta com a regra de extensão do tamanho (item 8) e o teto do esforço.
func (m *Modulo) redigir(ctx context.Context, tenant, minutaID pgtype.UUID, c contextoGeracao, pl plano, uso *ia.Uso, texto string) (string, error) {
	var b strings.Builder
	b.WriteString(texto)
	secao(&b, regraLegislacao, c.legislacao)
	secao(&b, regraJurimetria, c.jurimetria)
	p := pl.pedido(instrucoesMinuta+"\n"+instrucaoTamanho(pl.tamanho), orientacoes(c.insumos), pl.perfil.maxRedacao, b.String())
	return m.etapaWeb(ctx, tenant, minutaID, uso, p, pl.web)
}

// etapa grava a etapa e chama o modelo fora de transação (o ia.Anthropic põe o prazo de 120 s); a falha da IA vira
// motivoFalha com a etapa.
func (m *Modulo) etapa(ctx context.Context, tenant, minutaID pgtype.UUID, etapa string, uso *ia.Uso, p ia.Pedido) (string, error) {
	r, err := m.etapaResposta(ctx, tenant, minutaID, etapa, uso, p)
	return r.Texto, err
}

// etapaResposta é a etapa devolvendo a resposta inteira (as citações da pesquisa web).
func (m *Modulo) etapaResposta(ctx context.Context, tenant, minutaID pgtype.UUID, etapa string, uso *ia.Uso, p ia.Pedido) (ia.Resposta, error) {
	n, err := db.New(m.pool).MarcarEtapa(ctx, db.MarcarEtapaParams{
		Etapa: pgtype.Text{String: etapa, Valid: true}, TenantID: tenant, ID: minutaID,
	})
	if err != nil {
		return ia.Resposta{}, fmt.Errorf("marcar etapa %s: %w", etapa, err)
	}
	if n == 0 {
		return ia.Resposta{}, errParou
	}
	r, err := m.modelo.Conversar(ctx, p)
	*uso = somar(*uso, r.Uso)
	m.gastarIA(ctx, tenant, r.Uso)
	if motivo, ok := motivoIA(err); ok {
		return ia.Resposta{}, motivoFalha(fmt.Sprintf("%s (etapa: %s)", motivo, rotuloEtapa[etapa]))
	}
	if err != nil {
		return ia.Resposta{}, fmt.Errorf("chamar modelo na etapa %s: %w", etapa, err)
	}
	if motivo, ok := respostaIncompleta(r); ok {
		return ia.Resposta{}, motivoFalha(fmt.Sprintf("%s (etapa: %s)", motivo, rotuloEtapa[etapa]))
	}
	return r, nil
}

func usuario(texto string) []ia.Mensagem {
	return []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: texto}}
}

// orientacoes junta habilidades, orientação do modelo, o perfil de escrita e os trechos do estilo do advogado, já
// tarjados com os nomes de terceiros (tarjarTodos).
func orientacoes(in insumos) string {
	var b strings.Builder
	secao(&b, "Orientações do escritório", strings.Join(in.orientacoes, "\n"))
	if in.estilo == EstiloPerfil {
		secao(&b, "Perfil de escrita", in.perfil)
	}
	if in.estilo != EstiloNeutro {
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
		CacheEscrita: a.CacheEscrita + b.CacheEscrita, BuscasWeb: a.BuscasWeb + b.BuscasWeb, CustoCentavos: a.CustoCentavos + b.CustoCentavos,
	}
}

// regraJurimetria: os números são só do escritório e servem de contexto, não de argumento citado como fonte.
const regraJurimetria = "Jurimetria dos processos do próprio escritório (contexto interno; não cite como fonte nem " +
	"invente número que não esteja aqui)"
