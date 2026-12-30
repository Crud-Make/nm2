package importada

import (
	"context"
	"fmt"
	"time"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// ligadaNoNM é uma tarefa ligada a esta; Relacao diz como (espera por, bloqueia, ligada a) e falta na de cima.
type ligadaNoNM struct {
	Relacao string `json:"relacao,omitempty"`
	Titulo  string `json:"titulo"`
	Status  string `json:"status"`
	Link    string `json:"link"`
}

// subtarefaNoNM é uma subtarefa de qualquer nível (1 é a filha direta), logo abaixo da tarefa de que ela é. Sem ConcluidaEm, a
// concluída veio da importação sem a data.
type subtarefaNoNM struct {
	Nivel        int        `json:"nivel"`
	Titulo       string     `json:"titulo"`
	Status       string     `json:"status"`
	Responsaveis []string   `json:"responsaveis,omitempty"`
	Prazo        *time.Time `json:"prazo,omitempty"`
	Concluida    bool       `json:"concluida"`
	ConcluidaEm  *time.Time `json:"concluidaEm,omitempty"`
	Arquivada    bool       `json:"arquivada"`
	Link         string     `json:"link"`
}

// ligadas põe a tarefa de cima e as dependências que quem pede vê; das que ele não vê, nem a conta sai (spec 116, item 11).
func (l *leitor) ligadas(ctx context.Context, t *tarefaNoNM) error {
	ls, err := db.New(l.pool).LigadasDaTarefa(ctx, db.LigadasDaTarefaParams{TenantID: l.quem.TenantID, TarefaID: t.id,
		Travados: l.travados, VePrivado: tarefa.PodeVerPrivado(l.quem.Papel), UsuarioID: l.quem.UsuarioID})
	if err != nil {
		return fmt.Errorf("ligadas à tarefa: %w", err)
	}
	if len(ls) > 0 && ls[0].Relacao == "acima" { // a primeira na ordem da consulta
		cima, _ := lerLigada(ls[0])
		cima.Relacao = ""
		t.TarefaDeCima, ls = &cima, ls[1:]
	}
	t.Dependencias, t.DependenciasDeFora = queCabem(ls, &l.cota, lerLigada)
	return nil
}

func lerLigada(l db.LigadasDaTarefaRow) (ligadaNoNM, string) {
	m := conhecimento.MascararCredenciais
	g := ligadaNoNM{Relacao: l.Relacao, Titulo: m(l.Titulo), Status: m(l.Status), Link: linkDaTarefa(l.ID.String())}
	return g, g.Titulo + g.Status
}

func lerSubtarefa(l db.SubtarefasDaTarefaRow) (subtarefaNoNM, string) {
	m := conhecimento.MascararCredenciais
	s := subtarefaNoNM{Nivel: int(l.Nivel), Titulo: m(l.Titulo), Status: m(l.Status), Responsaveis: l.Responsaveis,
		Prazo: tarefa.Instante(l.Prazo), Concluida: l.Concluida, ConcluidaEm: tarefa.Instante(l.ConcluidaEm),
		Arquivada: l.Arquivada, Link: linkDaTarefa(l.ID.String())}
	return s, s.Titulo + s.Status
}
