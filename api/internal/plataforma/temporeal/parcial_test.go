package temporeal

import (
	"strings"
	"testing"
)

// A resposta do Caco ao vivo (spec 057): o texto que ele escreve chega à tela de quem perguntou e a mais ninguém do
// escritório; o aviso comum segue indo a todos.
func TestEventos_TextoParcialSoParaQuemPerguntou(t *testing.T) {
	p := novoPalco(t)
	escritorio, ana, conversa := uuid(t, tenantA), uuid(t, usuarioA), uuid(t, idConversa)
	p.v.logar("ana", escritorio, ana)
	p.v.logar("bia", escritorio, uuid(t, usuarioB))
	deAna, deBia := p.conectar(t, "ana"), p.conectar(t, "bia")
	lerEvento(t, deAna) // a presença da bia

	p.hub.Publicar(Aviso{TenantID: escritorio, ConversaID: conversa, Tipo: "chat.mensagem_parcial", UsuarioID: ana,
		MensagemID: conversa, Texto: "O prazo vence"})
	p.hub.Publicar(Aviso{TenantID: escritorio, ConversaID: conversa, Tipo: "chat.mensagem_parcial", Texto: "sem dono"})
	p.hub.Publicar(Aviso{TenantID: escritorio, ConversaID: conversa, Tipo: "chat.mensagem"})

	if ev := lerEvento(t, deAna); !strings.Contains(ev, `"texto":"O prazo vence"`) || !strings.Contains(ev, `"mensagemId":"`+idConversa+`"`) {
		t.Errorf("quem perguntou recebeu %q, quer o texto e a mensagem", ev)
	}
	for nome, leitor := range map[string]interface{ ReadString(byte) (string, error) }{"ana": deAna, "bia": deBia} {
		linha, err := leitor.ReadString('\n')
		if err != nil || !strings.Contains(linha, `"tipo":"chat.mensagem"`) || strings.Contains(linha, "texto") {
			t.Errorf("%s: aviso seguinte = %q, %v; quer só o chat.mensagem", nome, linha, err)
		}
	}
}
