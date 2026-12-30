package tarefa

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Conflito da importação (spec 102, cenário 10): a base guarda o resumo de cada campo nos dois lados na última
// gravação; mudou só no ClickUp, atualiza; só no NM, fica; nos dois, vira conflito e nada da tarefa é gravado.

// apagadaNoNM é a mudança do NM quando a tarefa foi apagada (ou a lista dela está na lixeira); não é campo do contrato.
const apagadaNoNM = "apagada"

// mudancaDosLados são os campos (nomes do contrato) mudados em cada lado desde a última gravação.
type mudancaDosLados struct{ ClickUp, NM []string }

// conflito diz se os dois lados mudaram.
func (m mudancaDosLados) conflito() bool { return len(m.ClickUp) > 0 && len(m.NM) > 0 }

// ladoDaTarefa é a tarefa do mapa: a base gravada (origem nula = sem base) e o que está no NM agora.
type ladoDaTarefa struct {
	id                pgtype.UUID
	viva, emConflito  bool
	importadaEm       time.Time
	origem, nm, atual map[string]string
	editados          []string
}

// mudancasDasTarefas diz, para cada id externo já no mapa, os campos mudados em cada lado desde a última gravação.
func (e *execucao) mudancasDasTarefas(ctx context.Context, q *db.Queries, ts []clickup.Tarefa) (map[string]mudancaDosLados, error) {
	lados, err := ladosDasTarefas(ctx, q, e.tenant, idsExternos(ts)...)
	if err != nil {
		return nil, err
	}
	ms := make(map[string]mudancaDosLados, len(lados))
	for _, t := range ts {
		if l, ok := lados[t.ID]; ok {
			ms[t.ID] = l.mudanca(t, e.equipe)
		}
	}
	return ms, nil
}

// conferirConflitos compara os lados, fora da transação, e confere as tarefas que as em conflito citam: o texto do
// conflito só pode dizer o nome das liberadas (cenário 9).
func (e *execucao) conferirConflitos(ctx context.Context, ts []clickup.Tarefa) (map[string]mudancaDosLados, error) {
	ms, err := e.mudancasDasTarefas(ctx, db.New(e.banco), ts)
	if err != nil {
		return nil, err
	}
	var emConflito []clickup.Tarefa
	for _, t := range ts {
		if ms[t.ID].conflito() {
			emConflito = append(emConflito, t)
		}
	}
	e.citadas, err = e.citadasLivres(ctx, emConflito)
	return ms, err
}

func idsExternos(ts []clickup.Tarefa) []string {
	ids := make([]string, len(ts))
	for i, t := range ts {
		ids[i] = t.ID
	}
	return ids
}

// ladosDasTarefas lê a base e o estado no NM de cada id externo que está no mapa.
func ladosDasTarefas(ctx context.Context, q *db.Queries, tenant pgtype.UUID, externos ...string) (map[string]*ladoDaTarefa, error) {
	linhas, err := q.LadosDasTarefas(ctx, db.LadosDasTarefasParams{TenantID: tenant, Fonte: FonteClickUp, IdsExternos: externos})
	if err != nil {
		return nil, fmt.Errorf("lados das tarefas: %w", err)
	}
	lados := make(map[string]*ladoDaTarefa, len(linhas))
	for _, r := range linhas {
		l := &ladoDaTarefa{id: r.IDInterno, viva: r.Viva, emConflito: r.EmConflito, importadaEm: r.ImportadaEm.Time,
			editados: camposDoHistorico(r.Editados)}
		if r.Origem != nil {
			if err := json.Unmarshal(r.Origem, &l.origem); err != nil {
				return nil, fmt.Errorf("base da importação: %w", err)
			}
			if err := json.Unmarshal(r.Nm, &l.nm); err != nil {
				return nil, fmt.Errorf("base da importação: %w", err)
			}
		}
		if l.atual, err = resumoDoNM(r.Atual); err != nil {
			return nil, err
		}
		lados[r.IDExterno] = l
	}
	return lados, nil
}

// mudanca compara os dois lados com a base. Sem base (importada antes da 0245) não se sabe o que mudou no ClickUp: a
// editada no NM depois da importação é conflito; a apagada, só se o ClickUp mexeu nela depois; o resto atualiza. Se
// nada mudou, quem entrou na equipe depois da última gravação conta como mudança do ClickUp.
func (l *ladoDaTarefa) mudanca(t clickup.Tarefa, equipe map[string]pgtype.UUID) mudancaDosLados {
	var m mudancaDosLados
	if l.origem != nil {
		m = mudancaDosLados{ClickUp: camposDiferentes(l.origem, resumoDoClickUp(t)), NM: camposDiferentes(l.nm, l.atual)}
		if slices.Contains(m.ClickUp, campoArquivada) && slices.Contains(m.NM, campoArquivada) { // é sim ou não: mudou nos dois, ficou igual
			arquivada := func(campo string) bool { return campo == campoArquivada }
			m.ClickUp, m.NM = slices.DeleteFunc(m.ClickUp, arquivada), slices.DeleteFunc(m.NM, arquivada)
		}
	}
	switch {
	case !l.viva:
		m.NM = []string{apagadaNoNM}
		if l.origem == nil && t.Atualizada.Hora().After(l.importadaEm) {
			m.ClickUp = []string{campoTitulo}
		}
	case l.origem == nil && len(l.editados) > 0:
		m = mudancaDosLados{ClickUp: l.editados, NM: l.editados}
	case l.origem == nil:
		m.ClickUp = slices.Clone(camposDaTarefa)
	case len(m.ClickUp)+len(m.NM) == 0:
		m.ClickUp = l.ganhouPar(t, equipe)
	}
	return m
}

