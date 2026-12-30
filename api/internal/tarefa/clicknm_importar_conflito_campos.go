package tarefa

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// campoNosDoisLados é um campo personalizado da tarefa em conflito, com os dois valores no formato do NM.
type campoNosDoisLados struct {
	campo           CampoPersonalizado
	noNM, noClickUp []byte
	// fora é quantas pessoas, tarefas ou anexos do valor do ClickUp o NM não tem.
	fora int
	// ilegivel diz que o valor do ClickUp não tem conversão.
	ilegivel bool
}

// textosDosCampos põe "Campo: valor" por linha, só os que diferem entre os lados.
func (e *execucao) textosDosCampos(ctx context.Context, tx pgx.Tx, id pgtype.UUID, t clickup.Tarefa, apagada bool) (string, string, error) {
	pares, err := e.camposNosDoisLados(ctx, tx, id, t, apagada)
	if err != nil {
		return "", "", err
	}
	var citados []pgtype.UUID
	for _, p := range pares {
		for _, valor := range [][]byte{p.noNM, p.noClickUp} {
			var ids []pgtype.UUID
			if json.Unmarshal(valor, &ids) == nil {
				citados = append(citados, ids...)
			}
		}
	}
	nomes, err := e.nomesNoNM(ctx, db.New(tx), citados)
	if err != nil {
		return "", "", err
	}
	var noNM, noClickUp []string
	for _, p := range pares {
		if v := valorParaLer(p.campo, p.noNM, nomes); v != "" {
			noNM = append(noNM, p.campo.Nome+": "+v)
		}
		if v := p.doClickUpParaLer(nomes); v != "" {
			noClickUp = append(noClickUp, p.campo.Nome+": "+v)
		}
	}
	a, b := soDiferentes(noNM, noClickUp)
	return a, b, nil
}

func (p campoNosDoisLados) doClickUpParaLer(nomes map[string]string) string {
	if p.ilegivel {
		return "valor que o NM não lê"
	}
	v := valorParaLer(p.campo, p.noClickUp, nomes)
	if p.fora == 0 {
		return v
	}
	if v != "" {
		v += ", "
	}
	return v + strconv.Itoa(p.fora) + " " + foraDoNM
}

// camposNosDoisLados casa cada campo importado da tarefa com o valor gravado no NM e o do ClickUp convertido.
func (e *execucao) camposNosDoisLados(ctx context.Context, tx pgx.Tx, id pgtype.UUID, t clickup.Tarefa, apagada bool) ([]campoNosDoisLados, error) {
	q := db.New(tx)
	l := &loteTarefas{e: e, tarefas: map[string]pgtype.UUID{}, mapeadas: map[string]pgtype.UUID{},
		ids: idsImportados{equipe: e.equipe, opcoes: map[string]string{}}}
	l.ids.tarefas = l.tarefas
	if err := l.carregarCampos(ctx, q, []clickup.Tarefa{t}); err != nil {
		return nil, err
	}
	// só as conferidas por conferirConflitos: a bloqueada conta como fora do NM, sem nome
	if err := l.carregarTarefas(ctx, q, e.citadas); err != nil {
		return nil, err
	}
	var anexos []string
	for _, cf := range t.Campos { // do valor do campo: a tarefa da listagem não traz os anexos
		if cf.Tipo == "attachment" {
			anexos = append(anexos, citadosNoValor(cf.Valor)...)
		}
	}
	var err error
	if l.ids.anexos, err = e.doMapa(ctx, q, "anexo", anexos); err != nil {
		return nil, err
	}
	gravados := map[string][]byte{}
	if !apagada {
		vs, err := q.ValoresDaTarefa(ctx, db.ValoresDaTarefaParams{TenantID: e.tenant, TarefaID: id})
		if err != nil {
			return nil, fmt.Errorf("valores no conflito: %w", err)
		}
		for _, v := range vs {
			gravados[v.CampoID.String()] = v.Valor
		}
	}
	var pares []campoNosDoisLados
	for _, cf := range t.Campos {
		c, ok := l.campos[cf.ID]
		if !ok || Calculado(c) {
			continue
		}
		v, lido := valorDoClickUp(cf, l.ids)
		pares = append(pares, campoNosDoisLados{campo: c, noNM: valorSemCredencial(e.cliente, c, gravados[c.ID]), noClickUp: v, fora: l.citadosFora(cf), ilegivel: !lido})
	}
	return pares, nil
}

// citadosFora conta as pessoas, tarefas e anexos do valor que o NM não tem.
func (l *loteTarefas) citadosFora(cf clickup.Campo) int {
	n := 0
	switch cf.Tipo {
	case "tasks", "attachment":
		m := l.ids.tarefas
		if cf.Tipo == "attachment" {
			m = l.ids.anexos
		}
		for _, id := range citadosNoValor(cf.Valor) {
			if _, ok := m[id]; !ok {
				n++
			}
		}
	case "users":
		var us []clickup.Usuario
		_ = json.Unmarshal(cf.Valor, &us) // ilegível já sai como tal
		for _, u := range us {
			if _, ok := l.e.equipe[emailChave(u.Email)]; !ok {
				n++
			}
		}
	}
	return n
}

// valorParaLer é o valor de campo já no formato do NM; nomes resolve os ids de pessoa, tarefa e anexo.
func valorParaLer(c CampoPersonalizado, valor []byte, nomes map[string]string) string {
	if ehNulo(valor) {
		return ""
	}
	switch c.Tipo {
	case TipoCampoData:
		return dataDoCampo(valor)
	case TipoCampoLocal:
		var l valorLocal
		if json.Unmarshal(valor, &l) != nil || l.Endereco == nil {
			return ""
		}
		return *l.Endereco
	case TipoCampoMoeda:
		if f, ok := numeroDe(valor); ok {
			return strings.TrimSpace(c.Config.Moeda + " " + strings.Replace(strconv.FormatFloat(f/100, 'f', 2, 64), ".", ",", 1))
		}
	case TipoCampoCaixa:
		if string(valor) == "true" {
			return "Sim"
		}
		return "Não"
	case TipoCampoProgresso:
		return string(valor) + "%"
	}
	return textoOuNomes(c, valor, nomes)
}

func dataDoCampo(valor []byte) string {
	var d valorData
	if json.Unmarshal(valor, &d) != nil || d.Data == nil {
		return ""
	}
	quando, err := time.Parse(time.RFC3339, *d.Data)
	return dataParaLer(pgtype.Timestamptz{Time: quando, Valid: err == nil}, d.ComHora != nil && *d.ComHora)
}

// textoOuNomes é o texto como está, ou o nome de cada opção, pessoa, tarefa e anexo citado.
func textoOuNomes(c CampoPersonalizado, valor []byte, nomes map[string]string) string {
	nomeDe := func(id string) string {
		if i := slices.IndexFunc(c.Config.Opcoes, func(o OpcaoCampo) bool { return o.ID == id }); i >= 0 {
			return c.Config.Opcoes[i].Nome
		}
		return nomes[id]
	}
	var um string
	if json.Unmarshal(valor, &um) == nil {
		return cmp.Or(nomeDe(um), um)
	}
	var varios []string
	if json.Unmarshal(valor, &varios) != nil {
		return string(valor)
	}
	for i, id := range varios {
		varios[i] = cmp.Or(nomeDe(id), foraDoNM)
	}
	slices.Sort(varios)
	return strings.Join(varios, ", ")
}
