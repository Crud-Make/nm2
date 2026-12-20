package historico

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrBaseAtualRestrita recusa a base atual a quem não é admin enquanto houver tarefa de hoje sem área identificada
// (spec 094, Fase 2): contar sem ela seria número falso. Embrulha ErrConsultaInvalida, então quem ainda não a
// distingue responde como consulta inválida (400 na rota, recusa sem número no Caco).
var ErrBaseAtualRestrita = fmt.Errorf("%w: as tarefas de hoje só podem ser consultadas por administradores até a área ser identificada",
	ErrConsultaInvalida)

// carregarAtual lê numa só chamada as tarefas de hoje vindas do ClickUp que a pessoa vê (base atual, cenário 21);
// filtro, agrupamento e página são os mesmos da base histórica, em Go. Quem não é admin não vê tarefa de cliente
// travado (spec 094, Fase 2), pelo esc.travados que também entra no hash do cursor, nem tarefa fora da sua área.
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
		// área antes da trava: com todas as tarefas de cliente travado, tirar a trava primeiro dava "0" em vez da recusa
		if atuais, err = daArea(atuais, esc.areas); err != nil {
			return nil, err
		}
		atuais = slices.DeleteFunc(atuais, func(a RegistroAtual) bool {
			return a.ClienteID.Valid && slices.Contains(esc.travados, a.ClienteID)
		})
	}
	return linhasAtuais(atuais), nil
}

// daArea deixa só as tarefas da área de quem pergunta; uma tarefa de área não identificada recusa a consulta
// inteira, como na base histórica a área nao_identificada é só do admin.
func daArea(atuais []RegistroAtual, areas []string) ([]RegistroAtual, error) {
	vistas := make([]RegistroAtual, 0, len(atuais))
	for _, a := range atuais {
		area, ok := areaDaTarefaAtual(a)
		if !ok {
			return nil, ErrBaseAtualRestrita
		}
		if slices.Contains(areas, area) {
			vistas = append(vistas, a)
		}
	}
	return vistas, nil
}

// areaDaTarefaAtual: tarefas, listas e espaços não têm área, e clientes.area usa outro vocabulário que usuarios.areas.
func areaDaTarefaAtual(RegistroAtual) (string, bool) {
	return "", false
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
