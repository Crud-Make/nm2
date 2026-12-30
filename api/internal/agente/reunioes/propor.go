package reunioes

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Tipos das ações da Agenda (equipe.Acao.Tipo).
const (
	TipoMarcar    = "agenda.marcar_reuniao"
	TipoDesmarcar = "agenda.desmarcar_reuniao"
)

// horizonteDesmarcar é até onde se procura a reunião a desmarcar.
const horizonteDesmarcar = 365 * 24 * time.Hour

// dadosMarcar é o que o cartão guarda; a chave fixa faz o aceite repetido dar a mesma reunião.
type dadosMarcar struct {
	ConversaID pgtype.UUID `json:"conversaId"`
	Cliente    string      `json:"cliente"`
	Inicio     time.Time   `json:"inicio"`
	Chave      pgtype.UUID `json:"chave"`
}

type dadosDesmarcar struct {
	ReuniaoID pgtype.UUID `json:"reuniaoId"`
	Cliente   string      `json:"cliente"`
	Inicio    time.Time   `json:"inicio"`
}

// proporMarcar resolve o cliente pelo nome e guarda a ação; nada grava.
func (v *vez) proporMarcar(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	if v.acao != nil {
		return equipe.Recusar(ctx, ch.Nome, t, "Já propus uma ação nesta resposta; responda à pessoa.")
	}
	var e struct{ Cliente, Inicio string }
	if json.Unmarshal(ch.Entrada, &e) != nil || strings.TrimSpace(e.Cliente) == "" {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: cliente e inicio (AAAA-MM-DDTHH:MM).")
	}
	inicio, err := time.ParseInLocation("2006-01-02T15:04", e.Inicio, fusoSP)
	if err != nil || !inicio.After(v.p.Agora) {
		return equipe.Recusar(ctx, ch.Nome, t, "Horário inválido: precisa ser futuro, no formato AAAA-MM-DDTHH:MM.")
	}
	cs, err := v.a.agenda.ConversasDoCliente(ctx, t, strings.TrimSpace(e.Cliente))
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui ler os clientes agora.")
	}
	if len(cs) != 1 {
		nomes := make([]string, len(cs))
		for i, c := range cs {
			nomes[i] = c.Nome
		}
		return equipe.Recusar(ctx, ch.Nome, t, umSo(nomes, "cliente com esse nome entre os contatos com conversa", agenda.MaxConversasDoCliente))
	}
	chave, err := novaChave()
	d := dadosMarcar{ConversaID: cs[0].ConversaID, Cliente: cs[0].Nome, Inicio: inicio, Chave: chave}
	return v.guardar(ctx, ch.Nome, TipoMarcar, fmt.Sprintf("Marcar reunião com %s em %s.", d.Cliente, quando(inicio)), d, err)
}

// proporDesmarcar acha a próxima reunião marcada com o cliente e guarda a ação; nada grava.
func (v *vez) proporDesmarcar(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	if v.acao != nil {
		return equipe.Recusar(ctx, ch.Nome, t, "Já propus uma ação nesta resposta; responda à pessoa.")
	}
	var e struct{ Cliente string }
	if json.Unmarshal(ch.Entrada, &e) != nil || strings.TrimSpace(e.Cliente) == "" {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: cliente.")
	}
	rs, err := v.a.agenda.ReunioesDoCliente(ctx, t, strings.TrimSpace(e.Cliente), v.p.Agora, v.p.Agora.Add(horizonteDesmarcar))
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui ler a agenda agora.")
	}
	if len(rs) != 1 {
		opcoes := make([]string, len(rs))
		for i, r := range rs {
			opcoes[i] = r.Cliente + " em " + quando(r.Inicio)
		}
		return equipe.Recusar(ctx, ch.Nome, t, umSo(opcoes,
			"reunião com esse cliente nos próximos 12 meses, fora atendimento marcado pelo link", agenda.MaxReunioesDoPeriodo))
	}
	d := dadosDesmarcar{ReuniaoID: rs[0].ID, Cliente: rs[0].Cliente, Inicio: rs[0].Inicio}
	return v.guardar(ctx, ch.Nome, TipoDesmarcar, fmt.Sprintf("Desmarcar a reunião com %s de %s.", d.Cliente, quando(d.Inicio)), d, nil)
}

// guardar põe a ação na resposta; o cartão mostra o resumo.
func (v *vez) guardar(ctx context.Context, ferramenta, tipo, resumo string, dados any, err error) ia.Resultado {
	t := v.p.Quem.TenantID
	var b []byte
	if err == nil {
		b, err = json.Marshal(dados)
	}
	if err != nil {
		return equipe.Devolver(ctx, ferramenta, t, nil, err, "Não consegui preparar a proposta agora.")
	}
	v.acao = &equipe.Acao{Tipo: tipo, Resumo: resumo, Dados: b}
	return equipe.Devolver(ctx, ferramenta, t, map[string]any{"proposta": true, "resumo": resumo}, nil, "")
}

// umSo diz ao modelo que não achou ou que há mais de um, para ele perguntar qual; nunca escolhe. Lista do tamanho do corte
// pode ter deixado outros de fora.
func umSo(opcoes []string, oque string, corte int) string {
	if len(opcoes) == 0 {
		return "Não achei " + oque + "."
	}
	outros := ""
	if len(opcoes) == corte {
		outros = " Pode haver outros além desses."
	}
	achados, _ := ia.Conteudo("agenda do escritório", strings.Join(opcoes, "; "))
	return "Há mais de um(a) " + oque + ". Pergunte qual." + outros + "\n" + achados
}

// novaChave é a chave de idempotência da marcação (uuid v4).
func novaChave() (pgtype.UUID, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return pgtype.UUID{}, fmt.Errorf("gerar chave: %w", err)
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return pgtype.UUID{Bytes: b, Valid: true}, nil
}
