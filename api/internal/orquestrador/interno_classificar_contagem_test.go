package orquestrador

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Revisão da Fase 2, achado 7: com a chave desligada, pergunta de contagem que o classificador mandou ao acervo, às
// tarefas ou à conversa livre também sai com o aviso; ligada, ou pergunta que não é de contagem, passa sem aviso.
func TestEncaminhar_ContagemEmOutroDominioSaiComAviso(t *testing.T) {
	desligada := (&Interno{agentes: Agentes{Registros: &agenteFixo{}}}).ComConsultaEstruturada(ligadaFixa(false))
	ligada := (&Interno{agentes: Agentes{Registros: &agenteFixo{}}}).ComConsultaEstruturada(ligadaFixa(true))
	casos := []struct {
		n                 *Interno
		dominio, pergunta string
		indisponivel      bool
		aviso             string
	}{
		{desligada, dominioAcervo, "Quantas tarefas do INSS temos no ClickUp?", true, TextoContagemIndisponivel},
		{desligada, dominioTarefas, "qual o número de tarefas da lista Trabalhista?", true, TextoContagemNaoExata},
		{desligada, dominioNenhum, "Quantos casos abertos?", true, TextoContagemNaoExata},
		{desligada, dominioAcervo, "o que diz a tarefa c01?", false, ""},
		{ligada, dominioAcervo, "quantas tarefas temos?", false, ""},
	}
	for _, c := range casos {
		d, ind := c.n.encaminhar(t.Context(), pgtype.UUID{}, c.dominio, c.pergunta)
		s := comAvisoSe(ind, d, saida{texto: "Encontrei 42 tarefas."})
		t.Logf("%s / %q -> indisponivel=%v texto=%q", c.dominio, c.pergunta, ind, s.texto)
		if d != c.dominio || ind != c.indisponivel || (ind && !strings.HasPrefix(s.texto, c.aviso)) || (!ind && s.texto != "Encontrei 42 tarefas.") {
			t.Errorf("%s %q: destino %s indisponivel %v texto %q", c.dominio, c.pergunta, d, ind, s.texto)
		}
	}
}

// Etapa complementar da Fase 2, item 5: o detector por palavras pega as frases rotuladas com "contagem" e deixa de
// fora as do acervo.
func TestPerguntaDeContagem_FrasesRotuladas(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("testdata", "classificador", "registros.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fs []struct {
		Frase, Dominio string
		Contagem       bool
	}
	if err := json.Unmarshal(b, &fs); err != nil {
		t.Fatal(err)
	}
	vistas := 0
	for _, f := range fs {
		switch {
		case f.Contagem && !perguntaDeContagem(f.Frase):
			t.Errorf("contagem não detectada: %q", f.Frase)
		case f.Dominio == dominioAcervo && perguntaDeContagem(f.Frase):
			t.Errorf("acervo lido como contagem: %q", f.Frase)
		}
		if f.Contagem {
			vistas++
		}
	}
	if vistas < 10 {
		t.Fatalf("só %d frases de contagem rotuladas", vistas)
	}
	for _, f := range []string{"muito obrigado", "o que diz a tarefa c01?", "aumenta o prazo da c01"} {
		if perguntaDeContagem(f) {
			t.Errorf("lida como contagem: %q", f)
		}
	}
}
