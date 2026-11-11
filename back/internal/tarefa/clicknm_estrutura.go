package tarefa

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Estrutura de um nó (spec 055-A2, item 9): o que o duplicar copia e o template guarda (jsonb), nunca tarefas.

// estruturaNo é um espaço, pasta ou lista com o que está dentro.
type estruturaNo struct {
	Nome           string            `json:"nome"`
	Cor            string            `json:"cor"`
	Icone          string            `json:"icone,omitempty"`
	Privado        bool              `json:"privado,omitempty"`
	StatusProprios bool              `json:"statusProprios"`
	Status         []statusEstrutura `json:"status,omitempty"`
	Campos         []campoEstrutura  `json:"campos,omitempty"`
	Funcoes        map[string]bool   `json:"funcoes,omitempty"`
	Pastas         []estruturaNo     `json:"pastas,omitempty"`
	Listas         []estruturaNo     `json:"listas,omitempty"`
	// origem é a lista de onde o duplicar com tarefas copia; membros, os do espaço duplicado. Fora do template.
	origem  pgtype.UUID
	membros []pgtype.UUID
}

// statusEstrutura é um status próprio do nó, na ordem.
type statusEstrutura struct {
	Nome            string `json:"nome"`
	Cor             string `json:"cor"`
	Grupo           string `json:"grupo"`
	LimiteAndamento int32  `json:"limiteAndamento,omitempty"`
}

// campoEstrutura é um campo próprio do nó (os acrescentados de outro nó não vão).
type campoEstrutura struct {
	Nome        string          `json:"nome"`
	Tipo        string          `json:"tipo"`
	Config      json.RawMessage `json:"config"`
	Descricao   string          `json:"descricao,omitempty"`
	Obrigatorio bool            `json:"obrigatorio,omitempty"`
	Ordem       string          `json:"ordem,omitempty"`
}

// capturarEstrutura lê o nó e o que está dentro (arquivados também; a lixeira não). materializar dá à raiz de pasta
// ou lista os status em vigor como próprios: o template aplicado noutro lugar não herda de um pai diferente.
func capturarEstrutura(ctx context.Context, q *db.Queries, tenant pgtype.UUID, n noA2, materializar bool) (estruturaNo, error) {
	pastas, listas, err := filhosDoNo(ctx, q, tenant, n)
	if err != nil {
		return estruturaNo{}, err
	}
	c := captura{q: q, tenant: tenant}
	if err := c.lerCampos(ctx, n, pastas, listas); err != nil {
		return estruturaNo{}, err
	}
	if err := c.lerStatusEFuncoes(ctx, n, pastas, listas); err != nil {
		return estruturaNo{}, err
	}
	raiz := c.no(n.tipo, n.id, n.nome, n.cor, n.statusProprios)
	c.encaixar(&raiz, n, pastas, listas)
	if n.tipo == noEspaco {
		if err := dadosDoEspaco(ctx, q, tenant, n.id, &raiz); err != nil {
			return raiz, err
		}
	}
	if materializar && !raiz.StatusProprios {
		raiz.StatusProprios = true
		raiz.Status, err = c.statusEmVigor(ctx, n)
	}
	return raiz, err
}

// filhosDoNo são as pastas e listas fora da lixeira dentro do nó (a lista só a si mesma).
func filhosDoNo(ctx context.Context, q *db.Queries, tenant pgtype.UUID, n noA2) ([]db.ListarPastasDosEspacosRow, []db.ListarListasDosEspacosRow, error) {
	if n.tipo == noLista {
		return nil, nil, nil
	}
	ids := []pgtype.UUID{n.espacoID}
	ps, err := q.ListarPastasDosEspacos(ctx, db.ListarPastasDosEspacosParams{TenantID: tenant, EspacoIds: ids, IncluirArquivados: true})
	if err != nil {
		return nil, nil, fmt.Errorf("pastas do nó: %w", err)
	}
	ls, err := q.ListarListasDosEspacos(ctx, db.ListarListasDosEspacosParams{TenantID: tenant, EspacoIds: ids, IncluirArquivados: true})
	if err != nil {
		return nil, nil, fmt.Errorf("listas do nó: %w", err)
	}
	var pastas []db.ListarPastasDosEspacosRow
	for _, p := range ps {
		if n.tipo == noEspaco || p.ID == n.id {
			pastas = append(pastas, p)
		}
	}
	var listas []db.ListarListasDosEspacosRow
	for _, l := range ls {
		if n.tipo == noEspaco || l.PastaID == n.id {
			listas = append(listas, l)
		}
	}
	return pastas, listas, nil
}

// dadosDoEspaco completa a raiz espaço com ícone, privado e membros.
func dadosDoEspaco(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID, raiz *estruturaNo) error {
	es, err := q.ListarEspacosVisiveis(ctx, db.ListarEspacosVisiveisParams{TenantID: tenant, VeTodos: true, IncluirArquivados: true})
	if err != nil {
		return fmt.Errorf("dados do espaço: %w", err)
	}
	for _, e := range es {
		if e.ID == id {
			raiz.Icone, raiz.Privado, raiz.membros = e.Icone.String, e.Privado, e.Membros
		}
	}
	return nil
}
