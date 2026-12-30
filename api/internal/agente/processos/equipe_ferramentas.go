package processos

import (
	"encoding/json"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Ferramentas da conversa com a equipe (decisão 007): a do prazo em aberto vem do x-agente de GET /v1/processos/prazos;
// as outras leem as rotas da equipe (GET /v1/processos e /v1/processos/{id}) pelo que a spec 063 abre ao agente.
var (
	BuscarProcessos = ia.Ferramenta{
		Nivel:     1,
		Nome:      "buscar_processos",
		Descricao: "Acha processos do escritório pelo número (ou parte dele), pelo nome do cliente ou pela parte contrária, até 30; temMais diz que há outros; sem processo com o nome, traz o cliente que existe e as próximas audiências dele, com tipo e local; só leitura (spec 063, origem GET /v1/processos)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["busca"],"properties":{
			"busca":{"type":"string","minLength":2,"maxLength":100,"description":"só o número, o nome do cliente ou a parte contrária, sem o assunto"}}}`),
	}
	VerProcessoDaEquipe = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ver_processo",
		Descricao: "Mostra um processo pelo número, nome do cliente ou parte contrária: dados, quem responde por ele, os 5 andamentos mais novos e quantos existem, e os prazos em aberto, com o que gerou cada um; só leitura (spec 063, origem GET /v1/processos/{id})",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["processo"],"properties":{
			"processo":{"type":"string","minLength":2,"maxLength":100,"description":"só o número, o nome do cliente ou a parte contrária, sem o assunto"}}}`),
	}
	LerPrazosEmAberto = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ler_prazos_em_aberto",
		Descricao: "Lista os prazos de processo em aberto do escritório, com quem responde por cada processo: até 12 a vencer e depois até 12 vencidos, com o total e quantos já venceram; com responsavel, de, ate ou aPartirDe, só os do filtro, até 30 por vez, e continuaEm diz de onde seguir; faltamDias é quanto falta e prazoConcedido é o tamanho do prazo",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
			"responsavel":{"type":"string","maxLength":120,"description":"eu ou o nome de alguém da equipe, para vir só o prazo dos processos por que ela responde"},
			"de":{"type":"string","maxLength":10,"description":"AAAA-MM-DD, o primeiro dia do período, incluído; vazio traz também o vencido"},
			"ate":{"type":"string","maxLength":10,"description":"AAAA-MM-DD, o último dia do período, incluído; a semana vai de segunda a domingo; vazio é sem limite"},
			"aPartirDe":{"type":"integer","minimum":1,"description":"a posição do primeiro prazo: o continuaEm da resposta anterior"}}}`),
	}
	ListarParados = ia.Ferramenta{
		Nivel:     1,
		Nome:      "listar_processos_parados",
		Descricao: "Lista os processos ativos sem movimentação há mais de 31 dias, do mais parado para o menos, até 30, com o total; só leitura (spec 063, origem GET /v1/processos?parados)",
		Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
	}
	CalcularPrazo = ia.Ferramenta{
		Nivel:     1,
		Nome:      "calcular_prazo",
		Descricao: "Calcula o vencimento de um prazo processual com o passo a passo e o fundamento",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["data","forma","dias","emDiasUteis","beneficio"],"properties":{
			"data":{"type":"string","description":"AAAA-MM-DD: a data da comunicação, como a forma pede"},
			"forma":{"type":"string","enum":["djen_disponibilizacao","djen_publicacao","domicilio_consulta","domicilio_automatica","correio","oficial_justica","escrivao","edital","carta_precatoria","termo_inicial_direto"]},
			"dias":{"type":"integer","minimum":1,"maximum":3650},
			"emDiasUteis":{"type":"boolean","description":"prazo processual conta em dias úteis; material, em corridos"},
			"beneficio":{"type":"string","enum":["nenhum","fazenda","defensoria","ministerio_publico","litisconsortes"]},
			"processoEletronico":{"type":"boolean"}}}`),
	}
	ProporConcluirPrazo = ia.Ferramenta{
		Nivel:     2,
		Nome:      "propor_concluir_prazo",
		Descricao: "Propõe marcar como cumprido um prazo em aberto de um processo; nada grava até a pessoa confirmar no cartão (spec 063, origem POST /v1/prazos/{id}/cumprir)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["processo"],"properties":{
			"processo":{"type":"string","minLength":2,"maxLength":100,"description":"número, nome do cliente ou parte contrária"},
			"prazoId":{"type":"string","format":"uuid","description":"quando o processo tem mais de um prazo em aberto"}}}`),
	}
)

// FerramentasDaEquipe são só as do Processos na conversa.
var FerramentasDaEquipe = []ia.Ferramenta{BuscarProcessos, VerProcessoDaEquipe, LerPrazosEmAberto, ListarParados, CalcularPrazo, ProporConcluirPrazo}
