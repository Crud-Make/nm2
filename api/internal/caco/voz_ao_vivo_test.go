package caco

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type semSessao struct{}

func (semSessao) Validar(context.Context, []byte) (sessao.Identidade, error) {
	return sessao.Identidade{}, errors.New("sem sessão")
}

func vozFalsa(instr *string) VozAoVivo {
	return VozAoVivo{
		Persona:  "PERSONA\n",
		Nomes:    func(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) { return nil, nil },
		Conversa: func(context.Context, sessao.Identidade) (string, error) { return "c1", nil },
		Memorias: func(_ context.Context, a Alvo, _ string) ([]string, error) {
			return []string{"combinado: ligar " + a.Tenant.String()}, nil
		},
		Acervo: func(context.Context, sessao.Identidade, string) (string, error) { return "trecho", nil },
		Lei:    func(_ context.Context, p, n, a string) (string, error) { return n + "|" + a + "|" + p, nil },
		Chave: func(_ context.Context, i string, fs []fala.FerramentaAoVivo) (fala.ChaveAoVivo, error) {
			*instr = i
			return fala.ChaveAoVivo{Valor: "ek_x", Expira: time.Unix(1, 0)}, nil
		},
		Estourado: func(context.Context, pgtype.UUID) bool { return false },
	}
}

func TestVozAoVivo_SessaoLevaPersonaEMemoriasDoTenant(t *testing.T) {
	var instr string
	quem := sessao.Identidade{TenantID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true}}
	s, err := vozFalsa(&instr).AbrirSessao(t.Context(), quem)
	if err != nil || s.ClientSecret != "ek_x" || s.ConversaID != "c1" || s.Modelo != fala.ModeloAoVivo {
		t.Fatalf("sessão = %+v, %v", s, err)
	}
	for _, quer := range []string{"PERSONA", "não chame pelo nome da conta", "tarefas atrasadas, prioritárias ou paradas", "combinado: ligar " + quem.TenantID.String()} {
		if !strings.Contains(instr, quer) {
			t.Errorf("instruções sem %q", quer)
		}
	}
	if _, err := vozFalsa(&instr).Executar(t.Context(), quem, "apagar_tudo", nil); !errors.Is(err, ErrFerramentaDesconhecida) {
		t.Errorf("ferramenta de escrita aceita: %v", err)
	}
}

// Como no chat, a sessão sabe a hora e de quem é a conta; o que só o chat faz ela não promete. Sem o nome, abre igual.
func TestVozAoVivo_SessaoSabeAHoraAContaEOQueNaoFaz(t *testing.T) {
	var instr string
	v := vozFalsa(&instr)
	quem := sessao.Identidade{TenantID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true}, UsuarioID: pgtype.UUID{Bytes: [16]byte{2}, Valid: true}}
	v.Nomes = func(_ context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		if tenant != quem.TenantID {
			return nil, errors.New("outro escritório")
		}
		return map[pgtype.UUID]string{ids[0]: "Ana Souza"}, nil
	}
	if _, err := v.AbrirSessao(t.Context(), quem); err != nil {
		t.Fatal(err)
	}
	for _, quer := range []string{`a conta de "Ana Souza"`, "calcular prazo", "cálculo judicial", "pesquisar na internet", "pesquisar jurisprudência", "prazo de cabeça", "no chat você faz", "quantos e quais clientes, processos e tarefas"} {
		if !strings.Contains(instr, quer) {
			t.Errorf("instruções sem %q", quer)
		}
	}
	_, resto, _ := strings.Cut(instr, "Agora: ")
	hora, _, _ := strings.Cut(resto, " (horário de Brasília)")
	if lida, err := time.ParseInLocation("02/01/2006 15:04", hora, fusoSP); err != nil || time.Since(lida).Abs() > 2*time.Minute {
		t.Errorf("hora da sessão = %q, %v", hora, err)
	}
	v.Nomes = func(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) {
		return nil, errors.New("banco fora")
	}
	if s, err := v.AbrirSessao(t.Context(), quem); err != nil || s.ClientSecret != "ek_x" || !strings.Contains(instr, "Agora: ") || strings.Contains(instr, "Quem pergunta") {
		t.Errorf("sem o nome: sessão = %+v, %v", s, err)
	}
}

