package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// captura lê status, campos e funções de cada nó da estrutura, tudo numa consulta por tipo (sem query dentro de
// for): lerCampos e lerStatusEFuncoes leem a raiz e os filhos de uma vez; no só monta do que já foi lido.
type captura struct {
	q       *db.Queries
	tenant  pgtype.UUID
	campos  map[pgtype.UUID][]campoEstrutura  // dono → campos próprios
	funcoes map[pgtype.UUID]map[string]bool   // dono → funções próprias
	status  map[pgtype.UUID][]statusEstrutura // dono → status próprios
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

// lerStatusEFuncoes lê numa consulta cada (status próprios de quem tem; funções próprias de todos) os nós da
// estrutura: a raiz, as pastas e as listas.
func (c *captura) lerStatusEFuncoes(ctx context.Context, n noA2, pastas []db.ListarPastasDosEspacosRow, listas []db.ListarListasDosEspacosRow) error {
	fp, donos := arranjosDoLote(n, pastas, listas)
	fp.TenantID = c.tenant
	fs, err := c.q.FuncoesLigadasDosDonosEmLote(ctx, fp)
	if err != nil {
		return fmt.Errorf("funções dos nós: %w", err)
	}
	c.funcoes = agruparFuncoesDoLote(fs)
	c.status = map[pgtype.UUID][]statusEstrutura{}
	if len(donos) == 0 {
		return nil
	}
	ss, err := c.q.StatusDosDonos(ctx, db.StatusDosDonosParams{TenantID: c.tenant, Donos: donos})
	if err != nil {
		return fmt.Errorf("status dos nós: %w", err)
	}
	for _, s := range ss {
		c.status[s.Dono] = append(c.status[s.Dono],
			statusEstrutura{Nome: s.Nome, Cor: s.Cor, Grupo: s.Grupo, LimiteAndamento: s.LimiteAndamento.Int32})
	}
	return nil
}

// arranjosDoLote monta os ids da raiz e dos filhos por tipo (para a busca de funções) e os donos com status
// próprios (para a busca de status) — os dois em lote, sem query dentro de for.
func arranjosDoLote(n noA2, pastas []db.ListarPastasDosEspacosRow, listas []db.ListarListasDosEspacosRow) (db.FuncoesLigadasDosDonosEmLoteParams, []pgtype.UUID) {
	fp := db.FuncoesLigadasDosDonosEmLoteParams{EspacoIds: []pgtype.UUID{}, PastaIds: []pgtype.UUID{}, ListaIds: []pgtype.UUID{}}
	var donos []pgtype.UUID
	switch n.tipo {
	case noEspaco:
		fp.EspacoIds = append(fp.EspacoIds, n.id)
	case noLista:
		fp.ListaIds = append(fp.ListaIds, n.id)
	default:
		fp.PastaIds = append(fp.PastaIds, n.id)
	}
	if n.statusProprios || n.tipo == noEspaco {
		donos = append(donos, n.id)
	}
	for _, p := range pastas {
		fp.PastaIds = append(fp.PastaIds, p.ID)
		if p.StatusProprios {
			donos = append(donos, p.ID)
		}
	}
	for _, l := range listas {
		fp.ListaIds = append(fp.ListaIds, l.ID)
		if l.StatusProprios {
			donos = append(donos, l.ID)
		}
	}
	return fp, donos
}

// agruparFuncoesDoLote junta as linhas por dono (espaço, pasta ou lista).
func agruparFuncoesDoLote(fs []db.FuncoesLigadasDosDonosEmLoteRow) map[pgtype.UUID]map[string]bool {
	m := map[pgtype.UUID]map[string]bool{}
	for _, f := range fs {
		dono := f.EspacoID
		if f.PastaID.Valid {
			dono = f.PastaID
		} else if f.ListaID.Valid {
			dono = f.ListaID
		}
		if m[dono] == nil {
			m[dono] = map[string]bool{}
		}
		m[dono][f.Chave] = f.Ligada
	}
	return m
}

// no monta um nó com os status, campos e funções próprios já lidos por lerCampos e lerStatusEFuncoes.
func (c *captura) no(tipo string, id pgtype.UUID, nome, cor string, proprios bool) estruturaNo {
	e := estruturaNo{Nome: nome, Cor: cor, StatusProprios: proprios || tipo == noEspaco, Campos: c.campos[id],
		Funcoes: c.funcoes[id]}
	if tipo == noLista {
		e.origem = id
	}
	if e.StatusProprios {
		e.Status = c.status[id]
	}
	return e
}

func statusDaEstrutura(rows []db.StatusDoDonoRow) []statusEstrutura {
	ss := make([]statusEstrutura, 0, len(rows))
	for _, s := range rows {
		ss = append(ss, statusEstrutura{Nome: s.Nome, Cor: s.Cor, Grupo: s.Grupo, LimiteAndamento: s.LimiteAndamento.Int32})
	}
	return ss
}

// encaixar põe as pastas (com as listas delas) e as listas soltas debaixo da raiz.
func (c *captura) encaixar(raiz *estruturaNo, n noA2, pastas []db.ListarPastasDosEspacosRow, listas []db.ListarListasDosEspacosRow) {
	if n.tipo == noLista {
		return
	}
	porPasta := map[pgtype.UUID][]estruturaNo{}
	for _, l := range listas {
		porPasta[l.PastaID] = append(porPasta[l.PastaID], c.no(noLista, l.ID, l.Nome, l.Cor, l.StatusProprios))
	}
	if n.tipo == noPasta {
		raiz.Listas = porPasta[n.id]
		return
	}
	raiz.Listas = porPasta[pgtype.UUID{}]
	for _, p := range pastas {
		e := c.no(noPasta, p.ID, p.Nome, p.Cor, p.StatusProprios)
		e.Listas = porPasta[p.ID]
		raiz.Pastas = append(raiz.Pastas, e)
	}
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
