package tarefa

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// maxNomeMemoria corta o nome da fonte na memória do Caco ("ClickUp · <lista> / <tarefa>").
const maxNomeMemoria = 200

// memorizarTarefa manda à memória do cliente o texto da tarefa (nome, lista, status, datas, descrição e comentários
// com autor e data) e os anexos; só com indexar_no_caco e o cliente com processamento autorizado (spec 096, item 7).
// Repetir gera nova versão da fonte, sem duplicar.
func (e *execucao) memorizarTarefa(ctx context.Context, q *db.Queries, cliente pgtype.UUID, autor AutorPasta, t db.TarefasParaVincularRow, anexos []AnexoDaPasta) error {
	ok, err := e.pasta.Autorizado(ctx, e.tenant, cliente)
	if err != nil || !ok {
		return err
	}
	cs, err := q.ComentariosParaMemoria(ctx, db.ComentariosParaMemoriaParams{TenantID: e.tenant, TarefaID: t.ID})
	if err != nil {
		return fmt.Errorf("comentários para a memória: %w", err)
	}
	nome, _ := cortarRunas("ClickUp · "+t.Lista+" / "+t.Nome, maxNomeMemoria)
	if err := e.pasta.Memorizar(ctx, e.tenant, autor, MemoriaDaPasta{ClienteID: cliente, Nome: nome, Dados: []byte(textoDaTarefa(nome, t, cs))}); err != nil {
		return fmt.Errorf("memorizar tarefa: %w", err)
	}
	for _, a := range anexos {
		if err := e.pasta.Memorizar(ctx, e.tenant, autor, MemoriaDaPasta{ClienteID: cliente, Nome: a.Nome, MidiaID: a.MidiaID}); err != nil {
			return fmt.Errorf("memorizar anexo: %w", err)
		}
	}
	return nil
}

// textoDaTarefa monta o texto da memória; as datas vão em AAAA-MM-DD.
func textoDaTarefa(titulo string, t db.TarefasParaVincularRow, cs []db.ComentariosParaMemoriaRow) string {
	var b strings.Builder
	b.WriteString(titulo + "\n\nStatus: " + t.Status + "\n")
	for _, d := range []struct {
		rotulo string
		v      pgtype.Timestamptz
	}{{"Criada em", t.CriadaEm}, {"Prazo", t.Prazo}, {"Concluída em", t.ConcluidaEm}} {
		if d.v.Valid {
			b.WriteString(d.rotulo + ": " + d.v.Time.Format("2006-01-02") + "\n")
		}
	}
	if strings.TrimSpace(t.Texto) != "" {
		b.WriteString("\nDescrição:\n" + t.Texto + "\n")
	}
	if len(cs) > 0 {
		b.WriteString("\nComentários:\n")
	}
	for _, c := range cs {
		autor := c.Autor
		if autor == "" {
			autor = "sem autor"
		}
		b.WriteString("- " + autor + " (" + c.CriadoEm.Time.Format("2006-01-02 15:04") + "): " + c.Texto + "\n")
	}
	return b.String()
}
