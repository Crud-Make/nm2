// Package usuario cuida de quem entra no sistema: usuários do escritório, login e sessão (spec 002).
package usuario

import (
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Os números batem com x-limites do contrato; o Security Gate confere a rajada.
const (
	janelaLogin       = 15 * time.Minute
	prazoSessao       = 12 * time.Hour
	verificacoesJunto = 4 // argon2 usa 19 MiB por verificação: rajada não pode esgotar a memória
)

// Modulo é o ponto de entrada do usuario: o main o monta e registra as rotas dele.
type Modulo struct {
	pool          *pgxpool.Pool
	validador     *Validador
	falhas        *limite.Contador // por e-mail
	porIP         *limite.Contador
	limiteEu      *limite.Contador // por sessão
	limiteSai     *limite.Contador // por sessão
	limiteEqp     *limite.Contador // por sessão
	limiteCnv     *limite.Contador // convites por escritório
	limiteAce     *limite.Contador // aceites por IP
	argon         chan struct{}
	conferir      func(hash, senha string) (bool, error) // trocado no teste para contar as verificações
	// emailRapido é o LOGIN_RAPIDO_EMAIL (spec 058): login sem e-mail autentica a senha contra ele.
	emailRapido string
	// soUsuario é o LOGIN_SO_USUARIO (spec 058, parte B): nome → e-mail; vazio, o login só com o usuário dá 401.
	soUsuario map[string]string
}

// New recebe o pool de fora porque o main é o dono do ciclo de vida dele; donos são os e-mails de DONOS_PLATAFORMA.
func New(pool *pgxpool.Pool, donos ...string) *Modulo {
	marcados := make(map[string]bool, len(donos))
	for _, e := range donos {
		marcados[strings.ToLower(e)] = true
	}
	return &Modulo{
		pool:          pool,
		validador:     &Validador{pool: pool, donos: marcados},
		falhas:        limite.Novo(5, janelaLogin),
		porIP:         limite.Novo(30, janelaLogin),
		limiteEu:      limite.Novo(120, time.Minute),
		limiteSai:     limite.Novo(30, time.Minute),
		limiteEqp:     limite.Novo(120, time.Minute),
		limiteCnv:     limite.Novo(20, time.Hour),
		limiteAce:     limite.Novo(10, time.Minute),
		argon:         make(chan struct{}, verificacoesJunto),
		conferir:      conferir,
	}
}

// UsarLoginRapido liga o login só com a senha (spec 058); chamado na montagem, antes de o servidor atender.
func (m *Modulo) UsarLoginRapido(email string) {
	m.emailRapido = normalizarEmail(email)
}

// UsarLoginSoUsuario liga o login só com o nome (spec 058, parte B); chamado na montagem, antes de o servidor atender.
func (m *Modulo) UsarLoginSoUsuario(nomes map[string]string) {
	m.soUsuario = make(map[string]string, len(nomes))
	for nome, email := range nomes {
		m.soUsuario[normalizarEmail(nome)] = normalizarEmail(email)
	}
}

// Validador devolve o validador de sessão que os outros módulos passam ao sessao.Proteger.
func (m *Modulo) Validador() *Validador {
	return m.validador
}

// Rotas devolve login, logout, quem sou eu, a equipe e os convites para o servidor montar num mux só.
func (m *Modulo) Rotas() []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/sessao", Handler: m.entrar},
		{Metodo: http.MethodDelete, Caminho: "/v1/sessao", Handler: sessao.Proteger(m.validador, sessao.Atendente, m.limiteSai, m.sair)},
		{Metodo: http.MethodGet, Caminho: "/v1/eu", Handler: sessao.Proteger(m.validador, sessao.Atendente, m.limiteEu, m.eu)},
		{Metodo: http.MethodGet, Caminho: "/v1/usuarios", Handler: sessao.Proteger(m.validador, sessao.Atendente, m.limiteEqp, m.equipe)},
		{Metodo: http.MethodPatch, Caminho: "/v1/usuarios/{id}", Handler: recusarGrande(sessao.Proteger(m.validador, sessao.Admin, m.limiteEqp, m.trocarAreas))},
		// Spec 040-B: o mesmo contador de 20/hora vale por sessão (Proteger) e por escritório (handler).
		{Metodo: http.MethodPost, Caminho: "/v1/convites", Handler: recusarGrande(sessao.Proteger(m.validador, sessao.Admin, m.limiteCnv, m.convidar))},
		{Metodo: http.MethodPost, Caminho: "/v1/convites/aceitar", Handler: recusarGrande(sessao.LimitarPorIP(m.limiteAce, m.aceitarConvite))},
	}
}
