package formulario

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Correções do QA da 055-F sem banco: o ip_hash é HMAC com chave derivada, o telefone vira E.164 e a descrição do
// envio respeita o teto do contrato.

func TestHashDoIPComChaveDerivada(t *testing.T) {
	tenant := pgtype.UUID{Bytes: [16]byte{9}, Valid: true}
	k1, err := NovaChaveIP("segredo um")
	if err != nil {
		t.Fatal(err)
	}
	k2, _ := NovaChaveIP("segredo dois")
	h := k1.hashDoIP(tenant, "203.0.113.7")
	sha := sha256.Sum256(append(tenant.Bytes[:], "203.0.113.7"...))
	switch {
	case len(h) != 32:
		t.Fatalf("hash com %d bytes, quer 32", len(h))
	case !bytes.Equal(h, k1.hashDoIP(tenant, "203.0.113.7")):
		t.Fatal("a mesma chave devia dar o mesmo hash")
	case bytes.Equal(h, k2.hashDoIP(tenant, "203.0.113.7")):
		t.Fatal("outro segredo deu o mesmo hash")
	case bytes.Equal(h, sha[:]):
		t.Fatal("o hash ainda é o sha256 puro, que se refaz a partir do IP")
	case bytes.Equal(h, k1.hashDoIP(pgtype.UUID{Bytes: [16]byte{8}, Valid: true}, "203.0.113.7")):
		t.Fatal("o mesmo IP em dois escritórios se cruzou")
	case bytes.Equal(k1.chave, []byte("segredo um")):
		t.Fatal("a chave do HMAC devia ser derivada, não o segredo")
	}
	if _, err := NovaChaveIP(""); err == nil {
		t.Fatal("segredo vazio devia falhar")
	}
}

func TestTelefoneE164(t *testing.T) {
	casos := map[string]string{
		"(11) 99999-0000": "+5511999990000", "11 3333-4444": "+551133334444", "+55 (11) 99999-0000": "+5511999990000",
		"+1 415 555 0100": "+14155550100", "99999-0000": "", "+12": "", "(11) 99999-00000": "", "+1234567890123456": "",
	}
	for entrada, quero := range casos {
		got, ok := telefoneE164(entrada)
		if ok != (quero != "") || got != quero {
			t.Errorf("telefoneE164(%q) = %q %v, quero %q", entrada, got, ok, quero)
		}
	}
}

func TestTelefoneSemE164ParaCampoTelefoneE422NaPergunta(t *testing.T) {
	campo := "019a0000-0000-7000-8000-0000000000f1"
	f := formularioPublicado{perguntas: []PerguntaFormulario{{ID: "tel", Tipo: perguntaTelefone, Destino: tarefa.PrefixoCampo + campo}}}
	campos := map[string]tarefa.CampoPersonalizado{campo: {ID: campo, Tipo: tarefa.TipoCampoTelefone}}
	vs, err := valoresDoEnvio(f, map[string]resposta{"tel": {texto: "(11) 99999-0000"}}, campos)
	if err != nil || len(vs) != 1 || string(vs[0].Valor) != `"+5511999990000"` {
		t.Fatalf("telefone normalizado = %v %v", vs, err)
	}
	_, err = valoresDoEnvio(f, map[string]resposta{"tel": {texto: "9999-00000"}}, campos)
	if detalheDe(t, err) != "tel" {
		t.Fatalf("telefone sem DDD devia ser 422 na pergunta: %v", err)
	}
	// No campo Texto, o telefone vai como a pessoa escreveu.
	campos[campo] = tarefa.CampoPersonalizado{ID: campo, Tipo: tarefa.TipoCampoTexto}
	if vs, err := valoresDoEnvio(f, map[string]resposta{"tel": {texto: "9999-00000"}}, campos); err != nil || string(vs[0].Valor) != `"9999-00000"` {
		t.Fatalf("telefone no campo Texto = %v %v", vs, err)
	}
}

func TestTextoCurtoNaoVaiParaEmailNemURL(t *testing.T) {
	for _, tipo := range []string{tarefa.TipoCampoEmail, tarefa.TipoCampoURL} {
		for _, c := range camposCompativeis[perguntaTextoCurto] {
			if c == tipo {
				t.Errorf("texto_curto ainda aceita o campo %s", tipo)
			}
		}
	}
	if !strings.Contains(strings.Join(camposCompativeis[perguntaEmail], ","), tarefa.TipoCampoEmail) {
		t.Error("a pergunta email devia continuar indo para o campo E-mail")
	}
}

// 50 perguntas de 5.000 caracteres, na descrição e repetidas nas respostas, passariam de 100.000: corta com aviso.
func TestDescricaoDoEnvioRespeitaOTeto(t *testing.T) {
	f := formularioPublicado{config: ConfigFormulario{RespostasNaDescricao: true}}
	rs := map[string]resposta{}
	for i := range 50 {
		id := fmt.Sprintf("p%d", i)
		f.perguntas = append(f.perguntas, PerguntaFormulario{ID: id, Tipo: perguntaTextoLongo, Titulo: "Pergunta " + id, Destino: destinoDescricao})
		rs[id] = resposta{texto: strings.Repeat("á", 5000)}
	}
	var d tarefa.DescricaoRica
	if err := json.Unmarshal(descricaoDoEnvio(f, rs), &d); err != nil {
		t.Fatal(err)
	}
	if _, titulo := d.Valida(); titulo != "" {
		t.Fatalf("a descrição do envio não passa no Valida: %s", titulo)
	}
	total := 0
	for _, b := range d.Blocos {
		total += utf8.RuneCountInString(b.Texto)
	}
	if ultimo := d.Blocos[len(d.Blocos)-1].Texto; !strings.HasSuffix(ultimo, avisoCortada) || total > tarefa.MaxTextoTotal {
		t.Fatalf("total %d, último bloco termina em %q", total, ultimo[max(len(ultimo)-30, 0):])
	}
}
