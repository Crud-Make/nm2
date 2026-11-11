package tarefa

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// A folha cortada no maxItems das linhas ainda soma tudo nos totais por dia, da semana e faturável.
func TestMontarFolhaCortadaSomaTudoNosTotais(t *testing.T) {
	segunda := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	var ls []db.FolhaDaSemanaRow
	for i := range linhasFolhaMax + 3 {
		id := pgtype.UUID{Valid: true}
		id.Bytes[14], id.Bytes[15] = byte(i>>8), byte(i)
		for dia := range 2 {
			ls = append(ls, db.FolhaDaSemanaRow{TarefaID: id, TarefaDescricao: "T",
				Dia: pgtype.Date{Time: segunda.AddDate(0, 0, dia), Valid: true}, Segundos: 60, FaturavelSeg: 30})
		}
	}
	f := montarFolha(segunda, ls)
	tarefas := int64(linhasFolhaMax + 3)
	if len(f.Linhas) != linhasFolhaMax || f.Linhas[linhasFolhaMax-1].TotalSeg != 120 {
		t.Fatalf("linhas = %d, quer %d com 120 s na última", len(f.Linhas), linhasFolhaMax)
	}
	if f.TotaisPorDia[0] != 60*tarefas || f.TotaisPorDia[1] != 60*tarefas || f.TotalSeg != 120*tarefas || f.TotalFaturavelSeg != 60*tarefas {
		t.Fatalf("totais = %v, %d, %d; quer tudo somado de %d tarefas", f.TotaisPorDia, f.TotalSeg, f.TotalFaturavelSeg, tarefas)
	}
}
