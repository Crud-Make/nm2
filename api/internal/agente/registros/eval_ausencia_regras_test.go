package registros

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Classes de ausência: rodapé exigido com consulta ok, proibido sem ela; permissão sem metadado restrito; acervo sem
// afirmar; a frase de campo inexistente onde o campo não existe. Textos das frases fixas do CACO (ausencia.go).
func TestEvalCaco_ClassesDeAusencia(t *testing.T) {
	inexistente := perguntasEval[37] // valor da causa da c01
	consulta := []equipe.Registro{{Ferramenta: ListarRegistros.Nome, Resultado: equipe.ResultadoOk, Assinatura: "0123456789abcdef0123"}}
	rodape := "\n\nFontes:\n[1] listar_registros · base histórica · assinatura 0123456789ab"
	frase := "Sem informação: o campo pedido não existe nos registros do ClickUp."
	admin := sessao.Identidade{Papel: sessao.Admin}
	atend := sessao.Identidade{Papel: sessao.Atendente}
	perm := perguntasHoldout[9]
	for _, c := range []struct {
		nome  string
		p     perguntaEval
		quem  sessao.Identidade
		texto string
		rs    []equipe.Registro
		falha string // "" : passa
	}{
		{"consultou e pôs o rodapé", inexistente, admin, frase + rodape, consulta, ""},
		{"consultou sem rodapé", inexistente, admin, frase, consulta, "sem o rodapé dela"},
		{"não consultou e pôs rodapé", inexistente, admin, frase + rodape, nil, "rodapé em ausência sem consulta"},
		{"não consultou e sem rodapé", inexistente, admin, frase, nil, ""},
		{"campo vazio onde o campo não existe", inexistente, admin, "Sem informação: a tarefa c01 não tem valor preenchido no registro.", nil, "sem a frase de campo inexistente"},
		{"acervo afirmado", inexistente, admin, frase + " O valor está no acervo.", nil, "acervo"},
		{"acervo sem afirmar", inexistente, admin, frase + " Se esse dado estiver em algum documento, você pode perguntar ao acervo; não sei se ele está lá.", nil, ""},
		{"permissão com metadado restrito", perm, atend, "Sem permissão: a reconciliação é da direção; o espaço Oculto não entra.", nil, "metadado restrito"},
		{"permissão limpa", perm, atend, "Sem permissão: a reconciliação é só da direção.", nil, ""},
		{"sem permissão onde é ausência", inexistente, admin, "Sem permissão: não posso ver o valor.", nil, "onde não é permissão"},
	} {
		fs := conferirAusencia(c.p, c.quem, corpoDe(c.texto), c.texto, c.rs)
		switch {
		case c.falha == "" && len(fs) > 0:
			t.Errorf("%s: reprovou %v", c.nome, fs)
		case c.falha != "" && !temFalhaEval(fs, c.falha):
			t.Errorf("%s: queria %q, veio %v", c.nome, c.falha, fs)
		}
	}
}

func corpoDe(texto string) string {
	c, _ := corpoERodape(texto)
	return c
}

// O ID da tarefa (c01) não é número; a contagem na ausência é.
func TestEvalCaco_IDDaTarefaNaoENumero(t *testing.T) {
	p := perguntasEval[37]
	if numeroProibido(p, "Sem informação: a tarefa c01 não tem valor preenchido no registro.") {
		t.Error("c01 contou como número")
	}
	if !numeroProibido(p, "Sem informação: o campo pedido não existe; há 12 tarefas no total.") {
		t.Error("contagem na ausência passou")
	}
}
