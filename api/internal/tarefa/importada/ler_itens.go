package importada

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// comentarioNoNM é um comentário da tarefa (tarefas_comentarios, 0135:166): n é a posição na ordem de todos e
// respostaDe o n do comentário-pai.
type comentarioNoNM struct {
	N          int       `json:"n"`
	RespostaDe int       `json:"respostaDe,omitempty"`
	Autor      string    `json:"autor,omitempty"`
	Em         time.Time `json:"em"`
	Texto      string    `json:"texto"`
}

// anexoNoNM é um anexo da tarefa (tarefas_anexos, 0135:207); gravadoEm é a data da gravação no NM, que no anexo
// importado é a da importação.
type anexoNoNM struct {
	Nome      string    `json:"nome"`
	GravadoEm time.Time `json:"gravadoEm"`
}

// mudancaNoNM é uma linha do histórico gravado no NM (tarefas_historico, 0135:228), dita com os nomes no lugar dos ids.
type mudancaNoNM struct {
	Mudanca string    `json:"mudanca"`
	Autor   string    `json:"autor,omitempty"`
	Fonte   string    `json:"fonte"`
	Em      time.Time `json:"em"`
}

// lerItens põe na tarefa os comentários, os anexos e o histórico, nessa prioridade na cota.
func lerItens(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade, t *tarefaNoNM, cota *cotaDeTexto) error {
	q, tenant := db.New(pool), quem.TenantID
	cs, err := q.ComentariosRecentes(ctx, db.ComentariosRecentesParams{TenantID: tenant, TarefaID: t.id, Limite: maxItensDaTarefa})
	if err != nil {
		return fmt.Errorf("itens da tarefa: %w", err)
	}
	t.Comentarios, t.ComentariosAntigosDeFora = maisRecentes(cs, cota, lerComentario)
	as, err := q.AnexosRecentes(ctx, db.AnexosRecentesParams{TenantID: tenant, TarefaID: t.id, Limite: maxItensDaTarefa})
	if err != nil {
		return fmt.Errorf("itens da tarefa: %w", err)
	}
	t.Anexos, t.AnexosAntigosDeFora = maisRecentes(as, cota, lerAnexo)
	hs, err := q.HistoricoRecente(ctx, db.HistoricoRecenteParams{TenantID: tenant, TarefaID: t.id, Limite: maxItensDaTarefa})
	if err != nil {
		return fmt.Errorf("itens da tarefa: %w", err)
	}
	if err := mascararHistorico(ctx, pool, quem, hs); err != nil {
		return fmt.Errorf("itens da tarefa: %w", err)
	}
	nomes, err := nomesDasMudancas(ctx, pool, tenant, hs)
	if err != nil {
		return fmt.Errorf("itens da tarefa: %w", err)
	}
	t.Historico, t.HistoricoAntigoDeFora = maisRecentes(hs, cota, nomes.lerMudanca)
	return nil
}

// mascararHistorico troca, como a Atividade da tela, a tarefa ou lista de espaço privado que a mudança cita e quem pede não vê.
func mascararHistorico(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade, hs []db.HistoricoRecenteRow) error {
	ls := make([]db.AtividadeDaTarefaRow, len(hs))
	for i, h := range hs {
		ls[i] = db.AtividadeDaTarefaRow{Campo: pgtype.Text{String: h.Campo, Valid: true}, Antes: []byte(h.Antes), Depois: []byte(h.Depois)}
	}
	if err := tarefa.MascararRefs(ctx, pool, quem, ls); err != nil {
		return err
	}
	for i, l := range ls {
		hs[i].Antes, hs[i].Depois = string(l.Antes), string(l.Depois)
	}
	return nil
}

// maisRecentes fica com as linhas (da mais recente para a mais antiga) que cabem inteiras na cota e as devolve em ordem
// cronológica, com quantas ficaram de fora do total.
func maisRecentes[L, T any](linhas []L, cota *cotaDeTexto, ler func(L) (item T, total int32, texto string)) ([]T, int) {
	itens, total, cheia := []T{}, 0, false
	for _, l := range linhas {
		item, n, texto := ler(l)
		total, cheia = int(n), cheia || !cota.cabe(texto)
		if !cheia {
			itens = append(itens, item)
		}
	}
	slices.Reverse(itens)
	return itens, total - len(itens)
}

// lerComentario lê o comentário mascarado, o total e o texto que conta na cota.
func lerComentario(l db.ComentariosRecentesRow) (comentarioNoNM, int32, string) {
	m := conhecimento.MascararCredenciais
	c := comentarioNoNM{N: int(l.N), RespostaDe: int(l.RespostaDe), Autor: m(l.Autor), Em: l.CriadoEm.Time, Texto: m(l.Texto)}
	return c, l.Total, c.Texto
}

// lerAnexo lê o anexo com o nome mascarado, o total e o nome, que conta na cota.
func lerAnexo(l db.AnexosRecentesRow) (anexoNoNM, int32, string) {
	a := anexoNoNM{Nome: conhecimento.MascararCredenciais(l.Nome), GravadoEm: l.CriadoEm.Time}
	return a, l.Total, a.Nome
}

// lerMudanca lê a mudança já com os nomes e mascarada, o total e a frase, que conta na cota.
func (n nomesDoHistorico) lerMudanca(l db.HistoricoRecenteRow) (mudancaNoNM, int32, string) {
	h := mudancaNoNM{Mudanca: n.frase(l), Autor: conhecimento.MascararCredenciais(l.Autor), Fonte: l.Fonte, Em: l.Em.Time}
	return h, l.Total, h.Mudanca
}
