package equipe

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Desconhecida é o nome registrado no lugar do que o modelo chamou fora das ferramentas dadas: o nome vem do modelo e,
// por injeção de prompt, poderia carregar texto da pergunta para a auditoria e o log.
const Desconhecida = "desconhecida"

// ErrSemResposta é o modelo que ainda chamava ferramenta quando os passos acabaram.
var ErrSemResposta = errors.New("equipe: o modelo não respondeu dentro dos passos")

// Laco roda o modelo com as ferramentas dadas até a resposta final ou maxPassos; devolve texto, uso somado e nomes das
// ferramentas usadas.
func Laco(ctx context.Context, m ia.Modelo, p ia.Pedido, chamar func(context.Context, ia.Chamada) ia.Resultado, maxPassos int) (string, ia.Uso, []string, error) {
	var uso ia.Uso
	var usadas []string
	if pt := DoPortao(ctx); pt != nil && pt.Modelo != nil {
		m = pt.Modelo
	}
	for range maxPassos {
		r, err := m.Conversar(ctx, p)
		somar(&uso, r.Uso)
		if err != nil {
			return "", uso, usadas, fmt.Errorf("conversar com o modelo: %w", err)
		}
		if len(r.Chamadas) == 0 {
			return r.Texto, uso, usadas, nil
		}
		// A mensagem bruta leva o raciocínio do modelo de volta intacto entre as chamadas de ferramenta.
		p.Mensagens = append(p.Mensagens, r.Mensagem())
		resultados := make([]ia.Resultado, len(r.Chamadas))
		for i, c := range r.Chamadas {
			if nome := nomeDada(p.Ferramentas, c.Nome); !slices.Contains(usadas, nome) {
				usadas = append(usadas, nome)
			}
			r, barrada := barrar(ctx, p.Ferramentas, c) // nível e suspensão no código, antes do dono (spec 092)
			if !barrada {
				r = chamar(ctx, c)
			}
			resultados[i] = r
			resultados[i].ChamadaID = c.ID
		}
		p.Mensagens = append(p.Mensagens, ia.Mensagem{Papel: ia.PapelUsuario, Resultados: resultados})
	}
	return "", uso, usadas, ErrSemResposta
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
