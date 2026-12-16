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
