package painel

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/painel/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// maxItensPorPessoa é o maxItems do contrato; total e fatais contam todos.
const maxItensPorPessoa = 50

// PendenciasDaEquipe é o schema PendenciasDaEquipe do contrato (spec 096); desde a 097, sempre uma linha só.
type PendenciasDaEquipe struct {
	Pessoas []PessoaComPendencias `json:"pessoas"`
}

// PessoaComPendencias é a lista do que fazer da pessoa logada.
type PessoaComPendencias struct {
	UsuarioID *pgtype.UUID   `json:"usuarioId,omitempty"`
	Nome      string         `json:"nome"`
	Total     int            `json:"total"`
	Fatais    int            `json:"fatais"`
	Itens     []ItemPendente `json:"itens"`
}

// VerPendenciasDaEquipe junta documentos faltando e pendências das pastas em que a pessoa logada é advogado ou
// estagiário e as tarefas abertas dela; todo papel, admin inclusive, vê só a própria linha (spec 097, critério 1).
func VerPendenciasDaEquipe(ctx context.Context, b Banco, quem sessao.Identidade, agora time.Time) (PendenciasDaEquipe, error) {
	itens, err := lerPendencias(ctx, b, quem, agora)
	if err != nil {
		return PendenciasDaEquipe{}, err
	}
	us, err := db.New(b).UsuariosAtivosPorID(ctx, db.UsuariosAtivosPorIDParams{TenantID: quem.TenantID, Ids: []pgtype.UUID{quem.UsuarioID}})
	if err != nil {
		return PendenciasDaEquipe{}, fmt.Errorf("pendências: quem pergunta: %w", err)
	}
	var nome string
	if len(us) > 0 {
		nome = us[0].Nome
	}
	id := quem.UsuarioID
	return PendenciasDaEquipe{Pessoas: []PessoaComPendencias{montarPessoa(&id, nome, itens)}}, nil
}

// lerPendencias lê dos módulos donos (controladoria e tarefa) e fica só com o que a pessoa deve fazer.
func lerPendencias(ctx context.Context, b Banco, quem sessao.Identidade, agora time.Time) ([]ItemPendente, error) {
	tenant, usuario := quem.TenantID, quem.UsuarioID
	docs, err := controladoria.DocumentosFaltando(ctx, b, tenant, usuario)
	if err != nil {
		return nil, err
	}
	pends, err := controladoria.PendenciasDasPastas(ctx, b, tenant, usuario)
	if err != nil {
		return nil, err
	}
	ts, err := tarefa.AbertasComResponsaveis(ctx, b, quem, usuario, agora)
	if err != nil {
		return nil, err
	}
	todos := append(itensDeDocumentos(docs), itensDePendencias(pends)...)
	todos = append(todos, itensDeTarefas(ts)...)
	var out []ItemPendente
	for _, p := range todos {
		// a pasta ou tarefa veio pela pessoa, mas a linha do colega nela não entra
		if p.usuario == usuario {
			out = append(out, p.item)
		}
	}
	return out, nil
}

// montarPessoa ordena os itens (fatal, prazo mais próximo, tarefa > pendência > documento, mais antigo), corta em 50
// e conta o total e os fatais reais.
func montarPessoa(id *pgtype.UUID, nome string, itens []ItemPendente) PessoaComPendencias {
	slices.SortFunc(itens, compararItens)
	p := PessoaComPendencias{UsuarioID: id, Nome: nome, Total: len(itens), Itens: itens[:min(len(itens), maxItensPorPessoa)]}
	for _, it := range itens {
		if it.Fatal {
			p.Fatais++
		}
	}
	if p.Itens == nil {
		p.Itens = []ItemPendente{}
	}
	return p
}

var pesoDoTipo = map[string]int{itemTarefa: 0, itemPendencia: 1, itemDocumento: 2}

func compararItens(a, b ItemPendente) int {
	return cmp.Or(compararFatal(a.Fatal, b.Fatal), compararPrazo(a.Prazo, b.Prazo),
		cmp.Compare(pesoDoTipo[a.Tipo], pesoDoTipo[b.Tipo]), a.criado.Compare(b.criado), cmp.Compare(a.ID.String(), b.ID.String()))
}

func compararFatal(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	default:
		return 1
	}
}

// compararPrazo põe o prazo mais próximo primeiro e o sem prazo por último.
func compararPrazo(a, b *time.Time) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	default:
		return a.Compare(*b)
	}
}
