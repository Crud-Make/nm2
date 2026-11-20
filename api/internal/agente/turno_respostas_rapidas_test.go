package agente

import (
	"encoding/json"
	"testing"
)

// Spec 059, teste que prova: o agente lista a compartilhada do escritório; a pessoal e a de outro escritório não aparecem.
func TestRespostasRapidas_AgenteSoCompartilhadas(t *testing.T) {
	c := novoCenario(t)
	outro := novoCenario(t)
	_, err := c.pool.Exec(t.Context(), `WITH u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@a.br', 'Ana', 'atendente', 'x') RETURNING tenant_id, id)
		INSERT INTO respostas_rapidas (tenant_id, dono_id, titulo, texto, atalho, criada_por)
		SELECT tenant_id, NULL, 'Documentos', 'RG e CPF', 'docs', id FROM u
		UNION ALL SELECT tenant_id, id, 'Pessoal', 'só da Ana', 'docs2', id FROM u`, c.tenant)
	if err != nil {
		t.Fatal(err)
	}
	r := c.ferramenta(t, &execucao{tenant: c.tenant}, ferramentaRespostasRapidas, `{"busca":"DOC"}`)
	var itens []struct{ Titulo, Texto string }
	if err := json.Unmarshal([]byte(r.Conteudo), &itens); r.Erro || err != nil || len(itens) != 1 || itens[0].Titulo != "Documentos" {
		t.Errorf("agente = %+v, quero só a compartilhada Documentos", r)
	}
	if r := c.ferramenta(t, &execucao{tenant: outro.tenant}, ferramentaRespostasRapidas, `{}`); r.Conteudo != respostasNenhuma {
		t.Errorf("outro escritório = %+v, quero nenhuma", r)
	}
}
