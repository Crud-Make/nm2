package docliente

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// ItemAberto é um item de checklist por fazer; DentroDe é o item de que ele faz parte, vazio no de fora.
type ItemAberto struct {
	TarefaID          pgtype.UUID
	Tarefa, Checklist string
	DentroDe, Texto   string
	Responsavel       string
}

// ItensAbertos devolve até teto itens de checklist por fazer das tarefas abertas do cliente, com o total (spec 116, item 12). A
// tarefa de espaço privado que a pessoa não vê não entra nem no total.
func ItensAbertos(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, cliente pgtype.UUID, teto int32) ([]ItemAberto, int, error) {
	if !cliente.Valid { // nulo, a consulta traria os do escritório todo
		return nil, 0, nil
	}
	linhas, err := db.New(b).ItensAbertosDoCliente(ctx, db.ItensAbertosDoClienteParams{TenantID: quem.TenantID, ClienteID: cliente,
		VePrivado: tarefa.PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID, Teto: teto})
	if err != nil {
		return nil, 0, fmt.Errorf("itens de checklist do cliente: %w", err)
	}
	total, is := 0, make([]ItemAberto, len(linhas))
	for i, l := range linhas {
		total = int(l.Total)
		is[i] = ItemAberto{TarefaID: l.TarefaID, Tarefa: l.Tarefa, Checklist: l.Checklist, DentroDe: l.DentroDe, Texto: l.Texto,
			Responsavel: l.Responsavel}
	}
	return is, total, nil
}

// TarefaAberta é uma tarefa aberta com o que falta nos checklists dela; ClienteID nulo é a que não tem cliente.
type TarefaAberta struct {
	ID, ClienteID   pgtype.UUID
	Titulo, Cliente string
	CriadaEm        time.Time
	Responsaveis    []pgtype.UUID
	Itens           []ItemAberto
}

// TarefasComItens devolve todas as tarefas abertas do escritório com item de checklist por fazer, também as sem cliente, da mais antiga
// para a mais nova, com a credencial mascarada (spec 116, item 21). A de espaço privado que a pessoa não vê e a de cliente em travados
// não vêm.
func TarefasComItens(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, travados []pgtype.UUID) ([]TarefaAberta, error) {
	linhas, err := db.New(b).ItensAbertosDoCliente(ctx, db.ItensAbertosDoClienteParams{TenantID: quem.TenantID, Travados: travados,
		VePrivado: tarefa.PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID, Teto: math.MaxInt32})
	if err != nil {
		return nil, fmt.Errorf("itens de checklist das tarefas abertas: %w", err)
	}
	var ts []TarefaAberta
	for _, l := range linhas {
		if n := len(ts); n == 0 || ts[n-1].ID != l.TarefaID {
			ts = append(ts, TarefaAberta{ID: l.TarefaID, ClienteID: l.ClienteID, Titulo: segredo.Trocar(l.Tarefa),
				Cliente: l.ClienteNome, CriadaEm: l.CriadaEm.Time, Responsaveis: l.Responsaveis})
		}
		i := ItemAberto{TarefaID: l.TarefaID, Tarefa: ts[len(ts)-1].Titulo, Checklist: segredo.Trocar(l.Checklist),
			Responsavel: l.Responsavel}
		rotulo := i.Checklist + ": "
		if l.DentroDe != "" {
			i.DentroDe = semRotulo(rotulo, l.DentroDe)
			rotulo += i.DentroDe + ": "
		}
		i.Texto = semRotulo(rotulo, l.Texto)
		ts[len(ts)-1].Itens = append(ts[len(ts)-1].Itens, i)
	}
	return ts, nil
}

// semRotulo mascara o texto com o rótulo na frente, que pode ser o que diz que ele é credencial, e devolve só o texto. Não é a máscara do
// conhecimento, que importa o agente: o painel, que lê daqui, está embaixo dele.
func semRotulo(rotulo, texto string) string {
	return strings.TrimPrefix(segredo.Trocar(rotulo+texto), rotulo)
}
