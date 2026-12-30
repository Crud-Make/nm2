package dossie

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

// A parte que falha é dita e não derruba as outras; com o feito incompleto, a última providência não é afirmada.
func TestRodar_ParteQueFalha(t *testing.T) {
	falha := func(context.Context) error { return errors.New("banco fora") }
	l := leitor{agora: time.Now()}
	l.rodar(t.Context(), []parte{
		{"prazos", "", falha},
		{"pendencias", "", func(context.Context) error { l.h.Pendencias = lista([]Pendencia{{Texto: "x"}}, 1); return nil }},
		{"", "tarefas", falha},
		{"", "andamentos", func(context.Context) error {
			l.fontes[dosProcessos] = fonte{[]fato{{Fato{OQue: "Petição"}, time.Now(), true}}, 1}
			return nil
		}},
	})
	if !slices.Equal(l.h.NaoLido, []string{"prazos", "feito (tarefas)", "ultimaProvidencia"}) || l.h.Prazos != nil || l.h.UltimaProvidencia != nil ||
		l.h.Pendencias.Total != 1 || l.h.Feito.Total != 1 {
		t.Errorf("com falha: %+v", l.h)
	}
	l = leitor{agora: time.Now()}
	if l.rodar(t.Context(), []parte{{"", "tarefas", falha}}); l.h.Feito != nil {
		t.Errorf("feito sem nada lido diz total %d; quer o campo ausente", l.h.Feito.Total)
	}
}

// As mudanças na pasta, o autor de fora da equipe no ClickUp e a automação saem com quem fez, sem o valor do telefone.
func TestLer_QuemFez(t *testing.T) {
	c := escritorio(t)
	c.gravar(t, `INSERT INTO clientes_eventos (tenant_id, cliente_id, tipo, de, para, autor_id, criado_em) VALUES
		($1, $2, 'status', 'falta_documento', 'em_andamento', $3, '2026-03-01T13:00:00Z'),
		($1, $2, 'cor', 'azul', 'verde', $3, '2026-03-02T13:00:00Z')`, c.maria, c.ana)
	c.gravar(t, `INSERT INTO clientes_historico (tenant_id, cliente_id, acao, antes, depois, autor_nome, criado_em) VALUES
		($1, $2, 'campo_editado', '{"alvo":"cliente","campo":"telefone","valor":"1100001111"}', '{"alvo":"cliente","campo":"telefone","valor":"1100002222"}', 'Caco', '2026-03-03T13:00:00Z'),
		($1, $2, 'documento_guardado', NULL, '{"nome":"RG.pdf"}', 'Caco', '2026-03-03T14:00:00Z')`, c.maria)
	c.gravar(t, `WITH t AS (INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, chave_origem, motivo, criada_em)
			VALUES ($1, $2, 'Revisar', 'importacao', '86fora', 'Importada', '2026-01-10T13:00:00Z') RETURNING id)
		INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, texto, criado_em)
		SELECT $1, id, v.texto, v.em::timestamptz FROM t, (VALUES ('(do ClickUp: João) Liguei para ela', '2026-03-04T13:00:00Z'),
			('(Automação: Cobrança) Sem resposta', '2026-03-05T13:00:00Z')) v (texto, em)`, c.maria)
	h := c.ler(t, c.admin, "Maria Souza")
	quer := []string{
		"05/03/2026 comentário: Na tarefa “Revisar”: (Automação: Cobrança) Sem resposta [automação]",
		"04/03/2026 comentário: Na tarefa “Revisar”: Liguei para ela [João]",
		"03/03/2026 mudança na pasta: Campo telefone da pasta alterado [Caco]",
		"01/03/2026 mudança na pasta: Situação da pasta: falta documento → em andamento [Ana Souza]",
	}
	if fatos := oQueFoiFeito(h); !slices.Equal(fatos, quer) || h.UltimaProvidencia.Quem != "automação" || h.Feito.Itens[1].IDClickUp != "86fora" {
		t.Errorf("feito:\n%s\núltima: %+v", strings.Join(fatos, "\n"), h.UltimaProvidencia)
	}
}

// A voz corta em 3.000 caracteres: com a carteira cheia, as pendências ainda cabem, e o total diz quantas ficaram de fora.
func TestParaVoz_TodaParteCabe(t *testing.T) {
	tarefas, pendencias := make([]Tarefa, 20), make([]Pendencia, 20)
	for i := range tarefas {
		tarefas[i] = Tarefa{Titulo: strings.Repeat("t", 80), Responsaveis: []string{"Ana Souza"}, Prioridade: "media", Link: linkDaTarefa + strings.Repeat("0", 36)}
		pendencias[i] = Pendencia{Tipo: "documento", Texto: strings.Repeat("p", 80), Desde: "01/03/2026", Link: linkDaPasta + strings.Repeat("0", 36)}
	}
	h := Historico{TarefasAbertas: lista(tarefas, 35), Pendencias: lista(pendencias, 20)}
	b, err := json.Marshal(h.ParaVoz())
	if fim := bytes.Index(b, []byte(`"pendencias":{"total":20,"foraDaLista":17`)); err != nil || fim < 0 || len(b) > 3000 ||
		!bytes.Contains(b, []byte(`"tarefasAbertas":{"total":35,"foraDaLista":32`)) {
		t.Errorf("na voz, %d bytes: %s, %v", len(b), b, err)
	}
	if len(h.TarefasAbertas.Itens) != 20 {
		t.Error("ParaVoz mexeu no histórico do chat")
	}
}

