package servidor

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// fabrica cria, num escritório novo (o B), o recurso que a rota pede pelo {id} e devolve o id.
type fabrica func(t *testing.T, pool *pgxpool.Pool) string

// fabricas cobre toda rota com {id} e x-tenant: sessao; rota nova sem fábrica reprova o gate.
var fabricas = map[string]fabrica{
	"/v1/conversas/{id}":           conversaDoB,
	"/v1/conversas/{id}/mensagens": conversaDoB,
	"/v1/conversas/{id}/lida":      conversaDoB,
	"/v1/conversas/{id}/assumir":   conversaDoB,
	"/v1/conversas/{id}/devolver":  conversaDoB,
	"/v1/conversas/{id}/passar":    conversaDoB,
	"/v1/conversas/{id}/resumo":    conversaDoB,
	// Spec 029: soltar o agente da conversa.
	"/v1/conversas/{id}/trocar-agente": conversaDoB,
	// Etiquetas em conversa do B dão 404 sem tocar nela.
	"/v1/conversas/{id}/etiquetas": conversaDoB,
	// Nota em conversa do B dá 404 antes de ler o corpo.
	"/v1/conversas/{id}/notas": conversaDoB,
	// Enviar de conversa do B dá 404 antes de ler o corpo ou chamar a Meta.
	"/v1/conversas/{id}/mensagens/midia": conversaDoB,
	"/v1/mensagens/{id}/midia":           mensagemDoB,
	// Ligar processo do B dá 404 antes de ler o corpo.
	"/v1/processos/{id}/contato": processoDoB,
	"/v1/movimentacoes/{id}":     movimentacaoDoB,
	// Spec 026: ficha, edição, lançamento, leitura e prazo do B dão 404 antes de ler o corpo.
	"/v1/processos/{id}": processoDoB,
	"/v1/clientes/{id}":  clienteDoB,
	// Memória do Caco do B: editar e esquecer dão 404.
	"/v1/caco/memorias/{id}":                 memoriaCacoDoB,
	"/v1/clientes/{id}/contatos/{contatoId}": clienteDoB,
	// Audiência e item do barema do B: 404 igual ao inexistente (spec 033, cenário 13).
	"/v1/audiencias/{id}":             audienciaDoB,
	"/v1/audiencias/{id}/barema":      audienciaDoB,
	"/v1/itens-barema-audiencia/{id}": itemBaremaDoB,
	// Spec 033-B: testemunha e contatos do B dão 404 antes de ler o corpo.
	"/v1/audiencias/{id}/testemunhas": audienciaDoB,
	"/v1/testemunhas/{id}":            testemunhaDoB,
	"/v1/testemunhas/{id}/contatos":   testemunhaDoB,
	// Spec 033-C: acordo e pós da audiência do B dão 404.
	"/v1/audiencias/{id}/acordo":        audienciaDoB,
	"/v1/audiencias/{id}/pos-audiencia": audienciaDoB,
	// Spec 055: a IA do processo e da audiência do B dá 404 antes de chamar a IA.
	"/v1/processos/{id}/insights-ia": processoDoB,
	"/v1/audiencias/{id}/preparo-ia": audienciaDoB,
	// Spec 045-A: tarefa do B dá 404 igual à inexistente, antes de ler o corpo.
	"/v1/tarefas/{id}":             tarefaDoB,
	"/v1/tarefas/{id}/status":      tarefaDoB,
	"/v1/tarefas/{id}/observacoes": tarefaDoB,
	// Spec 036-A: mover contato do B dá 404 antes de ler o corpo.
	"/v1/contatos/{id}/etapa-funil": contatoDoB,
	"/v1/contatos/{id}/perda":       contatoDoB,
	// Spec 036-B: classificar e palpitar contato do B dão 404 antes de ler o corpo.
	"/v1/contatos/{id}/triagem":         contatoDoB,
	"/v1/contatos/{id}/triagem/palpite": contatoDoB,
	// Spec 047-A: link de agendamento para contato do B dá 404 antes do endereço.
	"/v1/contatos/{id}/link-agendamento": contatoDoB,
	// Spec 036-C: o parecer do contato do B dá 404 sem chamar o modelo.
	"/v1/contatos/{id}/parecer": contatoDoB,
	// Spec 037-B: editar e conferir conteúdo do B dão 404 antes de ler o corpo.
	"/v1/conteudos-marketing/{id}":          conteudoDoB,
	"/v1/conteudos-marketing/{id}/conferir": conteudoDoB,
	// Spec 044: aprovar e recusar proposta do B dão 404 sem executar nada.
	"/v1/propostas/{id}/aprovar":       propostaDoB,
	"/v1/propostas/{id}/recusar":       propostaDoB,
	"/v1/processos/{id}/movimentacoes": processoDoB,
	"/v1/movimentacoes/{id}/leitura":   movimentacaoDoB,
	"/v1/movimentacoes/{id}/prazo":     movimentacaoDoB,
	"/v1/prazos/{id}/cumprir":          prazoDoB,
	// Ler, marcar e desmarcar reunião do B dá 404 antes de ler o corpo ou chamar o Google.
	"/v1/conversas/{id}/reunioes": conversaDoB,
	"/v1/reunioes/{id}":           reuniaoDoB,
	// Desbloquear contato do B dá 404 sem tocar no contato.
	"/v1/contatos/{id}/desbloquear": contatoDoB,
	// CPF do contato ou da conversa do B e a consulta dos processos do B: 404 antes de ler o corpo (spec 026).
	"/v1/contatos/{id}/cpf":        contatoDoB,
	"/v1/conversas/{id}/cpf":       conversaDoB,
	"/v1/conversas/{id}/processos": conversaDoB,
	// Retorno da conversa do B: ver, agendar, remarcar e cancelar dão 404 antes de olhar o corpo (spec 028).
	"/v1/conversas/{id}/retorno":          conversaDoB,
	"/v1/conversas/{id}/retorno/cancelar": conversaDoB,
	// Consulta à equipe do B: listar, abrir, responder, atualizar e fechar dão 404 antes de olhar o corpo (spec 021).
	// Spec 053: o rascunho do agente na conversa do B dá 404 antes de ler o corpo ou enviar.
	"/v1/conversas/{id}/rascunho-do-agente":        conversaDoB,
	"/v1/conversas/{id}/rascunho-do-agente/enviar": conversaDoB,
	"/v1/conversas/{id}/consultas":                 conversaDoB,
	"/v1/consultas/{id}/responder":                 consultaDoB,
	"/v1/consultas/{id}/atualizar":                 consultaDoB,
	"/v1/consultas/{id}/fechar":                    consultaDoB,
	// Template do B: apagar dá 404 antes de chamar a Meta; enviar template em conversa do B dá 404 antes do corpo.
	"/v1/templates/{id}":                    templateDoB,
	"/v1/conversas/{id}/mensagens/template": conversaDoB,
	// Fonte de lead do B: todas as rotas de admin dão 404 sem tocar nela.
	"/v1/fontes-de-lead/{id}":          fonteDoB,
	"/v1/fontes-de-lead/{id}/segredo":  fonteDoB,
	"/v1/fontes-de-lead/{id}/chegadas": fonteDoB,
	// Resolver ou reabrir aviso do B dá 404 sem tocar nele.
	"/v1/avisos/{id}": avisoDoB,
	// Destino e entrega de webhook do B: 404 antes de chamar a URL do cliente.
	"/v1/destinos-webhook/{id}":          destinoWebhookDoB,
	"/v1/destinos-webhook/{id}/testar":   destinoWebhookDoB,
	"/v1/destinos-webhook/{id}/segredo":  destinoWebhookDoB,
	"/v1/destinos-webhook/{id}/entregas": destinoWebhookDoB,
	"/v1/entregas-webhook/{id}/reenviar": entregaWebhookDoB,
	// Minuta, modelo e documentos do B: 404 antes de ler o corpo ou chamar a IA (spec 019).
	"/v1/minutas/{id}":                    minutaDoB,
	"/v1/minutas/{id}/conteudo":           minutaDoB,
	"/v1/minutas/{id}/versoes":            minutaDoB,
	"/v1/minutas/{id}/versoes/{numero}":   minutaDoB,
	"/v1/minutas/{id}/tentar-de-novo":     minutaDoB,
	"/v1/minutas/{id}/descartar":          minutaDoB,
	"/v1/minutas/{id}/docx":               minutaDoB,
	"/v1/minutas/{id}/sugestao":           minutaDoB,
	"/v1/minutas/{id}/drive":              minutaDoB,
	"/v1/estilo/{id}":                     estiloDoB,
	"/v1/habilidades/{id}":                habilidadeDoB,
	"/v1/lotes/{id}":                      loteDoB,
	"/v1/lotes/{id}/aprovar-molde":        loteDoB,
	"/v1/modelos-peca/{id}":               modeloPecaDoB,
	"/v1/candidatos/{id}":                 candidatoDoB,
	"/v1/candidatos/{id}/foto":            candidatoDoB,
	"/v1/candidatos/{id}/assinatura":      candidatoDoB,
	"/v1/candidatos/{id}/decisao":         candidatoDoB,
	"/v1/candidatos/{id}/entrevistas":     candidatoDoB,
	"/v1/entrevistas/{id}/transcricao":    entrevistaDoB,
	"/v1/entrevistas/{id}/avaliacao":      entrevistaDoB,
	"/v1/entrevistas/{id}/convite":        entrevistaDoB,
	"/v1/contatos/{id}/documentos-minuta": contatoDoB,
	"/v1/contatos/{id}/ligacoes":          contatoDoB,
	"/v1/ligacoes/{id}":                   ligacaoDoB,
	"/v1/ligacoes/{id}/audio":             ligacaoDoB,
	"/v1/ligacoes/{id}/reprocessar":       ligacaoDoB,
	"/v1/documentos-minuta/{id}":          documentoMinutaDoB,
	"/v1/revisoes/{id}":                   revisaoDoB,
	"/v1/revisoes/{id}/tentar-de-novo":    revisaoDoB,
	// Regra de automação do B: alterar, apagar, ligar, pausar e duplicar dão 404 sem tocar nela.
	"/v1/automacoes/{id}":          automacaoDoB,
	"/v1/automacoes/{id}/ligar":    automacaoDoB,
	"/v1/automacoes/{id}/pausar":   automacaoDoB,
	"/v1/automacoes/{id}/duplicar": automacaoDoB,
	// Atendimento do agente do B: 404 sem ler as mensagens (spec 024, cenário 11).
	"/v1/atendimentos/{id}": atendimentoDoB,
	// Fonte de conhecimento do B: editar, arquivar e reindexar dão 404 sem tocar nela nem chamar a OpenAI (spec 022).
	"/v1/conhecimento/fontes/{id}":           fonteConhecimentoDoB,
	"/v1/conhecimento/fontes/{id}/reindexar": fonteConhecimentoDoB,
	// Agente criado do B (spec 029): toda rota por {papel} dá 404 antes de ler o corpo ou chamar a IA; reverter dá 404
	// antes de olhar o {numero}.
	"/v1/agentes/{papel}/cadastro":                  agenteCriadoDoB,
	"/v1/agentes/{papel}/duplicar":                  agenteCriadoDoB,
	"/v1/agentes/{papel}/arquivar":                  agenteCriadoDoB,
	"/v1/agentes/{papel}/numeros":                   agenteCriadoDoB,
	"/v1/agentes/{papel}/ligado":                    agenteCriadoDoB,
	"/v1/agentes/{papel}/modo-assistido":            agenteCriadoDoB,
	"/v1/agentes/{papel}/testar":                    agenteCriadoDoB,
	"/v1/agentes/{papel}/rascunho":                  agenteCriadoDoB,
	"/v1/agentes/{papel}/publicar":                  agenteCriadoDoB,
	"/v1/agentes/{papel}/versoes":                   agenteCriadoDoB,
	"/v1/agentes/{papel}/versoes/{numero}/reverter": agenteCriadoDoB,
	"/v1/agentes/{papel}/fontes-conhecimento":       agenteCriadoDoB,
	// Spec 062: a versão da identidade do B não existe para o A; restaurar dá 404.
	"/v1/identidade-escritorio/versoes/{versao}/restaurar": versaoIdentidadeDoB,
	// Spec 034-A: modelo e documento da Produção Jurídica do B dão 404 sem tocar neles.
	"/v1/modelos-producao/{id}":          modeloProducaoDoB,
	"/v1/modelos-producao/{id}/favorito": modeloProducaoDoB,
	"/v1/documentos-producao/{id}":       documentoProducaoDoB,
	// Spec 038-A: baixar, desfazer e cancelar do B dão 404 sem mexer no dinheiro.
	"/v1/honorarios/{id}/cancelar": honorarioDoB,
	"/v1/parcelas/{id}/baixar":     parcelaDoB,
	"/v1/parcelas/{id}/reabrir":    parcelaDoB,
	"/v1/parcelas/{id}/cancelar":   parcelaDoB,
	// Spec 031-C: editar ou apagar o modelo de barema do B dá 404 sem tocar nele.
	"/v1/modelos-barema/{id}": modeloBaremaDoB,
	// Spec 049-C: mudar o status de lembrete do B dá 404 sem tocar nele.
	"/v1/lembretes/{id}/status": lembreteDoB,
}

