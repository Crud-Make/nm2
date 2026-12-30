package tarefa

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// O valor de cada lado do conflito em texto para ler (spec 102, cenário 10).

const (
	// maxTextoConflito é o maxLength de noNm e noClickUp.
	maxTextoConflito = 500
	// foraDoNM fica no lugar do item do ClickUp que o NM não tem: o nome dele não aparece.
	foraDoNM = "fora do NM"
)

// campoEmConflito é um item de ConflitoImportacao.campos.
type campoEmConflito struct {
	Campo     string `json:"campo"`
	NoNM      string `json:"noNm"`
	NoClickUp string `json:"noClickUp"`
}

var nomeDaPrioridade = map[string]string{"urgente": "Urgente", "alta": "Alta", "media": "Média", "baixa": "Baixa"}

// textosDoConflito monta os campos na ordem do contrato; na tarefa apagada o lado do NM fica vazio.
func (e *execucao) textosDoConflito(ctx context.Context, tx pgx.Tx, id pgtype.UUID, t clickup.Tarefa, campos []string) ([]campoEmConflito, error) {
	apagada := slices.Contains(campos, apagadaNoNM)
	noNM := map[string]string{}
	if !apagada {
		var err error
		if noNM, err = e.textosNoNM(ctx, tx, id); err != nil {
			return nil, err
		}
	}
	noClickUp, err := e.textosNoClickUp(ctx, db.New(tx), t)
	if err != nil {
		return nil, err
	}
	if slices.Contains(campos, campoChecklists) {
		if noNM[campoChecklists], noClickUp[campoChecklists], err = e.textosDosChecklists(ctx, tx, id, t, apagada); err != nil {
			return nil, err
		}
	}
	if slices.Contains(campos, campoPersonaliz) {
		if noNM[campoPersonaliz], noClickUp[campoPersonaliz], err = e.textosDosCampos(ctx, tx, id, t, apagada); err != nil {
			return nil, err
		}
	}
	out := []campoEmConflito{}
	for _, c := range naOrdemDoContrato(campos) {
		out = append(out, campoEmConflito{Campo: c, NoNM: textoDoConflito(noNM[c]), NoClickUp: textoDoConflito(noClickUp[c])})
	}
	return out, nil
}

// textoDoConflito limpa e corta no limite do contrato.
func textoDoConflito(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\x00", ""))
	if c, cortou := CortarRunas(s, maxTextoConflito-1); cortou {
		return c + "…"
	}
	return s
}

