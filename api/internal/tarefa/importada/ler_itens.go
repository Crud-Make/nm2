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

// comentarioNoNM é um comentário da tarefa ou da subtarefa que ele diz (tarefas_comentarios, 0135:166): n é a posição na
// ordem de todos e respostaDe o n do comentário-pai.
type comentarioNoNM struct {
	N          int       `json:"n"`
	RespostaDe int       `json:"respostaDe,omitempty"`
	Subtarefa  string    `json:"subtarefa,omitempty"`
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

// comentarios lê os da tarefa e os das subtarefas numa ordem só, separados: os das subtarefas entram por último na cota.
func (l *leitor) comentarios(ctx context.Context, t pgtype.UUID, subs []db.SubtarefasDaTarefaRow) (dela, dasSubs []db.ComentariosRecentesRow, err error) {
	ids := make([]pgtype.UUID, len(subs))
	for i, s := range subs {
		ids[i] = s.ID
	}
	cs, err := db.New(l.pool).ComentariosRecentes(ctx, db.ComentariosRecentesParams{TenantID: l.quem.TenantID, TarefaID: t,
		Subtarefas: ids, Limite: maxItensDaTarefa})
	if err != nil {
		return nil, nil, fmt.Errorf("comentários da tarefa: %w", err)
	}
	for _, c := range cs {
		if c.Subtarefa == "" {
			dela = append(dela, c)
			continue
		}
		dasSubs = append(dasSubs, c)
	}
	return dela, dasSubs, nil
}

// anexosEHistorico põe os dois na tarefa, nessa prioridade na cota.
func (l *leitor) anexosEHistorico(ctx context.Context, t *tarefaNoNM) error {
	q, tenant := db.New(l.pool), l.quem.TenantID
	as, err := q.AnexosRecentes(ctx, db.AnexosRecentesParams{TenantID: tenant, TarefaID: t.id, Limite: maxItensDaTarefa})
	if err != nil {
		return fmt.Errorf("itens da tarefa: %w", err)
	}
	t.Anexos, t.AnexosAntigosDeFora = maisRecentes(as, &l.cota, lerAnexo)
	hs, err := q.HistoricoRecente(ctx, db.HistoricoRecenteParams{TenantID: tenant, TarefaID: t.id, Limite: maxItensDaTarefa})
	if err != nil {
		return fmt.Errorf("itens da tarefa: %w", err)
	}
	if err := mascararHistorico(ctx, l.pool, l.quem, hs); err != nil {
		return fmt.Errorf("itens da tarefa: %w", err)
	}
	if err := l.esconderTravadas(ctx, hs); err != nil {
		return err
	}
	nomes, err := nomesDasMudancas(ctx, l.pool, tenant, hs)
	if err != nil {
		return fmt.Errorf("itens da tarefa: %w", err)
	}
	t.Historico, t.HistoricoAntigoDeFora = maisRecentes(hs, &l.cota, nomes.lerMudanca)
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
	c := comentarioNoNM{N: int(l.N), RespostaDe: int(l.RespostaDe), Subtarefa: m(l.Subtarefa), Autor: m(l.Autor), Em: l.CriadoEm.Time, Texto: m(l.Texto)}
	if l.Subtarefa != "" {
		c.Texto = mascararCom(l.Subtarefa, l.Texto)
	}
	return c, l.Total, c.Subtarefa + c.Texto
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
