package registros

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Textos fixos da troca (spec 094, Fase 2, item 7).
const (
	FraseMontada       = "Resposta montada a partir dos dados da consulta."
	TextoSemConsulta   = "Não consegui consultar os registros; tente de novo."
	MotivoTrocada      = "resposta_conferida_trocada"
	FerramentaConferir = "conferir_resposta"
	maxItensMontados   = 10
)

// lidoDaConsulta é o que a versão montada usa de ContagemRegistros e PaginaRegistros.
type lidoDaConsulta struct {
	Total  int    `json:"total"`
	Base   string `json:"base"`
	Grupos []struct {
		Rotulo string `json:"rotulo"`
		Total  int    `json:"total"`
	} `json:"grupos"`
	Itens []struct {
		IDExterno string     `json:"idExterno"`
		Titulo    *string    `json:"titulo"`
		Status    *string    `json:"statusHistorico"`
		PrazoEm   *time.Time `json:"prazoEm"`
	} `json:"itens"`
	Avisos     []string `json:"avisos"`
	Assinatura string   `json:"assinatura"`
}

// conferida confere a resposta do modelo; falhou, grava a troca (só as falhas, nunca o texto) e devolve a montada.
func conferida(ctx context.Context, texto string, p equipe.Pedido, c *colhido) string {
	falhas := conferir(texto, ultimaPergunta(p.Mensagens), c)
	if len(falhas) == 0 {
		return texto
	}
	params, _ := json.Marshal(map[string][]string{"falhas": falhas})
	equipe.Anotar(ctx, equipe.Registro{Ferramenta: FerramentaConferir, Resultado: equipe.ResultadoRecusada,
		Motivo: MotivoTrocada, Origem: origemCaco, Parametros: params})
	return montar(c)
}

// montar escreve a resposta só com o último resultado de contar ou listar; sem resultado, nunca um número.
func montar(c *colhido) string {
	var r lidoDaConsulta
	if len(c.dados) == 0 || json.Unmarshal(c.dados[len(c.dados)-1], &r) != nil {
		return TextoSemConsulta
	}
	linhas := []string{FraseMontada, fmt.Sprintf("Total: %d registros (base %s).", r.Total, r.Base)}
	for _, g := range r.Grupos {
		linhas = append(linhas, fmt.Sprintf("- %s: %d", g.Rotulo, g.Total))
	}
	for i, it := range r.Itens {
		if i == maxItensMontados {
			linhas = append(linhas, fmt.Sprintf("(mostrando %d de %d)", maxItensMontados, len(r.Itens)))
			break
		}
		linha := "- " + it.IDExterno + " — " + valorOu(it.Titulo) + " — " + valorOu(it.Status)
		if it.PrazoEm != nil {
			linha += " — prazo " + it.PrazoEm.In(fusoBrasilia).Format("02/01/2006")
		}
		linhas = append(linhas, linha)
	}
	linhas = append(linhas, r.Avisos...)
	linhas = append(linhas, "Assinatura: "+r.Assinatura)
	return strings.Join(linhas, "\n")
}

func valorOu(s *string) string {
	if s == nil {
		return "(sem valor)"
	}
	return *s
}

func ultimaPergunta(ms []ia.Mensagem) string {
	for i := len(ms) - 1; i >= 0; i-- {
		if ms[i].Papel == ia.PapelUsuario && ms[i].Texto != "" {
			return ms[i].Texto
		}
	}
	return ""
}
