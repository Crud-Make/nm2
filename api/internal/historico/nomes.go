package historico

import (
	"context"
	"log/slog"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
)

// fonteDeNomes é a forma das fontes NomesDeUsuarios, NomesDeEspacos e NomesDeClientes.
type fonteDeNomes = func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)

// lerNomes chama a fonte uma vez por página, com prazo, só com os ids válidos e sem repetição. Nome é só exibição:
// fonte nil ou com erro devolve mapa vazio (nomes nulos) e loga um aviso sem dado pessoal.
func lerNomes(ctx context.Context, fonte fonteDeNomes, rotulo string, tenant pgtype.UUID, ids []pgtype.UUID) map[pgtype.UUID]string {
	unicos := make([]pgtype.UUID, 0, len(ids))
	for _, id := range ids {
		if id.Valid && !slices.Contains(unicos, id) {
			unicos = append(unicos, id)
		}
	}
	if fonte == nil || len(unicos) == 0 {
		return map[pgtype.UUID]string{}
	}
	cctx, cancelar := context.WithTimeout(ctx, prazoFonte)
	defer cancelar()
	nomes, err := fonte(cctx, tenant, unicos)
	if err != nil {
		slog.WarnContext(ctx, "historico: nomes indisponíveis; seguem nulos", "fonte", rotulo, "ids", len(unicos), "erro", err)
		return map[pgtype.UUID]string{}
	}
	if nomes == nil {
		return map[pgtype.UUID]string{}
	}
	return nomes
}

// nomeOuNil devolve o nome do id, ou nulo se o id é inválido ou não veio da fonte (nunca o id no lugar do nome).
func nomeOuNil(nomes map[pgtype.UUID]string, id pgtype.UUID) *string {
	if !id.Valid {
		return nil
	}
	n, ok := nomes[id]
	if !ok {
		return nil
	}
	return &n
}

// nomearFotografias preenche carregadaPorNome e validadaPorNome com uma leitura só para todas as fotografias.
func (m *Modulo) nomearFotografias(ctx context.Context, tenant pgtype.UUID, fotos ...*Fotografia) {
	ids := make([]pgtype.UUID, 0, 2*len(fotos))
	for _, f := range fotos {
		ids = append(ids, f.carregadaPorID, f.validadaPorID)
	}
	nomes := lerNomes(ctx, m.fontes.NomesDeUsuarios, "usuarios", tenant, ids)
	for _, f := range fotos {
		f.CarregadaPorNome = nomeOuNil(nomes, f.carregadaPorID)
		f.ValidadaPorNome = nomeOuNil(nomes, f.validadaPorID)
	}
}

// nomesDaPagina são os nomes de uma página de permissões, lidos uma vez por fonte.
type nomesDaPagina struct{ usuarios, espacos, clientes map[pgtype.UUID]string }

func (m *Modulo) nomesDasPermissoes(ctx context.Context, tenant pgtype.UUID, linhas []db.ListarPermissoesHistoricasRow) nomesDaPagina {
	us, es, cs := make([]pgtype.UUID, 0, len(linhas)), make([]pgtype.UUID, 0, len(linhas)), make([]pgtype.UUID, 0, len(linhas))
	for _, l := range linhas {
		us = append(us, l.ValidadaPor)
		if l.EspacoEstado == Identificada {
			es = append(es, l.EspacoID)
		}
		if l.ClienteEstado == Identificada {
			cs = append(cs, l.ClienteID)
		}
	}
	return nomesDaPagina{usuarios: lerNomes(ctx, m.fontes.NomesDeUsuarios, "usuarios", tenant, us),
		espacos:  lerNomes(ctx, m.fontes.NomesDeEspacos, "espacos", tenant, es),
		clientes: lerNomes(ctx, m.fontes.NomesDeClientes, "clientes", tenant, cs)}
}
