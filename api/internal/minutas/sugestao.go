package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	maxTrecho          = 8000
	maxTokensSugestao  = 4000
	instrucoesSugestao = `Você ajuda um advogado a melhorar um trecho de uma minuta jurídica brasileira.
Regras:
- Não invente fato, data, valor, parte, lei, súmula ou julgado que não esteja no trecho.
- Marcadores como [NOME_0001] ou [CPF_0001] substituem dados pessoais: copie-os exatamente como vieram.
- Responda só com o texto novo do trecho, sem comentário.`
)

// Ações da sugestão, como no contrato.
var acoesSugestao = map[string]string{
	"reescrever": "Reescreva o trecho com mais clareza, mantendo o sentido.",
	"resumir":    "Resuma o trecho, mantendo o que importa juridicamente.",
	"fortalecer": "Fortaleça a argumentação do trecho, sem acrescentar fato novo.",
}

// ErrSugestaoInvalida é o trecho vazio, longo demais ou a ação fora da lista: vira 422.
var ErrSugestaoInvalida = errors.New("minutas: sugestão inválida")

// ErrIAFora é o provedor fora, lento, sem chave ou recusando; Motivo vai no detail do 503.
type ErrIAFora struct{ Motivo string }

func (e ErrIAFora) Error() string { return "minutas: ia fora: " + e.Motivo }

// Sugerir devolve o trecho reescrito pela IA; nada vai para o conteúdo, só tokens e custo somam na minuta.
func (m *Modulo) Sugerir(ctx context.Context, tenant, id pgtype.UUID, trecho, acao string) (string, error) {
	mi, err := m.achar(ctx, tenant, id)
	if err != nil {
		return "", err
	}
	pedidoAcao, ok := acoesSugestao[acao]
	if n := utf8.RuneCountInString(strings.TrimSpace(trecho)); !ok || n < 1 || utf8.RuneCountInString(trecho) > maxTrecho {
		return "", ErrSugestaoInvalida
	}
	if mi.Estado != EstadoPronta {
		return "", ErrEstado
	}
	nomes, err := contato.Nomes(ctx, m.pool, tenant, []pgtype.UUID{mi.ContatoID})
	if err != nil {
		return "", err
	}
	anon := novoAnonimizador(nomes[mi.ContatoID])
	// Chamada externa fora de transação; o ia.Anthropic põe o prazo.
	r, err := m.modelo.Conversar(ctx, ia.Pedido{
		Modelo: ia.ModeloConversa, Estavel: instrucoesSugestao, MaxTokens: maxTokensSugestao,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: pedidoAcao + "\n\nTrecho:\n" + anon.tarjar(trecho)}},
	})
	for _, e := range motivosIA {
		if errors.Is(err, e.err) {
			// A recusa também cobra: o uso soma, mas falhar ao somar não troca o 503 por 500.
			if errSoma := m.somarUso(ctx, tenant, id, r.Uso); errSoma != nil {
				slog.WarnContext(ctx, "minutas: somar uso da sugestão recusada", "minuta_id", id.String(), "erro", errSoma)
			}
			return "", ErrIAFora{Motivo: string(e.motivo)}
		}
	}
	if err != nil {
		return "", fmt.Errorf("chamar modelo: %w", err)
	}
	if err := m.somarUso(ctx, tenant, id, r.Uso); err != nil {
		return "", err
	}
	return anon.devolver(r.Texto), nil
}

func (m *Modulo) somarUso(ctx context.Context, tenant, id pgtype.UUID, uso ia.Uso) error {
	_, err := db.New(m.pool).SomarUsoMinuta(ctx, db.SomarUsoMinutaParams{
		TokensEntrada: int32(uso.Entrada + uso.CacheLida + uso.CacheEscrita), //nolint:gosec // tokens de uma chamada cabem em int32
		TokensSaida:   int32(uso.Saida),                                      //nolint:gosec // idem
		CustoCentavos: numerico(uso.CustoCentavos), TenantID: tenant, ID: id,
	})
	if err != nil {
		return fmt.Errorf("somar uso da sugestão: %w", err)
	}
	return nil
}

func (m *Modulo) sugerirHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var c struct {
		Trecho string `json:"trecho"`
		Acao   string `json:"acao"`
	}
	if !lerJSON(w, r, &c) {
		return
	}
	texto, err := m.Sugerir(r.Context(), identidade(r).TenantID, id, c.Trecho, c.Acao)
	var fora ErrIAFora
	switch {
	case errors.As(err, &fora):
		slog.WarnContext(r.Context(), "minutas: sugestão sem ia", "minuta_id", id.String())
		problemaComDetalhe(w, http.StatusServiceUnavailable, "provedor de ia indisponivel", fora.Motivo)
	case errors.Is(err, ErrSugestaoInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, "trecho ou acao fora do limite")
	case err != nil:
		responderErro(w, r, "sugerir trecho", err)
	default:
		responder(w, http.StatusOK, map[string]string{"texto": texto})
	}
}
