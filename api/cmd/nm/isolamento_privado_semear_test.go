package main

import (
	"fmt"
	"testing"
)

// guardar põe o id privado na varredura e no ataque das escritas.
func (c *cenarioIsolado) guardar(segmento, id string) string {
	c.ids[segmento], c.alvo[segmento] = append(c.ids[segmento], id), append(c.alvo[segmento], id)
	return id
}

// semearFicha enche a tarefa privada principal: tudo que a ficha, a atividade e o tempo mostram.
func (c *cenarioIsolado) semearFicha(t *testing.T) {
	t.Helper()
	p, membro, resp := c.ids["principal"][0], c.pessoa("membro").id, c.pessoa("responsavel").id
	c.exec(t, `UPDATE tarefas SET motivo = $2, descricao_rica = jsonb_build_object('blocos', jsonb_build_array(
		jsonb_build_object('id', 'b1', 'tipo', 'paragrafo', 'texto', $3::text))) WHERE id = $1`, p, c.texto("motivo"), c.texto("descricao"))
	c.exec(t, `UPDATE tarefas SET link_reuniao = 'https://exemplo.invalid/' || $2 WHERE id = $1`, c.ids["reuniao"][0], c.marca("link"))
	c.guardar("comentarios", c.novo(t, `INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto, mencionados, atribuido_a)
		VALUES ($1, $2, $3, $4, ARRAY[$5]::uuid[], $5) RETURNING id::text`, c.tenant, p, membro, c.texto("comentario"), resp))
	c.guardar("anexos", c.anexo(t, p))
	check := c.guardar("checklists", c.novo(t, `INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) VALUES ($1, $2, $3, 'a') RETURNING id::text`, c.tenant, p, c.texto("checklist")))
	c.guardar("checklist-itens", c.novo(t, `INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem, responsavel_id) VALUES ($1, $2, $3, 'a', $4) RETURNING id::text`,
		c.tenant, check, c.texto("itemdochecklist"), resp))
	tag := c.guardar("tags", c.novo(t, `INSERT INTO tags_tarefa (tenant_id, espaco_id, nome) VALUES ($1, $2, $3) RETURNING id::text`, c.tenant, c.alvo["espacos"][0], c.marca("tag")))
	c.exec(t, `INSERT INTO tarefas_tags (tenant_id, tarefa_id, tag_id) VALUES ($1, $2, $3)`, c.tenant, p, tag)
	campo := c.guardar("campos", c.novo(t, `INSERT INTO campos (tenant_id, lista_id, nome, tipo) VALUES ($1, $2, $3, 'texto') RETURNING id::text`, c.tenant, c.alvo["listas"][0], c.texto("campo")))
	c.exec(t, `INSERT INTO tarefas_campos_valores (tenant_id, tarefa_id, campo_id, valor) VALUES ($1, $2, $3, to_jsonb($4::text))`, c.tenant, p, campo, c.texto("valordocampo"))
	c.exec(t, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, autor_id, fonte)
		VALUES ($1, $2, 'descricao', to_jsonb($3::text), to_jsonb('x'::text), $4, 'pessoa')`, c.tenant, p, c.texto("historico"), membro)
	c.guardar("tempo", c.novo(t, `INSERT INTO tempo_lancamentos (tenant_id, tarefa_id, usuario_id, inicio, fim, duracao_seg, notas, criado_por)
		VALUES ($1, $2, $3, now() - interval '1 hour', now(), 3600, $4, $3) RETURNING id::text`, c.tenant, p, membro, c.texto("nota")))
	// quem perdeu o acesso ainda tem o tempo que lançou e o cronômetro que deixou rodando
	for _, nome := range []string{"responsavel", "fora"} {
		c.exec(t, `INSERT INTO tempo_lancamentos (tenant_id, tarefa_id, usuario_id, inicio, fim, duracao_seg) VALUES ($1, $2, $3, now() - interval '1 hour', now(), 3600)`, c.tenant, p, c.pessoa(nome).id)
		c.exec(t, `INSERT INTO tempo_lancamentos (tenant_id, tarefa_id, usuario_id, inicio) VALUES ($1, $2, $3, now() - interval '5 minutes')`, c.tenant, p, c.pessoa(nome).id)
	}
}

// marca registra o canário do campo curto ou sem espaço, em que o termo da busca não cabe.
func (c *cenarioIsolado) marca(campo string) string {
	c.texto(campo)
	return c.canarios[campo]
}

// semearLigacoes prende a tarefa privada em coisa aberta: dependência, relação, campo de relação, histórico e meta.
func (c *cenarioIsolado) semearLigacoes(t *testing.T) {
	t.Helper()
	p, mae, membro := c.ids["principal"][0], c.ids["mae"][0], c.pessoa("membro").id
	c.exec(t, `INSERT INTO tarefas_dependencias (tenant_id, tarefa_id, espera_por_id) VALUES ($1, $2, $3), ($1, $4, $2)`, c.tenant, mae, p, c.ids["fatal"][0])
	c.exec(t, `INSERT INTO tarefas_relacoes (tenant_id, tarefa_a_id, tarefa_b_id) VALUES ($1, least($2::uuid, $3::uuid), greatest($2::uuid, $3::uuid))`, c.tenant, mae, p)
	relacao := c.novo(t, `INSERT INTO campos (tenant_id, nome, tipo) VALUES ($1, 'Ligadas', 'relacao') RETURNING id::text`, c.tenant)
	c.exec(t, `INSERT INTO tarefas_campos_valores (tenant_id, tarefa_id, campo_id, valor) VALUES ($1, $2, $3, jsonb_build_array($4::text))`, c.tenant, mae, relacao, p)
	for _, campo := range []string{"esperaPor", "bloqueia", "relacionadas"} {
		c.exec(t, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, depois, autor_id, fonte)
			SELECT $1, $2, $3, jsonb_build_object('id', id, 'descricao', descricao), $4, 'pessoa' FROM tarefas WHERE id = $5`, c.tenant, mae, campo, membro, p)
	}
	c.exec(t, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, autor_id, fonte) VALUES ($1, $2, 'listaId', to_jsonb($3::text), $4, 'pessoa')`,
		c.tenant, mae, c.alvo["listas"][0], membro)
	meta := c.novo(t, `INSERT INTO metas (tenant_id, numero, nome, criado_por) VALUES ($1, 1, 'Meta aberta', $2) RETURNING id::text`, c.tenant, membro)
	c.ids["metas"] = []string{meta}
	c.exec(t, `INSERT INTO metas_alvos (tenant_id, meta_id, nome, tipo, ordem, lista_id) VALUES ($1, $2, 'Da lista', 'tarefas', 0, $3)`, c.tenant, meta, c.alvo["listas"][0])
	c.exec(t, `WITH a AS (INSERT INTO metas_alvos (tenant_id, meta_id, nome, tipo, ordem) VALUES ($1, $2, 'Escolhidas', 'tarefas', 1) RETURNING id)
		INSERT INTO metas_alvos_tarefas (tenant_id, alvo_id, tarefa_id) SELECT $1, id, $3 FROM a`, c.tenant, meta, p)
	c.guardar("formularios", c.novo(t, `INSERT INTO formularios (tenant_id, lista_id, nome, descricao, token) VALUES ($1, $2, $3, $3, left($4 || repeat('x', 43), 43)) RETURNING id::text`,
		c.tenant, c.alvo["listas"][0], c.texto("formulario"), c.sufixo))
}

// semearHistoricos grava o que saiu antes das correções: aviso, resumo de painel, memória e ação do Caco com o título.
func (c *cenarioIsolado) semearHistoricos(t *testing.T) {
	t.Helper()
	titulo := func(chave string) string { return c.termo() + " " + c.canarios[chave] }
	for _, status := range []string{"aberto", "resolvido"} {
		c.guardar("avisos", c.novo(t, `INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo, ref_tipo, ref_id, status, resolvido_em)
			VALUES ($1, 'tarefa_fatal', 'critico', 'Tarefa com prazo', $2, 'tarefa', $3, $4, CASE WHEN $4 = 'resolvido' THEN now() END) RETURNING id::text`,
			c.tenant, titulo("fatal")+" Responsável: Pessoa.", c.ids["fatal"][0], status))
		c.guardar("avisos", c.novo(t, `INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo, ref_tipo, ref_id, status, resolvido_em)
			VALUES ($1, 'tarefa_urgente_parada', 'critico', 'Tarefa urgente sem andamento', $2, 'tarefa', $3, $4, CASE WHEN $4 = 'resolvido' THEN now() END) RETURNING id::text`,
			c.tenant, titulo("titulo"), c.ids["principal"][0], status))
	}
	card := fmt.Sprintf(`{"cards":[{"id":"%s","tipo":"lista","titulo":"Tarefas","largura":2,"limite":20}]}`, c.ids["mae"][0])
	painel := c.novo(t, `INSERT INTO visualizacoes (tenant_id, tipo, nome, config, criada_por, ordem) VALUES ($1, 'painel', 'Painel do escritório', $2::jsonb, $3, 'a') RETURNING id::text`,
		c.tenant, card, c.pessoa("admin").id)
	c.ids["visualizacoes"] = append(c.ids["visualizacoes"], painel)
	privado := c.guardar("visualizacoes", c.novo(t, `INSERT INTO visualizacoes (tenant_id, tipo, nome, lista_id, criada_por, ordem) VALUES ($1, 'painel', $2, $3, $4, 'b') RETURNING id::text`,
		c.tenant, c.marca("visualizacao"), c.alvo["listas"][0], c.pessoa("membro").id))
	c.guardar("comentarios-painel", c.novo(t, `INSERT INTO visualizacoes_comentarios (tenant_id, visualizacao_id, autor_id, texto) VALUES ($1, $2, $3, $4) RETURNING id::text`,
		c.tenant, privado, c.pessoa("membro").id, c.texto("discussao")))
	for id, chave := range map[string]string{painel: "atrasada", privado: "titulo"} {
		c.exec(t, `INSERT INTO paineis_resumos (tenant_id, visualizacao_id, texto, gerado_por, gerado_em) VALUES ($1, $2, $3, $4, now() - interval '3 days')`,
			c.tenant, id, "Atenção à tarefa "+titulo(chave), c.pessoa("admin").id)
	}
	c.guardar("memorias", c.novo(t, `INSERT INTO caco_memorias (tenant_id, tipo, texto) VALUES ($1, 'pendencia', $2) RETURNING id::text`, c.tenant, "Falta concluir "+titulo("titulo")))
	c.guardar("acoes", c.novo(t, `INSERT INTO caco_acoes (tenant_id, rodada_id, tipo, alvo, chave, resumo, criado_id) VALUES ($1, uuidv7(), 'criar_tarefa', 'prazo', uuidv7()::text, $2, $3) RETURNING id::text`,
		c.tenant, "Criei a tarefa "+titulo("titulo"), c.ids["principal"][0]))
	c.guardar("acoes", c.novo(t, `INSERT INTO caco_acoes (tenant_id, rodada_id, tipo, alvo, chave, resumo, responsavel_anterior) VALUES ($1, uuidv7(), 'atribuir_responsavel', $3, uuidv7()::text, $2, $4) RETURNING id::text`,
		c.tenant, "Atribuí "+titulo("titulo"), c.ids["principal"][0], c.pessoa("membro").id))
}
