package tarefa

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/tarefa/passagem"
)

// grupoDoTipoClickUp traduz o tipo do status do ClickUp para o grupo do NM (spec 055-K).
var grupoDoTipoClickUp = map[string]string{
	"open": GrupoNaoIniciado, "custom": GrupoAtivo, "closed": GrupoFechado, "done": GrupoFechado,
}

// gravarStatus grava os status do ClickUp no nó: o já mapeado atualiza, o novo cria; o resto do nó fica como está.
func (e *execucao) gravarStatus(ctx context.Context, q *db.Queries, dono donoStatus, status []clickup.Status) error {
	if len(status) == 0 {
		return nil
	}
	externos := make([]string, len(status))
	for i, s := range status {
		externos[i] = s.ID
	}
	mapa, err := e.doMapa(ctx, q, tipoMapaStatus, externos)
	if err != nil {
		return err
	}
	if dono.novo { // os do mapa são do lugar de antes e ficam com ele
		mapa = nil
	}
	p := db.GravarStatusDoDonoParams{TenantID: e.tenant, EspacoID: dono.espaco, PastaID: dono.pasta, ListaID: dono.lista}
	for i, s := range status {
		grupo, ok := grupoDoTipoClickUp[s.Tipo]
		if !ok {
			grupo = GrupoAtivo
		}
		p.Ids = append(p.Ids, mapa[s.ID])
		p.Nomes = append(p.Nomes, nomeDoStatus(s.Nome))
		p.Cores = append(p.Cores, corImportada(s.Cor))
		p.Grupos = append(p.Grupos, grupo)
		p.Ordens = append(p.Ordens, int32(i))
	}
	gravados, err := q.GravarStatusDoDono(ctx, p)
	if err != nil {
		return fmt.Errorf("gravar status: %w", err)
	}
	return e.mapearStatus(ctx, q, status, p.Nomes, gravados, mapa)
}

// mapearStatus liga cada status do ClickUp ao gravado pelo nome (único no nó) e conta; ja é o mapa de antes.
func (e *execucao) mapearStatus(ctx context.Context, q *db.Queries, status []clickup.Status, nomes []string, gravados []db.GravarStatusDoDonoRow, ja map[string]pgtype.UUID) error {
	porNome := make(map[string]pgtype.UUID, len(gravados))
	for _, g := range gravados {
		porNome[g.Nome] = g.ID
	}
	var externos []string
	var internos []pgtype.UUID
	e.somarTotal(tipoMapaStatus, len(status))
	for i, s := range status {
		id, ok := porNome[nomes[i]]
		if !ok {
			e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaStatus, IDExterno: s.ID, Nome: s.Nome, Motivo: motivoDadoRecusado})
			continue
		}
		externos = append(externos, s.ID)
		internos = append(internos, id)
		_, existia := ja[s.ID]
		e.contar(tipoMapaStatus, !existia)
		apontarCorte(e, falhaImportacao{Tipo: tipoMapaStatus, IDExterno: s.ID, Nome: s.Nome}, s.Nome, maxNomeStatus)
	}
	return e.mapear(ctx, q, tipoMapaStatus, externos, internos)
}

const maxNomeStatus = 40

func nomeDoStatus(nome string) string {
	nome, _ = CortarRunas(strings.TrimSpace(nome), maxNomeStatus)
	return nome
}

// gravarTags grava as tags do espaço; casa pelo nome (a que já existe no espaço é adotada).
func (e *execucao) gravarTags(ctx context.Context, tx pgx.Tx, espaco pgtype.UUID, espacoExterno clickup.ID, tags []clickup.Tag) error {
	for _, t := range tags {
		externo := string(espacoExterno) + ":" + strings.ToLower(t.Nome)
		_, err := e.item(ctx, tx, falhaImportacao{Tipo: tipoMapaTag, IDExterno: externo, Nome: t.Nome},
			func(q *db.Queries) error {
				r, err := q.ImportarTag(ctx, db.ImportarTagParams{
					TenantID: e.tenant, EspacoID: espaco, Nome: t.Nome, Cor: corImportada(t.Fundo), Limite: maxTagsPorEspaco,
					Fonte: FonteClickUp, IDExterno: externo, ImportacaoID: e.id,
				})
				if errors.Is(err, pgx.ErrNoRows) {
					e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaTag, IDExterno: externo, Nome: t.Nome, Motivo: "o espaço chegou ao limite de tags"})
					return nil
				}
				if err != nil {
					return err
				}
				e.contar(tipoMapaTag, r.Criado)
				return nil
			})
		if err != nil {
			return err
		}
	}
	return nil
}

// tentativasDoHistorico: a queda do ClickUp ao dar o histórico de status segue a repetição do job até esta tentativa
// (~100 s de espera); dali em diante a página entra sem ele.
const tentativasDoHistorico = 4

// Os avisos do histórico de status no relatório: uma linha de cada, no máximo. Tipo status não segura o marco.
const (
	nomeDoHistorico = "Histórico de status"

	historicoRecusado = "historico"
	motivoRecusado    = "o ClickUp não entregou o histórico de status: ligue \"Total time in Status\" em ClickApps (plano Business ou " +
		"acima) e use \"Reler tudo\" para trazê-lo"
	historicoPendente = "historico-pendente"
	motivoPendente    = "o ClickUp caiu ao entregar o histórico de status de parte das tarefas: a próxima rodada pede de novo"
	historicoRemovido = "historico-removido"
	motivoRemovido    = "passagens por status que a lista não tem mais: %d; na tarefa, aparecem como (removido)"
)