// seguirGravando decide o que fazer com a tarefa que já está no mapa, com a linha travada: só a mudada só no ClickUp
// segue. O conflito aberto em que um dos lados voltou ao que era fecha sozinho.
func (e *execucao) seguirGravando(ctx context.Context, tx pgx.Tx, t clickup.Tarefa, l *ladoDaTarefa) (bool, error) {
	m := l.mudanca(t, e.equipe)
	if m.conflito() {
		e.contagem("tarefa").Feitos++
		return false, e.registrarConflito(ctx, tx, t, append(m.NM, m.ClickUp...))
	}
	if l.emConflito {
		if err := db.New(tx).FecharConflitoImportacao(ctx, db.FecharConflitoImportacaoParams{TenantID: e.tenant,
			Fonte: FonteClickUp, IDExterno: t.ID}); err != nil {
			return false, fmt.Errorf("fechar conflito: %w", err)
		}
	}
	if len(m.ClickUp) == 0 {
		e.contagem("tarefa").Feitos++
		return false, nil
	}
	return true, nil
}

// registrarConflito abre (ou atualiza) o conflito da tarefa com o valor de cada lado nos campos dados.
func (e *execucao) registrarConflito(ctx context.Context, tx pgx.Tx, t clickup.Tarefa, campos []string) error {
	q := db.New(tx)
	ids, err := e.doMapa(ctx, q, "tarefa", []string{t.ID})
	if err != nil {
		return err
	}
	textos, err := e.textosDoConflito(ctx, tx, ids[t.ID], t, campos)
	if err != nil {
		return err
	}
	for i, c := range textos { // a lista que só mudou de espaço tem o mesmo nome dos dois lados
		if c.Campo == campoLista && c.NoNM == c.NoClickUp {
			textos[i].NoClickUp += " (" + e.nomes[string(t.Espaco.ID)] + ")"
		}
	}
	origem := resumoDoClickUp(t)
	origem[extraTitulo], origem[extraSemPar] = nomeDaTarefa(t.Nome), pessoasSemPar(t, e.equipe)
	jsonCampos, err := json.Marshal(textos)
	if err != nil {
		return fmt.Errorf("campos do conflito: %w", err)
	}
	jsonOrigem, err := json.Marshal(origem)
	if err != nil {
		return fmt.Errorf("origem do conflito: %w", err)
	}
	if err := q.AbrirConflitoImportacao(ctx, db.AbrirConflitoImportacaoParams{TenantID: e.tenant, ImportacaoID: e.id,
		Fonte: FonteClickUp, IDExterno: t.ID, TarefaID: ids[t.ID], Campos: jsonCampos, Origem: jsonOrigem}); err != nil {
		return fmt.Errorf("abrir conflito: %w", err)
	}
	return nil
}

// gravarBase guarda os dois lados como a última gravação.
func (e *execucao) gravarBase(ctx context.Context, q *db.Queries, externo string, origem, nm map[string]string) error {
	o, err := json.Marshal(origem)
	if err != nil {
		return fmt.Errorf("base da importação: %w", err)
	}
	n, err := json.Marshal(nm)
	if err != nil {
		return fmt.Errorf("base da importação: %w", err)
	}
	if err := q.GravarBaseImportacao(ctx, db.GravarBaseImportacaoParams{TenantID: e.tenant, Fonte: FonteClickUp,
		IDExterno: externo, Origem: o, Nm: n}); err != nil {
		return fmt.Errorf("gravar base da importação: %w", err)
	}
	return nil
}

// baseDaGravada grava a base da tarefa que a fase de tarefas acabou de escrever; pendente é o que as fases seguintes
// ainda vão completar.
func (e *execucao) baseDaGravada(ctx context.Context, q *db.Queries, t clickup.Tarefa, pendente []string) error {
	lados, err := ladosDasTarefas(ctx, q, e.tenant, t.ID)
	if err != nil {
		return err
	}
	l, ok := lados[t.ID]
	if !ok {
		return fmt.Errorf("tarefa importada fora do mapa: %w", ErrNaoEncontrada)
	}
	origem := resumoDoClickUp(t)
	origem[extraLigadas], origem[extraPendente] = l.origem[extraLigadas], strings.Join(pendente, " ")
	origem[extraSemPar] = pessoasSemPar(t, e.equipe)
	return e.gravarBase(ctx, q, t.ID, origem, l.atual)
}
