package agente

import (
	"slices"
	"testing"
)

// permitidasNoTurno é a lista fechada do que o Turno do atendimento pode chamar. O Turno fala com cliente (Thiago, 03/11):
// ferramenta nova só entra aqui depois de conferir que não entrega dado interno do escritório e que fica presa ao
// contato da conversa. Ferramenta de equipe espera o agente interno da equipe.
var permitidasNoTurno = []string{
	"responder_cliente", "passar_ao_humano", "ler_horarios_livres", "marcar_reuniao",
	"confirmar_cpf", "consultar_processos", "consultar_proxima_audiencia", "marcar_item_preparo_audiencia",
	"agendar_retorno", "remarcar_retorno", "cancelar_retorno",
	"consultar_equipe", "atualizar_consulta", "fechar_consulta",
	"cadastrar_candidato", "agendar_entrevista", "convidar_para_entrevista", "gerar_link_agendamento",
	"consultar_parcelas", "listar_respostas_rapidas", // só as compartilhadas, texto aprovado (spec 059)
	"consultar_conhecimento", "buscar_legislacao", "trocar_de_agente", // a lei é pública (spec 054)
}

func TestFerramentasDoTurno_SoAsPermitidas(t *testing.T) {
	for _, f := range ferramentasConhecidas {
		if !slices.Contains(permitidasNoTurno, f.Nome) {
			t.Errorf("a ferramenta %s entrou no Turno do atendimento sem passar pela lista permitidasNoTurno", f.Nome)
		}
	}
	if len(ferramentasConhecidas) != len(permitidasNoTurno) {
		t.Errorf("o Turno tem %d ferramentas e a lista %d: tire da lista o que saiu", len(ferramentasConhecidas), len(permitidasNoTurno))
	}
}
