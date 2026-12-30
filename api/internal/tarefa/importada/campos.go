package importada

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// maximoDoCampo é o teto de caracteres de um valor: o texto longo vai a 100 mil e levaria sozinho a cota dos outros.
const maximoDoCampo = 2_000

// campoNoNM é um campo preenchido, com o valor como a tela mostra.
type campoNoNM struct {
	Nome             string `json:"nome"`
	Valor            string `json:"valor"`
	CaracteresDeFora int    `json:"caracteresDeFora,omitempty"`
}

// campos põe na tarefa os campos preenchidos, com o nome da opção e da pessoa no lugar do id. Quem resolve é o histórico: o
// valor de agora entra como o "depois" de uma mudança.
func (l *leitor) campos(ctx context.Context, t *tarefaNoNM, vs []tarefa.ValorCampo, subs []db.SubtarefasDaTarefaRow) error {
	hs := make([]db.HistoricoRecenteRow, len(vs))
	for i, v := range vs {
		hs[i] = db.HistoricoRecenteRow{Campo: tarefa.PrefixoCampo + v.CampoID, Depois: string(v.Valor)}
	}
	if err := l.esconderTravadas(ctx, hs); err != nil {
		return err
	}
	nomes, err := nomesDasMudancas(ctx, l.pool, l.quem.TenantID, hs)
	if err != nil {
		return fmt.Errorf("campos da tarefa: %w", err)
	}
	if len(l.travados) > 0 {
		nomes.contarSoVisiveis(hs, subs)
	}
	var cs []campoNoNM
	for _, h := range hs {
		if c := nomes.preenchido(h); c.Valor != "" {
			cs = append(cs, c)
		}
	}
	t.Campos, t.CamposDeFora = queCabem(cs, &l.cota, func(c campoNoNM) (campoNoNM, string) { return c, c.Nome + c.Valor })
	return nil
}

// preenchido lê o campo com o valor mascarado; o vazio, ou só com tarefa que quem pede não vê, sai com Valor vazio.
func (n nomesDoHistorico) preenchido(h db.HistoricoRecenteRow) campoNoNM {
	c, v := n.campo(h.Campo), valorGravado(h.Campo, h.Depois)
	campo := campoNoNM{Nome: strings.TrimPrefix(c.rotulo, "campo ")}
	if v == nil {
		return campo
	}
	if c.semValor {
		campo.Valor = conhecimento.CredencialRemovida
		return campo
	}
	itens, ok := v.([]any)
	if !ok {
		itens = []any{v}
	}
	var partes []string
	for _, item := range itens {
		if o, _ := item.(map[string]any); o["semAcesso"] != true {
			partes = append(partes, n.item(c, item))
		}
	}
	teto := cotaDeTexto{resta: maximoDoCampo}
	campo.Valor, campo.CaracteresDeFora = teto.caber(mascararCom(campo.Nome, strings.Join(partes, ", ")))
	return campo
}

// item escreve um valor. O texto digitado sai como está, mesmo que seja o UUID de uma tarefa: só o campo que guarda id tem nome a
// pôr no lugar, e o nome dela pode ser de espaço privado.
func (n nomesDoHistorico) item(c campoMudado, v any) string {
	if s, ok := v.(string); ok && removidos[c.tipo] == "" {
		return s
	}
	return n.valor(c, v)
}

// contarSoVisiveis refaz o progresso automático só com as subtarefas que quem pede vê, porque o da ficha conta também a de cliente
// travado. A fórmula que cita um progresso refeito fica sem valor: o dela viria com a conta da ficha.
func (n nomesDoHistorico) contarSoVisiveis(hs []db.HistoricoRecenteRow, subs []db.SubtarefasDaTarefaRow) {
	visivel, refeitos := progresso(subs), []string{}
	for i, h := range hs {
		c := n.campo(h.Campo)
		if c.tipo == tarefa.TipoCampoProgresso && c.config.Modo == "subtarefas" && h.Depois != visivel {
			hs[i].Depois, refeitos = visivel, append(refeitos, strings.TrimPrefix(h.Campo, tarefa.PrefixoCampo))
		}
	}
	for i, h := range hs {
		expressao := strings.ToLower(n.campo(h.Campo).config.Expressao)
		if slices.ContainsFunc(refeitos, func(id string) bool { return strings.Contains(expressao, id) }) {
			hs[i].Depois = ""
		}
	}
}

// progresso é a porcentagem das filhas diretas concluídas, como a ficha a grava; sem nenhuma, vazio.
func progresso(subs []db.SubtarefasDaTarefaRow) string {
	total, feitas := 0, 0
	for _, s := range subs {
		if s.Nivel != 1 {
			continue
		}
		total++
		if s.Concluida {
			feitas++
		}
	}
	if total == 0 {
		return ""
	}
	return strconv.Itoa(feitas * 100 / total)
}
