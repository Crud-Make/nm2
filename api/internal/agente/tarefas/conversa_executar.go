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
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

const nadaFeito = "Não fiz nada: deu erro no meio e desfiz o que tinha começado. Tente de novo."

// ExecutarAcao roda o cartão aceito (spec 111) com a identidade de quem aceitou, papel e acesso conferidos de novo;
// cada cartão é uma transação só.
func (c *Conversa) ExecutarAcao(ctx context.Context, quem sessao.Identidade, ac equipe.Acao) (string, error) {
	if !quem.Papel.Alcanca(papelDaEscrita) {
		return "", equipe.SemPermissao{}
	}
	var fazer func(context.Context, pgx.Tx, aceite) (string, error)
	var err error
	switch ac.Tipo {
	case AcaoDistribuir:
		var d dadosDistribuir
		err = json.Unmarshal(ac.Dados, &d)
		fazer = func(ctx context.Context, tx pgx.Tx, a aceite) (string, error) { return d.aplicar(ctx, tx, a) }
	case AcaoAcompanhar:
		var d dadosAcompanhar
		err = json.Unmarshal(ac.Dados, &d)
		fazer = func(ctx context.Context, tx pgx.Tx, a aceite) (string, error) { return d.aplicar(ctx, tx, a) }
	case AcaoVincular: // a porta da pasta abre a própria transação: fora da de baixo
		return c.vincularAceito(ctx, quem, ac.Dados)
	default:
		return "", fmt.Errorf("tarefas: ação desconhecida %q", ac.Tipo)
	}
	if err != nil {
		return "", fmt.Errorf("ler ação %s: %w", ac.Tipo, err)
	}
	ps, err := c.equipe(ctx, quem.TenantID)
	if err != nil {
		return "", &equipe.NaoFeita{Motivo: nadaFeito, Causa: err}
	}
	var texto string
	err = pgx.BeginFunc(ctx, c.pool, func(tx pgx.Tx) (err error) {
		texto, err = fazer(ctx, tx, aceite{quem: quem, donos: c.donos, equipe: ps})
		return err
	})
	if _, ok := errors.AsType[*equipe.NaoFeita](err); err != nil && !ok {
		err = &equipe.NaoFeita{Motivo: nadaFeito, Causa: err}
	}
	return texto, err
}

// aceite é quem confirmou o cartão e a equipe ativa na hora do aceite.
type aceite struct {
	quem   sessao.Identidade
	donos  tarefa.Donos
	equipe []usuario.Pessoa
}

func (a aceite) nome(id pgtype.UUID) (string, bool) {
	for _, p := range a.equipe {
		if p.ID == id {
			return p.Nome, true
		}
	}
	return "", false
}

// assinatura é o que vai no registro: só quem pediu decide o próprio cartão.
func (a aceite) assinatura() string {
	n, _ := a.nome(a.quem.UsuarioID)
	return "pedido e aceito por " + n
}

// aplicar troca o responsável de cada linha que continua como a pessoa viu; a que mudou fica de fora e o texto diz qual.
func (d dadosDistribuir) aplicar(ctx context.Context, tx pgx.Tx, a aceite) (string, error) {
	ids := make([]pgtype.UUID, len(d.Linhas))
	for i, l := range d.Linhas {
		ids[i] = l.TarefaID
	}
	agora, err := tarefa.TravarSituacao(ctx, tx, a.quem, ids)
	if err != nil {
		return "", err
	}
	var feitas, fora []string
	for _, l := range d.Linhas {
		troca := fmt.Sprintf("%s: de %s para %s", cortar(l.Titulo, 120), quemEra(l.De), l.ParaNome)
		atual, existe := agora[l.TarefaID]
		if existe && len(atual.Responsaveis) == 1 && atual.Responsaveis[0] == l.Para {
			feitas = append(feitas, cortar(l.Titulo, 120)+": já está com "+l.ParaNome)
			continue
		}
		motivo := l.Mudou(atual)
		if !existe {
			motivo = "você não tem mais acesso a ela ou ela não existe mais"
		} else if _, ativo := a.nome(l.Para); !ativo {
			motivo = l.ParaNome + " não está mais na equipe"
		}
		if motivo != "" {
			fora = append(fora, cortar(l.Titulo, 120)+": "+motivo)
			continue
		}
		if err := d.trocar(ctx, tx, a, l, "Distribuição, "+troca+" ("+a.assinatura()+")."); err != nil {
			return "", err
		}
		feitas = append(feitas, troca)
	}
	if len(feitas) == 0 {
		return "", &equipe.NaoFeita{Motivo: "Não troquei nenhuma tarefa:" + itens(fora) + "\nPeça de novo ao Caco."}
	}
	texto := fmt.Sprintf("Distribuí %d de %d tarefa(s):", len(feitas), len(d.Linhas)) + itens(feitas)
	if len(fora) > 0 {
		texto += "\n\nNão mexi nestas:" + itens(fora)
	}
	return texto, nil
}

// trocar muda a tarefa e grava em Ações do Caco, com o Desfazer de atribuir_responsavel.
func (dadosDistribuir) trocar(ctx context.Context, tx pgx.Tx, a aceite, l linhaDistribuir, resumo string) error {
	if err := tarefa.PassarPara(ctx, tx, a.donos, a.quem, l.TarefaID, l.Para); err != nil {
		return err
	}
	var anterior pgtype.UUID
	if len(l.Responsaveis) > 0 {
		anterior = l.Responsaveis[0]
	}
	return registrarNoCaco(ctx, tx, a.quem.TenantID, AtribuirResponsavel.Nome, l.TarefaID.String(), resumo, l.TarefaID, pgtype.UUID{}, anterior)
}

func quemEra(nome string) string {
	if nome == "" {
		return "ninguém"
	}
	return nome
}

func itens(ls []string) string { return "\n- " + strings.Join(ls, "\n- ") }
