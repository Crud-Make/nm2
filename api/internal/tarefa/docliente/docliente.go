// Package docliente lê as tarefas de um cliente para o histórico dele (spec 115, item 14b).
package docliente

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Os tipos de Feito, como a query os escreve.
const (
	Comentario      = "comentario"
	MudancaDeStatus = "status" // Texto é o nome do status para onde a tarefa foi
	ItemMarcado     = "item"   // Texto é o checklist, o item de cima e o item
	Anexo           = "anexo"  // Texto é o nome do arquivo
)

// Feito é uma tarefa concluída (Tipo "conclusao") ou o que fizeram nela.
type Feito struct {
	TarefaID      pgtype.UUID
	IDClickUp     string
	Tipo          string
	Titulo, Texto string
	Quem          string
	Em            time.Time
	DaImportacao  bool // a data é a da importação, não a do fato
	NoClickUp     bool // concluída ou mudada de status lá, na data de lá; a API não diz por quem
	Providencia   bool // feito por pessoa, agente ou automação, no NM ou no ClickUp
}

// Feitos devolve, do mais novo ao mais velho, até teto providências e até teto gravações da importação, com o total. A
// tarefa de espaço privado que a pessoa não vê não entra nem no total.
func Feitos(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, cliente pgtype.UUID, teto int32) ([]Feito, int, error) {
	linhas, err := db.New(b).FeitosDoCliente(ctx, db.FeitosDoClienteParams{TenantID: quem.TenantID, ClienteID: cliente,
		VePrivado: tarefa.PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID, Teto: teto})
	if err != nil {
		return nil, 0, fmt.Errorf("feitos nas tarefas do cliente: %w", err)
	}
	total, fs := 0, make([]Feito, len(linhas))
	for i, l := range linhas {
		total = int(l.Total)
		autor, texto := autoria(l)
		fs[i] = Feito{TarefaID: l.ID, IDClickUp: l.IDClickup, Tipo: l.Tipo, Titulo: l.Descricao, Texto: texto, Quem: autor,
			Em: l.Em.Time, DaImportacao: l.DaImportacao, NoClickUp: l.Fonte == "clickup", Providencia: l.Providencia}
	}
	return fs, total, nil
}

// MidiasDosAnexos devolve os arquivos que Feitos conta como anexo, com a mesma visão do espaço privado.
func MidiasDosAnexos(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, cliente pgtype.UUID) ([]pgtype.UUID, error) {
	midias, err := db.New(b).MidiasDosAnexosDoCliente(ctx, db.MidiasDosAnexosDoClienteParams{TenantID: quem.TenantID, ClienteID: cliente,
		VePrivado: tarefa.PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("arquivos das tarefas do cliente: %w", err)
	}
	return midias, nil
}

// autoria diz quem fez e o texto sem a marca de autor: sem usuário, a importação e a automação põem o nome entre
// parênteses no começo do comentário. Na importação do Markdown o autor gravado é quem importou, não quem escreveu.
func autoria(l db.FeitosDoClienteRow) (quem, texto string) {
	switch {
	case l.DaImportacao:
		return "", l.Texto
	case l.Quem != "":
		return l.Quem, l.Texto
	case l.Fonte == "agente":
		return "agente de IA", l.Texto
	case l.Fonte == "automacao":
		return "automação", l.Texto
	}
	if resto, ok := strings.CutPrefix(l.Texto, "(do ClickUp: "); ok {
		if nome, comentario, ok := strings.Cut(resto, ") "); ok {
			return nome, comentario
		}
	}
	if strings.HasPrefix(l.Texto, "(Automação: ") {
		return "automação", l.Texto
	}
	return "", l.Texto
}

// Aberta é a tarefa aberta com o nome dos responsáveis e o ID do ClickUp, vazio na que nasceu no NM.
type Aberta struct {
	tarefa.Aberta
	Nomes     []string
	IDClickUp string
}

// Abertas devolve até teto tarefas abertas do cliente que a pessoa vê, a parada há mais tempo primeiro, com o total.
func Abertas(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, cliente pgtype.UUID, teto int, agora time.Time) ([]Aberta, int, error) {
	todas, err := tarefa.AbertasComResponsaveis(ctx, b, quem, pgtype.UUID{}, agora)
	if err != nil {
		return nil, 0, err
	}
	// a oculta vem sem o cliente, então sai aqui
	todas = slices.DeleteFunc(todas, func(a tarefa.Aberta) bool { return a.ClienteID != cliente })
	slices.SortStableFunc(todas, func(a, b tarefa.Aberta) int { return a.MovidaEm.Compare(b.MovidaEm) })
	total := len(todas)
	todas = todas[:min(total, teto)]
	ids, out := make([]pgtype.UUID, len(todas)), make([]Aberta, len(todas))
	for i, a := range todas {
		ids[i], out[i] = a.ID, Aberta{Aberta: a}
	}
	linhas, err := db.New(b).ComplementoDasAbertas(ctx, db.ComplementoDasAbertasParams{TenantID: quem.TenantID, Ids: ids})
	if err != nil {
		return nil, 0, fmt.Errorf("complemento das tarefas do cliente: %w", err)
	}
	for _, l := range linhas {
		i := slices.Index(ids, l.ID)
		out[i].Nomes, out[i].IDClickUp = l.Responsaveis, l.IDClickup
	}
	return out, total, nil
}
