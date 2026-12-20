package orquestrador

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrPropostaMudou é o cartão cujo conteúdo ou destino mudou depois de proposto: o aceite antigo não vale (spec 092).
var ErrPropostaMudou = fmt.Errorf("conteúdo ou destino mudou depois de proposto: %w", ErrPropostaFechada)

// errNaoExecutou é a ferramenta repetida no aceite que o dono recusou ou não conseguiu fazer.
var errNaoExecutou = errors.New("a ação do cartão não foi feita")

// portao lê o teto e a suspensão do Caco no tenant; falha de leitura fica no padrão mais fechado (teto 2, suspenso
// se a leitura da suspensão falhou).
func (n *Interno) portao(ctx context.Context, tenant pgtype.UUID, dominio string) *equipe.Portao {
	p := &equipe.Portao{Dominio: dominio, Teto: equipe.TetoPadrao}
	suspenso, err := agente.CacoSuspenso(ctx, n.pool, tenant)
	if err != nil {
		suspenso = true
		slog.ErrorContext(ctx, "agente_interno.portao", "tenant_id", tenant.String(), "etapa", "suspensao", "erro", err)
	}
	p.Suspenso = suspenso
	if teto, err := agente.CacoTetoNivel(ctx, n.pool, tenant); err == nil {
		p.Teto = int(teto)
	} else {
		slog.ErrorContext(ctx, "agente_interno.portao", "tenant_id", tenant.String(), "etapa", "teto", "erro", err)
	}
	return p
}

// hashConteudo é o que o aceite confere: tipo, resumo (destino e conteúdo mostrados) e o rascunho guardado.
func hashConteudo(tipo, resumo string, rascunho []byte) string {
	h := sha256.New()
	for _, parte := range [][]byte{[]byte(tipo), []byte(resumo), rascunho} {
		h.Write(parte)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// repetir executa a proposta do portão: o dono roda de novo o roteiro guardado (leituras e a ferramenta proposta)
// com as próprias validações e a identidade de quem aceitou; só a ferramenta do cartão passa do teto.
func (n *Interno) repetir(ctx context.Context, quem sessao.Identidade, tipo, resumo string, dados []byte) (string, error) {
	dominio, nome, _ := strings.Cut(tipo, equipe.SepNivel)
	a := n.agente(dominio)
	if a == nil {
		return "", fmt.Errorf("%s: %w", tipo, errSemExecutor)
	}
	var r equipe.Roteiro
	if err := json.Unmarshal(dados, &r); err != nil || len(r.Chamadas) == 0 || r.Chamadas[len(r.Chamadas)-1].Nome != nome {
		return "", fmt.Errorf("roteiro da proposta %s: %w", tipo, ErrPropostaMudou)
	}
	pt := equipe.Portao{Dominio: dominio, Teto: equipe.TetoPadrao, Liberada: nome,
		Modelo: &equipe.Roteirizado{Chamadas: r.Chamadas, Texto: "Feito."}}
	feita := false
	ctx = equipe.ComRegistro(equipe.ComPortao(ctx, &pt), func(_ context.Context, reg equipe.Registro) {
		if reg.Ferramenta == nome {
			feita = reg.Resultado == equipe.ResultadoOk
		}
	})
	texto := "Feito: " + resumo
	_, err := a.ResponderEquipe(ctx, equipe.Pedido{Quem: quem, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: resumo}},
		Agora: time.Now()})
	if err != nil {
		return "", fmt.Errorf("repetir %s: %w", tipo, err)
	}
	if !feita {
		return "", fmt.Errorf("%s: %w", tipo, errNaoExecutou)
	}
	return texto, nil
}
