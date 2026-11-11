package conversa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// MensagemDoTurno é uma mensagem como a tela de atendimentos mostra: texto, tipo do contrato e horário.
type MensagemDoTurno struct {
	Texto string
	Tipo  string // o do contrato: texto, audio, imagem...
	Em    time.Time
}

// Turno é o que identifica um turno do agente na conversa; Fim zero = ainda em andamento.
type Turno struct {
	Conversa, Gatilho pgtype.UUID
	Inicio, Fim       time.Time
}

// MensagensDoTurno devolve a rajada do cliente até o gatilho e o que a IA enviou no turno, cada lista na ordem
// (spec 024, cenário 5); conversa de outro tenant volta vazia.
func MensagensDoTurno(ctx context.Context, b Banco, tenant pgtype.UUID, t Turno) (cliente, agente []MensagemDoTurno, err error) {
	linhas, err := db.New(b).MensagensDoTurno(ctx, db.MensagensDoTurnoParams{
		TenantID: tenant, ConversaID: t.Conversa, MensagemGatilhoID: t.Gatilho,
		IniciadoEm: pgtype.Timestamptz{Time: t.Inicio, Valid: true}, TerminadoEm: pgtype.Timestamptz{Time: t.Fim, Valid: !t.Fim.IsZero()},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("mensagens do turno: %w", err)
	}
	cliente, agente = []MensagemDoTurno{}, []MensagemDoTurno{}
	for _, l := range linhas {
		m := MensagemDoTurno{Texto: textoDoTurno(l.Tipo, l.Conteudo), Tipo: tipoDoContrato(l.Tipo), Em: l.EnviadaEm.Time}
		if l.Direcao == "entrada" {
			cliente = append(cliente, m)
		} else {
			agente = append(agente, m)
		}
	}
	return cliente, agente, nil
}

// textoDoTurno: o texto como veio; mídia pelo nome que a caixa usa ("Áudio", "Foto").
func textoDoTurno(tipo string, conteudo []byte) string {
	if tipo == "text" {
		return textoDe(conteudo)
	}
	return Previa(tipo, "")
}

func tipoDoContrato(tipo string) string {
	if t, ok := tiposDoContrato[tipo]; ok {
		return t
	}
	return "nao_suportada"
}
