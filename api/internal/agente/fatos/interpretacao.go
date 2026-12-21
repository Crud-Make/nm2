package fatos

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Motivos da conferência: curtos e sem dado pessoal, vão para a anotação interpretacao_removida.
const (
	MotivoVazia      = "vazia"
	MotivoLonga      = "longa"
	MotivoEscrita    = "escrita"
	MotivoEndereco   = "endereco"
	MotivoHash       = "hash"
	MotivoAlgarismo  = "algarismo"
	MotivoAusencia   = "ausencia"
	MotivoRecusa     = "recusa"
	MotivoData       = "data"
	MotivoExtenso    = "extenso"
	MotivoCopia      = "copia_de_titulo"
	MotivoNomeFora   = "nome_fora"
	MotivoEstado     = "estado"
	limiteTexto      = 400
	tokensCopiaTitul = 4 // mais de três termos seguidos de um título é cópia de conteúdo recuperado
)

// ConferirInterpretacao é a rede de segurança da interpretação (decisão 036, "Conferência restrita"): a regra é "não
// tem". Reprova letra fora do alfabeto do português, algarismo (salvo o ID de um item escolhido), número por extenso,
// data e prazo, ausência, recusa, hash, cópia de título, estado ou prioridade que não veio nas evidências e nome que
// não é rótulo delas.
//
// conhecidos são os valores conhecidos do domínio que o adaptador passa: nomes de pessoa, status, prioridades,
// listas, qualquer valor que a interpretação poderia afirmar. Valor conhecido que as evidências escolhidas não trazem
// reprova escrito em qualquer caixa e sem acento, inteiro ou pelo primeiro ou último termo quando esse termo é único
// entre os conhecidos (o último só com três letras ou mais). Trabalha por termos e listas, sem expressão regular.
func ConferirInterpretacao(i Interpretacao, escolhidas []Evidencia, conhecidos ...string) (ok bool, motivo string) {
	texto := strings.TrimSpace(i.Texto)
	switch {
	case texto == "":
		return false, MotivoVazia
	case utf8.RuneCountInString(texto) > limiteTexto:
		return false, MotivoLonga
	case strings.ContainsRune(texto, '@') || strings.Contains(texto, "://"):
		return false, MotivoEndereco
	case !soPortugues(texto):
		return false, MotivoEscrita
	}
	ts := semRotulo(termosDe(texto))
	if len(ts) == 0 {
		return false, MotivoVazia
	}
	c := novoConhecido(escolhidas)
	c.foraDasEvidencias(conhecidos)
	for _, conferir := range []func([]termoLido, *conhecido) string{
		conferirAusencia, conferirLocucoes, conferirTermos, conferirEstados, conferirUm, conferirCopia, conferirNomes, conferirConhecidos,
	} {
		if m := conferir(ts, c); m != "" {
			return false, m
		}
	}
	return true, ""
}

// semRotulo tira um "Leitura:" ou "Sugestão:" que o modelo tenha escrito: o rótulo é do código.
func semRotulo(ts []termoLido) []termoLido {
	if len(ts) > 1 && (ts[0].norm == "leitura" || ts[0].norm == "sugestao") && ts[0].seguinte == ':' {
		ts = ts[1:]
		ts[0].inicio = true
	}
	return ts
}

// conferirTermos olha cada termo sozinho: escrita, hash, algarismo, data e número por extenso.
func conferirTermos(ts []termoLido, c *conhecido) string {
	for k, t := range ts {
		switch {
		case !t.latino:
			return MotivoEscrita
		case c.ids[t.norm]:
			continue
		case palavrasHash[t.norm] || pareceHash(t.norm) || (t.norm == "fotografia" && k+1 < len(ts) && ts[k+1].numero):
			return MotivoHash
		case t.numero:
			return MotivoAlgarismo
		case t.maiuscula && !t.inicio:
			continue // maiúscula no meio da frase é nome ("Dias"): a regra de nomes decide pelos rótulos
		case palavrasData[t.norm]:
			return MotivoData
		case numerosExtenso[t.norm]:
			return MotivoExtenso
		}
	}
	return ""
}

// pareceHash: oito ou mais dígitos hexadecimais com algarismo, ou dez ou mais só com letras de a a f.
func pareceHash(s string) bool {
	if len(s) < 8 {
		return false
	}
	digito := false
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digito = true
		case r < 'a' || r > 'f':
			return false
		}
	}
	return digito || len(s) >= 10
}

