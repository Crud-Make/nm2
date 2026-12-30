package processos

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

const (
	maxSemProcesso   = 5
	anosDeAudiencia  = 100 // na prática, sem limite
	regraSemProcesso = "nenhum processo está ligado a este nome, mas o cliente existe: a audiência fica na pasta dele, com ou sem processo, e " +
		"proximasAudiencias são todas as agendadas de agora em diante; vazia, não há nenhuma"
)

// clienteSemProcesso é a pasta que a busca de processo não mostra, com as audiências dela (spec 117).
type clienteSemProcesso struct {
	Nome       string             `json:"nome"`
	Arquivada  bool               `json:"arquivada,omitempty"`
	Advogado   string             `json:"advogado,omitempty"`
	Link       string             `json:"link"`
	Audiencias []proximaAudiencia `json:"proximasAudiencias"`
	id         pgtype.UUID
}

type proximaAudiencia struct {
	Quando string `json:"quando"`
	Tipo   string `json:"tipo"`
	Local  string `json:"local,omitempty"`
	Sala   string `json:"linkDaSala,omitempty"`
	Link   string `json:"link"`
}

// semProcesso é a resposta da busca que só achou cliente.
type semProcesso struct {
	Regra    string               `json:"regra"`
	TemMais  bool                 `json:"temMais,omitempty"`
	Clientes []clienteSemProcesso `json:"clientes"`
}

// AlvoDaConsulta é o do cliente, quando só um foi achado.
func (s semProcesso) AlvoDaConsulta() (tipo, id string) {
	if len(s.Clientes) != 1 || s.TemMais {
		return "", ""
	}
	return equipe.AlvoCliente, s.Clientes[0].id.String()
}

// verSemProcesso responde pelo cliente quando não há processo com o nome; achou falso segue com o "não achei" de sempre.
func verSemProcesso(ctx context.Context, v *vez, ferramenta, termo string) (_ ia.Resultado, achou bool) {
	out, err := lerSemProcesso(ctx, v, termo)
	if err != nil {
		slog.WarnContext(ctx, "agente_interno.sem_processo", "tenant_id", v.p.Quem.TenantID.String(), "erro", err)
	}
	if err != nil || len(out.Clientes) == 0 {
		return ia.Resultado{}, false
	}
	return equipe.DevolverConteudo(ctx, ferramenta, v.p.Quem.TenantID, origemProcessos, out, nil, falhaDeLeitura), true
}

// recusarProcesso é a recusa do resolver, menos quando ele não achou processo e o cliente existe.
func recusarProcesso(ctx context.Context, v *vez, ferramenta, termo, recusa string) ia.Resultado {
	if recusa == naoAchou {
		if r, achou := verSemProcesso(ctx, v, ferramenta, termo); achou {
			return r
		}
	}
	return equipe.Recusar(ctx, ferramenta, v.p.Quem.TenantID, recusa)
}

func lerSemProcesso(ctx context.Context, v *vez, termo string) (semProcesso, error) {
	out, tenant, arquivada := semProcesso{Regra: regraSemProcesso}, v.p.Quem.TenantID, false
	ps, err := controladoria.BuscarPasta(ctx, v.e.pool, tenant, termo)
	if err == nil && len(ps) == 0 {
		arquivada = true
		ps, err = controladoria.BuscarPastaArquivada(ctx, v.e.pool, tenant, termo)
	}
	if ps = controladoria.ComONome(ps, termo); err != nil || len(ps) == 0 { // o pedaço de outro nome não é o cliente
		return out, err
	}
	agora := time.Now()
	as, err := audiencia.AgendadasEntre(ctx, v.e.pool, tenant, agora, agora.AddDate(anosDeAudiencia, 0, 0))
	if err != nil {
		return out, err
	}
	out.TemMais = len(ps) > maxSemProcesso
	for _, p := range ps[:min(len(ps), maxSemProcesso)] {
		c := clienteSemProcesso{Nome: p.Nome, Arquivada: arquivada, Advogado: p.Advogado, Link: "/controladoria/" + p.ID.String(),
			Audiencias: []proximaAudiencia{}, id: p.ID}
		for _, a := range as {
			if a.Cliente.ID == p.ID.String() {
				c.Audiencias = append(c.Audiencias, proximaAudiencia{Quando: a.DataHora.In(tarefa.FusoSP).Format("02/01/2006 15:04"),
					Tipo: audiencia.RotuloDoTipo(a.Tipo), Local: a.Local, Sala: a.Link, Link: "/audiencias/" + a.ID})
			}
		}
		out.Clientes = append(out.Clientes, c)
	}
	return out, nil
}
