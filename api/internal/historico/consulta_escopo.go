package historico

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// prazoFonte limita cada leitura de outro módulo; nenhuma roda com a transação da consulta aberta.
const prazoFonte = 10 * time.Second

// lerEscopo lê a cada chamada o que a pessoa vê agora: espaços visíveis, áreas, clientes travados e
// clientes válidos. Fonte nil ou com erro fecha a consulta de quem não é admin.
func (m *Modulo) lerEscopo(ctx context.Context, quem sessao.Identidade) (escopo, error) {
	if quem.Papel == sessao.Admin {
		return escopo{admin: true}, nil
	}
	e := escopo{areas: slices.Clone(quem.Areas)}
	if m.fontes.EspacosVisiveis == nil || m.fontes.ClientesTravados == nil || m.fontes.ClientesValidos == nil {
		return escopo{}, fmt.Errorf("escopo: fontes não ligadas")
	}
	cctx, cancelar := context.WithTimeout(ctx, prazoFonte)
	defer cancelar()
	var err error
	if e.espacos, err = m.fontes.EspacosVisiveis(cctx, quem); err != nil {
		return escopo{}, fmt.Errorf("espaços visíveis: %w", err)
	}
	if e.travados, err = m.fontes.ClientesTravados(cctx, quem.TenantID); err != nil {
		return escopo{}, fmt.Errorf("clientes travados: %w", err)
	}
	if e.validos, err = m.fontes.ClientesValidos(cctx, quem.TenantID); err != nil {
		return escopo{}, fmt.Errorf("clientes válidos: %w", err)
	}
	return e, nil
}

// enriquecer põe a tarefa do NM (só se a pessoa vê o espaço dela) e as fontes do acervo que ela pode ver.
func (m *Modulo) enriquecer(ctx context.Context, quem sessao.Identidade, esc escopo, itens []ItemRegistro) error {
	if len(itens) == 0 || m.fontes.TarefasDoMapa == nil || m.fontes.FontesDasTarefas == nil {
		return nil
	}
	ids := make([]string, 0, len(itens))
	for _, i := range itens {
		ids = append(ids, i.IDExterno)
	}
	cctx, cancelar := context.WithTimeout(ctx, prazoFonte)
	defer cancelar()
	mapa, err := m.fontes.TarefasDoMapa(cctx, quem.TenantID, ids)
	if err != nil {
		return fmt.Errorf("tarefas do mapa: %w", err)
	}
	fontes, err := m.fontes.FontesDasTarefas(cctx, quem, ids)
	if err != nil {
		return fmt.Errorf("fontes das tarefas: %w", err)
	}
	for k := range itens {
		if t, ok := mapa[itens[k].IDExterno]; ok && t.TarefaID.Valid && (esc.admin || slices.Contains(esc.espacos, t.EspacoID)) {
			itens[k].TarefaNm = textoAtual(t.TarefaID.String())
		}
		for _, f := range fontes[itens[k].IDExterno] {
			itens[k].FontesAcervo = append(itens[k].FontesAcervo, FonteDoItem(f))
		}
	}
	return nil
}

// lerUUID aceita vazio (a referência) ou um uuid; outra coisa é pedido inválido.
func lerUUID(s string) (pgtype.UUID, error) {
	var id pgtype.UUID
	if s == "" {
		return id, nil
	}
	if err := id.Scan(s); err != nil {
		return id, fmt.Errorf("%w: fotografiaId", ErrConsultaInvalida)
	}
	return id, nil
}
