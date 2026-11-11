package bi

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Crud-Make/nm2/back/internal/funil"
)

// instrucaoLeitura é escrita a partir da intenção do item 9 da spec 039, não copiada do NM ONE.
const instrucaoLeitura = `Você escreve, em português do Brasil, a leitura semanal do painel de um escritório de advocacia.
Quem lê é o dono do escritório: não é técnico e lê com pressa.

Você recebe os números da semana já contados pelo sistema. Responda só com um objeto JSON, sem nada antes ou depois:
{"titulo": "6 a 10 palavras que resumem a semana", "leitura": "2 a 4 frases", "destaque": "uma frase sobre a única coisa que pede atenção, ou null"}

Regras:
- Use só os números recebidos. Não invente, não estime e não deduza número que não veio.
- Bloco marcado como "ainda não disponível" não existe para você: não comente nem conclua nada dele.
- Não dê conselho jurídico nem opinião sobre casos.
- Não elogie à toa: semana fraca é dita fraca.
- Não repita a tabela em texto; diga o que os números querem dizer na prática, comparando com a semana anterior quando fizer sentido.
- Número estranho (quase nenhuma resposta, muita gente sem resposta) é possível falha de registro, não fato consumado.
- Se uma comparação vier marcada como não comparável, não compare.`

// resumoDaSemana é o que vai ao provedor: só contagens, nunca nome nem texto de mensagem (item 9).
func resumoDaSemana(r Relatorio) string {
	m := r.Movimento
	linhas := []string{
		"Semana de " + r.Inicio + " a " + r.Fim,
		"",
		fmt.Sprintf("Contatos novos: %d (semana anterior: %d)", m.ContatosNovos, m.ContatosNovosAntes),
		fmt.Sprintf("Mensagens recebidas: %d (anterior: %d)", m.Recebidas, m.RecebidasAntes),
		fmt.Sprintf("Respostas do escritório: %d (anterior: %d)", m.Enviadas, m.EnviadasAntes),
		fmt.Sprintf("Conversas movimentadas: %d", m.ConversasAtivas),
		"",
		fmt.Sprintf("Ficaram sem resposta: %d", len(r.Atencao.SemResposta)),
		fmt.Sprintf("Perguntaram do processo: %d", len(r.Atencao.DuvidaAberta)),
		fmt.Sprintf("Prometeram pagar e a data passou: %d", len(r.Atencao.PagamentoAtrasado)),
		fmt.Sprintf("Reclamaram nos últimos 30 dias, sem resposta depois: %d", len(r.Atencao.Reclamaram)),
		"",
		linhaFunil(r.Funil),
		"",
		fmt.Sprintf("Fatos anotados pela IA na semana: %d", r.FatosTotal),
	}
	for _, f := range r.Fatos {
		linhas = append(linhas, fmt.Sprintf("- %s: %d", f.Tipo, f.Total))
	}
	return strings.Join(linhas, "\n")
}

func linhaFunil(f *funil.Resumo) string {
	if f == nil {
		return "Funil: ainda não disponível"
	}
	return fmt.Sprintf("Contratos fechados: %d (anterior: %d); em andamento: %d; parados no Lead novo: %d",
		f.Fecharam, f.FecharamAntes, f.EmAndamento, f.ParadosNoTopo)
}

// Leitura é o texto da IA sobre os números (item 9).
type Leitura struct {
	Titulo   string  `json:"titulo"`
	Leitura  string  `json:"leitura"`
	Destaque *string `json:"destaque"`
}

// lerResposta tira o JSON do texto do modelo, tolerando cerca de código em volta; sem título ou leitura é recusa.
func lerResposta(texto string) (Leitura, bool) {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return Leitura{}, false
	}
	var l Leitura
	if json.Unmarshal([]byte(texto[ini:fim+1]), &l) != nil {
		return Leitura{}, false
	}
	l.Titulo, l.Leitura = strings.TrimSpace(l.Titulo), strings.TrimSpace(l.Leitura)
	if l.Destaque != nil && strings.TrimSpace(*l.Destaque) == "" {
		l.Destaque = nil
	}
	return l, l.Titulo != "" && l.Leitura != ""
}
