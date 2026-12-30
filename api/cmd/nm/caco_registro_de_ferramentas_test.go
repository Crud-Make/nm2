package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/email"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/gmail"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// chamaTudo pede de uma vez cada ferramenta que recebeu, com a entrada tirada do esquema dela, e guarda os nomes.
type chamaTudo struct {
	mu         sync.Mutex
	oferecidas []string
}

func (m *chamaTudo) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	if n := len(p.Mensagens); len(p.Ferramentas) == 0 || n > 0 && len(p.Mensagens[n-1].Resultados) > 0 {
		return ia.Resposta{Texto: "pronto"}, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var r ia.Resposta
	for i, f := range p.Ferramentas {
		var esquema map[string]any
		if err := json.Unmarshal(f.Esquema, &esquema); err != nil {
			return r, err
		}
		entrada, err := json.Marshal(entradaDoEsquema(esquema))
		if err != nil {
			return r, err
		}
		m.oferecidas = append(m.oferecidas, f.Nome)
		r.Chamadas = append(r.Chamadas, ia.Chamada{ID: strconv.Itoa(i), Nome: f.Nome, Entrada: entrada})
	}
	return r, nil
}

// entradaDoEsquema preenche todo campo com um valor que o esquema aceita.
func entradaDoEsquema(e map[string]any) any {
	if vs, ok := e["enum"].([]any); ok {
		return vs[0]
	}
	switch e["type"] {
	case "object":
		o := map[string]any{}
		campos, _ := e["properties"].(map[string]any)
		for nome, c := range campos {
			o[nome] = entradaDoEsquema(c.(map[string]any))
		}
		return o
	case "array":
		itens, _ := e["items"].(map[string]any)
		return []any{entradaDoEsquema(itens)}
	case "integer", "number":
		return 1
	case "boolean":
		return true
	}
	switch e["format"] {
	case "uuid":
		return "01900000-0000-7000-8000-000000000001"
	case "date":
		return "2026-12-30"
	}
	return "honorários"
}

type caixaVazia struct{}

func (caixaVazia) Buscar(context.Context, string, int) ([]gmail.Resumo, bool, error) {
	return nil, false, nil
}

func (caixaVazia) Mensagem(context.Context, string) (microsoft.Email, error) {
	return microsoft.Email{}, nil
}

// soLocal deixa passar só o servidor do teste.
type soLocal struct{ http.RoundTripper }

func (s soLocal) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Hostname() != "127.0.0.1" {
		return nil, errors.New("rede fechada no teste")
	}
	return s.RoundTripper.RoundTrip(r)
}

// cacoMontado monta os módulos como o servir, sobre o banco de teste, com a lei e a jurisprudência num servidor falso.
func cacoMontado(t *testing.T, modelo ia.Modelo) (dependencias, sessao.Identidade) {
	t.Helper()
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"Art. 1"}]}}`))
	}))
	t.Cleanup(servidor.Close)
	transporte := http.DefaultTransport
	http.DefaultTransport = soLocal{transporte}
	t.Cleanup(func() { http.DefaultTransport = transporte })
	d := dependencias{ctx: t.Context(), cfg: configDeTeste(t), pool: testebanco.Pool(t)}
	d.cfg.DatabaseURL, d.cfg.LeisMCPURL, d.cfg.MCPBrasilURL = testebanco.URL(t), servidor.URL, servidor.URL
	var err error
	if d.e, err = montarEnvio(d.cfg, d.pool); err != nil {
		t.Fatal(err)
	}
	if d.m, err = montarModulos(d.cfg, d.pool, d.e); err != nil {
		t.Fatal(err)
	}
	d.m.modelo, d.usuarios = modelo, usuario.New(d.pool)
	tenant, admin := escritorioDoClickUp(t, d.pool)
	if _, err := agente.NovaConsultaEstruturada(d.pool, nil).Trocar(t.Context(), tenant, true); err != nil { // liga a área dos registros
		t.Fatal(err)
	}
	return d, sessao.Identidade{TenantID: tenant, UsuarioID: admin, Papel: sessao.Admin}
}

// Spec 092, regra 4: toda chamada de ferramenta do Caco grava em consultas_agente_interno. O teste percorre as que cada área
// oferece ao modelo e as que a voz declara: a ferramenta nova que não se registra quebra aqui.
func TestCaco_TodaFerramentaChamadaFicaRegistrada(t *testing.T) {
	modelo := &chamaTudo{}
	d, quem := cacoMontado(t, modelo)
	agentes := agentesDoCaco(d.cfg, d.pool, d.m)
	agentes.Email = email.New(func(context.Context, pgtype.UUID) (email.Caixa, error) { return caixaVazia{}, nil }, modelo)
	areas := reflect.ValueOf(agentes)
	for i := range areas.NumField() {
		area := areas.Type().Field(i).Name
		a, ok := areas.Field(i).Interface().(orquestrador.AgenteDeDominio)
		if !ok {
			t.Errorf("%s: área desligada no teste", area)
			continue
		}
		var mu sync.Mutex
		var registradas []string
		ctx := equipe.ComRegistro(equipe.ComPortao(t.Context(), &equipe.Portao{Dominio: strings.ToLower(area), Teto: equipe.NivelAutonomo}),
			func(_ context.Context, r equipe.Registro) {
				mu.Lock()
				defer mu.Unlock()
				registradas = append(registradas, r.Ferramenta)
			})
		modelo.oferecidas = nil
		_, err := a.ResponderEquipe(ctx, equipe.Pedido{Quem: quem, Agora: time.Now(), Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "honorários"}},
			Lembrar: func(ctx context.Context, c ia.Chamada) ia.Resultado {
				return equipe.Devolver(ctx, c.Nome, quem.TenantID, "", nil, "")
			}})
		if err != nil || len(modelo.oferecidas) == 0 {
			t.Errorf("%s: ofereceu %d ferramentas, %v", area, len(modelo.oferecidas), err)
		}
		for _, f := range modelo.oferecidas {
			if !slices.Contains(registradas, f) {
				t.Errorf("%s: %s rodou sem registro", area, f)
			}
		}
	}
	naVozFicaRegistrada(t, d, quem)
}

// naVozFicaRegistrada chama cada ferramenta que a sessão de voz declara e confere que a chamada deixou registro.
func naVozFicaRegistrada(t *testing.T, d dependencias, quem sessao.Identidade) {
	t.Helper()
	var declaradas []fala.FerramentaAoVivo
	var mu sync.Mutex
	registros := 0
	v := vozAoVivoDoCaco(d)
	v.Chave = func(_ context.Context, _ string, fs []fala.FerramentaAoVivo) (fala.ChaveAoVivo, error) {
		declaradas = fs
		return fala.ChaveAoVivo{}, nil
	}
	v.Registrar = func(_ context.Context, q sessao.Identidade, _ equipe.Registro) {
		mu.Lock()
		defer mu.Unlock()
		if q.TenantID == quem.TenantID && q.UsuarioID == quem.UsuarioID {
			registros++
		}
	}
	if _, err := v.AbrirSessao(t.Context(), quem); err != nil || len(declaradas) == 0 {
		t.Fatalf("a voz declarou %d ferramentas, %v", len(declaradas), err)
	}
	for _, f := range declaradas {
		registros = 0
		args, _ := entradaDoEsquema(f.Parametros).(map[string]any)
		if _, err := v.Executar(t.Context(), quem, f.Nome, args); registros == 0 {
			t.Errorf("voz: %s rodou sem registro (%v)", f.Nome, err)
		}
	}
}
