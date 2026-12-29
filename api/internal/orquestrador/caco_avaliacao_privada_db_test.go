package orquestrador

import (
	"context"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// A correção da direção que veio de tarefa privada fica com quem corrigiu: nem memória do escritório, nem FAQ da base.
func TestAvaliacao_CorrecaoDeTarefaPrivadaNaoVaiParaOEscritorio(t *testing.T) {
	for _, c := range []struct {
		nome, certa  string
		ferramentas  []string
		doEscritorio bool
	}{
		{"comum", "Você recebeu R$ 20", []string{"consultar_recebimentos"}, true},
		{"cita a tarefa", "Veja " + tituloPrivado, []string{}, false},
		{"cita depois do corte da memória", longo(600) + tituloPrivado, []string{}, false},
		{"leu tarefa", "O sócio sai em março", []string{"listar_tarefas_da_lista"}, false},
		{"coordenada sem tarefa", "Você recebeu R$ 20", []string{"consultar_area", "consultar_recebimentos", "calcular_prazo"}, true},
		{"coordenada que leu tarefa", "O sócio sai em março", []string{"consultar_area", "listar_tarefas_da_lista"}, false},
	} {
		t.Run(c.nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			anotadas := 0
			av := s.avaliacao(func(context.Context, sessao.Identidade, string, string) error { anotadas++; return nil }, nil)
			msg := s.respostaDoCaco(t, s.e, c.ferramentas)
			quem := sessao.Identidade{TenantID: s.e.tenant, UsuarioID: s.e.usuario, Papel: sessao.Admin}
			if _, err := av.AvaliarResposta(t.Context(), quem, msg, -1, "", c.certa); err != nil {
				t.Fatal(err)
			}
			n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND usuario_id IS NULL`, s.e.tenant)
			pessoais := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND usuario_id = $2`, s.e.tenant, s.e.usuario)
			if (n == 1) != c.doEscritorio || (anotadas == 1) != c.doEscritorio || n+pessoais != 1 {
				t.Errorf("escritório %d, pessoais %d, FAQ %d", n, pessoais, anotadas)
			}
		})
	}
}

func longo(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = "ab "[i%3]
	}
	return string(b)
}