// A sessão abre com as memórias que quem fala vê: sem o papel, o gestor leria como ninguém.
func TestVozAoVivo_SessaoLeMemoriasComOPapel(t *testing.T) {
	var instr string
	var leu Alvo
	v := vozFalsa(&instr)
	v.Memorias = func(_ context.Context, a Alvo, _ string) ([]string, error) { leu = a; return nil, nil }
	quem := sessao.Identidade{TenantID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true}, UsuarioID: pgtype.UUID{Bytes: [16]byte{2}, Valid: true}, Papel: sessao.Gestor}
	if _, err := v.AbrirSessao(t.Context(), quem); err != nil || leu.Papel != quem.Papel || leu.Responsavel != quem.UsuarioID {
		t.Fatalf("memórias lidas como %+v, %v", leu, err)
	}
}

func TestVozAoVivo_SemSessao401(t *testing.T) {
	var instr string
	for _, rt := range vozFalsa(&instr).Rotas(semSessao{}) {
		w := httptest.NewRecorder()
		rt.Handler(w, httptest.NewRequest(http.MethodPost, rt.Caminho, strings.NewReader("{}")))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s = %d, quer 401", rt.Caminho, w.Code)
		}
	}
}

func TestVozAoVivo_BuscarLei(t *testing.T) {
	var instr string
	v := vozFalsa(&instr)
	if _, err := v.AbrirSessao(t.Context(), sessao.Identidade{}); err != nil || !strings.Contains(instr, "chame buscar_lei") {
		t.Fatalf("persona sem buscar_lei: %v", err)
	}
	got, err := v.Executar(t.Context(), sessao.Identidade{}, "buscar_lei", map[string]any{"pergunta": "multa", "norma": " CLT ", "artigo": "477"})
	if err != nil || got != "CLT|477|multa" {
		t.Errorf("buscar_lei = %q, %v", got, err)
	}
	for _, f := range FerramentasAoVivo {
		if f.Nome == "buscar_lei" && !strings.Contains(f.Descricao, "palavras-chave") {
			t.Errorf("buscar_lei não pede as palavras-chave: %s", f.Descricao)
		}
	}
}

func TestVozAoVivo_LeiturasRespeitamPapelPrazoECorte(t *testing.T) {
	var instr string
	v := vozFalsa(&instr)
	v.Leituras = []Leitura{{Papel: sessao.Gestor, Ferramentas: []ia.Ferramenta{{Nome: "estado_drive", Nivel: 1, Esquema: []byte(`{"type":"object"}`)}},
		Executar: func(ctx context.Context, _ sessao.Identidade, nome string, _ json.RawMessage) (ia.Resultado, bool) {
			if nome != "estado_drive" {
				return ia.Resultado{}, false
			}
			return ia.Resultado{Conteudo: strings.Repeat("x", 5000)}, true
		}}}
	atendente := sessao.Identidade{Papel: sessao.Atendente}
	for _, n := range []string{"estado_drive", "buscar_acervo"} {
		if _, err := v.Executar(t.Context(), atendente, n, nil); !errors.Is(err, ErrFerramentaDesconhecida) {
			t.Errorf("atendente rodou %s: %v", n, err)
		}
	}
	r, err := v.Executar(t.Context(), sessao.Identidade{Papel: sessao.Gestor}, "estado_drive", nil)
	if err != nil || r != strings.Repeat("x", maxResultado)+"…"+avisoCorte {
		t.Errorf("gestor: %d runas, %v: %.200q", len([]rune(r)), err, strings.TrimLeft(r, "x"))
	}
	v.Lei = func(ctx context.Context, _, _, _ string) (string, error) { <-ctx.Done(); return "", nil }
	if r, _ := v.Executar(t.Context(), atendente, "buscar_lei", map[string]any{"pergunta": "multa"}); r != naoConsegui {
		t.Errorf("sem prazo: %q", r)
	}
}

// Voz passa pelo mesmo portão do chat (spec 092): suspenso não roda nem leitura; ferramenta acima do teto é negada.
func TestVozAoVivo_PortaoDeNivelESuspensao(t *testing.T) {
	var instr string
	v := vozFalsa(&instr)
	rodou := false
	v.Leituras = []Leitura{{Papel: sessao.Atendente, Ferramentas: []ia.Ferramenta{{Nome: "importar", Nivel: 3}, {Nome: "ler", Nivel: 1}},
		Executar: func(context.Context, sessao.Identidade, string, json.RawMessage) (ia.Resultado, bool) {
			rodou = true
			return ia.Resultado{Conteudo: "ok"}, true
		}}}
	quem := sessao.Identidade{Papel: sessao.Admin}
	v.Portao = func(context.Context, pgtype.UUID) *equipe.Portao { return &equipe.Portao{Teto: equipe.TetoPadrao} }
	if _, err := v.Executar(t.Context(), quem, "importar", nil); err != nil || rodou {
		t.Fatalf("nível 3 rodou na voz com teto 2 (admin): %v", err)
	}
	v.Portao = func(context.Context, pgtype.UUID) *equipe.Portao { return &equipe.Portao{Teto: 4, Suspenso: true} }
	if _, err := v.Executar(t.Context(), quem, "ler", nil); err != nil || rodou {
		t.Fatalf("leitura rodou com o Caco suspenso: %v", err)
	}
	if _, err := v.AbrirSessao(t.Context(), quem); !errors.Is(err, ErrSemVozAoVivo) || instr != "" {
		t.Fatalf("sessão de voz abriu com o Caco suspenso: %v", err)
	}
}

