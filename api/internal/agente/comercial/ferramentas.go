package comercial

import (
	"encoding/json"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Ferramentas do funil na conversa com a equipe (decisão 007: nome e descrição do x-agente da rota de origem).
var (
	ListarEtapasFunil = ia.Ferramenta{
		Nivel:     1,
		Nome:      "listar_etapas_funil",
		Descricao: "Lê as etapas do funil de vendas do escritório, na ordem, com quantos leads há em cada uma; só leitura (spec 063, origem GET /v1/etapas-funil)",
		Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
	}
	ListarLeadsDaEtapa = ia.Ferramenta{
		Nivel:     1,
		Nome:      "listar_leads_da_etapa",
		Descricao: "Lista até 200 leads de uma etapa do funil com responsável e desde quando estão nela, quem entrou por último primeiro, com o total; com temMais, os parados há mais tempo não vieram; só leitura (spec 063, origem GET /v1/funil)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["etapa"],"properties":{
			"etapa":{"type":"string","description":"nome da etapa, como foi dito"}}}`),
	}
	VerLead = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ver_lead",
		Descricao: "Acha o lead em aberto pelo nome, sem diferenciar acento, ou telefone e mostra a etapa, o responsável e desde quando está nela; quem já é cliente, foi perdido ou não é lead não aparece aqui; só leitura (spec 063, origem GET /v1/funil)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["nome"],"properties":{
			"nome":{"type":"string","maxLength":100}}}`),
	}
	ProporMoverEtapa = ia.Ferramenta{
		Nivel:     2,
		Nome:      "propor_mover_etapa",
		Descricao: "Propõe mover o lead de etapa do funil; nada grava: a pessoa confirma no cartão (spec 063 item 6, origem mover_etapa_funil)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["lead","etapa"],"properties":{
			"lead":{"type":"string","maxLength":100,"description":"nome do lead, como foi dito"},
			"etapa":{"type":"string","description":"nome da etapa de destino, como foi dito"}}}`),
	}
)

// AnalisarReuniaoVenda é a ferramenta do POST /v1/reunioes-venda/{id}/analise.
var AnalisarReuniaoVenda = ia.Ferramenta{
	Nivel:     1,
	Nome:      "analisar_reuniao_venda",
	Descricao: "Analisa a transcrição de uma reunião de venda do contato e grava resumo, pontos fortes, objeções, próximos passos e tarefas sugeridas",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["id"],"properties":{
		"id":{"type":"string","format":"uuid","description":"id da reunião de venda"}}}`),
}

// Ferramentas são só as do Comercial.
var Ferramentas = []ia.Ferramenta{ListarEtapasFunil, ListarLeadsDaEtapa, VerLead, ProporMoverEtapa, AnalisarReuniaoVenda}
