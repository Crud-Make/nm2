package minutas

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// instrucoesParecer é a regra da análise (spec 056, item 6): as mesmas regras de citação da redação, com as seções fixas.
const instrucoesParecer = `Você escreve a análise de um caso para um advogado brasileiro revisar antes de usar.
Regras:
- Use só os fatos do contexto. Não invente fato, data, valor ou parte.
- Cite lei, súmula ou julgado SOMENTE se o texto exato vier do contexto (pedido, modelo ou documentos). Qualquer outra
  fundamentação vira a marcação [CONFERIR: tema] para o advogado pesquisar.
` + regraMarcadores + `
- Siga as orientações do escritório.
- Responda só com a análise, em Markdown simples, com estas seções nesta ordem, cada uma com título #:
  # Resumo, # Pontos fortes, # Pontos fracos, # Riscos, # Prazos citados (só os que aparecem no contexto; sem nenhum,
  diga isso) e # Próximos passos.`

// analisar extrai os fatos e escreve o parecer, sem a etapa de estrutura; o parecer usa a etapa de redação na tela.
func (m *Modulo) analisar(ctx context.Context, tenant, minutaID pgtype.UUID, c contextoGeracao, pl plano) (gerado, ia.Uso, error) {
	var uso ia.Uso
	fatos, err := m.etapa(ctx, tenant, minutaID, EtapaFatos, &uso, pl.pedido(instrucoesFatos, "", maxTokensRoteiro, c.caso))
	if err != nil {
		return gerado{}, uso, err
	}
	var r strings.Builder
	secao(&r, "Contexto do caso", c.caso)
	secao(&r, "Fatos extraídos", fatos)
	secao(&r, regraLegislacao, c.legislacao)
	if len(c.perguntas) > 0 {
		secao(&r, "Perguntas da tabela do lote", perguntasColunas(c.perguntas))
	}
	p := pl.pedido(instrucoesParecer+"\n"+instrucaoTamanho(pl.tamanho), orientacoes(c.insumos), pl.perfil.maxRedacao, r.String())
	texto, err := m.etapaWeb(ctx, tenant, minutaID, &uso, p, pl.web)
	return gerado{texto: texto}, uso, err
}