// Spec 116, item 35: o que não cabe na voz fica para o "continua", nunca pela metade: o comprido encurta a lista em vez de sumir no corte.
func TestParaVoz_CompridoEncurtaALista(t *testing.T) {
	fatos, pendencias := make([]Fato, 6), make([]Pendencia, 6)
	for i := range fatos {
		fatos[i], pendencias[i] = Fato{OQue: strings.Repeat("f", 700)}, Pendencia{Tipo: "documento", Texto: strings.Repeat("p", 300)}
	}
	h := Historico{Pendencias: lista(pendencias, 6), Feito: lista(fatos, 6)}.ParaVoz()
	if n := len(h.Feito.Itens); !h.cabeNaVoz() || n == 0 || h.Feito.ContinuaEm != n+1 || h.Pendencias.ContinuaEm != len(h.Pendencias.Itens)+1 {
		t.Errorf("na voz: %d fatos, continua em %d; %d pendências, continua em %d; cabe: %v", n, h.Feito.ContinuaEm,
			len(h.Pendencias.Itens), h.Pendencias.ContinuaEm, h.cabeNaVoz())
	}
}

// Com o texto no limite em toda parte, nem um item de cada cabe: as últimas ficam só com o total, e o "continua" começa pelo primeiro delas.
func TestParaVoz_TextoNoLimiteEmTodaParte(t *testing.T) {
	texto, link := strings.Repeat("x", textoMaximo), linkDaTarefa+strings.Repeat("0", 36)
	fato := Fato{"29/12/2026 10:00", "comentário", "Ana Souza", texto, link, "86adx58y4"}
	h := Historico{Pasta: &Pasta{Nome: "Jandira Umbuzeiro", Advogado: "Ana Souza", Link: link}, UltimaProvidencia: &fato,
		TarefasAbertas:     lista([]Tarefa{{Titulo: texto, Link: link}, {Titulo: texto}}, 2),
		Pendencias:         lista([]Pendencia{{Texto: texto, Link: link}, {}}, 2),
		DocumentosFaltando: lista([]Documento{{texto, "Aposentadoria", "01/12/2026", link}, {}}, 2),
		Prazos:             lista([]Prazo{{"0000000-00.2026.8.05.0001", "30/12/2026", 1, link}, {}}, 2),
		ProximasAudiencias: lista([]Audiencia{{"30/12/2026 10:00", "Instrução", texto, "", texto, "Ana Souza", link}, {}}, 2),
		Processos:          lista([]Processo{{Numero: "0000000-00.2026.8.05.0001", Link: link}, {}}, 2),
		Feito:              lista([]Fato{fato, fato}, 2)}.ParaVoz()
	if !h.cabeNaVoz() || len(h.TarefasAbertas.Itens) != 1 || len(h.Pendencias.Itens) != 1 || len(h.Feito.Itens) != 0 || h.Feito.ContinuaEm != 1 {
		t.Errorf("cabe: %v; tarefas %+v; pendências %+v; feito %+v", h.cabeNaVoz(), h.TarefasAbertas, h.Pendencias, h.Feito)
	}
}

func TestSeguro(t *testing.T) {
	if s := seguro("Na tarefa “x”: ", strings.Repeat("a", 500)); len([]rune(s)) != 15+textoMaximo {
		t.Errorf("cortou em %d", len([]rune(s)))
	}
	if s := seguro("", "senha: Segredo@123 "+strings.Repeat("b", 400)); strings.Contains(s, "Segredo") {
		t.Errorf("a senha saiu: %s", s)
	}
}

// A voz corta a resposta em 3.000 caracteres: o feito, o campo mais longo, é o último do JSON.
func TestHistorico_FeitoPorUltimo(t *testing.T) {
	bruto, err := json.Marshal(Historico{Candidatos: []Candidato{{}}, MaisCandidatos: true, Pasta: &Pasta{}, NaoLido: []string{"prazos"},
		UltimaProvidencia: &Fato{}, TarefasAbertas: &Lista[Tarefa]{}, Pendencias: &Lista[Pendencia]{}, DocumentosFaltando: &Lista[Documento]{},
		ItensDeChecklist: &Lista[ItemAberto]{}, Prazos: &Lista[Prazo]{}, ProximasAudiencias: &Lista[Audiencia]{}, Processos: &Lista[Processo]{},
		TarefasSemPasta: &Lista[TarefaSemPasta]{}, Feito: &Lista[Fato]{}})
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(bruto))
	if _, err := dec.Token(); err != nil { // a chave que abre o objeto
		t.Fatal(err)
	}
	var campos []string
	for dec.More() {
		campo, err := dec.Token()
		var valor json.RawMessage
		if err = errors.Join(err, dec.Decode(&valor)); err != nil {
			t.Fatal(err)
		}
		campos = append(campos, campo.(string))
	}
	quer := []string{"candidatos", "maisCandidatos", "pasta", "naoLido", "ultimaProvidencia", "tarefasAbertas", "pendencias",
		"documentosFaltando", "itensDeChecklistAbertos", "prazos", "proximasAudiencias", "processos", "tarefasSemPasta", "feito"}
	if !slices.Equal(campos, quer) {
		t.Errorf("campos na ordem %v", campos)
	}
}
