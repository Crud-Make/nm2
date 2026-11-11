package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// TemplateLembrete é o nome do template "lembrete de pagamento" na Meta (item 29, decisão 7): corpo com o primeiro
// nome, o valor e o vencimento, nessa ordem. Criar na Meta só com o ok do Thiago.
const TemplateLembrete = "lembrete_pagamento"

// Erros do envio da cobrança; o handler traduz em 422 e 502 (itens 29 e 29a).
var (
	ErrSemTemplate      = errors.New("template de lembrete de pagamento não aprovado")
	ErrContatoBloqueado = errors.New("contato pediu para não receber mensagens")
	ErrSemConversa      = errors.New("cliente sem conversa pelo WhatsApp")
	ErrMetaRecusou      = errors.New("a Meta não aceitou o envio")
)

// titulosDaCobranca são os títulos do 422 (itens 29 e 29a).
var titulosDaCobranca = map[error]string{
	ErrSemTemplate:      "O modelo de lembrete de pagamento ainda não foi aprovado pela Meta.",
	ErrContatoBloqueado: "Este contato pediu para não receber mensagens.",
	ErrSemConversa:      "Este cliente ainda não tem conversa pelo WhatsApp.",
}

// tempoDoEnvio limita a chamada à Meta da cobrança.
const tempoDoEnvio = 30 * time.Second

// PedidoCobranca é o envio pela Meta oficial: o texto na janela de 24 h, o template fora dela (spec 005 e 009).
type PedidoCobranca struct {
	TenantID, ConversaID, Chave pgtype.UUID
	Texto                       string
	Valores                     map[string]string // variáveis do template, por nome e por posição
}

// Mensageiro envia a cobrança; devolve ErrSemTemplate, ErrContatoBloqueado ou ErrMetaRecusou quando não sai.
type Mensageiro interface {
	Cobrar(ctx context.Context, p PedidoCobranca) error
}

// CobrancaEnviada é o schema CobrancaEnviada.
type CobrancaEnviada struct {
	CobradoEm time.Time `json:"cobradoEm"`
}

// Cobrar manda o texto (já editado pela pessoa) e grava cobrado_em; opt-out e conversa são conferidos antes, nada sai.
func Cobrar(ctx context.Context, b Banco, m Mensageiro, tenant, id, chave pgtype.UUID, texto string, agora time.Time) (CobrancaEnviada, error) {
	l, err := parcelaParaCobrar(ctx, b, tenant, id)
	switch {
	case err != nil:
		return CobrancaEnviada{}, err
	case l.Situacao != "aberta":
		return CobrancaEnviada{}, &ErrSituacao{"Só se cobra parcela em aberto"}
	case l.Bloqueado:
		return CobrancaEnviada{}, ErrContatoBloqueado
	case !l.ConversaID.Valid:
		return CobrancaEnviada{}, ErrSemConversa
	}
	hoje := hojeSP(agora)
	nome, valor, venc := primeiroNome(l.ContatoNome), reais(l.ValorCentavos), l.Vencimento.Time.Format("02/01/2006")
	envio, cancelar := context.WithTimeout(ctx, tempoDoEnvio)
	defer cancelar()
	err = m.Cobrar(envio, PedidoCobranca{TenantID: tenant, ConversaID: l.ConversaID, Chave: chave, Texto: texto,
		Valores: map[string]string{"1": nome, "2": valor, "3": venc, "nome": nome, "valor": valor, "vencimento": venc,
			"situacao": situacaoDoVencimento(l.Vencimento.Time, hoje)}})
	if err != nil {
		return CobrancaEnviada{}, fmt.Errorf("enviar cobrança: %w", err)
	}
	em, err := db.New(b).MarcarCobrada(context.WithoutCancel(ctx), db.MarcarCobradaParams{TenantID: tenant, ID: id})
	if err != nil {
		return CobrancaEnviada{}, fmt.Errorf("marcar cobrada: %w", err)
	}
	return CobrancaEnviada{CobradoEm: em.Time}, nil
}

// errosDaCobranca traduz os erros do envio; false deixa o resto para falhar.
func errosDaCobranca(w http.ResponseWriter, err error) bool {
	for alvo, titulo := range titulosDaCobranca {
		if errors.Is(err, alvo) {
			sessao.Problema(w, http.StatusUnprocessableEntity, titulo)
			return true
		}
	}
	if errors.Is(err, ErrMetaRecusou) || errors.Is(err, context.DeadlineExceeded) {
		sessao.Problema(w, http.StatusBadGateway, "A Meta não aceitou o envio; tente de novo em instantes.")
		return true
	}
	return false
}

func cobrarHTTP(b Banco, m Mensageiro) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, "Parcela não encontrada")
		if !ok {
			return
		}
		var corpo struct {
			Texto             string      `json:"texto"`
			ChaveIdempotencia pgtype.UUID `json:"chaveIdempotencia"`
		}
		if err := lerCorpo(r, &corpo); err != nil {
			recusarCorpo(w, err)
			return
		}
		if strings.TrimSpace(corpo.Texto) == "" || len([]rune(corpo.Texto)) > 4096 || !corpo.ChaveIdempotencia.Valid {
			sessao.Problema(w, http.StatusBadRequest, "texto e chaveIdempotencia obrigatórios")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		c, err := Cobrar(r.Context(), b, m, tenant, id, corpo.ChaveIdempotencia, corpo.Texto, time.Now())
		if errosDaCobranca(w, err) {
			return
		}
		if err != nil {
			falhar(w, r, "cobrar parcela", err)
			return
		}
		responder(w, http.StatusOK, c)
	}
}

// RotasCobranca entrega a prévia e o envio da cobrança (038-D); o envio usa o Mensageiro da Meta oficial.
func RotasCobranca(v sessao.Validador, b Banco, m Mensageiro) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/parcelas/{id}/cobranca", Handler: proteger(120, verCobrancaHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/parcelas/{id}/cobrar", Handler: limitarCorpo(proteger(30, cobrarHTTP(b, m)))},
	}
}
