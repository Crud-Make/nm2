package tarefa

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Resumo de painel já guardado: no painel do escritório, quem não vê todo espaço só lê o que foi gerado sem os privados.

// resumoAntigo põe o resumo como a versão anterior deixou no banco.
func resumoAntigo(t *testing.T, s *cenarioConsulta, painel pgtype.UUID) {
	t.Helper()
	s.exec(t, `INSERT INTO paineis_resumos (tenant_id, visualizacao_id, texto) VALUES ($1, $2, 'Cita Privada')`, s.c.tenant, painel)
}

func textoLido(t *testing.T, s *cenarioConsulta, quem sessao.Identidade, painel pgtype.UUID) string {
	t.Helper()
	r, err := LerResumoPainel(t.Context(), s.pool, Donos{}, quem, painel)
	if err != nil {
		t.Fatal(err)
	}
	if r == nil {
		return ""
	}
	return r.Texto
}

func gerarCom(t *testing.T, s *cenarioConsulta, quem sessao.Identidade, painel pgtype.UUID, texto string) error {
	t.Helper()
	_, err := GerarResumoPainel(t.Context(), s.pool, Donos{}, ResumoIA{Modelo: iateste.Novo(iateste.Texto(texto))}, quem, painel)
	return err
}

func TestResumoAntigoDoEscritorioSoGestorEAdminLeem(t *testing.T) {
	s := novoCenarioConsulta(t)
	painel := novaVisualizacao(t, db.New(s.pool), s.c.escritorio, "Geral", db.CriarVisualizacaoParams{Tipo: tipoPainel}).ID
	resumoAntigo(t, s, painel)
	admin, gestor := s.c.quem(), s.outra
	gestor.Papel = sessao.Gestor
	for _, quem := range []sessao.Identidade{admin, gestor} {
		if got := textoLido(t, s, quem, painel); got != "Cita Privada" {
			t.Errorf("%s leu %q", quem.Papel, got)
		}
		if err := gerarCom(t, s, quem, painel, "x"); !errors.As(err, new(*ErrResumoCedo)) {
			t.Errorf("%s gera de novo antes de 5 min = %v, quero ErrResumoCedo", quem.Papel, err)
		}
	}
	if got := textoLido(t, s, s.atendente, painel); got != "" {
		t.Fatalf("atendente leu %q", got)
	}
	if err := gerarCom(t, s, s.atendente, painel, "Sem privado"); err != nil {
		t.Fatalf("o resumo que não pode ver segurou o novo: %v", err)
	}
	for _, quem := range []sessao.Identidade{admin, gestor, s.atendente} {
		if got := textoLido(t, s, quem, painel); got != "Sem privado" {
			t.Errorf("%s leu %q depois do novo", quem.Papel, got)
		}
	}
	if err := gerarCom(t, s, s.atendente, painel, "x"); !errors.As(err, new(*ErrResumoCedo)) {
		t.Fatalf("o limite de 5 min do novo = %v, quero ErrResumoCedo", err)
	}
}

// Corrida: a geração começou com o painel privado do criador (com os privados) e gravou depois de ele ser aberto.
func TestResumoGeradoPrivadoEAbertoNoMeioNaoSaiParaAEquipe(t *testing.T) {
	s := novoCenarioConsulta(t)
	painel := novaVisualizacao(t, db.New(s.pool), s.c.escritorio, "Meu", db.CriarVisualizacaoParams{Tipo: tipoPainel, Privada: true}).ID
	resumoPedidoPor(t, s, painel)
	s.exec(t, `UPDATE visualizacoes SET privada = false WHERE id = $1`, painel)
	if got := textoLido(t, s, s.atendente, painel); got != "" {
		t.Fatalf("a equipe leu %q", got)
	}
	if got := textoLido(t, s, s.c.quem(), painel); got == "" {
		t.Fatal("o admin perdeu o resumo")
	}
}

