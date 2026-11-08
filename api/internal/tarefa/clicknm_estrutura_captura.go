package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// captura lê status, campos e funções de cada nó da estrutura.
type captura struct {
	q      *db.Queries
	tenant pgtype.UUID
	campos map[pgtype.UUID][]campoEstrutura // dono → campos próprios
}

// lerCampos lê numa consulta os campos próprios de todos os nós da estrutura.
func (c *captura) lerCampos(ctx context.Context, n noA2, pastas []db.ListarPastasDosEspacosRow, listas []db.ListarListasDosEspacosRow) error {
	p := db.CamposDosDonosParams{TenantID: c.tenant, EspacoIds: []pgtype.UUID{}, PastaIds: []pgtype.UUID{}, ListaIds: []pgtype.UUID{}}
	switch n.tipo {
	case noEspaco:
		p.EspacoIds = append(p.EspacoIds, n.id)
	case noLista:
		p.ListaIds = append(p.ListaIds, n.id)
	}
	for _, x := range pastas {
		p.PastaIds = append(p.PastaIds, x.ID)
	}
	for _, x := range listas {
		p.ListaIds = append(p.ListaIds, x.ID)
	}
	rows, err := c.q.CamposDosDonos(ctx, p)
	if err != nil {
		return fmt.Errorf("campos dos nós: %w", err)
	}
	c.campos = map[pgtype.UUID][]campoEstrutura{}
	for _, r := range rows {
		dono := r.EspacoID
		if r.PastaID.Valid {
			dono = r.PastaID
		} else if r.ListaID.Valid {
			dono = r.ListaID
		}
		c.campos[dono] = append(c.campos[dono], campoEstrutura{Nome: r.Nome, Tipo: r.Tipo, Config: r.Config,
			Descricao: r.Descricao.String, Obrigatorio: r.Obrigatorio, Ordem: r.Ordem.String})
	}
	return nil
}

// no monta um nó com os status próprios, os campos e as funções próprias dele.
func (c *captura) no(ctx context.Context, tipo string, id pgtype.UUID, nome, cor string, proprios bool) (estruturaNo, error) {
	e := estruturaNo{Nome: nome, Cor: cor, StatusProprios: proprios || tipo == noEspaco, Campos: c.campos[id]}
	if tipo == noLista {
		e.origem = id
	}
	if e.StatusProprios {
		rows, err := c.q.StatusDoDono(ctx, db.StatusDoDonoParams{TenantID: c.tenant, Dono: id})
		if err != nil {
			return e, fmt.Errorf("status do nó: %w", err)
		}
		e.Status = statusDaEstrutura(rows)
	}
	p := db.FuncoesLigadasDosDonosParams{TenantID: c.tenant}
	switch tipo {
	case noEspaco:
		p.EspacoID = id
	case noPasta:
		p.PastaID = id
	default:
		p.ListaID = id
	}
	fs, err := c.q.FuncoesLigadasDosDonos(ctx, p)
	if err != nil {
		return e, fmt.Errorf("funções do nó: %w", err)
	}
	for _, f := range fs {
		if e.Funcoes == nil {
			e.Funcoes = map[string]bool{}
		}
		e.Funcoes[f.Chave] = f.Ligada
	}
	return e, nil
}

func statusDaEstrutura(rows []db.StatusDoDonoRow) []statusEstrutura {
	ss := make([]statusEstrutura, 0, len(rows))
	for _, s := range rows {
		ss = append(ss, statusEstrutura{Nome: s.Nome, Cor: s.Cor, Grupo: s.Grupo, LimiteAndamento: s.LimiteAndamento.Int32})
	}
	return ss
}

// encaixar põe as pastas (com as listas delas) e as listas soltas debaixo da raiz.
func (c *captura) encaixar(ctx context.Context, raiz *estruturaNo, n noA2, pastas []db.ListarPastasDosEspacosRow, listas []db.ListarListasDosEspacosRow) error {
	if n.tipo == noLista {
		return nil
	}
	porPasta := map[pgtype.UUID][]estruturaNo{}
	for _, l := range listas {
		e, err := c.no(ctx, noLista, l.ID, l.Nome, l.Cor, l.StatusProprios)
		if err != nil {
			return err
		}
		porPasta[l.PastaID] = append(porPasta[l.PastaID], e)
	}
	if n.tipo == noPasta {
		raiz.Listas = porPasta[n.id]
		return nil
	}
	raiz.Listas = porPasta[pgtype.UUID{}]
	for _, p := range pastas {
		e, err := c.no(ctx, noPasta, p.ID, p.Nome, p.Cor, p.StatusProprios)
		if err != nil {
			return err
		}
		e.Listas = porPasta[p.ID]
		raiz.Pastas = append(raiz.Pastas, e)
	}
	return nil
}

// statusEmVigor são os status que a raiz herda hoje (os do pai em vigor).
func (c *captura) statusEmVigor(ctx context.Context, n noA2) ([]statusEstrutura, error) {
	if n.tipo == noLista {
		rows, err := c.q.StatusEmVigorDaLista(ctx, db.StatusEmVigorDaListaParams{TenantID: c.tenant, ListaID: n.id})
		if err != nil {
			return nil, fmt.Errorf("status em vigor: %w", err)
		}
		ss := make([]statusEstrutura, 0, len(rows))
		for _, s := range rows {
			ss = append(ss, statusEstrutura{Nome: s.Nome, Cor: s.Cor, Grupo: s.Grupo, LimiteAndamento: s.LimiteAndamento.Int32})
		}
		return ss, nil
	}
	rows, err := c.q.StatusDoDono(ctx, db.StatusDoDonoParams{TenantID: c.tenant, Dono: n.espacoID})
	if err != nil {
		return nil, fmt.Errorf("status do espaço: %w", err)
	}
	return statusDaEstrutura(rows), nil
}
