package minutas

import (
	"context"
	"encoding/json"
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
	"reescrever":     "Reescreva o trecho com mais clareza, mantendo o sentido.",
	"resumir":        "Resuma o trecho, mantendo o que importa juridicamente.",
	"fortalecer":     "Fortaleça a argumentação do trecho, sem acrescentar fato novo.",
	"quadro_resumo":  "Liste os pontos principais do texto para um quadro-resumo: de 3 a 6 tópicos curtos, um por linha, cada linha começando com \"- \".",
	"linha_do_tempo": "Extraia os fatos datados do texto em ordem cronológica, um por linha, no formato \"data | fato\" (a data como aparece no texto, o fato em uma frase curta). Sem fato datado, responda só \"-\".",
	"continuar":      "O trecho é o fim do que o advogado escreveu até agora. Escreva só a continuação imediata, com 1 ou 2 frases curtas, sem repetir o trecho.",
}

// maxTokensContinuar segura o autocompletar curto (spec 066-D).
const maxTokensContinuar = 200

// ErrSugestaoInvalida é o trecho vazio, longo demais ou a ação fora da lista: vira 422.
var ErrSugestaoInvalida = errors.New("minutas: sugestão inválida")

// ErrIAFora é o provedor fora, lento, sem chave ou recusando; Motivo vai no detail do 503.
type ErrIAFora struct{ Motivo string }

func (e ErrIAFora) Error() string { return "minutas: ia fora: " + e.Motivo }

// Sugerir devolve o trecho reescrito pela IA; nada vai para o conteúdo, só tokens e custo somam na minuta.
// Dado pessoal que sobra depois da tarja não sai: ErrDadoPessoalSobrou (422).
func (m *Modulo) Sugerir(ctx context.Context, q Quem, id pgtype.UUID, trecho, acao string) (string, error) {
	tenant := q.TenantID
	mi, err := m.acharDocumento(ctx, q, id)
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
	tarjado, anon, err := m.tarjarTrecho(ctx, mi, trecho)
	if err != nil {
		return "", err
	}
	pedido := ia.Pedido{
		Modelo: ia.ModeloConversa, Estavel: instrucoesSugestao, MaxTokens: maxTokensSugestao,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: pedidoAcao + "\n\nTrecho:\n" + tarjado}},
	}
	if acao == "continuar" {
		// Autocompletar: modelo rápido, resposta curta, título e fontes da minuta como contexto.
		titulo, err := anon.tarjarGuardado(mi.Titulo+"\n"+fontesDaMinuta(mi.Fontes), "o título")
		if err != nil {
			return "", err
		}
		pedido.Modelo, pedido.MaxTokens = ia.ModeloRapido, maxTokensContinuar
		pedido.Mensagens[0].Texto = "Minuta: " + titulo + "\n\n" + pedido.Mensagens[0].Texto
	}
	// Chamada externa fora de transação; o ia.Anthropic põe o prazo.
	r, err := m.modelo.Conversar(ctx, pedido)
	m.gastarIA(ctx, tenant, r.Uso)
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

// tarjarTrecho tarja como a geração (terceiros também, se a minuta é sigilosa) e barra o dado pessoal que sobrou.
func (m *Modulo) tarjarTrecho(ctx context.Context, mi db.Minuta, trecho string) (string, *anonimizador, error) {
	nomes, err := contato.Nomes(ctx, m.pool, mi.TenantID, []pgtype.UUID{mi.ContatoID})
	if err != nil {
		return "", nil, err
	}
	anon := novoAnonimizador(nomes[mi.ContatoID])
	if mi.Sigilosa {
		anon = novoAnonimizadorSigiloso(nomes[mi.ContatoID])
	}
	tarjado, err := anon.tarjarGuardado(trecho, "o trecho")
	return tarjado, anon, err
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
	texto, err := m.Sugerir(r.Context(), quemDe(r), id, c.Trecho, c.Acao)
	var fora ErrIAFora
	sobrou, temDado := errors.AsType[ErrDadoPessoalSobrou](err)
	switch {
	case temDado:
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "dado pessoal no trecho", sobrou.Error())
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

// fontesDaMinuta lista os títulos das fontes da web que entraram na geração; json ruim vira lista vazia.
func fontesDaMinuta(bruto []byte) string {
	var fs []FonteWeb
	_ = json.Unmarshal(bruto, &fs) // idem pesquisa_web.go: fonte ilegível só sai do contexto
	if len(fs) == 0 {
		return ""
	}
	t := make([]string, 0, len(fs))
	for _, f := range fs {
		t = append(t, f.Titulo)
	}
	return "Fontes: " + strings.Join(t, "; ")
}