func TestSecurityGateEntreTenants(t *testing.T) {
	pool := testebanco.Pool(t)
	for _, op := range lerContrato(t) {
		criar, ok := fabricas[op.Caminho]
		if op.Tenant != "sessao" || !ok {
			continue
		}
		t.Run(op.Metodo+" "+op.Caminho, func(t *testing.T) {
			t.Parallel()
			h := New(pool, "dev", rotasDosModulos(t, pool)...)
			doA := criarLogado(t, pool, h, sessao.Admin)
			// o {donoTipo} do ClickNM é um tipo, não um id: a fábrica dele cria uma lista
			caminho := strings.Replace(op.Caminho, "{donoTipo}", "listas", 1)
			caminho = parametroDeCaminho.ReplaceAllString(caminho, criar(t, pool))
			req := httptest.NewRequestWithContext(t.Context(), op.Metodo, caminho, bytes.NewReader(op.exemplo(t)))
			req.AddCookie(doA.cookie)
			resp := httptest.NewRecorder()
			h.ServeHTTP(resp, req)
			if resp.Code != http.StatusNotFound {
				t.Errorf("tenant A pedindo recurso do B = %d, quero 404 (nunca 403)", resp.Code)
			}
		})
	}
}

func conversaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	conversa, _ := recebidaDoB(t, pool)
	return conversa
}

func mensagemDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	_, mensagem := recebidaDoB(t, pool)
	return mensagem
}

// recebidaDoB grava num escritório novo uma mensagem recebida e devolve a conversa e a mensagem.
func recebidaDoB(t *testing.T, pool *pgxpool.Pool) (string, string) {
	t.Helper()
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(t.Context()) //nolint:errcheck // depois do commit não faz nada
	var tenantID, contatoID pgtype.UUID
	if err := tx.QueryRow(t.Context(), "INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id").Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	err = tx.QueryRow(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		VALUES ($1, 'whatsapp', '5500000000000', 'B') RETURNING id`, tenantID).Scan(&contatoID)
	if err != nil {
		t.Fatal(err)
	}
	m := conversa.Mensagem{TenantID: tenantID, ContatoID: contatoID, Canal: "whatsapp", IDExterno: "gate-b",
		Tipo: "text", Previa: "oi", Conteudo: []byte(`{}`), EnviadaEm: time.Now()}
	r, err := conversa.RegistrarRecebida(t.Context(), tx, m)
	if err != nil {
		t.Fatal(err)
	}
	var id pgtype.UUID
	if err := tx.QueryRow(t.Context(), "SELECT id FROM conversas WHERE tenant_id = $1", tenantID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(id.String()), r.MensagemID.String()
}

// processoDoB grava num escritório novo um processo com uma movimentação e devolve os ids deles.
func processoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	processo, _ := movimentacaoDoBCom(t, pool)
	return processo
}

func movimentacaoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	_, movimentacao := movimentacaoDoBCom(t, pool)
	return movimentacao
}

func movimentacaoDoBCom(t *testing.T, pool *pgxpool.Pool) (string, string) {
	t.Helper()
	var tenantID, processoID, movimentacaoID pgtype.UUID
	if err := pool.QueryRow(t.Context(), "INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id").Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	err := pool.QueryRow(t.Context(), "INSERT INTO processos (tenant_id, numero_cnj) VALUES ($1, '00000000000000000001') RETURNING id", tenantID).Scan(&processoID)
	if err != nil {
		t.Fatal(err)
	}
	err = pool.QueryRow(t.Context(), `INSERT INTO movimentacoes (tenant_id, processo_id, origem, email_id_externo, remetente, assunto,
		recebido_em, data_movimento, texto) VALUES ($1, $2, 'email', 'gate-b', 'x@y', 'a', now(), current_date, 't') RETURNING id`,
		tenantID, processoID).Scan(&movimentacaoID)
	if err != nil {
		t.Fatal(err)
	}
	return processoID.String(), movimentacaoID.String()
}

// prazoDoB grava um prazo na movimentação de um escritório novo (spec 026).
func prazoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	_, movimentacao := movimentacaoDoBCom(t, pool)
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite)
		SELECT tenant_id, id, 5, false, current_date + 7 FROM movimentacoes WHERE id = $1 RETURNING id`, movimentacao).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id.String()
}

