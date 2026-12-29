package processos

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Limites de cada lista do relatório: ele inteiro cabe no cartão.
const (
	maxNaLista     = 5
	maxAndamentos  = 3
	maxTextoDoItem = 110
	// prazosDaLeitura é quantos ListarPrazosEmAberto devolve: cheio, pode haver mais.
	prazosDaLeitura = 12
)

// relatorio são os fatos lidos agora, uma linha por fato, e de onde vieram.
type relatorio struct {
	titulo            string
	dados, fontes     []string
	cliente, processo pgtype.UUID
	em                time.Time
}

func (r relatorio) texto(narrativa string) string {
	em := r.em.In(tarefa.FusoSP).Format("02/01/2006 às 15:04")
	return strings.ToUpper(r.titulo) + "\nDados de " + em + "\n\nDADOS\n- " + strings.Join(r.dados, "\n- ") +
		"\n\nANÁLISE\n" + narrativa + "\n\nFONTES\n" + strings.Join(r.fontes, "; ") + ", no NM 2.0, em " + em + "."
}

// montarRelatorio lê os fatos do alvo no escritório de quem pede; recusa não vazia vai ao modelo como está.
func (v *vez) montarRelatorio(ctx context.Context, e entradaRelatorio) (relatorio, string, error) {
	r := relatorio{em: time.Now()}
	// O rascunho é de toda a equipe: a tarefa de espaço privado fica fora, mesmo que quem pede a veja.
	abertas, err := tarefa.AbertasComResponsaveis(ctx, v.e.pool, sessao.Identidade{TenantID: v.p.Quem.TenantID}, pgtype.UUID{}, r.em)
	if err != nil {
		return r, "", err
	}
	abertas = slices.DeleteFunc(abertas, func(t tarefa.Aberta) bool { return t.Descricao == tarefa.TituloOculto })
	switch {
	case e.Alvo == "operacao":
		return r, "", v.daOperacao(ctx, &r, abertas)
	case strings.TrimSpace(e.Busca) == "":
		return r, "Diga de qual cliente ou processo é o relatório.", nil
	case e.Alvo == "processo":
		f, recusa, err := v.resolver(ctx, e.Busca)
		if err == nil && recusa == "" {
			r.doProcesso(f)
		}
		return r, recusa, err
	case e.Alvo == "cliente":
		c, recusa, err := AcharCliente(ctx, v.e.pool, v.p.Quem.TenantID, e.Busca)
		if err != nil || recusa != "" {
			return r, recusa, err
		}
		return r, "", v.doCliente(ctx, &r, c, abertas)
	}
	return r, "Entrada inválida: alvo é cliente, processo ou operacao.", nil
}

func (r *relatorio) doProcesso(f processo.Ficha) {
	r.titulo, r.processo = "Relatório do processo "+processo.FormatarCNJ(f.NumeroCNJ), f.ID
	r.fontes = []string{"Processo /processos?aberto=" + f.ID.String()}
	if f.Cliente != nil {
		r.dados = append(r.dados, "Cliente: "+umaLinha(f.Cliente.Nome))
	}
	if f.ParteContraria != "" {
		r.dados = append(r.dados, "Parte contrária: "+umaLinha(f.ParteContraria))
	}
	r.dados = append(r.dados, linhaDoProcesso(f.Processo))
	var prazos []string
	n := 0
	for _, m := range f.LinhaDoTempo {
		if m.Prazo != nil && m.Prazo.CumpridoEm.IsZero() {
			prazos = append(prazos, data(m.Prazo.DataLimite))
		}
	}
	r.dados = append(r.dados, contagem("Prazos em aberto", len(prazos), prazos))
	for _, m := range f.LinhaDoTempo {
		if m.Leitura == nil || m.Leitura.ResumoEquipe == "" || n == maxAndamentos {
			continue
		}
		n++
		r.dados = append(r.dados, "Andamento de "+data(m.DataMovimento)+": "+umaLinha(m.Leitura.ResumoEquipe))
	}
}

