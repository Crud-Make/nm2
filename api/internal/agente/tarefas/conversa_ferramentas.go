package tarefas

import (
	"encoding/json"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Ferramentas da conversa com a equipe (decisão 007: nome e descrição do x-agente da rota de origem).
var (
	ListarListas = ia.Ferramenta{
		Nivel:     1,
		Nome:      "listar_listas",
		Descricao: "Lista os espaços, pastas e listas do ClickNM que a pessoa que pergunta pode ver; só leitura (spec 057, origem 055-A1)",
		Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
	}
	ListarTarefasDaLista = ia.Ferramenta{
		Nivel:     1,
		Nome:      "listar_tarefas_da_lista",
		Descricao: "Lista as tarefas de uma lista do ClickNM, abertas ou fechadas, com responsável, prazo e status; só leitura (spec 057, origem 055-A1)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["listaId"],"properties":{
			"listaId":{"type":"string","format":"uuid"},"incluirFechadas":{"type":"boolean"},
			"pagina":{"type":"integer","minimum":1}}}`),
	}
	VerStatusDaLista = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ver_status_da_lista",
		Descricao: "Mostra os status de uma lista, pasta ou espaço do ClickNM e o grupo de cada um; só leitura (spec 057, origem 055-A1)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["donoTipo","id"],"properties":{
			"donoTipo":{"type":"string","enum":["espaco","pasta","lista"]},"id":{"type":"string","format":"uuid"}}}`),
	}
	VerLigacao = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ver_ligacao",
		Descricao: "Lê o parecer de uma ligação (resumo, o que foi prometido, pontos de atenção) do escritório de quem pergunta; só leitura (spec 057, origem 050)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["id"],"properties":{
			"id":{"type":"string","format":"uuid"}}}`),
	}
	CriarTarefaPelaConversa = ia.Ferramenta{
		Nivel:     3,
		Nome:      "criar_tarefa_pela_conversa",
		Descricao: "Cria a tarefa que a pessoa da equipe pediu pela conversa (responsável, prazo, descrição); faltando dado vira proposta que a pessoa confirma no cartão, completa cria direto com origem agente_interno (spec 057, origem 055 item 67)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
			"descricao":{"type":"string","maxLength":500},
			"responsavel":{"type":"string","description":"nome da pessoa da equipe, como foi dito; se é para quem está pedindo, o nome da conta dela"},
			"prazo":{"type":"string","description":"AAAA-MM-DD, ou AAAA-MM-DDTHH:MM com hora, no horário de Brasília"},
			"prioridade":{"type":"string","enum":["baixa","media","alta","urgente"]},
			"listaId":{"type":"string","format":"uuid"}}}`),
	}
)

// FerramentasDaConversa são só as do Tarefas na conversa; nenhuma está no Turno.
var FerramentasDaConversa = []ia.Ferramenta{ListarListas, ListarTarefasDaLista, VerStatusDaLista, VerLigacao, CriarTarefaPelaConversa,
	AtribuirResponsavel, CriarPrazo, VincularTarefaAPasta}
