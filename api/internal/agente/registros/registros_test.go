package registros

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"go.yaml.in/yaml/v3"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// historicoFalso é a fronteira: conta as chamadas e devolve o erro dado.
type historicoFalso struct {
	ligada                bool
	erro                  error
	contar, reconciliacao int
}

func (f *historicoFalso) Contar(context.Context, sessao.Identidade, historico.Consulta) (historico.Contagem, error) {
	f.contar++
	return historico.Contagem{}, f.erro
}

func (f *historicoFalso) Listar(context.Context, sessao.Identidade, historico.Consulta) (historico.Pagina, error) {
	return historico.Pagina{}, f.erro
}

func (f *historicoFalso) ValoresDosFiltros(context.Context, sessao.Identidade, string, string, pgtype.UUID) (historico.Valores, error) {
	return historico.Valores{}, f.erro
}

func (f *historicoFalso) Reconciliar(context.Context, sessao.Identidade, pgtype.UUID, string, string, int) (historico.Reconciliacao, error) {
	f.reconciliacao++
	return historico.Reconciliacao{}, f.erro
}

func (f *historicoFalso) Ligada(context.Context, pgtype.UUID) (bool, error) { return f.ligada, nil }

// gravados liga um registrador que guarda o que as ferramentas anotaram.
func gravados(t *testing.T) (context.Context, *[]equipe.Registro) {
	t.Helper()
	var rs []equipe.Registro
	return equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { rs = append(rs, r) }), &rs
}

var atendente = sessao.Identidade{Papel: sessao.Atendente}

func TestChamar_EsquemaRecusaCampoExtra(t *testing.T) {
	ctx, rs := gravados(t)
	f := &historicoFalso{ligada: true}
	a := New(f, nil)
	recusadas := []string{
		`{"entidade":"clickup_tarefa","nomeCliente":"x"}`,
		`{"entidade":"clickup_tarefa","filtros":{"texto":"INSS"}}`,
		`{"entidade":"outra"}`,
		`{"entidade":"clickup_tarefa","agruparPor":"cliente"}`,
		`{"entidade":"clickup_tarefa","cursor":"abc"}`, // cursor é só do listar
		`{"entidade":"clickup_tarefa","filtros":{"situacaoPrazo":["vencido"]}}`,
	}
	for _, e := range recusadas {
		r, _ := a.Chamar(ctx, atendente, ia.Chamada{Nome: ContarRegistros.Nome, Entrada: json.RawMessage(e)})
		if !r.Erro {
			t.Errorf("%s: aceita fora do esquema", e)
		}
	}
	if f.contar != 0 || len(*rs) != len(recusadas) || (*rs)[0].Resultado != equipe.ResultadoRecusada {
		t.Fatalf("recusa não chega ao módulo e é registrada: contar=%d registros=%+v", f.contar, *rs)
	}
	r, _ := a.Chamar(ctx, atendente, ia.Chamada{Nome: ContarRegistros.Nome,
		Entrada: json.RawMessage(`{"entidade":"clickup_tarefa","filtros":{"listas":["Lista X"]},"agruparPor":"status"}`)})
	if r.Erro || f.contar != 1 {
		t.Fatalf("entrada válida: %+v, contar=%d", r, f.contar)
	}
}

func TestChamar_ReconciliarSoAdmin(t *testing.T) {
	ctx, rs := gravados(t)
	f := &historicoFalso{ligada: true}
	a := New(f, nil)
	c := ia.Chamada{Nome: ReconciliarFotografia.Nome, Entrada: json.RawMessage(`{"fotografiaId":"0193e2a0-0000-7000-8000-000000000001"}`)}
	for _, papel := range []sessao.Papel{sessao.Atendente, sessao.Gestor} {
		if r, _ := a.Chamar(ctx, sessao.Identidade{Papel: papel}, c); !r.Erro {
			t.Fatalf("%s reconciliou", papel)
		}
	}
	if f.reconciliacao != 0 || (*rs)[0].Resultado != equipe.ResultadoNegada || (*rs)[0].Motivo != equipe.MotivoSemAcesso {
		t.Fatalf("negada sem_acesso sem chamar o módulo: %d %+v", f.reconciliacao, *rs)
	}
	if r, _ := a.Chamar(ctx, sessao.Identidade{Papel: sessao.Admin}, c); r.Erro || f.reconciliacao != 1 {
		t.Fatalf("admin reconcilia: %+v", r)
	}
	// Todo papel recebe reconciliar_fotografia; a negação é do código, acima.
	if !slices.ContainsFunc(Ferramentas(sessao.Atendente), func(x ia.Ferramenta) bool { return x.Nome == ReconciliarFotografia.Nome }) {
		t.Fatal("reconciliar_fotografia fora da lista do atendente")
	}
}