// Espaço que virou privado depois da geração: o resumo do escritório pode citar a tarefa dele.
func TestResumoDoEscritorioCaiQuandoOEspacoViraPrivado(t *testing.T) {
	s := novoCenarioConsulta(t)
	painel := novaVisualizacao(t, db.New(s.pool), s.c.escritorio, "Geral", db.CriarVisualizacaoParams{Tipo: tipoPainel}).ID
	if err := gerarCom(t, s, s.c.quem(), painel, "Cita Alfa"); err != nil {
		t.Fatal(err)
	}
	if got := textoLido(t, s, s.atendente, painel); got != "Cita Alfa" {
		t.Fatalf("antes: %q", got)
	}
	if _, err := EditarEspaco(t.Context(), s.pool, s.c.quem(), s.c.espaco, corpoEspaco{Privado: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	if got := textoLido(t, s, s.atendente, painel); got != "" {
		t.Fatalf("depois: %q", got)
	}
	if err := gerarCom(t, s, s.atendente, painel, "Novo"); err != nil {
		t.Fatal(err)
	}
	if got := textoLido(t, s, s.atendente, painel); got != "Novo" {
		t.Fatalf("o novo: %q", got)
	}
}

// Painel de um nó: quem o abre vê o espaço, e o resumo guardado continua como hoje; quem não vê leva 404.
func TestResumoAntigoDePainelDeNoContinua(t *testing.T) {
	s := novoCenarioConsulta(t)
	s.exec(t, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) VALUES ($1, $2, $3)`, s.c.tenant, s.privEspaco, s.atendente.UsuarioID)
	for nome, p := range map[string]db.CriarVisualizacaoParams{"aberto": {EspacoID: s.c.espaco}, "privado": {EspacoID: s.privEspaco}} {
		p.Tipo = tipoPainel
		painel := novaVisualizacao(t, db.New(s.pool), s.c.escritorio, nome, p).ID
		resumoAntigo(t, s, painel)
		if got := textoLido(t, s, s.atendente, painel); got != "Cita Privada" {
			t.Errorf("%s: membro leu %q", nome, got)
		}
		_, err := LerResumoPainel(t.Context(), s.pool, Donos{}, s.outra, painel)
		if errors.Is(err, ErrNoNaoEncontrado) != (nome == "privado") {
			t.Errorf("%s: de fora = %v", nome, err)
		}
	}
}

// Pela rota: 204 para quem não pode ver o antigo, e a tentativa do criador no painel privado não gasta a da equipe.
func TestRotaResumoAntigoRespondeComoNaoGerado(t *testing.T) {
	s := novoCenarioConsulta(t)
	painel := novaVisualizacao(t, db.New(s.pool), s.c.escritorio, "Meu", db.CriarVisualizacaoParams{Tipo: tipoPainel, Privada: true}).ID
	b := novoClickNM(t, s.pool)
	sess := sessoesFalsas{"admin": s.c.quem(), "a": s.atendente, "b": gestorDe(b.escritorio)}
	h := servidor.New(s.pool, "teste", RotasClickNMPaineisResumo(sess, s.pool, Donos{},
		ResumoIA{Modelo: iateste.Novo(iateste.Texto("Cita Privada"), iateste.Texto("Da equipe"))})...)
	caminho := "/v1/clicknm/visualizacoes/" + painel.String() + "/resumo"
	pedir := func(token, metodo string, quero int) {
		t.Helper()
		if w := pedirResumo(t, h, token, metodo, caminho); w.Code != quero {
			t.Fatalf("%s %s = %d %s, quero %d", token, metodo, w.Code, w.Body, quero)
		}
	}
	pedir("admin", http.MethodPost, http.StatusOK)
	s.exec(t, `UPDATE visualizacoes SET privada = false WHERE id = $1`, painel)
	pedir("", http.MethodGet, http.StatusUnauthorized)
	pedir("b", http.MethodGet, http.StatusNotFound)
	pedir("admin", http.MethodGet, http.StatusOK)
	pedir("a", http.MethodGet, http.StatusNoContent)
	pedir("a", http.MethodPost, http.StatusOK)
	pedir("a", http.MethodGet, http.StatusOK)
	pedir("a", http.MethodPost, http.StatusTooManyRequests)
}

// modeloQue faz algo no meio da chamada à IA, para reproduzir a corrida.
type modeloQue struct {
	*iateste.Falso
	noMeio func()
}

func (m modeloQue) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	m.noMeio()
	return m.Falso.Conversar(ctx, p)
}

// Corrida: o espaço virou privado enquanto a IA escrevia; os números já tinham sido lidos.
func TestResumoLidoAntesDeOEspacoVirarPrivadoNaoSaiParaAEquipe(t *testing.T) {
	s := novoCenarioConsulta(t)
	painel := novaVisualizacao(t, db.New(s.pool), s.c.escritorio, "Geral", db.CriarVisualizacaoParams{Tipo: tipoPainel}).ID
	m := modeloQue{iateste.Novo(iateste.Texto("Cita Alfa")), func() {
		if _, err := EditarEspaco(t.Context(), s.pool, s.c.quem(), s.c.espaco, corpoEspaco{Privado: ptr(true)}); err != nil {
			t.Error(err)
		}
	}}
	if _, err := GerarResumoPainel(t.Context(), s.pool, Donos{}, ResumoIA{Modelo: m}, s.c.quem(), painel); err != nil {
		t.Fatal(err)
	}
	if got := textoLido(t, s, s.atendente, painel); got != "" {
		t.Fatalf("a equipe leu %q", got)
	}
}
