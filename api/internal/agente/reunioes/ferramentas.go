package reunioes

import (
	"encoding/json"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Ferramentas da Agenda na conversa com a equipe (decisão 007: nome e descrição do x-agente da rota de origem).
var (
	ListarReunioesDoPeriodo = ia.Ferramenta{
		Nivel:     1,
		Nome:      "listar_reunioes_do_periodo",
		Descricao: "Lê até 50 reuniões marcadas na conversa do cliente num período (hoje, amanhã, a semana), com o cliente e o link da conversa; atendimento marcado pelo link e audiência não entram; temMais quando pode haver outras; só leitura (spec 063, origem listar_reunioes)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["de","ate"],"properties":{
			"de":{"type":"string","description":"AAAA-MM-DD, primeiro dia, horário de Brasília"},
			"ate":{"type":"string","description":"AAAA-MM-DD, último dia (incluído), no máximo 31 dias depois de de"}}}`),
	}
	LerHorariosLivres = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ler_horarios_livres",
		Descricao: "Lê até 3 exemplos de horário livre na agenda do escritório para oferecer ao cliente, um por dia primeiro, no máximo 14 dias à frente; não é a lista de todos",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
			"de":{"type":"string","format":"date-time","description":"padrão: agora + 2 h"},
			"ate":{"type":"string","format":"date-time","description":"padrão e máximo: 14 dias"},
			"usuarioId":{"type":"string","format":"uuid","description":"com a pessoa: usa o horário de trabalho dela, se tiver (senão o padrão)"}}}`),
	}
	ProporMarcarReuniao = ia.Ferramenta{
		Nivel:     2,
		Nome:      "propor_marcar_reuniao",
		Descricao: "Propõe marcar na agenda do escritório, no horário dito, a reunião com o cliente que já tem conversa; a pessoa confirma no cartão (spec 063, origem marcar_reuniao)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["cliente","inicio"],"properties":{
			"cliente":{"type":"string","description":"nome do cliente, como foi dito"},
			"inicio":{"type":"string","description":"AAAA-MM-DDTHH:MM no horário de Brasília"}}}`),
	}
	ProporDesmarcarReuniao = ia.Ferramenta{
		Nivel:     2,
		Nome:      "propor_desmarcar_reuniao",
		Descricao: "Propõe desmarcar a reunião marcada com o cliente nos próximos 12 meses; havendo mais de uma, pergunta qual; a pessoa confirma no cartão (spec 063, origem desmarcar_reuniao)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["cliente"],"properties":{
			"cliente":{"type":"string","description":"nome do cliente, como foi dito"}}}`),
	}
)

// Ferramentas são só as da Agenda.
var Ferramentas = []ia.Ferramenta{ListarReunioesDoPeriodo, LerHorariosLivres, ProporMarcarReuniao, ProporDesmarcarReuniao}
