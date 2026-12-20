package historico

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// carregarAtual lê numa só chamada as tarefas de hoje vindas do ClickUp que a pessoa vê (base atual, cenário 21);
// filtro, agrupamento e página são os mesmos da base histórica, em Go. Quem não é admin não vê tarefa de cliente
// travado (spec 094, Fase 2), pelo esc.travados que também entra no hash do cursor.
func (m *Modulo) carregarAtual(ctx context.Context, quem sessao.Identidade, esc escopo) ([]linhaConsulta, error) {
	if m.fontes.TarefasAtuais == nil {
		return nil, fmt.Errorf("tarefas atuais: fonte não ligada")
	}
	ctx, cancelar := context.WithTimeout(ctx, 10*time.Second)
	defer cancelar()
	atuais, err := m.fontes.TarefasAtuais(ctx, quem)
	if err != nil {
		return nil, fmt.Errorf("tarefas atuais: %w", err)
	}
	if !esc.admin {
		atuais = slices.DeleteFunc(atuais, func(a RegistroAtual) bool {
			return a.ClienteID.Valid && slices.Contains(esc.travados, a.ClienteID)
		})
	}
	return linhasAtuais(atuais), nil
}

// linhasAtuais numera por ID externo (ordem estável) e usa atualizada_em como conteúdo da assinatura.
func linhasAtuais(atuais []RegistroAtual) []linhaConsulta {
	atuais = slices.Clone(atuais)
	slices.SortFunc(atuais, func(a, b RegistroAtual) int { return cmp.Compare(a.IDExterno, b.IDExterno) })
	linhas := make([]linhaConsulta, 0, len(atuais))
	for k, a := range atuais {
		marca := a.AtualizadaEm.UTC().Format(time.RFC3339Nano)
		item := ItemRegistro{
			IDExterno: a.IDExterno, Titulo: textoAtual(a.Titulo), Espaco: textoAtual(a.Espaco), Pasta: textoAtual(a.Pasta),
			Lista: textoAtual(a.Lista), StatusHistorico: textoAtual(a.Status), PrioridadeHistorica: textoAtual(a.Prioridade),
			Responsaveis: append([]string{}, a.Responsaveis...), Linha: k + 1, HashLinha: marca,
			CamposAusentes: []string{},
		}
		if a.Prazo != nil {
			p := *a.Prazo
			item.PrazoEm, item.PrazoTexto = &p, textoAtual(p.In(fusoBrasilia()).Format(time.RFC3339))
		}
		if a.TarefaID.Valid {
			item.TarefaNm = textoAtual(a.TarefaID.String())
		}
		linhas = append(linhas, linhaConsulta{item: item, conteudo: marca})
	}
	return linhas
}

// textoAtual: texto vazio da base atual é lacuna (nulo); na histórica o vazio vem como veio.
func textoAtual(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
