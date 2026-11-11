package agente

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

// Tetos da leitura: o modelo vê até 2.000 caracteres do texto (spec 026, cenário 20); prazo de 1 a 180 dias (cenário 7).
const (
	maxTextoLeitura = 2000
	maxResumoLeitor = 1000
	maxPartes       = 10
	maxCPFs         = 5
	maxDiasPrazo    = 180
)

// formatoLeitura fica no fim do sistema estável: o formato da saída não depende do escritório.
const formatoLeitura = `
Responda só com um JSON, sem texto antes ou depois, neste formato:
{"descartar": false, "entendeu": true, "tipo": "despacho", "resumoEquipe": "...", "resumoCliente": "...",
 "prazo": {"dias": 15, "corrido": false}, "partes": ["Nome Completo"]}
tipo é um de: decisao, despacho, sentenca, acordao, audiencia_marcada, intimacao, juntada, outro.
descartar é true só para aviso de sistema. entendeu é false se o texto não deixa claro o que aconteceu.
prazo é null quando o texto não diz o número de dias.`

// tiposDaLeitura é a lista fechada do contrato (LeituraMovimentacao.tipo).
var tiposDaLeitura = []string{"decisao", "despacho", "sentenca", "acordao", "audiencia_marcada", "intimacao", "juntada", "outro"}

// cpfNoTexto pega CPF com ou sem pontuação; o dígito verificador é conferido depois (contato.CPFValido).
var cpfNoTexto = regexp.MustCompile(`\b\d{3}\.?\d{3}\.?\d{3}-?\d{2}\b`)

// leituraDoModelo é o JSON que o Leitor devolve.
type leituraDoModelo struct {
	Descartar     bool   `json:"descartar"`
	Entendeu      bool   `json:"entendeu"`
	Tipo          string `json:"tipo"`
	ResumoEquipe  string `json:"resumoEquipe"`
	ResumoCliente string `json:"resumoCliente"`
	Prazo         *struct {
		Dias    int  `json:"dias"`
		Corrido bool `json:"corrido"`
	} `json:"prazo"`
	Partes []string `json:"partes"`
}

// pedidoDaLeitura monta o pedido sem ferramentas: o Leitor não fala com ninguém (cenário 27).
func pedidoDaLeitura(instrucoes, texto string) ia.Pedido {
	return ia.Pedido{
		Modelo:    ia.ModeloRapido,
		Estavel:   instrucoes + "\n" + formatoLeitura,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "Texto da movimentação:\n" + cortar(texto, maxTextoLeitura)}},
		MaxTokens: 1024,
	}
}

// lerLeitura aceita o JSON mesmo cercado de texto ou de bloco de código.
func lerLeitura(texto string) (leituraDoModelo, bool) {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return leituraDoModelo{}, false
	}
	var l leituraDoModelo
	if json.Unmarshal([]byte(texto[ini:fim+1]), &l) != nil {
		return leituraDoModelo{}, false
	}
	return l, true
}

// conferirLeitura é a conferência do servidor (cenários 25 e 26): tipo fora da lista ou resumo vazio vira "a conferir",
// e o prazo só fica se o número de dias está escrito no texto.
func conferirLeitura(l leituraDoModelo, texto string, uso ia.Uso) processo.NovaLeitura {
	r := processo.NovaLeitura{
		Situacao: processo.LeituraAConferir, Modelo: uso.Modelo,
		TokensEntrada: uso.Entrada, TokensSaida: uso.Saida, CustoCentavos: uso.CustoCentavos,
	}
	equipe := cortar(strings.TrimSpace(l.ResumoEquipe), maxResumoLeitor)
	cliente := cortar(strings.TrimSpace(l.ResumoCliente), maxResumoLeitor)
	if !l.Entendeu || !slices.Contains(tiposDaLeitura, l.Tipo) || equipe == "" || cliente == "" {
		return r
	}
	r.Situacao, r.Tipo, r.ResumoEquipe, r.ResumoCliente = processo.LeituraLida, l.Tipo, equipe, cliente
	if l.Prazo != nil && diasEscritos(texto, l.Prazo.Dias) {
		r.Prazo = &processo.PrazoLido{Dias: l.Prazo.Dias, Corrido: l.Prazo.Corrido && strings.Contains(strings.ToLower(texto), "corrido")}
	}
	return r
}

// diasEscritos confere que o texto diz "N dias" ou "N (extenso) dias": prazo deduzido é descartado (cenário 7).
func diasEscritos(texto string, dias int) bool {
	if dias < 1 || dias > maxDiasPrazo {
		return false
	}
	padrao := `(?i)(^|[^\d])0*` + strconv.Itoa(dias) + `\s*(\([^)]{1,40}\)\s*)?dias?\b`
	return regexp.MustCompile(padrao).MatchString(texto)
}

// cpfsDoTexto devolve os CPFs válidos do texto, sem repetir; nunca vão a log nem ao banco puros.
func cpfsDoTexto(texto string) []string {
	var cpfs []string
	for _, c := range cpfNoTexto.FindAllString(texto, -1) {
		if contato.CPFValido(c) && !slices.Contains(cpfs, c) && len(cpfs) < maxCPFs {
			cpfs = append(cpfs, c)
		}
	}
	return cpfs
}

// partesDoModelo apara os nomes e tira os vazios, os repetidos e os que não estão escritos no texto: o texto é de
// fora, e um nome que o modelo inventou levaria o andamento a outra pessoa (cenário 29a).
func partesDoModelo(partes []string, texto string) []string {
	noTexto := " " + normalizada(texto) + " "
	var saida []string
	for _, p := range partes {
		p = strings.Join(strings.Fields(p), " ")
		escrito := normalizada(p) != "" && strings.Contains(noTexto, " "+normalizada(p)+" ")
		if escrito && len(saida) < maxPartes && !slices.Contains(saida, p) {
			saida = append(saida, cortar(p, maxNome))
		}
	}
	return saida
}
