package tarefas

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

type entradaCriar struct {
	Descricao   string `json:"descricao"`
	Responsavel string `json:"responsavel"`
	Prazo       string `json:"prazo"`
	Prioridade  string `json:"prioridade"`
	ListaID     string `json:"listaId"`
}

// criarTarefa: faltando descrição, responsável ou prazo, monta a proposta e nada grava; completa, cria com origem
// agente_interno pelas mesmas regras da rota. Uma só por resposta.
func (v *vez) criarTarefa(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	r, res, completo := v.rascunho(ctx, ch)
	if !completo {
		return res
	}
	nova, err := equipe.UmaVez(ctx, ch, func() (tarefa.Tarefa, error) {
		return tarefa.CriarPelaConversa(ctx, v.c.pool, v.c.donos, v.p.Quem, novaDoRascunho(r))
	})
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui criar a tarefa: "+tituloDe(err))
	}
	_ = v.criada.Scan(nova.ID)
	return equipe.Devolver(ctx, ch.Nome, t, map[string]any{"criada": true, "descricao": nova.Descricao, "prazo": nova.Prazo}, nil, "")
}

// rascunho lê a tarefa pedida; completo = false traz a resposta da ferramenta: a recusa ou, faltando dado, a proposta
// para a pessoa completar no cartão.
func (v *vez) rascunho(ctx context.Context, ch ia.Chamada) (r equipe.Rascunho, res ia.Resultado, completo bool) {
	t := v.p.Quem.TenantID
	if v.proposta != nil || v.criada.Valid {
		return r, equipe.Recusar(ctx, ch.Nome, t, "Já tratei uma tarefa nesta resposta; responda à pessoa."), false
	}
	var e entradaCriar
	if !ler(ch.Entrada, &e) || (e.ListaID != "" && r.ListaID.Scan(e.ListaID) != nil) ||
		(e.Prioridade != "" && !prioridades[e.Prioridade]) {
		return r, equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: confira prioridade e lista."), false
	}
	r.Descricao, r.Prioridade = strings.TrimSpace(e.Descricao), e.Prioridade
	r.Prazo, r.PrazoComHora = prazoDito(e.Prazo)
	var err error
	if r.ResponsavelID, err = v.responsavel(ctx, e.Responsavel); err != nil {
		return r, equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui ler a equipe agora."), false
	}
	if falta := faltando(r); len(falta) > 0 {
		v.proposta = &equipe.PropostaNova{Rascunho: r, Faltando: falta}
		return r, equipe.Devolver(ctx, ch.Nome, t, map[string]any{"proposta": true, "faltando": falta}, nil, ""), false
	}
	return r, ia.Resultado{}, true
}

var prioridades = map[string]bool{"baixa": true, "media": true, "alta": true, "urgente": true}

// novaDoRascunho é a tarefa que o rascunho completo grava.
func novaDoRascunho(r equipe.Rascunho) tarefa.Nova {
	n := tarefa.Nova{Descricao: r.Descricao, Prioridade: r.Prioridade, ResponsavelID: r.ResponsavelID}
	if r.Prazo != nil {
		n.Prazo = pgtype.Timestamptz{Time: *r.Prazo, Valid: true}
		n.PrazoComHora = pgtype.Bool{Bool: r.PrazoComHora, Valid: true}
	}
	n.ListaID = r.ListaID
	return n
}

func faltando(r equipe.Rascunho) []string {
	var f []string
	if r.Descricao == "" || len([]rune(r.Descricao)) > 500 {
		f = append(f, equipe.FaltaDescricao)
	}
	if !r.ResponsavelID.Valid {
		f = append(f, equipe.FaltaResponsavel)
	}
	if r.Prazo == nil {
		f = append(f, equipe.FaltaPrazo)
	}
	return f
}

// prazoDito lê o prazo no horário de Brasília: só a data vale até 23:59 do dia, sem hora; data e hora, com hora.
func prazoDito(s string) (*time.Time, bool) {
	if d, err := time.ParseInLocation("2006-01-02", s, tarefa.FusoSP); err == nil {
		d = d.Add(23*time.Hour + 59*time.Minute)
		return &d, false
	}
	if d, err := time.ParseInLocation("2006-01-02T15:04", s, tarefa.FusoSP); err == nil {
		return &d, true
	}
	return nil, false
}

// responsavel acha a pessoa ativa do tenant pelo nome inteiro ou por um dos nomes; nenhuma ou mais de uma = falta.
func (v *vez) responsavel(ctx context.Context, nome string) (pgtype.UUID, error) {
	nome = strings.ToLower(strings.TrimSpace(nome))
	if nome == "" {
		return pgtype.UUID{}, nil
	}
	ps, err := v.c.equipe(ctx, v.p.Quem.TenantID)
	if err != nil {
		return pgtype.UUID{}, err
	}
	var achado pgtype.UUID
	achados := 0
	for _, p := range ps {
		completo := strings.ToLower(strings.TrimSpace(p.Nome))
		if completo == nome || slices.Contains(strings.Fields(completo), nome) {
			achado, achados = p.ID, achados+1
		}
	}
	if achados != 1 {
		return pgtype.UUID{}, nil
	}
	return achado, nil
}

func tituloDe(err error) string {
	if e, ok := errors.AsType[*tarefa.ErrRegraClickNM](err); ok {
		return e.Titulo
	}
	if e, ok := errors.AsType[*tarefa.ErrVinculo](err); ok {
		return e.Titulo
	}
	return "tente de novo daqui a pouco."
}
