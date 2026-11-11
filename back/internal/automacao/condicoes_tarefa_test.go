package automacao

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// Os campos de tarefa casam pela tarefa lida; prazo olha o relógio do disparo.
func TestCasaTarefa(t *testing.T) {
	agora := time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)
	resp := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	tr := tarefa.AlvoTarefa{
		Grupo: "ativo", Prioridade: "alta", Tipo: "reuniao", Responsaveis: []pgtype.UUID{resp},
		Prazo: pgtype.Timestamptz{Time: agora.Add(48 * time.Hour), Valid: true},
	}
	a := alvoTarefa{t: tr, fonte: "agente", agora: agora}
	casos := map[Condicao]bool{
		{"grupo", "e", "ATIVO"}: true, {"grupo", "nao_e", "ativo"}: false, {"prioridade", "e", "alta"}: true,
		{"tipo", "e", "reuniao"}: true, {"tipo", "nao_e", "tarefa"}: true, {"criada_via", "e", "pessoa"}: false,
		{"responsavel", "e", resp.String()}: true, {"responsavel", "vazio", ""}: false, {"tag", "nao_e", resp.String()}: true,
		{"prazo", "vencido", ""}: false, {"prazo", "proximos_dias", "1"}: false, {"prazo", "proximos_dias", "2"}: true,
		{"prazo", "vazio", ""}: false, {"nome", "contem", ""}: true,
	}
	for c, quero := range casos {
		if casaTarefa(c, a) != quero {
			t.Errorf("%+v: quero %v", c, quero)
		}
	}
}

// O valor de forma fechada é conferido ao salvar; vazio e vencido vão sem valor.
func TestValorDaCondicaoDeTarefa(t *testing.T) {
	validas := []Condicao{{"prazo", "vencido", ""}, {"prazo", "proximos_dias", "7"}, {"grupo", "e", "fechado"}, {"criada_via", "e", "importacao"}}
	for _, c := range validas {
		if m := motivoDaCondicao(gatilho.TarefaCriada, c); m != "" {
			t.Errorf("%+v: %s", c, m)
		}
	}
	invalidas := []Condicao{
		{"prazo", "proximos_dias", "0"}, {"grupo", "e", "aberta"}, {"status", "e", "x"}, {"nome", "e", "x"},
		{"canal", "vazio", ""}, {"prioridade", "contem", "a"}, {"campo_mudado", "e", "nome"}, {"status", "e", ""},
	}
	for _, c := range invalidas {
		if motivoDaCondicao(gatilho.TarefaCriada, c) == "" {
			t.Errorf("%+v aceita", c)
		}
	}
}
