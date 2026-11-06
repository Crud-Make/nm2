package minutas

import (
	"context"
	"fmt"
	"strings"
)

// Estados da citação (contrato, Citacao.estado) e a marca que a citação a conferir ganha no texto.
const (
	CitacaoConferida = "conferida"
	CitacaoConferir  = "conferir"
	marcaConferir    = "[CONFERIR]"
	maxTextoCitacao  = 500
)

// Motivos de conferir, como o painel mostra.
const (
	motivoNormaDesconhecida = "norma não identificada"
	motivoForaDoAcervo      = "artigo não achado no acervo de legislação"
	motivoTextoNaoBate      = "o texto citado não bate com o do acervo"
	motivoJurisprudencia    = "jurisprudência fora dos documentos do contexto"
)

// citacaoConferida é a citação com o resultado da verificação, como vai para citacoes_minuta.
type citacaoConferida struct {
	citacao
	estado, motivo string
}

// conferirCitacoes extrai as citações do documento, lê os artigos no acervo, decide cada uma e põe [CONFERIR] depois
// das que não passaram; contexto é o texto dos documentos, onde a jurisprudência citada tem de estar.
func conferirCitacoes(ctx context.Context, ler LeitorArtigos, doc *No, contexto string) ([]citacaoConferida, error) {
	porBloco := map[*No][]citacao{}
	var escolhidos []ArtigoEscolhido
	blocos := blocosDeTexto(doc)
	for _, b := range blocos {
		cs := extrairCitacoes(textoDoBloco(*b))
		porBloco[b] = cs
		for _, c := range cs {
			if c.tipo == CitacaoLei && c.norma != "" {
				escolhidos = append(escolhidos, ArtigoEscolhido{Norma: c.norma, Numero: c.numero})
			}
		}
	}
	acervo, err := lerAcervo(ctx, ler, escolhidos)
	if err != nil {
		return nil, err
	}
	ctxNorm := normalizado(contexto)
	vistas := map[string]bool{}
	var saida []citacaoConferida
	for _, b := range blocos {
		for _, c := range porBloco[b] {
			c.texto = string([]rune(c.texto)[:min(len([]rune(c.texto)), maxTextoCitacao)])
			r := decidir(c, acervo, ctxNorm)
			if r.estado == CitacaoConferir {
				marcarConferir(b, c.texto) // em todo bloco onde aparece; só a lista de citacoes_minuta deduplica
			}
			if !vistas[c.texto] {
				vistas[c.texto] = true
				saida = append(saida, r)
			}
		}
	}
	return saida, nil
}

// lerAcervo devolve o texto normalizado de cada artigo achado, pela chave norma|numero.
func lerAcervo(ctx context.Context, ler LeitorArtigos, escolhidos []ArtigoEscolhido) (map[string]string, error) {
	acervo := map[string]string{}
	if len(escolhidos) == 0 || ler == nil {
		return acervo, nil
	}
	lidos, err := ler(ctx, escolhidos)
	if err != nil {
		return nil, fmt.Errorf("ler artigos citados: %w", err)
	}
	for _, l := range lidos {
		acervo[l.Norma+"|"+l.Numero] += " " + normalizado(l.Texto)
	}
	return acervo, nil
}

// decidir: lei achada (e o texto entre aspas, se houver, dentro do artigo) é conferida; jurisprudência só quando está
// nos documentos do contexto.
func decidir(c citacao, acervo map[string]string, contexto string) citacaoConferida {
	r := citacaoConferida{citacao: c, estado: CitacaoConferir}
	if c.tipo == CitacaoJurisprudencia {
		if strings.Contains(contexto, normalizado(c.texto)) {
			r.estado = CitacaoConferida
		} else {
			r.motivo = motivoJurisprudencia
		}
		return r
	}
	texto, achou := acervo[c.norma+"|"+c.numero]
	switch {
	case c.norma == "":
		r.motivo = motivoNormaDesconhecida
	case !achou:
		r.motivo = motivoForaDoAcervo
	case c.aspas != "" && !strings.Contains(texto, normalizado(c.aspas)):
		r.motivo = motivoTextoNaoBate
	default:
		r.estado = CitacaoConferida
	}
	return r
}

// marcarConferir põe [CONFERIR] logo depois da citação; a que já tem a marca não ganha outra.
func marcarConferir(b *No, texto string) {
	if strings.Contains(textoDoBloco(*b), texto+" "+marcaConferir) {
		return
	}
	trocarNoBloco(b, texto, texto+" "+marcaConferir)
}
