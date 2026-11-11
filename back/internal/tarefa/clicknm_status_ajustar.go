package tarefa

import (
	"context"
	"errors"
	"fmt"

	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// ajuste é o PUT .../status já carregado: o nó, os status que valiam nele e as listas afetadas.
type ajuste struct {
	q         *db.Queries
	quem      sessao.Identidade
	no        noStatus
	proprios  bool
	pedido    PedidoStatus
	antigos   []StatusLista
	herdeiras []pgtype.UUID
}

// AjustarStatus grava os status próprios do nó ou o faz herdar do pai, levando as tarefas pelo mapa (spec 055, itens
// 3 a 5). Tudo numa transação: o nome único é conferido no commit e vira 422.
func AjustarStatus(ctx context.Context, b Transacional, quem sessao.Identidade, tipo string, id pgtype.UUID, p PedidoStatus) (ConjuntoStatus, error) {
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		a, err := carregarAjuste(ctx, db.New(tx), quem, tipo, id, p)
		if err != nil {
			return err
		}
		return a.aplicar(ctx)
	})
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok && pe.Code == "23505" {
		return ConjuntoStatus{}, regra422(tituloNomeStatus)
	}
	// o RESTRICT barrou apagar um status que ganhou tarefa depois da conferência: corrida, não pedido inválido
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok && pe.Code == "23503" && pe.ConstraintName == "tarefas_status_fk" {
		return ConjuntoStatus{}, &ErrRegraClickNM{Status: http.StatusConflict, Titulo: "Os status mudaram ao mesmo tempo; tente de novo"}
	}
	if err != nil {
		return ConjuntoStatus{}, err
	}
	return VerStatus(ctx, b, quem, tipo, id)
}

func carregarAjuste(ctx context.Context, q *db.Queries, quem sessao.Identidade, tipo string, id pgtype.UUID, p PedidoStatus) (ajuste, error) {
	// trava antes de ler antigos e herdeiras: um lugar ou outro ajuste no meio não muda o que foi lido
	if err := travarArvore(ctx, q, quem.TenantID); err != nil {
		return ajuste{}, err
	}
	n, err := carregarNo(ctx, q, quem, tipo, id)
	if err != nil {
		return ajuste{}, err
	}
	a := ajuste{q: q, quem: quem, no: n, proprios: *p.Proprios, pedido: p}
	if !a.proprios && n.tipo == noEspaco {
		return ajuste{}, regra422(tituloEspacoHerda)
	}
	if t := validarConjunto(p.Status); a.proprios && t != "" {
		return ajuste{}, regra422(t)
	}
	if a.antigos, err = statusDoDono(ctx, q, quem.TenantID, n.donoID); err != nil {
		return ajuste{}, err
	}
	if a.herdeiras, err = q.ListasHerdeiras(ctx, n.herdeiras); err != nil {
		return ajuste{}, fmt.Errorf("listas herdeiras: %w", err)
	}
	return a, nil
}

// aplicar segue a ordem que o banco pede: grava, leva as tarefas pelo mapa, acerta o grupo e só então apaga.
func (a ajuste) aplicar(ctx context.Context) error {
	ficam, err := a.ficam()
	if err != nil {
		return err
	}
	saem := saindo(a.antigos, ficam)
	mapa := mapaPorOrigem(a.pedido.Mapa)
	if err := a.conferirMapa(ctx, saem, mapa); err != nil {
		return err
	}
	destinos, err := a.gravar(ctx)
	if err != nil {
		return err
	}
	de, para, err := resolverMapa(saem, mapa, destinos)
	if err != nil {
		return err
	}
	t := a.quem.TenantID
	if _, err := a.q.AplicarMapaStatus(ctx, db.AplicarMapaStatusParams{UsuarioID: a.quem.UsuarioID, TenantID: t, ListaIds: a.herdeiras, De: de, Para: para}); err != nil {
		return fmt.Errorf("aplicar mapa: %w", err)
	}
	if _, err := a.q.AcertarStatusPeloGrupo(ctx, db.AcertarStatusPeloGrupoParams{UsuarioID: a.quem.UsuarioID, TenantID: t, ListaIds: a.herdeiras}); err != nil {
		return fmt.Errorf("acertar grupo: %w", err)
	}
	if err := a.apagar(ctx, destinos); err != nil {
		return err
	}
	if err := a.marcarProprios(ctx); err != nil {
		return err
	}
	return avisarClickNM(ctx, a.q, t, a.no.espacoID, listaDoNo(a.no))
}

// ficam são os status que seguem valendo; id pedido que não é próprio do nó é 422.
func (a ajuste) ficam() (map[string]bool, error) {
	ficam := map[string]bool{}
	if !a.proprios && !a.no.proprios {
		for _, s := range a.antigos {
			ficam[s.ID] = true
		}
		return ficam, nil
	}
	if !a.proprios {
		return ficam, nil
	}
	meus := map[string]bool{}
	for _, s := range a.antigos {
		meus[s.ID] = a.no.proprios
	}
	for _, s := range a.pedido.Status {
		if s.ID != "" && !meus[s.ID] {
			return nil, regra422(tituloStatusAlheio)
		}
		ficam[s.ID] = s.ID != ""
	}
	return ficam, nil
}

// conferirMapa exige destino para todo status que sai e ainda tem tarefa nas listas afetadas (422 com faltam).
func (a ajuste) conferirMapa(ctx context.Context, saem []string, mapa map[string]string) error {
	if len(saem) == 0 {
		return nil
	}
	rows, err := a.q.ContarTarefasPorStatus(ctx, db.ContarTarefasPorStatusParams{TenantID: a.quem.TenantID, ListaIds: a.herdeiras})
	if err != nil {
		return fmt.Errorf("contar tarefas por status: %w", err)
	}
	comTarefa := map[string]bool{}
	for _, r := range rows {
		comTarefa[r.StatusID.String()] = r.Total > 0
	}
	if faltam := faltamNoMapa(saem, comTarefa, mapa); len(faltam) > 0 {
		return &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: tituloMapaFaltando, Faltam: faltam}
	}
	return nil
}

func statusDoDono(ctx context.Context, q *db.Queries, tenant, dono pgtype.UUID) ([]StatusLista, error) {
	rows, err := q.StatusDoDono(ctx, db.StatusDoDonoParams{TenantID: tenant, Dono: dono})
	if err != nil {
		return nil, fmt.Errorf("status do dono: %w", err)
	}
	return statusDe(rows), nil
}

func listaDoNo(n noStatus) pgtype.UUID {
	if n.tipo == noLista {
		return n.id
	}
	return pgtype.UUID{}
}
