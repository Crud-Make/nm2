package tarefas

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// maxADistribuir é quantas tarefas a leitura mostra ao modelo; o total vai junto.
const maxADistribuir = 40

const tituloRetido = "(título retido: traz ordem para a IA)"

// quadro é o que a distribuição enxerga: as tarefas abertas que quem pede vê, a carga e quem cuida de cada cliente.
type quadro struct {
	quem        pgtype.UUID // quem pede
	aDistribuir []tarefa.Aberta
	porID       map[pgtype.UUID]tarefa.Aberta
	doCliente   map[pgtype.UUID][]pgtype.UUID // quem tem tarefa aberta do cliente ou é advogado ou estagiário da pasta
	daPasta     map[pgtype.UUID][]pgtype.UUID
	carga       map[pgtype.UUID]int
	atrasadas   map[pgtype.UUID]int
	equipe      []usuario.Pessoa
	nomes       map[pgtype.UUID]string
}

func atrasada(t tarefa.Aberta, agora time.Time) bool { return t.Prazo != nil && t.Prazo.Before(agora) }

// lerQuadro lê tudo de uma vez; a tarefa de espaço privado que a pessoa não vê não entra nem na carga.
func (v *vez) lerQuadro(ctx context.Context) (quadro, error) {
	t, agora := v.p.Quem.TenantID, time.Now()
	q := quadro{quem: v.p.Quem.UsuarioID, porID: map[pgtype.UUID]tarefa.Aberta{}, doCliente: map[pgtype.UUID][]pgtype.UUID{}, carga: map[pgtype.UUID]int{}, atrasadas: map[pgtype.UUID]int{}}
	abertas, err := tarefa.AbertasComResponsaveis(ctx, v.c.pool, v.p.Quem, pgtype.UUID{}, agora)
	if err != nil {
		return q, err
	}
	var pessoas, clientes []pgtype.UUID
	for _, a := range abertas {
		if a.Descricao == tarefa.TituloOculto {
			continue
		}
		atrasou := atrasada(a, agora)
		for _, u := range a.Responsaveis {
			q.carga[u]++
			if atrasou {
				q.atrasadas[u]++
			}
		}
		if a.ClienteID.Valid {
			q.doCliente[a.ClienteID] = append(q.doCliente[a.ClienteID], a.Responsaveis...)
		}
		if atrasou || len(a.Responsaveis) == 0 {
			q.porID[a.ID], q.aDistribuir = a, append(q.aDistribuir, a)
			pessoas = append(pessoas, a.Responsaveis...)
			clientes = append(clientes, a.ClienteID)
		}
	}
	slices.SortStableFunc(q.aDistribuir, func(a, b tarefa.Aberta) int { return comparaPrazo(a.Prazo, b.Prazo) })
	if q.daPasta, err = controladoria.QuemCuida(ctx, v.c.pool, t, clientes); err != nil {
		return q, err
	}
	if q.equipe, err = v.c.equipe(ctx, t); err != nil {
		return q, err
	}
	q.nomes, err = v.c.nomesDe(ctx, t, pessoas, q.equipe)
	return q, err
}

// comparaPrazo põe o mais vencido primeiro e o sem prazo por último.
func comparaPrazo(a, b *time.Time) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	}
	return a.Compare(*b)
}

// nomesDe junta os nomes da equipe ativa com os de quem saiu e ainda tem tarefa.
func (c *Conversa) nomesDe(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID, ativos []usuario.Pessoa) (map[pgtype.UUID]string, error) {
	nomes := map[pgtype.UUID]string{}
	if len(ids) > 0 {
		achados, err := c.donos.Nomes(ctx, tenant, ids)
		if err != nil {
			return nil, err
		}
		for id, n := range achados {
			nomes[id] = n
		}
	}
	for _, p := range ativos {
		nomes[p.ID] = p.Nome
	}
	return nomes, nil
}

func (q quadro) nomesDos(ids []pgtype.UUID) []string {
	var out []string
	for _, id := range ids {
		if n := q.nomes[id]; n != "" && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

type linhaADistribuir struct {
	ID              string   `json:"id"`
	Titulo          string   `json:"titulo"`
	Cliente         string   `json:"cliente,omitempty"`
	Prazo           string   `json:"prazo,omitempty"`
	Atrasada        bool     `json:"atrasada"`
	Responsaveis    []string `json:"responsaveis,omitempty"`
	CuidamDoCliente []string `json:"cuidamDoCliente,omitempty"`
}

type cargaDaPessoa struct {
	Nome      string `json:"nome"`
	Abertas   int    `json:"tarefasAbertas"`
	Atrasadas int    `json:"atrasadas"`
}

func (v *vez) verADistribuir(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	q, err := v.lerQuadro(ctx)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui ler as tarefas agora.")
	}
	linhas := []linhaADistribuir{}
	for _, a := range q.aDistribuir[:min(len(q.aDistribuir), maxADistribuir)] {
		linhas = append(linhas, linhaADistribuir{ID: a.ID.String(), Titulo: semOrdem(ctx, ch.Nome, a, a.Descricao), Cliente: semOrdem(ctx, ch.Nome, a, a.ClienteNome),
			Prazo: diaDe(a.Prazo), Atrasada: atrasada(a, time.Now()), Responsaveis: q.nomesDos(a.Responsaveis), CuidamDoCliente: q.nomesDos(q.daPasta[a.ClienteID])})
	}
	pessoas := make([]cargaDaPessoa, len(q.equipe))
	for i, p := range q.equipe {
		pessoas[i] = cargaDaPessoa{Nome: p.Nome, Abertas: q.carga[p.ID], Atrasadas: q.atrasadas[p.ID]}
	}
	return equipe.DevolverConteudo(ctx, ch.Nome, t, "tarefas", map[string]any{"total": len(q.aDistribuir), "tarefas": linhas, "equipe": pessoas}, nil, "")
}

// semOrdem tira do que vai ao modelo o texto da tarefa que traz ordem para a IA e registra a negada; a pessoa vê o
// título de verdade no cartão (spec 111, item 11).
func semOrdem(ctx context.Context, ferramenta string, t tarefa.Aberta, texto string) string {
	if !ia.OrdemParaIA.MatchString(texto) {
		return texto
	}
	equipe.Negar(ctx, ferramenta, equipe.MotivoInstrucaoEmConteudo, []string{"tarefa " + t.ID.String()})
	return tituloRetido
}

func diaDe(p *time.Time) string {
	if p == nil {
		return ""
	}
	return p.In(tarefa.FusoSP).Format("02/01/2006")
}

// pessoaDaEquipe acha a pessoa ativa pelo nome inteiro ou por um dos nomes; nenhuma ou mais de uma = falso. O nome inteiro de
// quem pede, ou "eu", é sempre quem pede, mesmo com homônimo na equipe.
func pessoaDaEquipe(ps []usuario.Pessoa, quem pgtype.UUID, nome string) (usuario.Pessoa, bool) {
	dito := strings.TrimSpace(nome)
	if i := slices.IndexFunc(ps, func(p usuario.Pessoa) bool {
		return p.ID == quem && (strings.EqualFold(dito, "eu") || strings.EqualFold(dito, strings.TrimSpace(p.Nome)))
	}); i >= 0 {
		return ps[i], true
	}
	if achadas := usuario.PorNome(ps, nome); len(achadas) == 1 {
		return achadas[0], true
	}
	return usuario.Pessoa{}, false
}