// reuniaoDoB grava, no escritório do B, uma reunião marcada numa conversa dele.
func reuniaoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `INSERT INTO reunioes (tenant_id, conversa_id, evento_google_id, inicio, fim, marcada_por, chave_idempotencia)
		SELECT tenant_id, id, 'gate-b', now() + interval '2 days', now() + interval '2 days 1 hour', 'ia', uuidv7()
		FROM conversas WHERE id = $1::uuid RETURNING id`, conversaDoB(t, pool)).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id.String()
}

// contatoDoB grava num escritório novo um contato bloqueado e devolve o id.
func contatoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO contatos (tenant_id, canal, id_externo, bloqueado_em, bloqueio_motivo)
		SELECT id, 'whatsapp', '5500000000001', now(), 'pediu_para_parar' FROM t RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id.String()
}

// templateDoB grava num escritório novo um template espelhado e devolve o id.
func templateDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO templates_whatsapp (tenant_id, waba_id, meta_id, nome, idioma, categoria, situacao, componentes, contrato_hash)
		SELECT id, 'waba-b', '1', 'aviso', 'pt_BR', 'utilidade', 'aprovado', '{"components":[]}', 'h' FROM t RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id.String()
}

// fonteDoB grava, num escritório novo, uma fonte de lead.
func fonteDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO fontes_de_lead (tenant_id, nome, token) SELECT id, 'fonte B', 'gate-b-' || id FROM t RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id.String()
}