// A operação do escritório por voz é lida com o acesso de quem fala; a rodada, sem Papel, com o de ninguém.
func TestVozAoVivo_OperacaoLeComoQuemFala(t *testing.T) {
	var instr string
	var leu sessao.Identidade
	v := vozFalsa(&instr)
	v.Leituras = []Leitura{{Papel: sessao.Atendente, Ferramentas: []ia.Ferramenta{{Nome: "ver_operacao", Nivel: 1}},
		Executar: func(_ context.Context, quem sessao.Identidade, _ string, _ json.RawMessage) (ia.Resultado, bool) {
			leu = quem
			return ia.Resultado{}, true
		}}}
	quem := sessao.Identidade{TenantID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true}, UsuarioID: pgtype.UUID{Bytes: [16]byte{2}, Valid: true}, Papel: sessao.Atendente}
	if _, err := v.Executar(t.Context(), quem, "situacao_do_escritorio", nil); !errors.Is(err, ErrFerramentaDesconhecida) {
		t.Errorf("a voz ainda aceita situacao_do_escritorio: %v", err)
	}
	if _, err := v.Executar(t.Context(), quem, "ver_operacao", nil); err != nil || !reflect.DeepEqual(leu, quem) {
		t.Fatalf("leu como %+v %v, quero %+v", leu, err, quem)
	}
	if r := (Alvo{Tenant: quem.TenantID, Responsavel: quem.UsuarioID}).Leitor(); !reflect.DeepEqual(r, sessao.Identidade{TenantID: quem.TenantID}) {
		t.Fatalf("a rodada lê como %+v, quero ninguém", r)
	}
}

// Spec 092, regra 4: a memória, a leitura que esquece de anotar e a ferramenta que não é da pessoa ficam registradas, no nome
// de quem fala; a falha, como erro.
func TestVozAoVivo_TodaChamadaFicaRegistrada(t *testing.T) {
	var instr string
	quem := sessao.Identidade{TenantID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true}, UsuarioID: pgtype.UUID{Bytes: [16]byte{2}, Valid: true}, Papel: sessao.Atendente}
	v := vozFalsa(&instr)
	v.Memorias = func(_ context.Context, _ Alvo, assunto string) ([]string, error) {
		if assunto == "falha" {
			return nil, errors.New("banco fora")
		}
		return []string{"a", "b"}, nil
	}
	v.Leituras = []Leitura{{Papel: sessao.Atendente, Ferramentas: []ia.Ferramenta{{Nome: "ler_x", Nivel: 1, Esquema: json.RawMessage(`{}`)}},
		Executar: func(context.Context, sessao.Identidade, string, json.RawMessage) (ia.Resultado, bool) {
			return ia.Resultado{Conteudo: "li"}, true
		}}}
	var regs []equipe.Registro
	v.Registrar = func(_ context.Context, q sessao.Identidade, r equipe.Registro) {
		if q.UsuarioID != quem.UsuarioID {
			t.Errorf("registro no nome de %s", q.UsuarioID)
		}
		regs = append(regs, r)
	}
	for _, c := range []struct {
		nome, assunto, ferramenta, resultado string
		itens                                int
	}{
		{"memorias", "acordo", "memorias", equipe.ResultadoOk, 2},
		{"memorias", "falha", "memorias", equipe.ResultadoErro, 0},
		{"buscar_lei", "", "buscar_lei", equipe.ResultadoRecusada, 0},
		{"ler_x", "", "ler_x", equipe.ResultadoOk, 1},
		{"buscar_acervo", "", equipe.Desconhecida, equipe.ResultadoRecusada, 0}, // só de gestor para cima
	} {
		regs = nil
		_, _ = v.Executar(t.Context(), quem, c.nome, map[string]any{"assunto": c.assunto})
		if len(regs) != 1 || regs[0].Ferramenta != c.ferramenta || regs[0].Resultado != c.resultado || regs[0].Itens != c.itens {
			t.Errorf("%s %q: registro = %+v, quer %s %s com %d", c.nome, c.assunto, regs, c.ferramenta, c.resultado, c.itens)
		}
	}
}