// contagem é a resposta do módulo pelas chaves do contrato (ContagemRegistros e PaginaRegistros).
type contagem struct {
	Total            int               `json:"total"`
	Base             string            `json:"base"`
	Assinatura       string            `json:"assinatura"`
	FiltrosAplicados map[string]any    `json:"filtrosAplicados"`
	Avisos           []string          `json:"avisos"`
	Fotografia       map[string]string `json:"fotografia"`
	Itens            []map[string]any  `json:"itens,omitempty"`
}

func TestDevolver_RegistraTotalAssinaturaEFotografia(t *testing.T) {
	ctx, rs := gravados(t)
	assinatura := strings.Repeat("ab", 32)
	v := contagem{Total: 573, Base: "historico", Assinatura: assinatura, FiltrosAplicados: map[string]any{"listas": []string{"l1"}},
		Avisos: []string{"registros pendentes de validação operacional"}, Fotografia: map[string]string{"id": "0193e2a0-0000-7000-8000-000000000001"},
		Itens: []map[string]any{{"idExterno": "86a1"}, {"idExterno": "86a2"}}}
	r, avisos := devolver(ctx, atendente, ListarRegistros.Nome, json.RawMessage(`{"entidade":"clickup_tarefa"}`), v, nil)
	g := (*rs)[0]
	if r.Erro || len(avisos) != 1 || g.Total == nil || *g.Total != 573 || g.Assinatura != assinatura || g.Base != "historico" ||
		g.Origem != "caco" || !g.FotografiaID.Valid || g.Itens != 2 || strings.Join(g.Fontes, ",") != "86a1,86a2" ||
		string(g.Parametros) != `{"listas":["l1"]}` {
		t.Fatalf("registro: %+v %s, avisos %v", g, g.Parametros, avisos)
	}
}

func TestDevolver_ErrosDoModulo(t *testing.T) {
	casos := []struct {
		err    error
		motivo string
		frase  string
	}{
		{historico.ErrFiltroAmbiguo{Campo: "listas", Candidatos: []string{"Lista A", "Lista B"}}, MotivoFiltroAmbiguo, `["Lista A","Lista B"]`},
		{historico.ErrPermissoesMudaram, MotivoPermissoesMudaram, "do início"},
		{historico.ErrCursorInvalido, MotivoCursorInvalido, "sem cursor"},
		{historico.ErrDesligada, MotivoDesligada, "desativada"},
		{errors.New("banco caiu"), "", "sem número"},
	}
	for _, c := range casos {
		ctx, rs := gravados(t)
		r, _ := devolver(ctx, atendente, ContarRegistros.Nome, nil, nil, c.err)
		if !r.Erro || !strings.Contains(r.Conteudo, c.frase) || (*rs)[0].Motivo != c.motivo || (*rs)[0].Total != nil {
			t.Errorf("%v: %+v %+v", c.err, r, (*rs)[0])
		}
	}
}

func TestResponderEquipe_DesligadaSemModeloNemFerramenta(t *testing.T) {
	m := iateste.Novo() // roteiro vazio: qualquer chamada ao modelo falha
	r, err := New(&historicoFalso{ligada: false}, m).ResponderEquipe(t.Context(), equipe.Pedido{Quem: atendente,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "quantas tarefas por status?"}}})
	if err != nil || r.Texto != TextoDesligada || len(r.Ferramentas) != 0 || len(m.Pedidos()) != 0 {
		t.Fatalf("desligada: %+v %v", r, err)
	}
}

func TestComAvisos(t *testing.T) {
	aviso := "registros pendentes de validação operacional"
	if got := comAvisos("Total: 3.", []string{aviso, ""}); !strings.HasSuffix(got, aviso) {
		t.Fatal(got)
	}
	if got := comAvisos("Total 3; "+aviso+".", []string{aviso}); strings.Count(got, "pendentes") != 1 {
		t.Fatal("aviso repetido", got)
	}
}

// Decisão 007: a descrição de cada ferramenta é a do x-agente da rota no contrato.
func TestFerramentas_BatemComOContrato(t *testing.T) {
	bruto, err := os.ReadFile("../../../../contrato/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(bruto, &doc); err != nil {
		t.Fatal(err)
	}
	descricoes := map[string]string{}
	for _, itens := range doc.Paths {
		for _, no := range itens {
			var op struct {
				Agente yaml.Node `yaml:"x-agente"`
			}
			var x struct{ Ferramenta, Descricao string }
			if no.Kind == yaml.MappingNode && no.Decode(&op) == nil && op.Agente.Kind == yaml.MappingNode && op.Agente.Decode(&x) == nil {
				descricoes[x.Ferramenta] = x.Descricao
			}
		}
	}
	for _, f := range Ferramentas(sessao.Admin) {
		if f.Nome == RastrearFotografia.Nome { // só do agente: sem rota nem x-agente no contrato
			continue
		}
		if descricoes[f.Nome] != f.Descricao || f.Nivel != 1 || !json.Valid(f.Esquema) {
			t.Errorf("%s: contrato %q, agente %q", f.Nome, descricoes[f.Nome], f.Descricao)
		}
	}
}
