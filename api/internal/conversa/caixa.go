package conversa

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// NomesDeUsuarios devolve o nome de cada usuário do tenant numa consulta só; quem implementa é o módulo usuario.
type NomesDeUsuarios func(ctx context.Context, tenantID pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)

// Modulo é o ponto de entrada da caixa de entrada: o main o monta e registra as rotas dele.
type Modulo struct {
	pool       *pgxpool.Pool
	midias     *midia.Modulo
	nomes      NomesDeUsuarios
	enviadores map[string]Enviador // por canal
	modelos    Modelos             // templates da Meta (spec 009)
	aoAssumir  AoAssumir
	aoPassar   AoPassar
}

// AoAssumir roda na transação em que alguém da equipe assume a conversa; o main liga o cancelamento do retorno
// (spec 028). Erro desfaz o assumir.
type AoAssumir func(ctx context.Context, tx pgx.Tx, tenant, conversa, usuario pgtype.UUID) error

// QuandoAssumir registra o que roda depois do assumir.
func (m *Modulo) QuandoAssumir(f AoAssumir) { m.aoAssumir = f }

// AoPassar roda na transação em que a conversa passa ao humano; o main liga o fechamento da consulta (spec 021).
type AoPassar func(ctx context.Context, tx pgx.Tx, tenant, conversa pgtype.UUID) error

// QuandoPassar registra o que roda junto com o passar da rota /passar.
func (m *Modulo) QuandoPassar(f AoPassar) { m.aoPassar = f }

// New recebe o pool e a mídia de fora porque o main é o dono do ciclo de vida deles.
func New(pool *pgxpool.Pool, midias *midia.Modulo) *Modulo {
	return &Modulo{pool: pool, midias: midias}
}

// RotasCaixa devolve as rotas da caixa (spec 003, parte A), já protegidas por sessão, papel e limite por sessão.
func (m *Modulo) RotasCaixa(v sessao.Validador, nomes NomesDeUsuarios) []rota.Rota {
	m.nomes = nomes
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return append([]rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/conversas", Handler: proteger(120, m.listar)},
		{Metodo: http.MethodGet, Caminho: "/v1/conversas/contagem", Handler: proteger(120, m.contar)},
		{Metodo: http.MethodGet, Caminho: "/v1/conversas/{id}", Handler: proteger(240, m.ver)},
		{Metodo: http.MethodGet, Caminho: "/v1/conversas/{id}/mensagens", Handler: proteger(240, m.mensagens)},
		{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/lida", Handler: limitarCorpo(corpoMaxLida, proteger(240, m.lida))},
		{Metodo: http.MethodGet, Caminho: "/v1/conversas/{id}/notas", Handler: proteger(240, m.listarNotas)},
		{Metodo: http.MethodGet, Caminho: "/v1/conversas/{id}/arquivos", Handler: proteger(240, m.arquivos)},
		{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/notas", Handler: limitarCorpo(corpoMaxNota, proteger(60, m.criarNota))},
		{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/assumir", Handler: proteger(60, m.assumir)},
		{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/devolver", Handler: proteger(60, m.devolver)},
		{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/passar", Handler: limitarCorpo(corpoMaxPassar, proteger(60, m.passar))},
		{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/trocar-agente", Handler: limitarCorpo(corpoMaxTrocar, proteger(30, m.trocarAgente))},
		{Metodo: http.MethodGet, Caminho: "/v1/conversas/{id}/resumo", Handler: proteger(120, m.verResumo)},
		{Metodo: http.MethodPut, Caminho: "/v1/conversas/{id}/etiquetas", Handler: limitarCorpo(corpoMaxEtiquetas, proteger(60, m.definirEtiquetas))},
		{Metodo: http.MethodGet, Caminho: "/v1/etiquetas", Handler: proteger(120, m.etiquetasEmUso)},
	}, m.rotasDasMarcas(proteger)...)
}

// conversaDaRota lê o {id}; id malformado responde 404, como conversa que não existe no tenant.
func conversaDaRota(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
		return id, false
	}
	return id, true
}

// responder escreve o corpo JSON de sucesso.
func responder(w http.ResponseWriter, status int, corpo any) {
	escrever(w, status, "application/json", corpo)
}

// escrever codifica o corpo com o Content-Type dado.
func escrever(w http.ResponseWriter, status int, tipo string, corpo any) {
	w.Header().Set("Content-Type", tipo)
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("caixa: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar loga o erro interno e responde 500 sem detalhe.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	slog.ErrorContext(r.Context(), "caixa: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}

// nomesDe busca de uma vez os nomes dos usuários citados, sem repetir nem consultar quando não há ninguém.
func (m *Modulo) nomesDe(ctx context.Context, tenant pgtype.UUID, citados ...pgtype.UUID) (map[pgtype.UUID]string, error) {
	var ids []pgtype.UUID
	for _, id := range citados {
		if id.Valid && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	nomes, err := m.nomes(ctx, tenant, ids)
	if err != nil {
		return nil, fmt.Errorf("nomes de usuários: %w", err)
	}
	return nomes, nil
}