func (e *execucao) textosNoNM(ctx context.Context, tx pgx.Tx, id pgtype.UUID) (map[string]string, error) {
	r, err := db.New(tx).TextosDaTarefaNoNM(ctx, db.TextosDaTarefaNoNMParams{TenantID: e.tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("textos do conflito no NM: %w", err)
	}
	var d DescricaoRica
	if len(r.DescricaoRica) > 0 {
		if err := json.Unmarshal(r.DescricaoRica, &d); err != nil {
			return nil, fmt.Errorf("descrição no conflito: %w", err)
		}
	}
	titulo := e.limpo(r.Descricao)
	descricao, _ := e.cliente.MascararCorpo(titulo, textoDaDescricao(&d))
	return map[string]string{
		campoTitulo: titulo, campoDescricao: descricao, campoStatus: r.Status,
		campoPrioridade: nomeDaPrioridade[r.Prioridade], campoResponsaveis: strings.Join(r.Responsaveis, ", "),
		campoObservadores: strings.Join(r.Observadores, ", "), campoPrazo: dataParaLer(r.Prazo, r.PrazoComHora),
		campoInicio: dataParaLer(r.Inicio, false), campoEstimativa: comUnidade(r.EstimativaMin, " min"),
		campoPontos: comUnidade(r.Pontos, ""), campoTipo: r.Tipo, campoLista: e.limpo(r.Lista), campoPai: e.limpo(r.Pai),
		campoTags: strings.Join(r.Tags, ", "), campoConcluidaEm: dataParaLer(r.ConcluidaEm, false), campoArquivada: simOuVazio(r.Arquivada),
	}, nil
}

func simOuVazio(sim bool) string {
	if sim {
		return "sim"
	}
	return ""
}

func (e *execucao) textosNoClickUp(ctx context.Context, q *db.Queries, t clickup.Tarefa) (map[string]string, error) {
	doNM := map[string]string{}
	for campo, ref := range map[string][2]string{campoLista: {"lista", string(t.Lista.ID)}, campoPai: {"tarefa", t.Pai},
		campoTipo: {"tipo_tarefa", tipoExterno(t)}} {
		var err error
		if doNM[campo], err = e.nomeDoMapa(ctx, q, ref[0], ref[1]); err != nil {
			return nil, err
		}
	}
	prioridade := ""
	if t.Prioridade != nil {
		prioridade = nomeDaPrioridade[prioridadeDoClickUp(t.Prioridade)]
	}
	tags := make([]string, 0, len(t.Tags))
	for _, g := range t.Tags {
		tags = append(tags, g.Nome)
	}
	d, _ := descricaoDoMarkdown(t.DescricaoMarkdown)
	return map[string]string{
		campoTitulo: t.Nome, campoDescricao: textoDaDescricao(d), campoStatus: t.Status.Nome, campoPrioridade: prioridade,
		campoResponsaveis: nomesDasPessoas(t.Responsaveis), campoObservadores: nomesDasPessoas(t.Observadores),
		campoPrazo:  dataParaLer(horaDoClickUp(t.Prazo), prazoComHoraDoClickUp(t).Bool),
		campoInicio: dataParaLer(horaDoClickUp(t.Inicio), false), campoEstimativa: comUnidade(estimativaDoClickUp(t.EstimativaMs), " min"),
		campoPontos: comUnidade(pontosDoClickUp(t.Pontos), ""), campoTipo: doNM[campoTipo], campoLista: doNM[campoLista],
		campoPai: doNM[campoPai], campoTags: strings.Join(tags, ", "), campoConcluidaEm: dataParaLer(horaDoClickUp(cmp.Or(t.Fechada, t.Feita)), false),
		campoArquivada: simOuVazio(t.Arquivada),
	}, nil
}

// nomeDoMapa é o nome no NM do item do ClickUp, ou foraDoNM.
func (e *execucao) nomeDoMapa(ctx context.Context, q *db.Queries, tipo, externo string) (string, error) {
	if externo == "" {
		return "", nil
	}
	m, err := e.doMapa(ctx, q, tipo, []string{externo})
	if err != nil {
		return "", err
	}
	nomes, err := e.nomesNoNM(ctx, q, []pgtype.UUID{m[externo]})
	if err != nil {
		return "", err
	}
	if nome, ok := nomes[m[externo].String()]; ok {
		return nome, nil
	}
	return foraDoNM, nil
}

func (e *execucao) nomesNoNM(ctx context.Context, q *db.Queries, ids []pgtype.UUID) (map[string]string, error) {
	linhas, err := q.NomesNoNM(ctx, db.NomesNoNMParams{TenantID: e.tenant, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("nomes no conflito: %w", err)
	}
	nomes := make(map[string]string, len(linhas))
	for _, l := range linhas {
		nomes[l.ID.String()] = e.limpo(l.Nome)
	}
	return nomes, nil
}

// textosDosChecklists põe um item por linha, só os que diferem entre os lados.
func (e *execucao) textosDosChecklists(ctx context.Context, tx pgx.Tx, id pgtype.UUID, t clickup.Tarefa, apagada bool) (string, string, error) {
	linha := func(checklist, item string, feito bool) string {
		if feito {
			return checklist + ": [x] " + item
		}
		return checklist + ": [ ] " + item
	}
	var noNM, noClickUp []string
	if !apagada {
		cks, err := checklistsDaTarefa(ctx, tx, e.tenant, id)
		if err != nil {
			return "", "", err
		}
		for _, c := range cks {
			itens := make([]*string, len(c.Itens))
			for j := range c.Itens {
				itens[j] = &c.Itens[j].Texto
			}
			e.cliente.LimparChecklist(&c.Nome, itens...)
			noNM = append(noNM, c.Nome)
			for _, i := range c.Itens {
				noNM = append(noNM, linha(c.Nome, i.Texto, i.Feito))
			}
		}
	}
	for _, c := range t.Checklists {
		nome := textoCabido(c.Nome, maxNomeChecklist, "Checklist")
		noClickUp = append(noClickUp, nome)
		for _, i := range c.Itens {
			noClickUp = append(noClickUp, linha(nome, textoCabido(i.Nome, maxTextoItem, "Item"), i.Feito))
		}
	}
	a, b := soDiferentes(noNM, noClickUp)
	return a, b, nil
}

// soDiferentes junta as linhas que um lado tem e o outro não; iguais em tudo, vão todas.
func soDiferentes(a, b []string) (string, string) {
	fora := func(ls, outro []string) []string {
		return slices.DeleteFunc(slices.Clone(ls), func(l string) bool { return slices.Contains(outro, l) })
	}
	da, db := fora(a, b), fora(b, a)
	if len(da)+len(db) == 0 {
		da, db = a, b
	}
	return strings.Join(da, "\n"), strings.Join(db, "\n")
}

func textoDaDescricao(d *DescricaoRica) string {
	if d == nil {
		return ""
	}
	textos := make([]string, len(d.Blocos))
	for i, b := range d.Blocos {
		textos[i] = b.Texto
	}
	return strings.Join(textos, "\n")
}

func nomesDasPessoas(us []clickup.Usuario) string {
	nomes := make([]string, 0, len(us))
	for _, u := range us {
		nomes = append(nomes, u.Nome)
	}
	slices.Sort(nomes)
	return strings.Join(nomes, ", ")
}

// dataParaLer é dd/mm/aaaa em São Paulo, com a hora se ela vale.
func dataParaLer(d pgtype.Timestamptz, comHora bool) string {
	if !d.Valid {
		return ""
	}
	formato := "02/01/2006"
	if comHora {
		formato += " 15:04"
	}
	return d.Time.In(FusoSP).Format(formato)
}

func comUnidade(n pgtype.Int4, unidade string) string {
	if !n.Valid {
		return ""
	}
	return strconv.Itoa(int(n.Int32)) + unidade
}
