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

// chamaTudo pede de uma vez cada ferramenta que recebeu, com a entrada tirada do esquema dela, e guarda o que cada uma devolveu.
type chamaTudo struct {
	mu         sync.Mutex
	oferecidas []ia.Ferramenta
	devolveu   map[string]ia.Resultado
}

func (m *chamaTudo) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if n := len(p.Mensagens); len(p.Ferramentas) == 0 || n > 0 && len(p.Mensagens[n-1].Resultados) > 0 {
		for _, r := range p.Mensagens[max(n-1, 0)].Resultados {
			if i, err := strconv.Atoi(r.ChamadaID); err == nil && i < len(m.oferecidas) {
				m.devolveu[m.oferecidas[i].Nome] = r
			}
		}
		return ia.Resposta{Texto: "pronto"}, nil
	}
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
		m.oferecidas = append(m.oferecidas, f)
		r.Chamadas = append(r.Chamadas, ia.Chamada{ID: strconv.Itoa(i), Nome: f.Nome, Entrada: entrada})
	}
	return r, nil
}

// semDelimitador são as leituras que o percurso vê voltar sem o <conteudo>, e por quê.
var semDelimitador = map[string]string{
	"calcular_prazo":          "conta do sistema",
	"estado_drive":            "conta do sistema",
	"ler_consumo_da_ia":       "conta do sistema",
	"ler_horarios_livres":     "conta do sistema",
	"listar_calculos":         "conta do sistema",
	"listar_tipos_de_calculo": "conta do sistema",
	"ver_calculo":             "conta do sistema",

	"buscar_acervo":          "não chega ao fim aqui: TestCaco_ConteudoDelimitadoERegistrado",
	"consultar_acervo":       "não chega ao fim aqui: TestCaco_ConteudoDelimitadoERegistrado",
	"analisar_reuniao_venda": "não chega ao fim aqui: TestComercial_OrdemEscondidaNaoViraCartao",
	"listar_leads_da_etapa":  "não chega ao fim aqui: TestComercial_OrdemEscondidaNaoViraCartao",
	"ver_conversa":           "não chega ao fim aqui: TestLeitura_OrdemEscondidaNaoViraCartao",
	"auditar_pasta_drive":    "não chega ao fim aqui: TestOrdemEscondida_VoltaComoDadoENaoAge",
	"ler_documento":          "não chega ao fim aqui: TestOrdemEscondida_VoltaComoDadoENaoAge",
	"listar_pasta_drive":     "não chega ao fim aqui: TestOrdemEscondida_VoltaComoDadoENaoAge",
	"ver_tarefa_clickup":     "não chega ao fim aqui: TestOrdemEscondida_VoltaComoDadoENaoAge",
	"ver_ligacao":            "não chega ao fim aqui: DevolverConteudo em tarefas/conversa_leitura.go",
	"ler_prazos_em_aberto":   "não chega ao fim aqui, o responsavel não existe: TestLerPrazos_PorResponsavel",

	"contar_registros":       "marca própria, <dados_da_ferramenta>: registros/conferir_papel_test.go",
	"listar_registros":       "marca própria, <dados_da_ferramenta>: registros/conferir_papel_test.go",
	"rastrear_fotografia":    "marca própria, <dados_da_ferramenta>: registros/conferir_papel_test.go",
	"reconciliar_fotografia": "marca própria, <dados_da_ferramenta>: registros/conferir_papel_test.go",
	"valores_dos_filtros":    "marca própria, <dados_da_ferramenta>: registros/conferir_papel_test.go",

	"memorias":       "memória do próprio Caco, como no chat: a preferência da pessoa tem de valer",
	"propor_acao":    "ação, não leitura",
	"confirmar_acao": "ação, não leitura",
	"lembrar":        "ação, não leitura",

	"ver_operacao":             "não chega ao fim aqui: DevolverConteudo em analise/operacao.go",
	"ver_historico_do_cliente": "não chega ao fim aqui, a parte não existe: agente/acervo/ver_historico_test.go",
	"ler_resumo_do_dia":        "não chega ao fim aqui: DevolverConteudo em analise/paineis.go",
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
	descricao, _ := e["description"].(string)
	switch {
	case e["format"] == "uuid":
		return idDoPercurso
	case e["format"] == "date", strings.Contains(descricao, "AAAA-MM-DD"):
		return "2026-12-30"
	case strings.Contains(descricao, "AAAA-MM"):
		return "2026-12"
	}
	return "honorários"
}

