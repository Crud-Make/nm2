package agente

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/ligacao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 050, "Agente integrado": o agente lê o parecer com a promessa e só sugere; nenhuma tarefa é criada.
func TestTurno_LeParecerDeLigacaoSemCriarTarefa(t *testing.T) {
	c := novoCenario(t)
	contato := c.novoContato(t, "Ana Lima")
	var id pgtype.UUID
	err := c.pool.QueryRow(t.Context(), `WITH u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'Bia', 'atendente', 'h') RETURNING id)
		INSERT INTO ligacoes (tenant_id, contato_id, midia_id, enviado_por, duracao_segundos, estado, parecer)
		SELECT $1, $2, uuidv7(), u.id, 120, 'pronto', $3 FROM u RETURNING id`, c.tenant, contato,
		`{"resumo":"Quer saber do BPC","oQueFoiPrometido":[{"oQue":"mandar o requerimento","quando":"sexta"}],`+
			`"documentosPendentes":[],"prazosOuDatasCitados":[],"valoresCitados":[],"precisaDeAtencao":true}`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	cf, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{4}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	if c.turno.Ligacoes, err = ligacao.New(c.pool, cf, t.TempDir(), ligacao.IA{}); err != nil {
		t.Fatal(err)
	}
	c.modelo = iateste.Novo(
		iateste.Chamadas(ia.Chamada{ID: "1", Nome: ferramentaListarLigacoes, Entrada: json.RawMessage(`{"contatoId":"` + contato.String() + `"}`)}),
		iateste.Chamadas(ia.Chamada{ID: "2", Nome: ferramentaVerParecerLigacao, Entrada: json.RawMessage(`{"id":"` + id.String() + `"}`)}),
		iateste.Chamadas(enviarTexto("3", "Combinado: o requerimento sai na sexta.")),
		iateste.Texto(""),
	)
	c.turno.Modelo = c.modelo
	conv := c.receber(t, "5511900000350", "e o meu requerimento?")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	var listou, leu bool
	for _, p := range c.modelo.Pedidos() {
		for _, m := range p.Mensagens {
			for _, r := range m.Resultados {
				listou = listou || strings.Contains(r.Conteudo, `"resumo":"Quer saber do BPC"`) && strings.Contains(r.Conteudo, `"itens"`)
				leu = leu || strings.Contains(r.Conteudo, `"oQue":"mandar o requerimento"`) && strings.Contains(r.Conteudo, "Você só sugere")
			}
		}
	}
	if !listou || !leu {
		t.Fatalf("resultados ao modelo: listou=%v leu=%v", listou, leu)
	}
	if n := c.contar(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1`, c.tenant); n != 0 {
		t.Fatalf("tarefas criadas = %d, quero 0 (a IA só propõe)", n)
	}
}
