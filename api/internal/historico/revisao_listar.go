package historico

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ListarRevisao lista os registros com campo sanitizado ou a revisar, só com a cópia mascarada (o original cifrado não é
// lido), filtrados pela situação (a_revisar, revisados, todos; vazio = a_revisar) e paginados por ID. Só admin.
func (m *Modulo) ListarRevisao(ctx context.Context, quem sessao.Identidade, foto pgtype.UUID, situacao, cursor string, tamanho int) (PaginaRevisao, error) {
	if situacao == "" {
		situacao = "a_revisar"
	}
	if !slices.Contains([]string{"a_revisar", "revisados", "todos"}, situacao) {
		return PaginaRevisao{}, ErrPedidoInvalido{"situação desconhecida"}
	}
	depois, err := lerCursorReconciliacao(cursor, foto, "revisao|"+situacao)
	if err != nil {
		return PaginaRevisao{}, err
	}
	q := db.New(m.pool)
	if err := fotografiaDoAdmin(ctx, q, quem, foto); err != nil {
		return PaginaRevisao{}, err
	}
	versao, err := q.LerVersaoPermissoes(ctx, quem.TenantID)
	if err != nil {
		return PaginaRevisao{}, fmt.Errorf("ler versão das permissões: %w", err)
	}
	linhas, err := q.ListarRegistrosEmRevisao(ctx, db.ListarRegistrosEmRevisaoParams{TenantID: quem.TenantID,
		FotografiaID: foto, Depois: depois, Situacao: situacao, Limite: int32(tamanho) + 1}) //nolint:gosec // até 101
	if err != nil {
		return PaginaRevisao{}, fmt.Errorf("listar registros em revisão: %w", err)
	}
	p := PaginaRevisao{Itens: make([]RegistroEmRevisao, 0, len(linhas)), VersaoPermissoes: versao}
	if len(linhas) > tamanho {
		p.ProximoCursor = escreverCursorReconciliacao(foto, "revisao|"+situacao, linhas[tamanho-1].IDExterno)
		linhas = linhas[:tamanho]
	}
	ids := make([]pgtype.UUID, len(linhas))
	for i, l := range linhas {
		ids[i] = l.UltimoUsuarioID
	}
	nomes := lerNomes(ctx, m.fontes.NomesDeUsuarios, "usuarios", quem.TenantID, ids)
	for _, l := range linhas {
		p.Itens = append(p.Itens, revisaoDaLinha(l, nomes))
	}
	return p, nil
}

func revisaoDaLinha(l db.ListarRegistrosEmRevisaoRow, nomes map[pgtype.UUID]string) RegistroEmRevisao {
	r := RegistroEmRevisao{IDExterno: l.IDExterno, Linha: l.Linha, CamposSanitizados: l.CamposSanitizados,
		Trechos: trechosDosCampos(l.Dados, l.CamposSanitizados), ARevisar: l.ARevisar}
	if r.CamposSanitizados == nil {
		r.CamposSanitizados = []string{}
	}
	if l.Titulo.Valid {
		r.Titulo = &l.Titulo.String
	}
	if l.UltimaDecisao != "" {
		r.UltimaRevisao = &UltimaRevisao{Decisao: l.UltimaDecisao, Motivo: l.UltimoMotivo,
			Por: l.UltimoUsuarioID.String(), PorNome: nomeOuNil(nomes, l.UltimoUsuarioID), Em: l.UltimaEm.Time}
	}
	return r
}
