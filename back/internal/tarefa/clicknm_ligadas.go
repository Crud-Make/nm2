package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Campos do histórico das ligações (spec 055-B, itens 13 e 14), com o nome do contrato.
const (
	campoEsperaPor    = "esperaPor"
	campoBloqueia     = "bloqueia"
	campoRelacionadas = "relacionadas"
)

// refTarefa é o valor das linhas de histórico das ligações: a outra tarefa com o nome, para a tela escrever a frase.
type refTarefa struct {
	ID        string `json:"id"`
	Descricao string `json:"descricao"`
}

// dependenciasDaTarefa são as listas da ficha: por quem esta espera e quem ela bloqueia; a ligada em espaço privado
// que a pessoa não vê fica de fora.
func dependenciasDaTarefa(ctx context.Context, b Banco, quem sessao.Identidade, tarefa pgtype.UUID) (esperaPor, bloqueia []ItemDaLista, err error) {
	q := db.New(b)
	es, err := q.EsperaPor(ctx, db.EsperaPorParams{TenantID: quem.TenantID, TarefaID: tarefa})
	if err != nil {
		return nil, nil, fmt.Errorf("espera por: %w", err)
	}
	bs, err := q.Bloqueia(ctx, db.BloqueiaParams{TenantID: quem.TenantID, TarefaID: tarefa})
	if err != nil {
		return nil, nil, fmt.Errorf("bloqueia: %w", err)
	}
	ls := make([]db.EsperaPorRow, 0, len(bs))
	for _, l := range bs {
		ls = append(ls, db.EsperaPorRow(l))
	}
	if esperaPor, err = itensVisiveis(ctx, b, quem, es); err != nil {
		return nil, nil, err
	}
	bloqueia, err = itensVisiveis(ctx, b, quem, ls)
	return esperaPor, bloqueia, err
}

// relacionadasDaTarefa é a lista "relacionadas" da ficha, com a mesma regra do privado.
func relacionadasDaTarefa(ctx context.Context, b Banco, quem sessao.Identidade, tarefa pgtype.UUID) ([]ItemDaLista, error) {
	rs, err := db.New(b).Relacionadas(ctx, db.RelacionadasParams{TenantID: quem.TenantID, TarefaID: tarefa})
	if err != nil {
		return nil, fmt.Errorf("relacionadas: %w", err)
	}
	ls := make([]db.EsperaPorRow, 0, len(rs))
	for _, l := range rs {
		ls = append(ls, db.EsperaPorRow(l))
	}
	return itensVisiveis(ctx, b, quem, ls)
}

// itensVisiveis confere o acesso das ligadas numa query só (AcessoDasRefs) e deixa de fora as que a pessoa não vê.
func itensVisiveis(ctx context.Context, b Banco, quem sessao.Identidade, ls []db.EsperaPorRow) ([]ItemDaLista, error) {
	ids := make([]pgtype.UUID, 0, len(ls))
	for _, l := range ls {
		ids = append(ids, l.ID)
	}
	vistos, err := refsVisiveis(ctx, b, quem, ids)
	if err != nil {
		return nil, err
	}
	itens := []ItemDaLista{}
	for _, l := range ls {
		if !vistos[l.ID] {
			continue
		}
		itens = append(itens, ItemDaLista{ID: l.ID.String(), Descricao: l.Descricao, StatusID: idOuVazio(l.StatusID),
			Responsavel: responsavel(l.ResponsavelID, l.ResponsavelNome), Prioridade: l.Prioridade, Prazo: instante(l.Prazo), Fatal: l.Fatal})
	}
	return itens, nil
}

// outraVisivel lê a outra ponta da ligação: a que a pessoa não vê (ou de outro tenant) é 422 no campo do corpo.
func outraVisivel(ctx context.Context, b Banco, quem sessao.Identidade, outra pgtype.UUID, campo string) (refTarefa, error) {
	if _, err := tarefaVisivel(ctx, b, quem, outra); err != nil {
		if errors.Is(err, ErrNaoEncontrada) {
			return refTarefa{}, recusaDoCampo("Tarefa não encontrada", campo)
		}
		return refTarefa{}, err
	}
	t, err := Ver(ctx, b, quem.TenantID, outra)
	if err != nil {
		return refTarefa{}, err
	}
	return refTarefa{ID: t.ID, Descricao: t.Descricao}, nil
}

// refDe lê o nome da tarefa para o histórico da ligação.
func refDe(ctx context.Context, b Banco, tenant, id pgtype.UUID) (refTarefa, error) {
	t, err := Ver(ctx, b, tenant, id)
	if err != nil {
		return refTarefa{}, err
	}
	return refTarefa{ID: t.ID, Descricao: t.Descricao}, nil
}