func (v *vez) doCliente(ctx context.Context, r *relatorio, c controladoria.PastaAchada, abertas []tarefa.Aberta) error {
	t := v.p.Quem.TenantID
	r.titulo, r.cliente = cortar("Relatório do cliente "+umaLinha(c.Nome), 110), c.ID
	r.fontes = []string{"Pasta /controladoria/" + c.ID.String(), "processos e tarefas do cliente"}
	pg, err := processo.ListarProcessos(ctx, v.e.pool, t, processo.Filtro{ClienteID: c.ID})
	if err != nil {
		return err
	}
	ls := make([]string, len(pg.Itens))
	for i, p := range pg.Itens {
		ls[i] = linhaDoProcesso(p)
	}
	total := fmt.Sprintf("Processos: %d", len(ls))
	if pg.Proximo != "" {
		total += " ou mais"
	}
	r.dados = append(append(r.dados, total), ls[:min(len(ls), maxNaLista)]...)
	docs, err := controladoria.DocumentosFaltando(ctx, v.e.pool, t, pgtype.UUID{})
	if err != nil {
		return err
	}
	for _, d := range docs {
		if d.ClienteID == c.ID {
			r.dados = append(r.dados, contagem("Documentos faltando", len(d.Rotulos), d.Rotulos))
		}
	}
	doCliente := slices.DeleteFunc(slices.Clone(abertas), func(a tarefa.Aberta) bool { return a.ClienteID != c.ID })
	r.dados = append(r.dados, tarefasAbertas(doCliente, r.em))
	return nil
}

func (v *vez) daOperacao(ctx context.Context, r *relatorio, abertas []tarefa.Aberta) error {
	t := v.p.Quem.TenantID
	r.titulo, r.fontes = "Relatório da operação", []string{"Prazos e processos parados em /processos", "tarefas em /tarefas"}
	prazos, err := processo.ListarPrazosEmAberto(ctx, v.e.pool, t)
	if err != nil {
		return err
	}
	total, parados, err := processo.ParadosDoPainel(ctx, v.e.pool, t, processo.HojeSP(r.em))
	if err != nil {
		return err
	}
	titulo := "Prazos em aberto"
	if len(prazos) == prazosDaLeitura {
		titulo = "Prazos em aberto mais próximos (pode haver outros)"
	}
	ps := make([]string, len(prazos))
	for i, p := range prazos {
		limite, _ := time.Parse(time.DateOnly, p.DataLimite)
		ps[i] = data(limite) + " no " + processo.FormatarCNJ(p.NumeroCNJ)
	}
	qs := make([]string, len(parados))
	for i, p := range parados {
		qs[i] = fmt.Sprintf("%s há %d dias", processo.FormatarCNJ(p.Numero), p.DiasParado)
	}
	r.dados = append(r.dados, contagem(titulo, len(ps), ps), contagem("Processos parados", int(total), qs), tarefasAbertas(abertas, r.em))
	return nil
}

func linhaDoProcesso(p processo.Processo) string {
	s := fmt.Sprintf("Processo %s: %s, %d dias sem andamento", processo.FormatarCNJ(p.NumeroCNJ), p.Situacao, p.DiasParado)
	if !p.ProximoPrazo.IsZero() {
		s += ", próximo prazo " + data(p.ProximoPrazo)
	}
	return s
}

func tarefasAbertas(ts []tarefa.Aberta, agora time.Time) string {
	atrasadas, semDono := 0, 0
	for _, t := range ts {
		if t.Prazo != nil && t.Prazo.Before(agora) {
			atrasadas++
		}
		if len(t.Responsaveis) == 0 {
			semDono++
		}
	}
	return fmt.Sprintf("Tarefas abertas (sem as de espaço privado): %d, atrasadas: %d, sem responsável: %d", len(ts), atrasadas, semDono)
}

// contagem é o total de verdade com os primeiros da lista; o que não coube é dito.
func contagem(nome string, total int, itens []string) string {
	s := fmt.Sprintf("%s: %d", nome, total)
	mostra := itens[:min(len(itens), maxNaLista)]
	if len(mostra) == 0 {
		return s
	}
	s += " (" + strings.Join(mostra, "; ")
	if total > len(mostra) {
		s += fmt.Sprintf("; e mais %d", total-len(mostra))
	}
	return s + ")"
}

func umaLinha(s string) string { return cortar(strings.Join(strings.Fields(s), " "), maxTextoDoItem) }

func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