// avisoDoB abre num escritório novo um aviso e devolve o id.
func avisoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo)
		SELECT id, 'conexao_caiu', 'critico', 'Conexão caiu', '' FROM t RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id.String()
}

// destinoWebhookDoB cria num escritório novo um destino de webhook e devolve o id.
func destinoWebhookDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO destinos_webhook (tenant_id, nome, url, eventos, segredo_cifrado)
		SELECT id, 'destino B', 'https://b.example.com', '{lead.recebido}', '\x00' FROM t RETURNING id`)
}

// entregaWebhookDoB cria num escritório novo um destino com uma entrega e devolve o id da entrega.
func entregaWebhookDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		d AS (INSERT INTO destinos_webhook (tenant_id, nome, url, eventos, segredo_cifrado)
			SELECT id, 'destino B', 'https://b.example.com', '{lead.recebido}', '\x00' FROM t RETURNING tenant_id, id)
		INSERT INTO entregas_webhook (tenant_id, destino_id, id_entrega, evento, corpo)
		SELECT tenant_id, id, gen_random_uuid(), 'lead.recebido', '{}' FROM d RETURNING id`)
}

// automacaoDoB cria num escritório novo uma regra de automação e devolve o id.
func automacaoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO regras_automacao (tenant_id, nome, gatilho, acoes)
		SELECT id, 'regra B', 'mensagem.recebida', '[{"tipo":"deixar_nota","nota":"x"}]' FROM t RETURNING id`)
}

func modeloBaremaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO modelos_barema (tenant_id, nome) SELECT id, 'modelo B' FROM t RETURNING id`)
}

func clienteDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id)
		INSERT INTO clientes (tenant_id, nome, area) SELECT id, 'pasta B', 'civel' FROM t RETURNING id`)
}

func idDoB(t *testing.T, pool *pgxpool.Pool, sql string) string {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), sql).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id.String()
}
