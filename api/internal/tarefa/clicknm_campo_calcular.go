package tarefa

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Os campos da ficha (TarefaCompleta.campos, spec 055-C): um por campo em vigor na lista da tarefa, na ordem da lista,
// com os calculados prontos (fórmula, progresso pelas subtarefas ou pelo checklist, votação).

// camposDaFicha monta os valores; o gravado de campo fora de vigor fica guardado e não aparece.
func camposDaFicha(ctx context.Context, b Banco, quem sessao.Identidade, t Tarefa) ([]ValorCampo, error) {
	q := db.New(b)
	cs, err := camposEmVigor(ctx, q, quem, mustUUID(t.ListaID))
	if err != nil || len(cs) == 0 {
		return []ValorCampo{}, err
	}
	id := mustUUID(t.ID)
	vs, err := q.ValoresDaTarefa(ctx, db.ValoresDaTarefaParams{TenantID: quem.TenantID, TarefaID: id})
	if err != nil {
		return nil, fmt.Errorf("valores da tarefa: %w", err)
	}
	gravados := make(map[string][]byte, len(vs))
	for _, v := range vs {
		gravados[v.CampoID.String()] = v.Valor
	}
	votos, err := votosDaTarefa(ctx, q, quem.TenantID, id)
	if err != nil {
		return nil, err
	}
	numeros := numerosDosCampos(cs, gravados, t)
	out := make([]ValorCampo, 0, len(cs))
	for _, c := range cs {
		out = append(out, valorNaFicha(c.CampoPersonalizado, gravados, votos, numeros, t))
	}
	return out, nil
}

func valorNaFicha(c CampoPersonalizado, gravados map[string][]byte, votos map[string][]pgtype.UUID, numeros map[pgtype.UUID]*float64, t Tarefa) ValorCampo {
	switch {
	case c.Tipo == tipoCampoVotacao:
		return valorDosVotos(c.ID, votos)
	case c.Tipo == tipoCampoFormula:
		return ValorCampo{CampoID: c.ID, Valor: numeroJSON(resultadoDaFormula(c.Config.Expressao, numeros)), Calculado: true}
	case calculado(c):
		return ValorCampo{CampoID: c.ID, Valor: numeroJSON(progressoAutomatico(c.Config.Modo, t)), Calculado: true}
	}
	return ValorCampo{CampoID: c.ID, Valor: gravados[c.ID]}
}

// numerosDosCampos são os valores que a fórmula pode citar (numero, moeda, avaliacao e progresso); vazio = nil.
func numerosDosCampos(cs []CampoEmVigor, gravados map[string][]byte, t Tarefa) map[pgtype.UUID]*float64 {
	ns := map[pgtype.UUID]*float64{}
	for _, c := range cs {
		switch c.Tipo {
		case tipoCampoNumero, tipoCampoMoeda, tipoCampoAvaliacao, tipoCampoProgresso:
		default:
			continue
		}
		if calculado(c.CampoPersonalizado) {
			ns[mustUUID(c.ID)] = progressoAutomatico(c.Config.Modo, t)
			continue
		}
		var f float64
		if g := gravados[c.ID]; g != nil && json.Unmarshal(g, &f) == nil {
			ns[mustUUID(c.ID)] = &f
		}
	}
	return ns
}

// resultadoDaFormula: a expressão já foi conferida ao gravar o campo; se não analisar, fica sem valor.
func resultadoDaFormula(expressao string, numeros map[pgtype.UUID]*float64) *float64 {
	f, err := analisarFormula(expressao)
	if err != nil {
		return nil
	}
	return f.calcular(numeros)
}

// progressoAutomatico é a porcentagem (inteira) de subtarefas fechadas ou itens feitos; sem nenhum, sem valor.
func progressoAutomatico(modo string, t Tarefa) *float64 {
	feitos, total := t.Checklist.Feitos, t.Checklist.Total
	if modo == "subtarefas" {
		feitos, total = t.Subtarefas.Fechadas, t.Subtarefas.Total
	}
	if total == 0 {
		return nil
	}
	p := float64(feitos * 100 / total)
	return &p
}

func numeroJSON(f *float64) json.RawMessage {
	if f == nil {
		return nil
	}
	j, _ := json.Marshal(*f) // número finito sempre vira JSON
	return j
}
