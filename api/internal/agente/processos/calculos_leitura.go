package processos

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// fusoBrasilia é o da data de criação mostrada; sem a base de fusos, o -03:00 fixo (sem horário de verão desde 2019).
var fusoBrasilia = func() *time.Location {
	if l, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return l
	}
	return time.FixedZone("BRT", -3*60*60)
}()

const falhaDosTipos = "Não consegui ler os tipos de cálculo agora."

func (v *vez) listarTipos(ctx context.Context) ia.Resultado {
	ts, err := v.e.calculos.servico.Tipos(ctx)
	return equipe.Devolver(ctx, ListarTiposDeCalculo.Nome, v.p.Quem.TenantID, map[string]any{"tipos": ts}, err, falhaDosTipos)
}

func (v *vez) verCalculo(ctx context.Context, ch ia.Chamada) ia.Resultado {
	var e struct{ CalculoID string }
	var id pgtype.UUID
	if !ler(ch.Entrada, &e) || id.Scan(e.CalculoID) != nil {
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, "Entrada inválida: calculoId é o id que listar_calculos devolveu.")
	}
	c, err := v.e.calculos.servico.Obter(ctx, v.p.Quem, id)
	if err != nil {
		return v.falhou(ctx, ch.Nome, err)
	}
	return v.devolverCalculo(ctx, ch.Nome, c)
}

// itemDeCalculo é a linha de listar_calculos: o destaque do resumo já formatado e os links.
type itemDeCalculo struct {
	ID       string   `json:"id"`
	Titulo   string   `json:"titulo"`
	Tipo     string   `json:"tipo"`
	CriadoEm string   `json:"criadoEm"`
	Destaque []string `json:"destaque,omitempty"`
	Links    links    `json:"links"`
	deQuem
}

// calculosAchados são os da lista; o alvo é o de todos, quando são de um só.
type calculosAchados []itemDeCalculo

func (cs calculosAchados) AlvoDaConsulta() (tipo, id string) {
	for i, c := range cs {
		t, d := c.AlvoDaConsulta()
		if i > 0 && d != id {
			return "", ""
		}
		tipo, id = t, d
	}
	return tipo, id
}

func (v *vez) listarCalculos(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	var e struct {
		Processo, Cliente string
		Limite            int
	}
	if !ler(ch.Entrada, &e) || e.Limite < 0 || e.Limite > 100 {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: processo, cliente e limite de 1 a 100.")
	}
	f := motor.Filtro{Limite: e.Limite}
	recusa, err := v.vincular(ctx, e.Processo, e.Cliente, &f.ProcessoID, &f.ClienteID)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui procurar o cliente ou o processo agora.")
	}
	if recusa != "" {
		return equipe.Recusar(ctx, ch.Nome, t, recusa)
	}
	cs, err := v.e.calculos.servico.Listar(ctx, v.p.Quem, f)
	if err != nil {
		return v.falhou(ctx, ch.Nome, err)
	}
	itens := make(calculosAchados, len(cs))
	for i, c := range cs {
		itens[i] = v.itemDe(c)
	}
	return equipe.Devolver(ctx, ch.Nome, t, itens, nil, "")
}

// itemDe resume o cálculo da lista e anota o que ela mostra para a guarda de números.
func (v *vez) itemDe(c motor.Calculo) itemDeCalculo {
	id := c.ID.String()
	it := itemDeCalculo{ID: id, Titulo: c.Resultado.Titulo, Tipo: c.Tipo, CriadoEm: c.CriadoEm.In(fusoBrasilia).Format("02/01/2006"),
		Links: links{linkDoArquivo(id, "pdf"), linkDoArquivo(id, "docx"), linkDoArquivo(id, "xlsx")}, deQuem: deQuem{c.ClienteID, c.ProcessoID}}
	for _, r := range c.Resultado.Resumo {
		if r.Destaque {
			it.Destaque = append(it.Destaque, r.Rotulo+": "+formatar(r.Valor, r.Tipo))
		}
	}
	v.conferido.anotarCalculo(c, "")
	v.conferido.corpus = append(v.conferido.corpus, it.CriadoEm)
	return it
}