// idDoPercurso é o id que toda entrada leva: o do cliente e o da lista semeados.
const idDoPercurso = "01900000-0000-7000-8000-000000000001"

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

// semearPercurso grava o que as ferramentas procuram, com o id fixo: só cabe uma vez no banco dos testes, por isso fora do cacoMontado.
func semearPercurso(t *testing.T, d dependencias, tenant pgtype.UUID) {
	t.Helper()
	gravarTeste(t, d.pool, `INSERT INTO clientes (id, tenant_id, nome, processamento_autorizado) VALUES ($2, $1, 'honorários', true)`, tenant, idDoPercurso)
	gravarTeste(t, d.pool, `INSERT INTO processos (tenant_id, numero_cnj, parte_contraria) VALUES ($1, '00012345520268260100', 'honorários')`, tenant)
	gravarTeste(t, d.pool, `WITH e AS (INSERT INTO espacos (id, tenant_id, nome, privado, ordem) VALUES ($2, $1, 'Percurso', false, 'z9') RETURNING id)
		INSERT INTO listas (id, tenant_id, espaco_id, nome, ordem) SELECT $2, $1, id, 'Percurso', 'z9' FROM e`, tenant, idDoPercurso)
}

// Spec 092, regras 4 e 7: toda chamada de ferramenta do Caco grava em consultas_agente_interno, e a leitura (nível 1) volta
// delimitada como conteúdo de fora. O teste percorre as que cada área oferece ao modelo e as que a voz declara: a ferramenta
// nova que não se registra, ou que devolve sem o delimitador e sem motivo em semDelimitador, quebra aqui.
func TestCaco_TodaFerramentaChamadaFicaRegistrada(t *testing.T) {
	modelo := &chamaTudo{}
	d, quem := cacoMontado(t, modelo)
	semearPercurso(t, d, quem.TenantID)
	agentes := agentesDoCaco(d.cfg, d.pool, d.m)
	agentes.Email = email.New(func(context.Context, pgtype.UUID) (email.Caixa, error) { return caixaVazia{}, nil }, modelo)
	areas := reflect.ValueOf(agentes)
	for i := range areas.NumField() {
		area := areas.Type().Field(i).Name
		if area == "Leituras" { // não é área: cada área as recebe no pedido
			continue
		}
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
		modelo.oferecidas, modelo.devolveu = nil, map[string]ia.Resultado{}
		_, err := a.ResponderEquipe(ctx, equipe.Pedido{Quem: quem, Agora: time.Now(), Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "honorários"}}, Leituras: agentes.Leituras,
			Lembrar: func(ctx context.Context, c ia.Chamada) ia.Resultado {
				return equipe.Devolver(ctx, c.Nome, quem.TenantID, "", nil, "")
			}})
		if err != nil || len(modelo.oferecidas) == 0 {
			t.Errorf("%s: ofereceu %d ferramentas, %v", area, len(modelo.oferecidas), err)
		}
		for _, f := range modelo.oferecidas {
			if !slices.Contains(registradas, f.Nome) {
				t.Errorf("%s: %s rodou sem registro", area, f.Nome)
			}
			r := modelo.devolveu[f.Nome]
			if delimitada := strings.HasPrefix(r.Conteudo, "<conteudo origem="); f.Nivel == equipe.NivelConsultivo && !delimitada && semDelimitador[f.Nome] == "" {
				t.Errorf("%s: %s voltou sem o delimitador: use equipe.DevolverConteudo ou diga o motivo em semDelimitador: %.200q", area, f.Nome, r.Conteudo)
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
		r, err := v.Executar(t.Context(), quem, f.Nome, args)
		if registros == 0 {
			t.Errorf("voz: %s rodou sem registro (%v)", f.Nome, err)
		}
		if !strings.HasPrefix(r, "<conteudo origem=") && semDelimitador[f.Nome] == "" {
			t.Errorf("voz: %s voltou sem o delimitador: %.200q", f.Nome, r)
		}
	}
}
