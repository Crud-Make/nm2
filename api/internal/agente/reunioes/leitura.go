package reunioes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const maxDias = 31

type reuniaoVista struct {
	Cliente string `json:"cliente"`
	Inicio  string `json:"inicio"`
	Fim     string `json:"fim"`
	Link    string `json:"link"`
}

// listar lê as reuniões marcadas de de até ate (dias inteiros, horário de Brasília).
func (v *vez) listar(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	var e struct{ De, Ate string }
	if json.Unmarshal(ch.Entrada, &e) != nil {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: de e ate no formato AAAA-MM-DD.")
	}
	de, err1 := time.ParseInLocation(time.DateOnly, e.De, fusoSP)
	ate, err2 := time.ParseInLocation(time.DateOnly, e.Ate, fusoSP)
	if err1 != nil || err2 != nil || ate.Before(de) || ate.Sub(de) > maxDias*24*time.Hour {
		return equipe.Recusar(ctx, ch.Nome, t, "Período inválido: de e ate no formato AAAA-MM-DD, até 31 dias.")
	}
	rs, err := v.a.agenda.ReunioesDoPeriodo(ctx, t, de, ate.AddDate(0, 0, 1))
	vistas := make([]reuniaoVista, len(rs))
	for i, r := range rs {
		vistas[i] = reuniaoVista{Cliente: r.Cliente, Inicio: quando(r.Inicio), Fim: quando(r.Fim), Link: link(r)}
	}
	return equipe.DevolverConteudo(ctx, ch.Nome, t, "reuniões marcadas", map[string]any{"reunioes": vistas, "temMais": len(rs) == agenda.MaxReunioesDoPeriodo,
		"onde": "só reuniões marcadas na conversa do cliente; atendimento marcado pelo link e audiência não entram"}, err,
		"Não consegui ler a agenda agora.")
}

// livres lê até 3 horários livres no Google, com as mesmas regras da rota.
func (v *vez) livres(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	var e struct {
		De, Ate   *time.Time
		UsuarioID pgtype.UUID
	}
	if json.Unmarshal(ch.Entrada, &e) != nil {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: de e ate em data e hora com fuso, usuarioId em uuid.")
	}
	hs, err := v.a.agenda.HorariosLivresDaPessoa(ctx, t, e.UsuarioID, e.De, e.Ate)
	vistas := make([]string, len(hs))
	for i, h := range hs {
		vistas[i] = quando(h.Inicio)
	}
	de, ate, _ := agenda.Intervalo(v.p.Agora, e.De, e.Ate) // o inválido já veio em err
	return equipe.Devolver(ctx, ch.Nome, t, map[string]any{"horarios": vistas, "temMais": len(hs) == agenda.MaxHorarios,
		"onde": fmt.Sprintf("até %d exemplos, um por dia primeiro, no horário de atendimento de %s até %s", agenda.MaxHorarios, quando(de), quando(ate))},
		err, fraseDe(err))
}

// fraseDe é o que o modelo ouve quando a agenda falha; o erro cru fica no log.
func fraseDe(err error) string {
	switch {
	case errors.Is(err, agenda.ErrNaoConectada):
		return "A agenda do escritório não está conectada ao Google."
	case errors.Is(err, agenda.ErrIntervalo):
		return "Período inválido: no máximo 14 dias a partir de agora."
	}
	return "Não consegui ler a agenda agora."
}
