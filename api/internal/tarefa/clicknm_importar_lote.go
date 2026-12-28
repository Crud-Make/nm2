package tarefa

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// loteTarefas é o que a página precisa do NM, lido uma vez dentro da transação: o lugar, os status em vigor, os mapas
// do ClickUp e os campos citados.
type loteTarefas struct {
	e        *execucao
	lista    pgtype.UUID
	grupos   map[pgtype.UUID]string
	primeiro map[string]pgtype.UUID
	status   map[string]pgtype.UUID
	// tarefas são as do mapa que estão no NM; mapeadas inclui as apagadas.
	tarefas  map[string]pgtype.UUID
	mapeadas map[string]pgtype.UUID
	tipos    map[string]pgtype.UUID
	tags     map[string]pgtype.UUID
	campos   map[string]CampoPersonalizado
	ids      idsImportados
}

// quemImporta é a identidade das conferências da 055-C: o escritório inteiro, sem pessoa (vê o espaço privado).
func (e *execucao) quemImporta() sessao.Identidade {
	return sessao.Identidade{TenantID: e.tenant, Papel: sessao.Gestor}
}

// donosDaEquipe confere pessoas pela equipe que o job já leu.
func (e *execucao) donosDaEquipe() Donos {
	return Donos{Nomes: func(_ context.Context, _ pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		nomes := map[pgtype.UUID]string{}
		for email, id := range e.equipe {
			if contem(ids, id) {
				nomes[id] = email
			}
		}
		return nomes, nil
	}}
}

func contem(ids []pgtype.UUID, id pgtype.UUID) bool {
	for _, i := range ids {
		if i == id {
			return true
		}
	}
	return false
}

// carregarLote lê o lugar e os mapas da página; os externos são os ids do ClickUp citados nas tarefas.
func (e *execucao) carregarLote(ctx context.Context, b Banco, p paginaImportacao) (*loteTarefas, error) {
	q := db.New(b)
	l := &loteTarefas{e: e, lista: p.listaNM, grupos: map[pgtype.UUID]string{}, primeiro: map[string]pgtype.UUID{},
		tarefas: map[string]pgtype.UUID{}, mapeadas: map[string]pgtype.UUID{}, ids: idsImportados{equipe: e.equipe, opcoes: map[string]string{}}}
	if err := l.carregarStatus(ctx, q); err != nil {
		return nil, err
	}
	var status, tarefas, tipos []string
	for _, t := range p.tarefas {
		status, tarefas = append(status, t.Status.ID), append(tarefas, t.ID, t.Pai)
		if id := tipoExterno(t); id != "" {
			tipos = append(tipos, id)
		}
	}
	var err error
	if l.status, err = e.doMapa(ctx, q, "status", status); err != nil {
		return nil, err
	}
	if err = l.carregarTarefas(ctx, q, tarefas); err != nil {
		return nil, err
	}
	if l.tipos, err = e.doMapa(ctx, q, "tipo_tarefa", tipos); err != nil {
		return nil, err
	}
	l.ids.tarefas = l.tarefas
	if err := l.carregarTags(ctx, q); err != nil {
		return nil, err
	}
	return l, l.carregarCampos(ctx, q, p.tarefas)
}

// carregarTarefas acrescenta ao lote as tarefas do mapa com os ids externos dados.
func (l *loteTarefas) carregarTarefas(ctx context.Context, q *db.Queries, externos []string) error {
	linhas, err := q.TarefasDoMapaVivas(ctx, db.TarefasDoMapaVivasParams{TenantID: l.e.tenant, Fonte: FonteClickUp, IdsExternos: externos})
	if err != nil {
		return fmt.Errorf("tarefas do mapa: %w", err)
	}
	for _, r := range linhas {
		l.mapeadas[r.IDExterno] = r.IDInterno
		if r.Viva {
			l.tarefas[r.IDExterno] = r.IDInterno
		}
	}
	return nil
}

// tipoExterno é o custom item da tarefa; 0 ou nada = a tarefa comum do ClickUp, sem tipo do escritório.
func tipoExterno(t clickup.Tarefa) string {
	if t.TipoID == nil || *t.TipoID <= 0 {
		return ""
	}
	return fmt.Sprintf("%.0f", float64(*t.TipoID))
}

func (l *loteTarefas) carregarStatus(ctx context.Context, q *db.Queries) error {
	ss, err := q.StatusEmVigorDaLista(ctx, db.StatusEmVigorDaListaParams{TenantID: l.e.tenant, ListaID: l.lista})
	if err != nil {
		return fmt.Errorf("status da lista: %w", err)
	}
	for _, s := range ss {
		l.grupos[s.ID] = s.Grupo
		if _, ok := l.primeiro[s.Grupo]; !ok {
			l.primeiro[s.Grupo] = s.ID
		}
	}
	return nil
}

// carregarTags casa a tag da tarefa pelo nome no espaço da lista (a fase de campos e tags já as criou).
func (l *loteTarefas) carregarTags(ctx context.Context, q *db.Queries) error {
	lista, err := q.BuscarLista(ctx, db.BuscarListaParams{TenantID: l.e.tenant, ID: l.lista})
	if errors.Is(err, pgx.ErrNoRows) {
		return &ErrVinculo{"Lista apagada no NM durante a importação"}
	}
	if err != nil {
		return fmt.Errorf("lista da página: %w", err)
	}
	ts, err := q.ListarTagsDoEspaco(ctx, db.ListarTagsDoEspacoParams{TenantID: l.e.tenant, EspacoID: lista.EspacoID})
	if err != nil {
		return fmt.Errorf("tags do espaço: %w", err)
	}
	l.tags = make(map[string]pgtype.UUID, len(ts))
	for _, t := range ts {
		l.tags[strings.ToLower(t.Nome)] = t.ID
	}
	return nil
}

// carregarCampos lê os campos do NM que as tarefas citam e as opções deles; tipo sem par não está no mapa e fica fora.
func (l *loteTarefas) carregarCampos(ctx context.Context, q *db.Queries, ts []clickup.Tarefa) error {
	var externos, opcoes []string
	for _, t := range ts {
		for _, c := range t.Campos {
			externos = append(externos, c.ID)
			for _, o := range c.Config.Opcoes {
				opcoes = append(opcoes, o.ID)
			}
		}
	}
	m, err := l.e.doMapa(ctx, q, "campo", externos)
	if err != nil {
		return err
	}
	l.campos = make(map[string]CampoPersonalizado, len(m))
	for ext, id := range m {
		linha, err := q.BuscarCampo(ctx, db.BuscarCampoParams{TenantID: l.e.tenant, ID: id})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && linha.ApagadoEm.Valid) {
			continue
		}
		if err != nil {
			return fmt.Errorf("campo do mapa: %w", err)
		}
		if l.campos[ext], err = campoDe(linha); err != nil {
			return err
		}
	}
	mo, err := l.e.doMapa(ctx, q, "opcao", opcoes)
	for ext, id := range mo {
		l.ids.opcoes[ext] = id.String()
	}
	return err
}

// pessoas casa os usuários do ClickUp com a equipe; quem não casa vai para o relatório.
func (l *loteTarefas) pessoas(us []clickup.Usuario) []pgtype.UUID {
	ids := []pgtype.UUID{}
	for _, u := range us {
		id, ok := l.e.equipe[emailChave(u.Email)]
		if !ok {
			l.e.relatorio.semPar(pessoaSemPar{Nome: u.Nome, Email: u.Email})
			continue
		}
		if !contem(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}
