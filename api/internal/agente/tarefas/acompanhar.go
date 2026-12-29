package tarefas

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// AcaoAcompanhar é o tipo do cartão das próximas datas de retorno (spec 111, item 3).
const AcaoAcompanhar = "tarefas.acompanhar"

// maxRetornos é o teto de tarefas por cartão de acompanhamento.
const maxRetornos = 6

type dadosAcompanhar struct {
	Chave       pgtype.UUID `json:"chave"`
	Descricao   string      `json:"descricao"`
	Alvo        string      `json:"alvo"`
	Responsavel pgtype.UUID `json:"responsavel"`
	ClienteID   pgtype.UUID `json:"clienteId"`
	ProcessoID  pgtype.UUID `json:"processoId"`
	Dias        []string    `json:"dias"` // AAAA-MM-DD, já em dia útil
}

func (v *vez) proporAcompanhamento(ctx context.Context, ch ia.Chamada) ia.Resultado {
	if r, pode := v.podePropor(ctx, ch); !pode {
		return r
	}
	t := v.p.Quem.TenantID
	var e struct {
		Cliente, Processo, Descricao, Responsavel string
		Datas                                     []string
	}
	if !ler(ch.Entrada, &e) || len([]rune(strings.TrimSpace(e.Descricao))) < 3 || utf8.RuneCountInString(e.Descricao) > 300 {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: diga o que fazer no retorno (3 a 300 letras) e as datas.")
	}
	dias, avisos, recusa := diasDeRetorno(e.Datas, processo.HojeSP(time.Now()))
	if recusa != "" {
		return equipe.Recusar(ctx, ch.Nome, t, recusa)
	}
	d := dadosAcompanhar{Chave: processos.NovaChave(), Descricao: strings.TrimSpace(e.Descricao), Dias: dias}
	recusa, err := v.alvoDoRetorno(ctx, e.Cliente, e.Processo, &d)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui procurar o cliente ou o processo agora.")
	}
	if recusa != "" {
		return equipe.Recusar(ctx, ch.Nome, t, recusa)
	}
	ps, err := v.c.equipe(ctx, t)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui ler a equipe agora.")
	}
	p, ok := v.responsavelDoRetorno(ps, e.Responsavel)
	if !ok {
		return equipe.Recusar(ctx, ch.Nome, t, "Não achei uma só pessoa da equipe com esse nome; pergunte qual.")
	}
	d.Responsavel = p.ID
	resumo := fmt.Sprintf("Criar %d tarefa(s) de acompanhamento de %s, com %s como responsável.\n\nTarefa: %s\n\nPrazos:%s",
		len(dias), d.Alvo, p.Nome, d.Descricao, itens(avisos))
	return v.propor(ctx, ch, AcaoAcompanhar, resumo, d)
}

// responsavelDoRetorno é a pessoa dita ou, sem nome, quem está pedindo.
func (v *vez) responsavelDoRetorno(ps []usuario.Pessoa, nome string) (usuario.Pessoa, bool) {
	if strings.TrimSpace(nome) != "" {
		return pessoaDaEquipe(ps, v.p.Quem.UsuarioID, nome)
	}
	eu, ok := aceite{equipe: ps}.nome(v.p.Quem.UsuarioID)
	return usuario.Pessoa{ID: v.p.Quem.UsuarioID, Nome: eu}, ok
}

// alvoDoRetorno liga a proposta ao cliente ou ao processo, um dos dois, só do escritório de quem pede.
func (v *vez) alvoDoRetorno(ctx context.Context, cliente, proc string, d *dadosAcompanhar) (recusa string, err error) {
	switch {
	case (cliente == "") == (proc == ""):
		return "Diga o cliente ou o processo do acompanhamento, um dos dois.", nil
	case proc != "":
		f, recusa, err := processos.AcharProcesso(ctx, v.c.pool, v.p.Quem.TenantID, proc)
		d.ProcessoID, d.Alvo = f.ID, "processo "+processo.FormatarCNJ(f.NumeroCNJ)
		return recusa, err
	}
	c, recusa, err := processos.AcharCliente(ctx, v.c.pool, v.p.Quem.TenantID, cliente)
	d.ClienteID, d.Alvo = c.ID, c.Nome
	return recusa, err
}

