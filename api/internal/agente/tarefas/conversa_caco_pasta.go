package tarefas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// VincularTarefaAPasta é o x-agente de vincularTarefaAPasta (spec 100, item D): só liga ao cliente que a pessoa disse.
var VincularTarefaAPasta = ia.Ferramenta{
	Nivel:     3,
	Nome:      "vincular_tarefa_a_pasta",
	Descricao: "Liga a tarefa à pasta do cliente que a pessoa disse (nome, CPF ou CNPJ), com os anexos; nunca escolhe o cliente sozinho: com mais de um, pergunta qual; depois do aceite no cartão, fica em Ações do Caco com Desfazer (spec 100)",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["tarefaId","cliente"],"properties":{
		"tarefaId":{"type":"string","format":"uuid"},
		"cliente":{"type":"string","minLength":2,"maxLength":200,"description":"nome, CPF ou CNPJ do cliente, como a pessoa disse"}}}`),
}

// AcaoVincular é o tipo do cartão que liga a tarefa à pasta do cliente.
const AcaoVincular = "tarefas.vincular_a_pasta"

type dadosVincular struct {
	TarefaID  pgtype.UUID `json:"tarefaId"`
	ClienteID pgtype.UUID `json:"clienteId"`
	Cliente   string      `json:"cliente"`
}

func (d dadosVincular) feito() string { return "Liguei a tarefa à pasta de " + d.Cliente + "." }

// acharVinculo lê a tarefa e acha a única pasta que casa com o cliente dito; ok falso traz a recusa pronta para o modelo.
func (v *vez) acharVinculo(ctx context.Context, ch ia.Chamada) (d dadosVincular, r ia.Resultado, ok bool) {
	t := v.p.Quem.TenantID
	var e struct{ TarefaID, Cliente string }
	if !ler(ch.Entrada, &e) || d.TarefaID.Scan(e.TarefaID) != nil || strings.TrimSpace(e.Cliente) == "" {
		return d, equipe.Recusar(ctx, ch.Nome, t, "Informe o id da tarefa e o cliente que a pessoa disse."), false
	}
	c, recusa, err := processos.AcharCliente(ctx, v.c.pool, t, e.Cliente)
	if err != nil {
		return d, equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui procurar o cliente agora."), false
	}
	if recusa != "" {
		return d, equipe.Recusar(ctx, ch.Nome, t, recusa), false
	}
	d.ClienteID, d.Cliente = c.ID, c.Nome
	return d, r, true
}

// proporVinculo monta o cartão com o título da tarefa e o nome do cliente; o aceite liga exatamente os dois.
func (v *vez) proporVinculo(ctx context.Context, ch ia.Chamada) ia.Resultado {
	d, r, ok := v.acharVinculo(ctx, ch)
	if !ok {
		return r
	}
	tar, err := tarefa.Ver(ctx, v.c.pool, v.p.Quem.TenantID, d.TarefaID)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, v.p.Quem.TenantID, nil, err, "Não consegui ler a tarefa agora.")
	}
	return v.propor(ctx, ch, AcaoVincular, fmt.Sprintf("Ligar a tarefa %q à pasta de %s, com as subtarefas ainda sem cliente. "+
		"Os anexos vão para a pasta, menos os de espaço privado.", cortar(tar.Descricao, 120), d.Cliente), d)
}

// vincularAceito liga a tarefa e o cliente que o cartão mostrou.
func (c *Conversa) vincularAceito(ctx context.Context, quem sessao.Identidade, bruto json.RawMessage) (string, error) {
	var d dadosVincular
	if err := json.Unmarshal(bruto, &d); err != nil {
		return "", fmt.Errorf("ler ação %s: %w", AcaoVincular, err)
	}
	if _, err := c.ligarNaPasta(ctx, quem, d); err != nil {
		return "", err
	}
	return d.feito(), nil
}

// vincularAPasta liga sem cartão, com o teto do escritório no nível 3.
func (v *vez) vincularAPasta(ctx context.Context, ch ia.Chamada) ia.Resultado {
	d, recusa, ok := v.acharVinculo(ctx, ch)
	if !ok {
		return recusa
	}
	t := v.p.Quem.TenantID
	r, err := equipe.UmaVez(ctx, ch, func() (tarefa.VinculoPasta, error) { return v.c.ligarNaPasta(ctx, v.p.Quem, d) })
	frase := naoLiguei
	if nf, ok := errors.AsType[*equipe.NaoFeita](err); ok {
		if nf.Causa == nil {
			return equipe.Recusar(ctx, ch.Nome, t, nf.Motivo)
		}
		frase = nf.Motivo
	}
	return equipe.Devolver(ctx, ch.Nome, t, map[string]any{"feito": true, "resumo": d.feito(), "subtarefas": r.Subtarefas,
		"anexosNaPasta": r.AnexosNaPasta}, err, frase)
}

const naoLiguei = "Não consegui ligar a tarefa à pasta agora."

// ligarNaPasta liga pela porta da pasta do cliente; não cria pasta, não troca o cliente de uma tarefa e recusa cliente
// sem processamento autorizado. A ação só é gravada se a ligação aconteceu agora (repetir não tem o que desfazer), e vai
// mesmo quando os anexos falham, porque a tarefa já está ligada. O erro é sempre *equipe.NaoFeita.
func (c *Conversa) ligarNaPasta(ctx context.Context, quem sessao.Identidade, d dadosVincular) (tarefa.VinculoPasta, error) {
	if c.pasta == nil {
		return tarefa.VinculoPasta{}, &equipe.NaoFeita{Motivo: "A ligação com a pasta do cliente não está disponível agora."}
	}
	autor := tarefa.AutorPasta{UsuarioID: quem.UsuarioID, Caco: true}
	r, err := tarefa.VincularAPasta(ctx, c.pool, c.pasta, quem, autor, d.TarefaID, d.ClienteID)
	if r.Ligou() {
		err = errors.Join(err, pgx.BeginFunc(ctx, c.pool, func(tx pgx.Tx) error {
			return registrarNoCaco(ctx, tx, quem.TenantID, VincularTarefaAPasta.Nome, d.TarefaID.String(), d.feito(),
				d.TarefaID, d.ClienteID, pgtype.UUID{})
		}))
	}
	regra, _ := errors.AsType[*tarefa.ErrRegraClickNM](err)
	switch {
	case err == nil:
		return r, nil
	case errors.Is(err, tarefa.ErrNaoEncontrada):
		return r, &equipe.NaoFeita{Motivo: tarefaNaoEncontrada}
	case regra != nil:
		return r, &equipe.NaoFeita{Motivo: regra.Titulo + "; não liguei."}
	case r.Ligou():
		return r, &equipe.NaoFeita{Motivo: "Liguei a tarefa à pasta de " + d.Cliente + ", mas deu erro depois: confira os anexos na pasta.", Causa: err}
	}
	return r, &equipe.NaoFeita{Motivo: naoLiguei, Causa: err}
}
