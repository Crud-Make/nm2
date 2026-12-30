package equipe

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Desconhecida é o nome registrado no lugar do que o modelo chamou fora das ferramentas dadas: o nome vem do modelo e,
// por injeção de prompt, poderia carregar texto da pergunta para a auditoria e o log.
const Desconhecida = "desconhecida"

// ErrSemResposta é o modelo que ainda chamava ferramenta quando os passos acabaram.
var ErrSemResposta = errors.New("equipe: o modelo não respondeu dentro dos passos")

const semMaisPassos = "\n\nNão dá para consultar mais nada: responda agora com o que já foi lido e diga o que ficou sem ver."

// Laco roda o modelo com as ferramentas dadas até a resposta final ou maxPassos; devolve texto, uso somado e nomes das
// ferramentas usadas.
func Laco(ctx context.Context, m ia.Modelo, p ia.Pedido, chamar func(context.Context, ia.Chamada) ia.Resultado, maxPassos int) (string, ia.Uso, []string, error) {
	texto, _, uso, usadas, err := LacoAte(ctx, m, p, chamar, maxPassos, "")
	return texto, uso, usadas, err
}

// LacoAte é o Laco que também termina quando o modelo chama a ferramenta fim (decisão 036, o responder), sem uma volta
// a mais: devolve a entrada da primeira chamada dela (nil se o modelo terminou em texto). As outras chamadas do mesmo
// passo rodam antes de terminar, para o resultado delas existir; fim vazio é o Laco de sempre.
func LacoAte(ctx context.Context, m ia.Modelo, p ia.Pedido, chamar func(context.Context, ia.Chamada) ia.Resultado, maxPassos int, fim string) (string, []byte, ia.Uso, []string, error) {
	var uso ia.Uso
	var usadas []string
	if pt := DoPortao(ctx); pt != nil && pt.Modelo != nil {
		m = pt.Modelo
	}
	for i := range maxPassos {
		if fim == "" && i > 0 && i == maxPassos-1 && len(p.Ferramentas) > 0 { // mais uma busca aqui deixaria a pessoa sem resposta
			p.Ferramentas, p.Volatil = nil, p.Volatil+semMaisPassos
		}
		r, err := m.Conversar(ctx, p)
		somar(&uso, r.Uso)
		if err != nil {
			return "", nil, uso, usadas, fmt.Errorf("conversar com o modelo: %w", err)
		}
		if len(r.Chamadas) == 0 {
			return r.Texto, nil, uso, usadas, nil
		}
		// A mensagem bruta leva o raciocínio do modelo de volta intacto entre as chamadas de ferramenta.
		p.Mensagens = append(p.Mensagens, r.Mensagem())
		resultados, entradaFim := passo(ctx, p.Ferramentas, r.Chamadas, chamar, fim, &usadas)
		if entradaFim != nil {
			return r.Texto, entradaFim, uso, usadas, nil
		}
		p.Mensagens = append(p.Mensagens, ia.Mensagem{Papel: ia.PapelUsuario, Resultados: resultados})
	}
	return "", nil, uso, usadas, ErrSemResposta
}

// passo roda as chamadas de uma volta e devolve a entrada da primeira chamada fim que passou pelo portão; a segunda
// fim do mesmo passo é ignorada e vai para o log (vale a primeira, decisão 036).
func passo(ctx context.Context, fs []ia.Ferramenta, cs []ia.Chamada, chamar func(context.Context, ia.Chamada) ia.Resultado, fim string, usadas *[]string) ([]ia.Resultado, []byte) {
	resultados := make([]ia.Resultado, len(cs))
	var entradaFim []byte
	var wg sync.WaitGroup
	var vagas chan struct{} // nil: uma chamada por vez
	if pt := DoPortao(ctx); pt != nil && pt.Juntas > 1 {
		vagas = make(chan struct{}, pt.Juntas)
	}
	for i, c := range cs {
		if nome := nomeDada(fs, c.Nome); !slices.Contains(*usadas, nome) {
			*usadas = append(*usadas, nome)
		}
		r, barrada := barrar(ctx, fs, c) // nível e suspensão no código, antes do dono (spec 092)
		switch {
		case !barrada && fim != "" && c.Nome == fim && entradaFim != nil:
			slog.InfoContext(ctx, "agente_interno.laco", "ferramenta", fim, "resultado", "fim_repetido_ignorado")
		case !barrada && fim != "" && c.Nome == fim:
			entradaFim = append([]byte{}, c.Entrada...) // nunca nil: entrada vazia também encerra
		case !barrada && vagas != nil:
			wg.Go(func() {
				vagas <- struct{}{}
				defer func() { <-vagas }()
				resultados[i] = chamar(ctx, c)
				resultados[i].ChamadaID = c.ID
				Leu(ctx, c, resultados[i])
			})
			continue
		case !barrada:
			r = chamar(ctx, c)
			Leu(ctx, c, r)
		}
		resultados[i] = r
		resultados[i].ChamadaID = c.ID
	}
	wg.Wait()
	return resultados, entradaFim
}

func somar(total *ia.Uso, u ia.Uso) {
	if u.Modelo != "" {
		total.Modelo = u.Modelo
	}
	total.Entrada += u.Entrada + u.CacheLida + u.CacheEscrita
	total.Saida += u.Saida
	total.CustoCentavos += u.CustoCentavos
}

// nomeDada devolve o nome se ele é de uma das ferramentas dadas; senão, Desconhecida.
func nomeDada(fs []ia.Ferramenta, nome string) string {
	for _, f := range fs {
		if f.Nome == nome {
			return nome
		}
	}
	return Desconhecida
}