// diasDeRetorno confere as datas e leva a sem expediente para o próximo dia útil; duas que caem no mesmo dia viram uma.
// avisos é a linha do cartão de cada dia.
func diasDeRetorno(datas []string, hoje time.Time) (dias, avisos []string, recusa string) {
	if len(datas) == 0 || len(datas) > maxRetornos {
		return nil, nil, fmt.Sprintf("Mande de 1 a %d datas por cartão.", maxRetornos)
	}
	vistos := map[string]bool{}
	for _, s := range datas {
		pedida, err := time.Parse(time.DateOnly, s)
		if err != nil || s <= hoje.Format(time.DateOnly) {
			return nil, nil, "Cada data vai como AAAA-MM-DD e precisa ser depois de hoje: " + s + "."
		}
		dia := pedida
		for !processo.DiaUtil(dia) {
			dia = dia.AddDate(0, 0, 1)
		}
		iso := dia.Format(time.DateOnly)
		if vistos[iso] {
			continue
		}
		vistos[iso] = true
		aviso := dia.Format("02/01/2006")
		if !dia.Equal(pedida) {
			aviso += " (" + pedida.Format("02/01/2006") + " não tem expediente)"
		}
		dias, avisos = append(dias, iso), append(avisos, aviso)
	}
	return dias, avisos, ""
}

// aplicar cria uma tarefa por data; a chave do cartão faz o aceite repetido não criar de novo.
func (d dadosAcompanhar) aplicar(ctx context.Context, tx pgx.Tx, a aceite) (string, error) {
	nome, ativo := a.nome(d.Responsavel)
	if !ativo {
		return "", &equipe.NaoFeita{Motivo: "Não criei as tarefas: o responsável não está mais na equipe. Peça de novo ao Caco."}
	}
	hoje := processo.HojeSP(time.Now()).Format(time.DateOnly)
	var feitas, fora []string
	for _, dia := range d.Dias {
		prazo, _ := prazoDito(dia)
		if prazo == nil || dia < hoje {
			fora = append(fora, diaDe(prazo)+": a data já passou")
			continue
		}
		if err := d.criar(ctx, tx, a, dia, *prazo, nome); err != nil {
			return "", err
		}
		feitas = append(feitas, diaDe(prazo))
	}
	if len(feitas) == 0 {
		return "", &equipe.NaoFeita{Motivo: "Não criei as tarefas: as datas já passaram. Peça de novo ao Caco."}
	}
	texto := fmt.Sprintf("Criei %d tarefa(s) de acompanhamento de %s, com %s:", len(feitas), d.Alvo, nome) + itens(feitas)
	if len(fora) > 0 {
		texto += "\n\nNão criei:" + itens(fora)
	}
	return texto, nil
}

// criar grava a ação antes da tarefa: a chave que já existe é o cartão repetido, e nada se cria.
func (d dadosAcompanhar) criar(ctx context.Context, tx pgx.Tx, a aceite, dia string, prazo time.Time, nome string) error {
	q, chave := db.New(tx), "cartao:"+d.Chave.String()+":"+dia
	ac, err := q.InserirCacoAcao(ctx, db.InserirCacoAcaoParams{TenantID: a.quem.TenantID, RodadaID: d.Chave, Tipo: "criar_tarefa", Alvo: chave, Chave: chave,
		Resumo: fmt.Sprintf("Acompanhamento de %s: criei a tarefa %q para %s, com %s (%s).", d.Alvo, d.Descricao, diaDe(&prazo), nome, a.assinatura())})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("registrar acompanhamento: %w", err)
	}
	n := tarefa.Nova{Descricao: d.Descricao, ResponsavelID: d.Responsavel, Chave: chave, Prazo: pgtype.Timestamptz{Time: prazo, Valid: true}}
	n.ClienteID, n.ProcessoID, n.PrazoComHora = d.ClienteID, d.ProcessoID, pgtype.Bool{Valid: true}
	t, err := tarefa.CriarPelaConversa(ctx, tx, a.donos, a.quem, n)
	if err != nil {
		return err
	}
	var id pgtype.UUID
	if err := id.Scan(t.ID); err != nil {
		return fmt.Errorf("id da tarefa criada: %w", err)
	}
	return q.GravarCacoCriado(ctx, db.GravarCacoCriadoParams{TenantID: a.quem.TenantID, ID: ac.ID, CriadoID: id, ClienteID: d.ClienteID})
}
