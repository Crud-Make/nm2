package bi

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// maxTokensLeitura segura título, 4 frases e destaque com folga.
const maxTokensLeitura = 800

// Motivos que a tela mostra quando a leitura falha; os números continuam (cenário "IA fora do ar").
const (
	motivoSemChave   = "A chave da IA não está cadastrada ou foi recusada. Confira em Configurações, Chaves."
	motivoForaDoAr   = "O provedor de IA não respondeu. Os números estão certos; tente a leitura de novo em alguns minutos."
	motivoTeto       = "O limite de gasto com IA deste mês acabou. Os números estão certos; a leitura volta no mês que vem ou com limite maior."
	motivoSemLeitura = "A IA não conseguiu escrever a leitura desta semana. Os números estão certos; tente de novo."
)

// ResultadoLeitura é o relatório com a leitura, ou com o motivo de ela faltar.
type ResultadoLeitura struct {
	Relatorio   Relatorio `json:"relatorio"`
	Leitura     *Leitura  `json:"leitura"`
	ErroLeitura string    `json:"erroLeitura,omitempty"`
}

// LerSemana conta a semana e pede a leitura ao provedor (itens 8 a 10). Falha da IA não é erro: vira ErroLeitura.
func (m *Modulo) LerSemana(ctx context.Context, tenant pgtype.UUID, s Semana) (ResultadoLeitura, error) {
	rel, err := m.RelatorioDaSemana(ctx, tenant, s)
	if err != nil {
		return ResultadoLeitura{}, err
	}
	leitura, motivo := m.pedirLeitura(ctx, tenant, rel)
	resultado := "ok"
	if motivo != "" {
		resultado = "erro"
	}
	slog.InfoContext(ctx, "bi_leitura_pedida", "tenant_id", tenant.String(), "resultado", resultado)
	return ResultadoLeitura{Relatorio: rel, Leitura: leitura, ErroLeitura: motivo}, nil
}

// pedirLeitura confere o teto, chama o provedor fora de transação e soma o gasto, inclusive da chamada que falhou.
func (m *Modulo) pedirLeitura(ctx context.Context, tenant pgtype.UUID, rel Relatorio) (*Leitura, string) {
	if m.teto.Estourado(ctx, tenant) {
		return nil, motivoTeto
	}
	r, err := m.modelo.Conversar(ctx, ia.Pedido{
		Modelo: ia.ModeloRapido, Estavel: instrucaoLeitura, MaxTokens: maxTokensLeitura,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: resumoDaSemana(rel)}},
	})
	m.teto.Somar(ctx, tenant, r.Uso.CustoCentavos)
	switch {
	case errors.Is(err, ia.ErrChaveRecusada):
		return nil, motivoSemChave
	case errors.Is(err, ia.ErrIndisponivel):
		return nil, motivoForaDoAr
	case err != nil:
		slog.WarnContext(ctx, "bi: leitura recusada", "tenant_id", tenant.String(), "erro", err)
		return nil, motivoSemLeitura
	}
	l, ok := lerResposta(r.Texto)
	if !ok {
		return nil, motivoSemLeitura
	}
	return &l, ""
}
