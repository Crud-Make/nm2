package tarefa

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

const (
	urlProcuracao = `"url":"{{BASE}}/anexos/procuracao.pdf"`
	campoArquivos = `{"id":"cf-arquivos","name":"Procuração","type":"attachment","type_config":{},"value":[{"id":"a1"}]},`
)

func (it *importacaoTeste) anexosNoNM(t *testing.T) int {
	t.Helper()
	return it.contar(t, `SELECT count(*) FROM tarefas_anexos WHERE tenant_id = $1`)
}

// O arquivo que o ClickUp não entrega não para a importação, vai para o relatório, e a rodada seguinte o traz uma vez só,
// com o campo de arquivos preenchido, mesmo sem a tarefa mudar no ClickUp.
func TestAnexoQueFalhouVoltaNaProximaRodada(t *testing.T) {
	for nome, status := range map[string]string{"fora do ar": "503", "sem acesso": "401", "limite": "429"} {
		t.Run(nome, func(t *testing.T) {
			it := novaImportacaoTeste(t)
			fora := `"url":"{{BASE}}/anexos/status/` + status + `"`
			it.s.Trocar("tasks_9101_0.json", `"custom_fields":[`, `"custom_fields":[`+campoArquivos)
			it.s.Trocar("tasks_9101_0.json", urlProcuracao, fora)
			it.rodarPrevia(t)
			l, r := it.rodarConfirmada(t)
			falhou := false
			for _, f := range r.Falhas {
				falhou = falhou || (f.Tipo == "anexo" && f.IDExterno == "a1" && f.Motivo == "o ClickUp não entregou o anexo")
			}
			if l.Estado != "concluida" || !falhou || it.anexosNoNM(t) != 0 {
				t.Fatalf("estado %s, %d anexos, falhas %+v; quer concluída com a falha de a1", l.Estado, it.anexosNoNM(t), r.Falhas)
			}
			it.s.Trocar("tasks_9101_0.json", fora, urlProcuracao)
			for range 2 {
				it.retomar(t)
				it.rodarPrevia(t)
				if l, _ = it.rodarConfirmada(t); l.Estado != "concluida" || it.anexosNoNM(t) != 1 {
					t.Fatalf("estado %s com %d anexos; quer concluída com 1", l.Estado, it.anexosNoNM(t))
				}
			}
			if n := it.contar(t, `SELECT count(*) FROM tarefas_campos_valores v JOIN campos c ON c.tenant_id = v.tenant_id AND c.id = v.campo_id
				JOIN tarefas_anexos a ON a.tenant_id = v.tenant_id AND v.valor ? a.id::text WHERE v.tenant_id = $1 AND c.tipo = 'arquivos'`); n != 1 {
				t.Fatalf("campos de arquivos com o anexo = %d, quer 1", n)
			}
		})
	}
}

// Spec 102, cenário 17: o anexo grande, vazio ou recusado e a descrição cortada são apontados em toda rodada, mesmo sem a
// tarefa mudar no ClickUp.
func TestOQueNaoEntrouSegueNoRelatorio(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Trocar("tasks_9101_0.json", urlProcuracao, `"url":"{{BASE}}/anexos/status/200"`)
	it.s.Trocar("tasks_9101_0.json", `"attachments":[`, `"attachments":[{"id":"a3","title":"fora.pdf","url":"https://fora.exemplo.test/fora.pdf"},`)
	it.s.Trocar("tasks_9102_0.json", `"markdown_description":""`, `"markdown_description":"`+strings.Repeat(`- item\n`, maxBlocos+1)+`"`)
	for rodada := range 3 {
		if rodada > 0 {
			it.retomar(t)
		}
		l, r := it.rodarAteOFim(t)
		var fora []string
		for _, f := range r.Falhas {
			if f.Tipo == "anexo" || f.Tipo == "descricao" {
				fora = append(fora, f.IDExterno+" "+f.Motivo)
			}
		}
		slices.Sort(fora)
		if quero := []string{"a1 anexo vazio no ClickUp", "a2 " + falhaAnexoGrande, "a3 endereço do anexo recusado",
			"t4 descrição cortada no limite da descrição em blocos"}; !slices.Equal(fora, quero) || !l.SincronizadaAte.Valid {
			t.Fatalf("rodada %d: fora = %q e marco %v; quer %q com o marco", rodada, fora, l.SincronizadaAte, quero)
		}
	}
}

// O prazo do job vencido na última tentativa ainda marca a importação como falhou, para outra poder começar.
func TestPrazoVencidoNaUltimaTentativaNaoPrendeAImportacao(t *testing.T) {
	it := novaImportacaoTeste(t)
	vencido, cancelar := context.WithCancel(t.Context())
	cancelar()
	job := &river.Job[ImportarClickUpArgs]{JobRow: &rivertype.JobRow{Attempt: tentativasImportacao, MaxAttempts: tentativasImportacao}}
	if err := it.w.desfecho(vencido, job, &execucao{tenant: it.e.tenant, id: it.id}, clickup.ErrForaDoAr); err != nil {
		t.Fatal(err)
	}
	if l, _ := it.estado(t); l.Estado != "falhou" || l.Motivo.String != motivoClickUpFora {
		t.Fatalf("estado %s/%s, quer falhou/clickup_fora", l.Estado, l.Motivo.String)
	}
}