var errSemHistorico = errors.New("resposta sem o histórico de nenhuma tarefa da página")

// gravarComHistorico grava a página e, na mesma transação, por quais status as tarefas dela passaram no ClickUp, lido
// antes de abri-la (spec 102, cenário 14).
func gravarComHistorico(ctx context.Context, e *execucao, p paginaImportacao, passo func(tx pgx.Tx) error) error {
	lidas, err := lerPassagens(ctx, e, p)
	if err != nil {
		return err
	}
	return e.gravar(ctx, p.proximo, func(tx pgx.Tx) error {
		if err := passo(tx); err != nil {
			return err
		}
		presas, err := tarefasPresas(ctx, e, db.New(tx), idsExternos(p.tarefas))
		if err != nil {
			return err
		}
		maps.DeleteFunc(lidas, func(id string, _ []clickup.Passagem) bool { return slices.Contains(presas, id) })
		var novas, removidas int
		_, err = e.item(ctx, tx, falhaImportacao{Tipo: tipoMapaStatus, IDExterno: p.lista, Nome: nomeDoHistorico}, func(q *db.Queries) (err error) {
			novas, removidas, err = passagem.Gravar(ctx, q, e.tenant, p.listaNM, lidas)
			return err
		})
		for range novas {
			e.relatorio.contar("historico", true)
		}
		somarRemovidas(e.relatorio, removidas)
		return err
	})
}

// lerPassagens pede o histórico de todas as tarefas da página: no incremental ela só traz as mudadas, e o "Reler tudo"
// precisa também das outras. Sem ele a página entra do mesmo jeito, com um aviso só no relatório.
func lerPassagens(ctx context.Context, e *execucao, p paginaImportacao) (map[string][]clickup.Passagem, error) {
	if len(p.tarefas) == 0 {
		return nil, nil
	}
	ps, err := e.cliente.Passagens(ctx, idsExternos(p.tarefas))
	if err == nil && len(ps) > 0 {
		return ps, nil
	}
	if err == nil {
		err = errSemHistorico
	}
	if errParada := paraAPagina(ctx, e, err); errParada != nil {
		return nil, fmt.Errorf("histórico de status: %w", errParada)
	}
	f := falhaImportacao{Tipo: tipoMapaStatus, IDExterno: historicoRecusado, Nome: nomeDoHistorico, Motivo: motivoRecusado}
	if errors.Is(err, clickup.ErrForaDoAr) {
		e.relerInteira(p.lista)
		f.IDExterno, f.Motivo = historicoPendente, motivoPendente
	}
	if avisoDoHistorico(e.relatorio, f.IDExterno) < 0 {
		e.relatorio.falhou(f)
		slog.WarnContext(ctx, "tarefa: o ClickUp não entregou o histórico de status", "importacao", e.id.String(), "erro", err)
	}
	return nil, nil
}

// paraAPagina devolve o erro que segue a regra de sempre do job: prazo vencido, limite, token recusado e, nas primeiras
// tentativas, a queda. A documentação não diz como o ClickUp recusa sem o recurso ligado; se for com o erro de token, o
// token que ainda lista os workspaces mostra que a recusa é só do histórico.
func paraAPagina(ctx context.Context, e *execucao, err error) error {
	_, limite := errors.AsType[*clickup.ErrLimite](err)
	switch {
	case ctx.Err() != nil, limite, errors.Is(err, clickup.ErrForaDoAr) && e.tentativa < tentativasDoHistorico:
		return err
	case errors.Is(err, clickup.ErrTokenInvalido):
		_, err := e.cliente.Workspaces(ctx)
		return err
	}
	return nil
}

func avisoDoHistorico(r *relatorioImportacao, id string) int {
	return linhaDoAviso(r, tipoMapaStatus, id)
}

func linhaDoAviso(r *relatorioImportacao, tipo, id string) int {
	return slices.IndexFunc(r.Falhas, func(f falhaImportacao) bool { return f.Tipo == tipo && f.IDExterno == id })
}

func somarRemovidas(r *relatorioImportacao, n int) {
	somarNoAviso(r, falhaImportacao{Tipo: tipoMapaStatus, IDExterno: historicoRemovido, Nome: nomeDoHistorico}, motivoRemovido, n)
}

// somarNoAviso soma na linha única do relatório, que é o que fica gravado entre um passo e outro; motivo tem um %d.
func somarNoAviso(r *relatorioImportacao, f falhaImportacao, motivo string, n int) {
	if n == 0 {
		return
	}
	i := linhaDoAviso(r, f.Tipo, f.IDExterno)
	if i < 0 {
		f.Motivo = fmt.Sprintf(motivo, n)
		r.falhou(f)
		return
	}
	var antes int
	_, _ = fmt.Sscanf(r.Falhas[i].Motivo, motivo, &antes) // o texto saiu daqui
	r.Falhas[i].Motivo = fmt.Sprintf(motivo, antes+n)
}
