package fala

import "unicode/utf8"

// Preço do gpt-realtime-2.1 em centavos de dólar por token (US$ 32, 64 e 0,40 por milhão: áudio de entrada, de saída
// e entrada em cache) e o ritmo do áudio: 1 token a cada 100 ms da pessoa e a cada 50 ms do modelo; a conversa inteira
// volta como entrada a cada resposta. Fontes: https://developers.openai.com/api/docs/pricing e
// https://developers.openai.com/api/docs/guides/voice-latency-cost (conferidos em 16/12/2026).
const (
	centavosEntradaAudio   = 32.0 * 100 / 1e6
	centavosSaidaAudio     = 64.0 * 100 / 1e6
	centavosAudioCache     = 0.40 * 100 / 1e6
	tokensPorSegundoGente  = 10
	tokensPorSegundoModelo = 20
	// caracteresPorSegundo é a fala em português em voz normal.
	caracteresPorSegundo = 15.0
)

// FalaDaSessao é um turno da conversa ao vivo como o navegador transcreveu: do modelo (Caco) ou da pessoa.
type FalaDaSessao struct {
	ID       string // a mensagem gravada na conversa; vazio antes de gravar
	DoModelo bool
	Texto    string
}

// CentavosAoVivo estima o gasto de uma sessão ao vivo pelas falas em ordem: o servidor não vê o usage da Realtime API,
// que vai só para o navegador.
// shortcut: duração tirada do tamanho do texto e sem as instruções e ferramentas; trocar pelo usage do response.done
// mandado pelo navegador se a estimativa se afastar do painel da OpenAI.
func CentavosAoVivo(falas []FalaDaSessao) float64 {
	var centavos, historico float64
	for _, f := range falas {
		segundos := float64(utf8.RuneCountInString(f.Texto)) / caracteresPorSegundo
		if !f.DoModelo {
			t := segundos * tokensPorSegundoGente
			centavos += t * centavosEntradaAudio
			historico += t
			continue
		}
		t := segundos * tokensPorSegundoModelo
		centavos += historico*centavosAudioCache + t*centavosSaidaAudio
		historico += t
	}
	return centavos
}

// UsoAoVivo é a soma do usage dos eventos response.done da sessão; as entradas incluem o que veio do cache.
// Fonte: https://developers.openai.com/api/reference/resources/realtime (RealtimeResponseUsage, conferido em 16/12/2026).
type UsoAoVivo struct {
	EntradaTexto int64 `json:"entradaTexto"`
	EntradaAudio int64 `json:"entradaAudio"`
	CacheTexto   int64 `json:"cacheTexto"`
	CacheAudio   int64 `json:"cacheAudio"`
	SaidaTexto   int64 `json:"saidaTexto"`
	SaidaAudio   int64 `json:"saidaAudio"`
}

// Texto do gpt-realtime-2.1: US$ 4 de entrada e 24 de saída por milhão; o cache de texto custa o mesmo do áudio.
const (
	centavosEntradaTexto = 4.0 * 100 / 1e6
	centavosSaidaTexto   = 24.0 * 100 / 1e6
)

// CentavosDoUso dá o custo exato da sessão; ok é falso se o uso vier incoerente (negativo ou cache maior que a entrada).
func CentavosDoUso(u UsoAoVivo) (float64, bool) {
	if u.CacheTexto < 0 || u.CacheAudio < 0 || u.SaidaTexto < 0 || u.SaidaAudio < 0 ||
		u.EntradaTexto < u.CacheTexto || u.EntradaAudio < u.CacheAudio {
		return 0, false
	}
	return float64(u.EntradaTexto-u.CacheTexto)*centavosEntradaTexto +
		float64(u.EntradaAudio-u.CacheAudio)*centavosEntradaAudio +
		float64(u.CacheTexto+u.CacheAudio)*centavosAudioCache +
		float64(u.SaidaTexto)*centavosSaidaTexto + float64(u.SaidaAudio)*centavosSaidaAudio, true
}
