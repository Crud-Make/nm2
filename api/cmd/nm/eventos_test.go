package main

import (
	"os"
	"regexp"
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// pendentes são os eventos do contrato que ainda só vão ao log (spec 043-B); a lista só pode diminuir.
var pendentes = []eventos.Nome{
	"audiencia.item_barema_concluido.v1", "automacao.alterada.v1", "aviso.resolvido.v1", "cliente.pasta_criada.v1",
	"conhecimento.consultado.v1", "consulta.aberta.v1", "consulta.atualizada.v1", "consulta.fechada.v1",
	"conversa.agente_trocado.v1", "conversa.cpf_confirmado.v1", "conversa.etiquetas_definidas.v1", "nota.criada.v1",
	"processo.consultado.v1", "processo.ligado.v1", "retorno.agendado.v1", "retorno.cancelado.v1",
}

var eventoDoXAgente = regexp.MustCompile(`(?m)^\s*x-agente:.*\bevento:\s*([a-z0-9_.]+)`)

// Spec 043, cenário 7: todo evento do x-agente é publicado (ou está pendente) e todo assinante aponta para evento declarado.
func TestEventosDoContratoSaoPublicados(t *testing.T) {
	yaml, err := os.ReadFile("../../../contrato/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	declarados := eventos.Declarados()
	vistos := map[eventos.Nome]bool{}
	for _, m := range eventoDoXAgente.FindAllStringSubmatch(string(yaml), -1) {
		n := eventos.Nome(m[1])
		if n == "nenhum" || vistos[n] {
			continue
		}
		vistos[n] = true
		publicado, pendente := slices.Contains(declarados, n), slices.Contains(pendentes, n)
		switch {
		case publicado && pendente:
			t.Errorf("%s já é publicado: tire da lista de pendentes", n)
		case !publicado && !pendente:
			t.Errorf("%s está no contrato e ninguém publica com eventos.Publicar", n)
		}
	}
	for _, p := range pendentes {
		if !vistos[p] {
			t.Errorf("pendente %s não está no contrato: tire da lista", p)
		}
	}
	for _, n := range eventos.Assinados() {
		if !slices.Contains(declarados, n) {
			t.Errorf("assinante de %s, que ninguém declara", n)
		}
	}
}
