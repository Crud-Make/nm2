package agente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpo-max do contrato em cada rota com corpo.
const (
	corpoMaxLigado   = 256
	corpoMaxRascunho = 102400
	corpoMaxTestar   = 8192
)

// CanalConectado diz se o escritório tem WhatsApp ou Instagram conectado (spec 007); o main liga os módulos donos.
type CanalConectado func(ctx context.Context, tenant pgtype.UUID) (bool, error)

// NomesDeUsuarios devolve o nome de cada usuário do escritório (módulo usuario).
type NomesDeUsuarios func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)

// TemChave diz se há chave da IA em uso agora; perguntada a cada uso, porque a chave troca pela tela (spec 025).
type TemChave func(ctx context.Context) bool

// AcertoDoMaterial conta as consultas ao material desde a data e quantas tiveram resposta boa (módulo conhecimento).
type AcertoDoMaterial func(ctx context.Context, tenant, agente pgtype.UUID, desde time.Time) (total, boas int64, err error)

// Montagem é o que o Modulo recebe do main, dono de tudo isso.
type Montagem struct {
	Pool           *pgxpool.Pool
	Nicho          Nicho
	TemChaveIA     TemChave // há chave da Anthropic em uso, da tela ou do .env (decisões 010 e 013)
	Turno          *Turno   // a mesma instância registrada na fila; roda o teste da tela
	CanalConectado CanalConectado
	Nomes          NomesDeUsuarios
	// TetoPadraoDolares é o mesmo do turno: o uso do mês e o teste conferem o teto (spec 023).
	TetoPadraoDolares float64
	CopiarMaterial    CopiarMaterial   // o duplicar copia as fontes do agente (spec 029, cenário 5)
	AcertoDoMaterial  AcertoDoMaterial // nil: o resumo sai sem o acerto do material (spec 052, cenário 2)
}

// Modulo é a porta das rotas de configuração dos agentes; o main o monta.
type Modulo struct {
	pool           *pgxpool.Pool
	nicho          Nicho
	temChaveIA     TemChave
	turno          *Turno
	canalConectado CanalConectado
	nomes          NomesDeUsuarios
	consumo        consumo
	copiarMaterial CopiarMaterial
	acerto         AcertoDoMaterial
	agora          func() time.Time
}

// New monta o módulo com o que o main liga.
func New(mt Montagem) *Modulo {
	return &Modulo{pool: mt.Pool, nicho: mt.Nicho, temChaveIA: mt.TemChaveIA, turno: mt.Turno,
		canalConectado: mt.CanalConectado, nomes: mt.Nomes, consumo: novoConsumo(mt.Pool, mt.TetoPadraoDolares),
		copiarMaterial: mt.CopiarMaterial, acerto: mt.AcertoDoMaterial, agora: time.Now}
}

// Rotas devolve as rotas da tela Agente; o x-limites de cada uma está no contrato.
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	return append([]rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/agentes",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), m.listarHTTP)},
		{Metodo: http.MethodPut, Caminho: "/v1/agentes/{papel}/ligado",
			Handler: limitarCorpo(corpoMaxLigado, sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), m.ligarHTTP))},
		{Metodo: http.MethodPut, Caminho: "/v1/agentes/{papel}/modo-assistido",
			Handler: limitarCorpo(corpoMaxModoAssistido, sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), m.modoAssistidoHTTP))},
		{Metodo: http.MethodPut, Caminho: "/v1/agentes/{papel}/rascunho",
			Handler: limitarCorpo(corpoMaxRascunho, sessao.Proteger(v, sessao.Admin, limite.Novo(60, time.Minute), m.salvarRascunhoHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/agentes/{papel}/publicar",
			Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), m.publicarHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/agentes/{papel}/versoes",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), m.historicoHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/agentes/{papel}/versoes/{numero}/reverter",
			Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), m.reverterHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/agentes/{papel}/testar",
			Handler: limitarCorpo(corpoMaxTestar, sessao.Proteger(v, sessao.Admin, limite.Novo(10, time.Minute), m.testarHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/agentes/uso-do-mes",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), m.usoDoMesHTTP)},
	}, append(m.rotasAtendimentos(v), m.rotasCadastro(v)...)...)
}

func (m *Modulo) listarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	as, err := m.Listar(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "listar", err)
		return
	}
	itens := make([]agenteJSON, 0, len(as))
	for _, a := range as {
		itens = append(itens, paraJSON(a))
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (m *Modulo) ligarHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Ligado *bool `json:"ligado"`
	}
	if !m.agenteDoCaminho(w, r) || !lerCorpo(w, r, corpoMaxLigado, &corpo) {
		return
	}
	if corpo.Ligado == nil {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	a, err := m.Ligar(r.Context(), tenant, r.PathValue("papel"), *corpo.Ligado)
	if err != nil {
		falhar(w, r, "ligar", err)
		return
	}
	responder(w, http.StatusOK, paraJSON(a))
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("agente: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// lerCorpo decodifica o JSON estrito; false = a resposta (413 ou 400) já foi escrita.
func lerCorpo(w http.ResponseWriter, r *http.Request, maximo int64, corpo any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximo))
	dec.DisallowUnknownFields()
	err := dec.Decode(corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return false
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return false
	}
	return true
}

func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if campo, ok := errors.AsType[*ErroCampo](err); ok {
		sessao.Problema(w, http.StatusBadRequest, campo.Error())
		return
	}
	if b, ok := errors.AsType[*ErroBloqueio](err); ok {
		sessao.Problema(w, http.StatusConflict, b.Motivo)
		return
	}
	switch {
	case errors.Is(err, ErrVersaoNaoExiste):
		sessao.Problema(w, http.StatusNotFound, "versao nao encontrada")
		return
	case errors.Is(err, ErrAgenteNaoExiste):
		sessao.Problema(w, http.StatusNotFound, "agente nao encontrado")
		return
	case errors.Is(err, ErrNomeEmUso):
		sessao.Problema(w, http.StatusConflict, "Já existe um agente com esse nome")
		return
	case errors.Is(err, ErrLimiteDeAgentes):
		sessao.Problema(w, http.StatusConflict, fmt.Sprintf("O escritório já tem %d agentes; arquive um para criar outro", maxCriados))
		return
	case errors.Is(err, ErrPapelInvalido):
		sessao.Problema(w, http.StatusBadRequest, "papel invalido")
		return
	case errors.Is(err, ErrSemChaveIA):
		sessao.Problema(w, http.StatusConflict, "O atendimento automático ainda não foi configurado no servidor")
		return
	}
	slog.ErrorContext(r.Context(), "agente: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}

// limitarCorpo dá 413 antes da sessão, como nos outros módulos.
func limitarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}
