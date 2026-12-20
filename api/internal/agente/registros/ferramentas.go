package registros

import (
	"encoding/json"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// esquemaConsulta são as propriedades do schema ConsultaRegistros do contrato (fechado, additionalProperties false).
const esquemaConsulta = `"entidade":{"type":"string","enum":["clickup_tarefa"]},
"base":{"type":"string","enum":["historico","atual"]},
"fotografiaId":{"type":"string","format":"uuid","description":"vazio: a fotografia de referência"},
"filtros":{"type":"object","additionalProperties":false,"properties":{
	"espacos":{"type":"array","maxItems":20,"items":{"type":"string","maxLength":200}},
	"pastas":{"type":"array","maxItems":20,"items":{"type":"string","maxLength":200}},
	"listas":{"type":"array","maxItems":20,"items":{"type":"string","maxLength":200}},
	"status":{"type":"array","maxItems":20,"items":{"type":"string","maxLength":200}},
	"prioridades":{"type":"array","maxItems":20,"items":{"type":"string","maxLength":200}},
	"responsaveis":{"type":"array","maxItems":20,"items":{"type":"string","maxLength":200}},
	"situacaoResponsaveis":{"type":"array","items":{"type":"string","enum":["com_responsavel","lista_vazia","nulo"]}},
	"situacaoPrazo":{"type":"array","items":{"type":"string","enum":["valido","nulo","texto_nao_data"]}},
	"prazo":{"type":"object","additionalProperties":false,"properties":{"de":{"type":"string","format":"date"},"ate":{"type":"string","format":"date"}}},
	"inicio":{"type":"object","additionalProperties":false,"properties":{"de":{"type":"string","format":"date"},"ate":{"type":"string","format":"date"}}},
	"arquivada":{"type":"array","maxItems":20,"items":{"type":"string","maxLength":200}},
	"validacaoOperacional":{"type":"array","maxItems":20,"items":{"type":"string","maxLength":200}},
	"ids":{"type":"array","maxItems":100,"items":{"type":"string","minLength":1,"maxLength":40}}}},
"agruparPor":{"type":"string","enum":["espaco","pasta","lista","status","prioridade","responsavel","situacao_prazo","mes_prazo","validacao_operacional"]}`

// Ferramentas do domínio registros (spec 094, "Agente integrado"): nível 1, só leitura; descrições iguais ao x-agente.
var (
	ContarRegistros = ia.Ferramenta{
		Nivel:     1,
		Nome:      "contar_registros",
		Descricao: "Conta registros por IDs distintos, com filtros validados e agrupamento opcional, só no que a pessoa pode ver; devolve fotografia e assinatura; só leitura",
		Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"required":["entidade"],"properties":{` + esquemaConsulta + `}}`),
	}
	ListarRegistros = ia.Ferramenta{
		Nivel:     1,
		Nome:      "listar_registros",
		Descricao: "Lista registros com filtros validados, até 50 por página, com a origem de cada um; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["entidade"],"properties":{` + esquemaConsulta + `,
"ordenar":{"type":"string","enum":["linha","prazo","id"]},
"cursor":{"type":"string","maxLength":1000},
"tamanho":{"type":"integer","minimum":1,"maximum":50}}}`),
	}
	ValoresDosFiltros = ia.Ferramenta{
		Nivel:     1,
		Nome:      "valores_dos_filtros",
		Descricao: "Valores de espaço, lista, status, prioridade e responsável que a pessoa pode ver, com contagem, para resolver nomes sem chute; só leitura",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["entidade"],"properties":{
"entidade":{"type":"string","enum":["clickup_tarefa"]},
"base":{"type":"string","enum":["historico","atual"]},
"fotografiaId":{"type":"string","format":"uuid"}}}`),
	}
	ReconciliarFotografia = ia.Ferramenta{
		Nivel:     1,
		Nome:      "reconciliar_fotografia",
		Descricao: "Cruza por ID a fotografia histórica do ClickUp com as tarefas importadas no NM e o acervo e explica cada divergência pela causa registrada; só leitura, só direção",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["fotografiaId"],"properties":{
"fotografiaId":{"type":"string","format":"uuid"},
"categoria":{"type":"string","enum":["em_todos","so_historico","fora_do_historico","metadado_divergente"]},
"cursor":{"type":"string","maxLength":1000},
"tamanho":{"type":"integer","minimum":1,"maximum":100}}}`),
	}
	// RastrearFotografia é só do agente (sem rota HTTP nem x-agente no contrato): devolve ao admin o rastreio da
	// fotografia (id e sha256); a outro papel o código recusa (rastrear.go).
	RastrearFotografia = ia.Ferramenta{
		Nivel:     1,
		Nome:      "rastrear_fotografia",
		Descricao: "Rastreio da fotografia histórica (id, sha256 e estado) para conferir a integridade; só leitura, só direção",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
"fotografiaId":{"type":"string","format":"uuid","description":"vazio: a fotografia de referência"}}}`),
	}
)
