package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// copiarTarefa grava a cópia de t (com outro nome e pai) na lista dela, no primeiro não iniciado e no fim da ordem,
// com responsáveis, observadores e tags; a chave repetida devolve a cópia já feita (criada falso).
func copiarTarefa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, t db.Tarefa, descricao string, pai pgtype.UUID, chave string) (pgtype.UUID, bool, error) {
	q := db.New(tx)
	status, err := primeiroNaoIniciado(ctx, q, quem.TenantID, t.ListaID)
	if err != nil {
		return pgtype.UUID{}, false, err
	}
	p := db.CriarTarefaParams{
		TenantID: quem.TenantID, Descricao: descricao, ResponsavelID: t.ResponsavelID, Prioridade: t.Prioridade, Prazo: t.Prazo,
		ClienteID: t.ClienteID, ProcessoID: t.ProcessoID, AudienciaID: t.AudienciaID, MovimentacaoID: t.MovimentacaoID,
		Origem: OrigemPessoa, ChaveOrigem: textoOuNulo(chave), CriadaPor: quem.UsuarioID,
		Tipo: pgtype.Text{String: t.Tipo, Valid: true}, Inicio: t.Inicio, DuracaoMin: t.DuracaoMin, ContatoID: t.ContatoID,
		LinkReuniao: t.LinkReuniao, ListaID: t.ListaID, StatusID: status, TarefaPaiID: pai, TipoID: t.TipoID,
		DescricaoRica: t.DescricaoRica, PrazoComHora: pgtype.Bool{Bool: t.PrazoComHora, Valid: true},
		EstimativaMin: t.EstimativaMin, Pontos: t.Pontos, Recorrencia: t.Recorrencia,
	}
	if t.ListaID.Valid && status.Valid {
		ordem, err := noFim(q.UltimaOrdemTarefa(ctx, db.UltimaOrdemTarefaParams{TenantID: quem.TenantID, ListaID: t.ListaID, StatusID: status}))
		if err != nil {
			return pgtype.UUID{}, false, err
		}
		p.Ordem = pgtype.Text{String: ordem, Valid: true}
	}
	id, criada, err := gravar(ctx, tx, p)
	if err != nil || !criada {
		return id, criada, err
	}
	return id, true, copiarListas(ctx, tx, quem.TenantID, t.ID, id)
}

func copiarListas(ctx context.Context, tx pgx.Tx, tenant, de, para pgtype.UUID) error {
	resp, obs, tags, err := listasDaTarefa(ctx, db.New(tx), tenant, de)
	if err != nil {
		return err
	}
	return aplicarListas(ctx, tx, tenant, para, Listas{ResponsavelIDs: uuids(resp), ObservadorIDs: uuids(obs), TagIDs: uuids(tags)})
}

// uuids converte ids que vieram do banco (sempre válidos); vazio vira vazio, para trocar a lista inteira.
func uuids(ss []string) []pgtype.UUID {
	ids := make([]pgtype.UUID, len(ss))
	for i, s := range ss {
		_ = ids[i].Scan(s) // veio do banco
	}
	return ids
}

// copiarChecklists copia os checklists de uma tarefa para outra, na mesma ordem, com os itens não feitos.
func copiarChecklists(ctx context.Context, tx pgx.Tx, tenant, de, para pgtype.UUID) error {
	q := db.New(tx)
	cks, err := q.ChecklistsDaTarefa(ctx, db.ChecklistsDaTarefaParams{TenantID: tenant, TarefaID: de})
	if err != nil {
		return fmt.Errorf("checklists da tarefa: %w", err)
	}
	itens, err := q.ItensDaTarefa(ctx, db.ItensDaTarefaParams{TenantID: tenant, TarefaID: de})
	if err != nil {
		return fmt.Errorf("itens da tarefa: %w", err)
	}
	novo := map[pgtype.UUID]pgtype.UUID{}
	for _, c := range cks {
		id, err := q.CriarChecklist(ctx, db.CriarChecklistParams{TenantID: tenant, TarefaID: para, Nome: c.Nome, Ordem: c.Ordem})
		if err != nil {
			return fmt.Errorf("copiar checklist: %w", err)
		}
		novo[c.ID] = id
	}
	// os itens vêm com o primeiro nível antes dos filhos: o pai já foi copiado quando o filho chega
	for _, i := range itens {
		p := db.CriarItemChecklistParams{TenantID: tenant, ChecklistID: novo[i.ChecklistID], PaiID: novo[i.PaiID],
			Texto: i.Texto, ResponsavelID: i.ResponsavelID, Ordem: i.Ordem}
		id, err := q.CriarItemChecklist(ctx, p)
		if err != nil {
			return fmt.Errorf("copiar item: %w", err)
		}
		novo[i.ID] = id
	}
	return nil
}

// copiarSubtarefas copia as filhas diretas que a pessoa vê para debaixo de outra tarefa, cada uma com os checklists
// dela; lista válida leva as cópias para ela (o duplicar de lista da 055-A2), nula as deixa na lista de cada filha.
func copiarSubtarefas(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, de, para, lista pgtype.UUID) error {
	filhas, err := db.New(tx).SubtarefasDiretas(ctx, db.SubtarefasDiretasParams{TenantID: quem.TenantID, TarefaPaiID: de,
		VePrivado: PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID})
	if err != nil {
		return fmt.Errorf("subtarefas diretas: %w", err)
	}
	for _, f := range filhas {
		t, err := travarLinha(ctx, tx, quem.TenantID, f.ID)
		if err != nil {
			return err
		}
		if lista.Valid {
			t.ListaID = lista
		}
		id, _, err := copiarTarefa(ctx, tx, quem, t, t.Descricao, para, "")
		if err != nil {
			return err
		}
		if err := copiarChecklists(ctx, tx, quem.TenantID, t.ID, id); err != nil {
			return err
		}
	}
	return nil
}
