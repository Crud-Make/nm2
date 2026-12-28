package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const maxTokensRevisao = 8000

// instrucoesRevisao: a resposta é JSON para virar apontamentos; citação nunca é dada como certa (item 17).
const instrucoesRevisao = `Você revisa uma peça jurídica brasileira para um advogado, que decide o que mudar.
Responda SOMENTE com um array JSON, sem texto fora dele, de objetos {"trecho": "...", "tipo": "...", "comentario": "..."}:
- trecho: o pedaço da peça, copiado exatamente como está;
- tipo: "citacao" para toda citação de lei, súmula ou julgado (sempre, mesmo que pareça certa), "argumento" para
  fragilidade de argumentação, "forma" para escrita, ortografia ou estrutura;
- comentario: o que conferir ou mudar, em uma ou duas frases. Em "citacao", comece com [CONFERIR].
Não invente fato nem fundamento.
` + regraMarcadores

// tiposApontamento são os tipos do contrato.
var tiposApontamento = map[string]bool{"citacao": true, "argumento": true, "forma": true}

// Apontamento é um comentário da revisão sobre um trecho da peça.
type Apontamento struct {
	Trecho     string `json:"trecho"`
	Tipo       string `json:"tipo"`
	Comentario string `json:"comentario"`
}

// Motivos da revisão que falhou, como o advogado lê.
const (
	motivoRevisaoFormato = motivoFalha("A resposta da IA veio fora do formato; tente de novo.")
	motivoRevisaoGrande  = motivoFalha("A peça passou do limite do modelo; envie um arquivo menor.")
	motivoRevisaoInterno = motivoFalha("Erro interno ao revisar a peça; tente de novo.")
)

// Revisar manda a peça tarjada à IA e grava os apontamentos; a revisão é sempre tratada como sigilosa (a peça pode
// ser da parte contrária). Erro devolvido é do banco: o River tenta de novo.
func (m *Modulo) Revisar(ctx context.Context, rev db.RevisoesPeca, arq db.ArquivoMinuta) error {
	if len(arq.Texto) > maxCharsContexto {
		return m.falharRevisao(ctx, rev, motivoRevisaoGrande, ia.Uso{})
	}
	anon := novoAnonimizadorSigiloso()
	texto, err := anon.tarjarGuardado(arq.Texto, "a peça "+arq.NomeArquivo)
	if sobrou, ok := errors.AsType[ErrDadoPessoalSobrou](err); ok {
		return m.falharRevisao(ctx, rev, motivoFalha(sobrou.Error()), ia.Uso{})
	}
	if err != nil {
		return fmt.Errorf("tarjar peça: %w", err)
	}
	// Chamada externa fora de transação; o ia.OpenAI põe o prazo.
	r, err := m.modelo.Conversar(ctx, ia.Pedido{
		Modelo: ia.ModeloConversa, Estavel: instrucoesRevisao, MaxTokens: maxTokensRevisao,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "Peça:\n" + texto}},
	})
	m.gastarIA(ctx, rev.TenantID, r.Uso)
	for _, e := range motivosIA {
		if errors.Is(err, e.err) {
			return m.falharRevisao(ctx, rev, e.motivo, r.Uso)
		}
	}
	if err != nil {
		return fmt.Errorf("chamar modelo: %w", err)
	}
	aps, ok := lerApontamentos(r.Texto, anon)
	if !ok {
		return m.falharRevisao(ctx, rev, motivoRevisaoFormato, r.Uso)
	}
	return m.concluirRevisao(ctx, rev, aps, r.Uso)
}

// lerApontamentos aceita o array com ou sem cerca de código; tipo fora da lista invalida a resposta.
func lerApontamentos(resposta string, anon *anonimizador) ([]Apontamento, bool) {
	s := strings.TrimSpace(resposta)
	if i, j := strings.Index(s, "["), strings.LastIndex(s, "]"); i >= 0 && j > i {
		s = s[i : j+1]
	}
	var aps []Apontamento
	if json.Unmarshal([]byte(s), &aps) != nil {
		return nil, false
	}
	for i, a := range aps {
		if !tiposApontamento[a.Tipo] {
			return nil, false
		}
		if a.Tipo == "citacao" && !strings.HasPrefix(a.Comentario, "[CONFERIR]") {
			a.Comentario = "[CONFERIR] " + a.Comentario
		}
		a.Trecho, a.Comentario = anon.devolver(a.Trecho), anon.devolver(a.Comentario)
		aps[i] = a
	}
	if aps == nil {
		aps = []Apontamento{}
	}
	return aps, true
}

func (m *Modulo) concluirRevisao(ctx context.Context, rev db.RevisoesPeca, aps []Apontamento, uso ia.Uso) error {
	corpo, err := json.Marshal(aps)
	if err != nil {
		return fmt.Errorf("codificar apontamentos: %w", err)
	}
	entrada, saida := tokensDe(uso)
	_, err = db.New(m.pool).ConcluirRevisao(ctx, db.ConcluirRevisaoParams{
		Apontamentos: corpo, TokensEntrada: entrada, TokensSaida: saida, CustoCentavos: numerico(uso.CustoCentavos),
		TenantID: rev.TenantID, ID: rev.ID,
	})
	if err != nil {
		return fmt.Errorf("concluir revisão: %w", err)
	}
	slog.InfoContext(ctx, "revisao pronta", "tenant_id", rev.TenantID.String(), "revisao_id", rev.ID.String(),
		"apontamentos", len(aps), "tokens_entrada", entrada, "tokens_saida", saida, "custo_centavos", uso.CustoCentavos)
	return nil
}

func (m *Modulo) falharRevisao(ctx context.Context, rev db.RevisoesPeca, motivo motivoFalha, uso ia.Uso) error {
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravarFalha)
	defer cancelar()
	entrada, saida := tokensDe(uso)
	_, err := db.New(m.pool).FalharRevisao(ctx, db.FalharRevisaoParams{
		Motivo: string(motivo), TokensEntrada: entrada, TokensSaida: saida, CustoCentavos: numerico(uso.CustoCentavos),
		TenantID: rev.TenantID, ID: rev.ID,
	})
	if err != nil {
		return fmt.Errorf("falhar revisão: %w", err)
	}
	slog.WarnContext(ctx, "revisao falhou", "tenant_id", rev.TenantID.String(), "revisao_id", rev.ID.String())
	return nil
}

// tokensDe soma o cache na entrada, como na minuta.
func tokensDe(uso ia.Uso) (int32, int32) {
	return int32(uso.Entrada + uso.CacheLida + uso.CacheEscrita), int32(uso.Saida) //nolint:gosec // tokens de uma chamada cabem em int32
}
