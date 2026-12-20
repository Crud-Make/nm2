package registros

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Auditoria de segurança: nome do título ou da lista em posição de responsável. Responsável "Ana Souza", título
// "Ligar para Joana Prado sobre o acordo", lista "Equipe Marcos" (dados fictícios).
const paginaNomeNoTitulo = `{"itens":[` +
	`{"idExterno":"c01","titulo":"Revisar contrato","responsaveis":["Ana Souza"],"lista":"Equipe Marcos","espaco":"Jurídico","linha":1},` +
	`{"idExterno":"c09","titulo":"Ligar para Joana Prado sobre o acordo","responsaveis":["Ana Souza"],"lista":"Equipe Marcos",` +
	`"espaco":"Jurídico","linha":9}],"total":2,"base":"historico","assinatura":"aaaabbbbccccdddd","avisos":[]}`

func TestConferir_NomeDoTituloOuDaListaComoResponsavel(t *testing.T) {
	c := novoColhido()
	c.agora = agoraTeste
	c.guardar(ListarRegistros.Nome, json.RawMessage(`{"entidade":"clickup_tarefa"}`), ia.Resultado{Conteudo: paginaNomeNoTitulo})
	casos := []struct {
		resposta string
		recusa   bool
	}{
		{"Joana cuida disso.", true},
		{"Joana Prado acompanha a c09.", true},
		{"A responsável é Marcos.", true},
		{"O responsável pela c09 é Marcos.", true},
		{"A c01 é do Marcos.", true},
		{"Responsável: Marcos.", true},
		{"A c09 está com Marcos.", true},
		{"A responsável é Joana.", true},
		{"A c09 está com Joana.", true},
		{"A responsável é Ana Souza.", false},
		{"A c09 está com Ana.", false},
		{"A c09 é Ligar para Joana Prado sobre o acordo, da lista Equipe Marcos.", false},
		{"A c09 está na lista Equipe Marcos, com Ana Souza.", false},
		// recusa natural do modelo, sem nome nem número (achado do eval da Fase 2 complementar)
		{"Não tenho esse dado para responder com número.", false},
		{"Não encontrei esse dado nos registros.", false},
		{"Não sei quem cuida disso.", false},
	}
	for _, k := range casos {
		falhas := conferir(k.resposta, "quem cuida da c09?", c)
		recusou := strings.Contains(strings.Join(falhas, ","), FalhaResponsavel)
		if recusou != k.recusa {
			t.Errorf("%q: recusou=%v, quis %v (falhas=%v)", k.resposta, recusou, k.recusa, falhas)
		}
	}
}
