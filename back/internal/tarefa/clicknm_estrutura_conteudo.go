package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// conteudo grava no nó recém-criado os status próprios, os campos e as funções da estrutura.
func (a aplicacao) conteudo(ctx context.Context, tipo string, id, espaco pgtype.UUID, e estruturaNo) error {
	if err := a.status(ctx, tipo, id, espaco, e); err != nil {
		return err
	}
	t := a.quem.TenantID
	if len(e.Campos) > 0 {
		p := db.CriarCamposEmLoteParams{TenantID: t, CriadoPor: a.quem.UsuarioID}
		colunaDoDono(tipo, id, &p.EspacoID, &p.PastaID, &p.ListaID)
		for _, c := range e.Campos {
			p.Nomes, p.Tipos = append(p.Nomes, c.Nome), append(p.Tipos, c.Tipo)
			p.Configs, p.Descricoes = append(p.Configs, []byte(c.Config)), append(p.Descricoes, c.Descricao)
			p.Obrigatorios, p.Ordens = append(p.Obrigatorios, c.Obrigatorio), append(p.Ordens, c.Ordem)
		}
		if _, err := a.q.CriarCamposEmLote(ctx, p); err != nil {
			return fmt.Errorf("copiar campos: %w", err)
		}
	}
	f := db.GravarFuncoesDoDonoParams{TenantID: t}
	colunaDoDono(tipo, id, &f.EspacoID, &f.PastaID, &f.ListaID)
	for _, fc := range CatalogoFuncoes { // só as chaves do catálogo de hoje: o template antigo pode ter outra
		if v, ok := e.Funcoes[fc.Chave]; ok {
			f.Chaves, f.Ligadas = append(f.Chaves, fc.Chave), append(f.Ligadas, v)
		}
	}
	if len(f.Chaves) == 0 {
		return nil
	}
	return embrulhar("copiar funções", a.q.GravarFuncoesDoDono(ctx, f))
}

// status grava os próprios (o espaço sempre tem; sem nenhum na estrutura, o template Simples) e marca a pasta ou a
// lista com status próprios; sem próprios, ela herda do pai novo.
func (a aplicacao) status(ctx context.Context, tipo string, id, espaco pgtype.UUID, e estruturaNo) error {
	t := a.quem.TenantID
	if tipo == noEspaco && len(e.Status) == 0 {
		return copiarModelo(ctx, a.q, t, espaco, pgtype.UUID{})
	}
	if !e.StatusProprios || len(e.Status) == 0 {
		return nil
	}
	p := db.GravarStatusDoDonoParams{TenantID: t}
	colunaDoDono(tipo, id, &p.EspacoID, &p.PastaID, &p.ListaID)
	for i, s := range e.Status {
		p.Ids, p.Nomes, p.Cores = append(p.Ids, pgtype.UUID{}), append(p.Nomes, s.Nome), append(p.Cores, s.Cor)
		p.Grupos, p.Ordens, p.Limites = append(p.Grupos, s.Grupo), append(p.Ordens, int32(i)), append(p.Limites, s.LimiteAndamento)
	}
	if _, err := a.q.GravarStatusDoDono(ctx, p); err != nil {
		return fmt.Errorf("copiar status: %w", err)
	}
	sim := pgtype.Bool{Bool: true, Valid: true}
	var err error
	switch tipo {
	case noPasta:
		_, err = a.q.EditarPasta(ctx, db.EditarPastaParams{StatusProprios: sim, TenantID: t, ID: id})
	case noLista:
		_, err = a.q.EditarLista(ctx, db.EditarListaParams{StatusProprios: sim, TenantID: t, ID: id})
	}
	return embrulhar("marcar status próprios", err)
}

// colunaDoDono põe o id na coluna do tipo (as outras ficam nulas).
func colunaDoDono(tipo string, id pgtype.UUID, espaco, pasta, lista *pgtype.UUID) {
	switch tipo {
	case noEspaco:
		*espaco = id
	case noPasta:
		*pasta = id
	default:
		*lista = id
	}
}

// copiarTarefasDaLista copia as tarefas de primeiro nível da lista de origem para a nova, cada uma com checklists e
// subtarefas (as cópias da 055-B), no primeiro status não iniciado da lista nova.
func copiarTarefasDaLista(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, de, para pgtype.UUID) error {
	ids, err := db.New(tx).TarefasRaizDaLista(ctx, db.TarefasRaizDaListaParams{TenantID: quem.TenantID, ListaID: de})
	if err != nil {
		return fmt.Errorf("tarefas da lista: %w", err)
	}
	for _, id := range ids {
		t, err := travarLinha(ctx, tx, quem.TenantID, id)
		if err != nil {
			return err
		}
		t.ListaID = para
		nova, _, err := copiarTarefa(ctx, tx, quem, t, t.Descricao, pgtype.UUID{}, "")
		if err != nil {
			return err
		}
		if err := copiarChecklists(ctx, tx, quem.TenantID, id, nova); err != nil {
			return err
		}
		if err := copiarSubtarefas(ctx, tx, quem, id, nova, para); err != nil {
			return err
		}
	}
	return nil
}