// conferirAusencia: palavra de ausência, "não" seguido de verbo de existência ou de recusa, "sem permissão" e
// "falha técnica".
func conferirAusencia(ts []termoLido, c *conhecido) string {
	for k, t := range ts {
		if palavrasAusencia[t.norm] {
			return MotivoAusencia
		}
		prox := func(d int) string {
			if k+d < len(ts) {
				return ts[k+d].norm
			}
			return ""
		}
		switch t.norm {
		case "nao", "nunca", "jamais":
			if verbosExistencia[prox(1)] || verbosExistencia[prox(2)] {
				return MotivoAusencia
			}
			if recusaDepoisDeNao[prox(1)] || recusaDepoisDeNao[prox(2)] {
				return MotivoRecusa
			}
		case "sem":
			if m := depoisDeSem(prox(1), prox(2), c); m != "" {
				return m
			}
		case "falha":
			if prox(1) == "tecnica" {
				return MotivoRecusa
			}
		}
	}
	return ""
}

// conferirUm: "um"/"uma" só reprovam como quantidade ("tem uma", "uma só", "mais de um").
func conferirUm(ts []termoLido, _ *conhecido) string {
	for k, t := range ts {
		if t.norm != "um" && t.norm != "uma" && t.norm != "uns" && t.norm != "umas" {
			continue
		}
		if k > 0 && antesDeUm[ts[k-1].norm] {
			return MotivoExtenso
		}
		if k+1 < len(ts) && depoisDeUm[ts[k+1].norm] {
			return MotivoExtenso
		}
		if k > 1 && ts[k-1].norm == "de" && (ts[k-2].norm == "mais" || ts[k-2].norm == "menos") {
			return MotivoExtenso
		}
	}
	return ""
}

// conferirCopia: título é dado da origem, não confiável; repeti-lo por mais de três termos é seguir conteúdo
// recuperado (injeção), não interpretar.
func conferirCopia(ts []termoLido, c *conhecido) string {
	texto := make([]string, len(ts))
	for k, t := range ts {
		texto[k] = t.norm
	}
	for _, titulo := range c.titulos {
		for k := 0; k+tokensCopiaTitul <= len(titulo); k++ {
			if contemSequencia(texto, titulo[k:k+tokensCopiaTitul]) {
				return MotivoCopia
			}
		}
	}
	return ""
}

// conferirNomes: cada sequência de termos com maiúscula precisa aparecer seguida dentro de um rótulo escolhido
// ("Ana" e "Ana Souza" passam; "Ana Lima" não, mesmo com "Ana" e "Lima" em rótulos diferentes).
func conferirNomes(ts []termoLido, c *conhecido) string {
	for k := 0; k < len(ts); k++ {
		if !ts[k].maiuscula {
			continue
		}
		fim := k
		for fim+1 < len(ts) && ts[fim].colado && ts[fim+1].maiuscula {
			fim++
		}
		seq := make([]string, 0, fim-k+1)
		for j := k; j <= fim; j++ {
			seq = append(seq, ts[j].norm)
		}
		k = fim
		// Sem dicionário, a palavra que abre a frase só se distingue de nome por esta lista: na dúvida, é nome.
		if ts[k-len(seq)+1].inicio && iniciaisComuns[seq[0]] {
			seq = seq[1:]
		}
		if len(seq) > 0 && !c.rotulo(seq) {
			return MotivoNomeFora
		}
	}
	return ""
}

// depoisDeSem: "sem permissão" é recusa; "está sem responsável" nega um campo, e ausência é fato que só sai da lacuna.
// Fica a locução fixa ("sem pressa") e a referência a uma ausência que a evidência escolhida provou.
func depoisDeSem(um, dois string, c *conhecido) string {
	if recusaDepoisDeSem[um] {
		return MotivoRecusa
	}
	if artigos[um] {
		um = dois
	}
	if !locucoesSem[um] && !c.provada(um) {
		return MotivoAusencia
	}
	return ""
}

// letrasPortugues: as letras acentuadas do português; fora delas e de a-z, A-Z, a letra é de outro alfabeto ou um
// homóglifo ("ʙ", U+0299) que esconde um nome ou uma palavra proibida da comparação por termos.
const letrasPortugues = "áàâãéêíóôõúüçÁÀÂÃÉÊÍÓÔÕÚÜÇ"

// soPortugues percorre as runas: toda letra é latina básica ou do português e nenhum símbolo é proibido. Acento solto (texto já decomposto)
// não é letra e passa; a normalização tira depois.
func soPortugues(s string) bool {
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case unicode.IsLetter(r) && !strings.ContainsRune(letrasPortugues, r), simboloProibido(r):
			return false
		}
	}
	return true
}
