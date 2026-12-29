package atendimento

import (
	"encoding/json"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Ferramentas do Atendimento na conversa com a equipe (decisão 007: nome e descrição do x-agente da rota de origem;
// as de escrita viram proposta, spec 063 itens 6 e 7).
var (
	BuscarContato = ia.Ferramenta{
		Nivel:     1,
		Nome:      "buscar_contato",
		Descricao: "Busca contatos do escritório pelo nome ou telefone, sem diferenciar acento, até 10; temMais quando pode haver outros; só leitura (spec 063, origem buscarContatos)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["termo"],"properties":{
			"termo":{"type":"string","maxLength":100}}}`),
	}
	ListarConversas = ia.Ferramenta{
		Nivel:     1,
		Nome:      "listar_conversas",
		Descricao: "Lista até 20 conversas não arquivadas do escritório: fila (passadas para humano, esperando), minhas, automatico (com a IA) ou todas, com busca por nome ou telefone; temMais quando há outras; só leitura (spec 063, origem listarConversas)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
			"aba":{"type":"string","enum":["fila","minhas","automatico","todas"]},
			"busca":{"type":"string","maxLength":100},"soNaoLidas":{"type":"boolean"}}}`),
	}
	VerConversa = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ver_conversa",
		Descricao: "Lê uma conversa: quem atende, etiquetas, se a janela de 24 h está aberta, o resumo e as 10 últimas mensagens; temMais quando há mais antigas que não vieram; só leitura (spec 063, origem listarMensagens)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["conversaId"],"properties":{
			"conversaId":{"type":"string","format":"uuid"}}}`),
	}
	ListarAutomacoes = ia.Ferramenta{
		Nivel:     1,
		Nome:      "listar_automacoes",
		Descricao: "Lê as regras de automação do escritório e se estão ligadas; só leitura (spec 063, origem listarAutomacoes)",
		Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
	}
	ProporEtiqueta = ia.Ferramenta{
		Nivel:     2,
		Nome:      "propor_etiqueta",
		Descricao: "Propõe pôr ou tirar etiquetas da conversa; a pessoa confirma no cartão (spec 063, origem definirEtiquetas)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{` + alvo + `,
			"adicionar":{"type":"array","items":{"type":"string","maxLength":40}},
			"remover":{"type":"array","items":{"type":"string","maxLength":40}}}}`),
	}
	ProporNota = ia.Ferramenta{
		Nivel:     2,
		Nome:      "propor_nota",
		Descricao: "Propõe deixar uma nota interna para a equipe na conversa; a pessoa confirma no cartão (spec 063, origem criarNota)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["texto"],"properties":{` + alvo + `,
			"texto":{"type":"string","maxLength":4096}}}`),
	}
	ProporMensagem = ia.Ferramenta{
		Nivel:     2,
		Nome:      "propor_mensagem_ao_cliente",
		Descricao: "Propõe enviar uma mensagem de texto ao cliente na conversa, com o texto exato; só na janela de 24 h e com a conversa assumida pela pessoa; ela confirma no cartão (spec 063 item 7, origem enviarTexto)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["texto"],"properties":{` + alvo + `,
			"texto":{"type":"string","maxLength":4096}}}`),
	}
	ProporAutomacao = ia.Ferramenta{
		Nivel:     2,
		Nome:      "propor_automacao",
		Descricao: "Propõe ligar ou pausar uma regra de automação; a pessoa confirma no cartão (spec 063, origem ligarAutomacao e pausarAutomacao)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["automacaoId","ligar"],"properties":{
			"automacaoId":{"type":"string","format":"uuid"},"ligar":{"type":"boolean"}}}`),
	}
)

// alvo é a conversa da proposta: o id que listar_conversas trouxe ou o nome do contato.
const alvo = `"conversaId":{"type":"string","format":"uuid"},"contato":{"type":"string","maxLength":100}`

// Ferramentas são só as do Atendimento da equipe; nenhuma está no Turno.
var Ferramentas = []ia.Ferramenta{BuscarContato, ListarConversas, VerConversa, ListarAutomacoes,
	ProporEtiqueta, ProporNota, ProporMensagem, ProporAutomacao}
