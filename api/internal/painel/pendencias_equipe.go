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

// nomeSemResponsavel é o grupo das pastas sem advogado nem estagiário e das tarefas sem responsável (só admin).
const nomeSemResponsavel = "Sem responsável"

// PendenciasDaEquipe é o schema PendenciasDaEquipe do contrato (spec 096).
type PendenciasDaEquipe struct {
	Pessoas []PessoaComPendencias `json:"pessoas"`
}

// PessoaComPendencias é a lista do que fazer de uma pessoa; sem UsuarioID é o grupo "Sem responsável".
type PessoaComPendencias struct {
	UsuarioID *pgtype.UUID   `json:"usuarioId,omitempty"`
	Nome      string         `json:"nome"`
	Total     int            `json:"total"`
	Fatais    int            `json:"fatais"`
	Itens     []ItemPendente `json:"itens"`
}

// VerPendenciasDaEquipe junta documentos faltando e pendências das pastas (advogado e estagiário) e tarefas abertas
// (cada responsável). O admin vê toda a equipe ativa e o "Sem responsável"; os demais, só a própria linha.
func VerPendenciasDaEquipe(ctx context.Context, b Banco, quem sessao.Identidade, agora time.Time) (PendenciasDaEquipe, error) {
	admin := quem.Papel.Alcanca(sessao.Admin)
	filtro := quem.UsuarioID
	if admin {
		filtro = pgtype.UUID{}
	}
	itens, err := lerPendencias(ctx, b, quem.TenantID, filtro, agora)
	if err != nil {
		return PendenciasDaEquipe{}, err
	}
	pessoas, err := pessoasDaLista(ctx, b, quem, admin)
	if err != nil {
		return PendenciasDaEquipe{}, err
	}
	porPessoa := map[pgtype.UUID][]ItemPendente{}
	for _, p := range itens {
		porPessoa[p.usuario] = append(porPessoa[p.usuario], p.item)
	}
	out := PendenciasDaEquipe{Pessoas: make([]PessoaComPendencias, 0, len(pessoas)+1)}
	for _, u := range pessoas {
		id := u.ID
		out.Pessoas = append(out.Pessoas, montarPessoa(&id, u.Nome, porPessoa[u.ID]))
	}
	ordenarPessoas(out.Pessoas)
	if sem := porPessoa[pgtype.UUID{}]; admin && len(sem) > 0 {
		out.Pessoas = append(out.Pessoas, montarPessoa(nil, nomeSemResponsavel, sem))
	}
	return out, nil
}

// lerPendencias lê dos módulos donos (controladoria e tarefa) e endereça cada item a quem deve fazê-lo.
func lerPendencias(ctx context.Context, b Banco, tenant, usuario pgtype.UUID, agora time.Time) ([]paraPessoa, error) {
	docs, err := controladoria.DocumentosFaltando(ctx, b, tenant, usuario)
	if err != nil {
		return nil, err
	}
	pends, err := controladoria.PendenciasDasPastas(ctx, b, tenant, usuario)
	if err != nil {
		return nil, err
	}
	ts, err := tarefa.AbertasComResponsaveis(ctx, b, tenant, usuario, agora)
	if err != nil {
		return nil, err
	}
	out := append(itensDeDocumentos(docs), itensDePendencias(pends)...)
	out = append(out, itensDeTarefas(ts)...)
	if usuario.Valid {
		// a pasta ou tarefa veio pela pessoa, mas o colega dela não entra na lista de quem não é admin
		out = slices.DeleteFunc(out, func(p paraPessoa) bool { return p.usuario != usuario })
	}
	return out, nil
}

// pessoasDaLista é a equipe ativa (admin, até 200 do contrato) ou só quem pergunta, mesmo sem nada pendente.
func pessoasDaLista(ctx context.Context, b Banco, quem sessao.Identidade, admin bool) ([]db.UsuariosAtivosRow, error) {
	q := db.New(b)
	if admin {
		us, err := q.UsuariosAtivos(ctx, quem.TenantID)
		if err != nil {
			return nil, fmt.Errorf("pendências da equipe: usuários ativos: %w", err)
		}
		return us, nil
	}
	us, err := q.UsuariosAtivosPorID(ctx, db.UsuariosAtivosPorIDParams{TenantID: quem.TenantID, Ids: []pgtype.UUID{quem.UsuarioID}})
	if err != nil {
		return nil, fmt.Errorf("pendências da equipe: quem pergunta: %w", err)
	}
	out := []db.UsuariosAtivosRow{{ID: quem.UsuarioID}}
	if len(us) > 0 {
		out[0].Nome = us[0].Nome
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

// ordenarPessoas: mais fatais, mais itens, nome.
func ordenarPessoas(ps []PessoaComPendencias) {
	slices.SortFunc(ps, func(a, b PessoaComPendencias) int {
		return cmp.Or(cmp.Compare(b.Fatais, a.Fatais), cmp.Compare(b.Total, a.Total), cmp.Compare(a.Nome, b.Nome))
	})
}
