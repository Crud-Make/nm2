package minutas

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Itens 3, 4, 5 e 9 da spec 019: modelo, estilo do advogado, habilidades e molde do lote entram no prompt.

func (e ambiente) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func (e ambiente) uuid(t *testing.T, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := e.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// modelo cria um modelo de peça pronto, com texto e orientação.
func (e ambiente) modelo(t *testing.T, texto, orientacao string) pgtype.UUID {
	t.Helper()
	arq := e.uuid(t, `INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256, estado, texto, criado_por)
		VALUES ($1, 'modelo', 'modelo.docx', 'application/pdf', 1, uuidv7()::text, 'pronto', $2, $3) RETURNING id`, e.a.tenant, texto, e.a.usuario)
	return e.uuid(t, `INSERT INTO modelos_peca (tenant_id, nome, arquivo_id, orientacao) VALUES ($1, 'Inicial', $2, $3) RETURNING id`,
		e.a.tenant, arq, orientacao)
}

func (e ambiente) pecaEstilo(t *testing.T, texto string) {
	t.Helper()
	e.exec(t, `INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256, estado, texto, criado_por)
		VALUES ($1, 'estilo', 'peca.pdf', 'application/pdf', 1, uuidv7()::text, 'pronto', $2, $3)`, e.a.tenant, texto, e.a.usuario)
}

func TestModeloEntraNaEstruturaENaRedacao(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	mod := e.modelo(t, "EXCELENTISSIMO SENHOR JUIZ\nDOS FATOS\nDOS PEDIDOS", "Peça curta, sem latim.")
	corpo, _ := json.Marshal(map[string]any{"contatoId": e.a.contato.String(), "modeloId": mod.String(), "titulo": "Inicial",
		"instrucao": "Cobrança", "documentoIds": []string{}, "chaveIdempotencia": "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c30"})
	resp := e.chamar(t, http.MethodPost, "/v1/minutas", "sessao-a", string(corpo))
	if resp.Code != http.StatusAccepted {
		t.Fatalf("pedir = %d %s", resp.Code, resp.Body)
	}
	var m Minuta
	if err := json.Unmarshal(resp.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	e.gerar(t, m.ID)
	p := e.falso.Pedidos()
	if len(p) != 3 || !strings.Contains(p[1].Mensagens[0].Texto, "EXCELENTISSIMO SENHOR JUIZ") {
		t.Fatalf("estrutura sem o modelo: %+v", p)
	}
	if !strings.Contains(p[2].Volatil, "Peça curta, sem latim.") {
		t.Errorf("redação sem a orientação do modelo: %q", p[2].Volatil)
	}
	if n := e.contar(t, "SELECT count(*) FROM minutas WHERE id = $1 AND usou_orientacao_modelo", m.ID); n != 1 {
		t.Error("usou_orientacao_modelo não gravou true")
	}
}

func TestEstiloProprioComTresPecas(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	for _, p := range []string{"Data venia, requer", "Termos em que pede deferimento", "Nestes termos"} {
		e.pecaEstilo(t, p+" — peça de "+nomeCliente)
	}
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c31")
	e.gerar(t, m.ID)
	v := e.falso.Pedidos()[2].Volatil
	if !strings.Contains(v, "Data venia") || !strings.Contains(v, "Nestes termos") || strings.Contains(v, nomeCliente) {
		t.Errorf("redação sem os trechos do estilo, ou com nome real: %q", v)
	}
	if n := e.contar(t, "SELECT count(*) FROM minutas WHERE id = $1 AND estilo = 'proprio'", m.ID); n != 1 {
		t.Error("estilo não gravado como proprio")
	}
}

func TestEstiloNeutroComDuasPecasOuPeloAgente(t *testing.T) {
	e := novoAmbiente(t, append(redacao("Minuta"), redacao("Minuta")...)...)
	e.pecaEstilo(t, "Data venia")
	e.pecaEstilo(t, "Nestes termos")
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c32")
	e.gerar(t, m.ID)
	e.pecaEstilo(t, "Termos em que pede deferimento")
	agente := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c33")
	e.exec(t, "UPDATE minutas SET criada_por = NULL WHERE id = $1", agente.ID)
	e.gerar(t, agente.ID)
	for _, p := range e.falso.Pedidos() {
		if strings.Contains(p.Volatil, "Data venia") {
			t.Errorf("estilo entrou sem valer: %q", p.Volatil)
		}
	}
	if n := e.contar(t, "SELECT count(*) FROM minutas WHERE id = ANY($1::uuid[]) AND estilo = 'neutro'", []string{m.ID, agente.ID}); n != 2 {
		t.Errorf("neutras = %d, quero 2", n)
	}
}

func TestHabilidadesAtivasEntramEGravam(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	ativa := e.uuid(t, `INSERT INTO habilidades_minuta (tenant_id, nome, texto) VALUES ($1, 'Tom', 'Sempre pedir justiça gratuita') RETURNING id`, e.a.tenant)
	e.exec(t, `INSERT INTO habilidades_minuta (tenant_id, nome, texto, ativa) VALUES ($1, 'Velha', 'Citar Pontes de Miranda', false)`, e.a.tenant)
	e.exec(t, `INSERT INTO habilidades_minuta (tenant_id, nome, texto) VALUES ($1, 'Outro escritório', 'Pedir tutela')`, e.b.tenant)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c34")
	e.gerar(t, m.ID)
	v := e.falso.Pedidos()[2].Volatil
	if !strings.Contains(v, "justiça gratuita") || strings.Contains(v, "Pontes de Miranda") || strings.Contains(v, "Pedir tutela") {
		t.Errorf("habilidades erradas no prompt: %q", v)
	}
	if n := e.contar(t, "SELECT count(*) FROM minutas WHERE id = $1 AND habilidade_ids = ARRAY[$2::uuid]", m.ID, ativa); n != 1 {
		t.Error("habilidade_ids não gravou só a ativa")
	}
	if n := e.contar(t, "SELECT count(*) FROM minutas WHERE id = $1 AND NOT usou_orientacao_modelo", m.ID); n != 1 {
		t.Error("sem modelo, usou_orientacao_modelo devia ser false")
	}
}

// Lote com molde aprovado: a estrutura vem da versão atual do molde, e os dados do cliente do molde viram um marcador
// fixo que nunca volta ao texto, mesmo que a IA copie marcadores para a minuta do 2º cliente.
func TestLoteUsaMoldeComoEstrutura(t *testing.T) {
	e := novoAmbiente(t, redacao("# Inicial\n\n[PARTE DO MOLDE], [NOME_0001], [NOME_0002] e [CPF_0002] contra o réu.")...)
	const outro, cpfOutro = "José Pereira Lima", "111.444.777-35"
	c2 := e.uuid(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5511900000000', $2) RETURNING id`, e.a.tenant, outro)
	lote := e.uuid(t, `INSERT INTO lotes_minuta (tenant_id, titulo, contato_ids, estado, chave_idempotencia, criado_por)
		VALUES ($1, 'Lote', ARRAY[$2::uuid, $3::uuid], 'gerando', uuidv7(), $4) RETURNING id`, e.a.tenant, c2, e.a.contato, e.a.usuario)
	molde := e.uuid(t, `INSERT INTO minutas (tenant_id, contato_id, titulo, estado, chave_idempotencia, versao_atual, lote_id)
		VALUES ($1, $2, 'Lote', 'pronta', uuidv7(), 2, $3) RETURNING id`, e.a.tenant, c2, lote)
	e.exec(t, `INSERT INTO versoes_minuta (tenant_id, minuta_id, numero, conteudo) VALUES ($1, $2, 1, $3), ($1, $2, 2, $4)`, e.a.tenant, molde,
		`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"VERSAO VELHA"}]}]}`,
		`{"type":"doc","content":[{"type":"heading","content":[{"type":"text","text":"DOS PEDIDOS DO MOLDE de `+outro+`, CPF `+cpfOutro+`"}]}]}`)
	e.exec(t, "UPDATE lotes_minuta SET molde_minuta_id = $1 WHERE id = $2", molde, lote)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c35")
	e.exec(t, "UPDATE minutas SET lote_id = $1 WHERE id = $2", lote, m.ID)
	e.gerar(t, m.ID)
	estrutura := e.falso.Pedidos()[1].Mensagens[0].Texto
	if !strings.Contains(estrutura, "DOS PEDIDOS DO MOLDE de [PARTE DO MOLDE], CPF [PARTE DO MOLDE]") || strings.Contains(estrutura, "VERSAO VELHA") {
		t.Errorf("estrutura não veio da versão atual do molde tarjada: %s", estrutura)
	}
	conteudo := string(e.ver(t, m.ID).Conteudo)
	if strings.Contains(conteudo, outro) || strings.Contains(conteudo, cpfOutro) || !strings.Contains(conteudo, nomeCliente) {
		t.Errorf("minuta do 2º cliente com dado do cliente do molde: %s", conteudo)
	}
}

// O lote vira concluido quando a última minuta dele sai de gerando, pronta ou falhou.
func TestLoteConcluiQuandoAUltimaTermina(t *testing.T) {
	e := novoAmbiente(t, append(redacao("Minuta"), iateste.Falha(ia.ErrIndisponivel))...)
	c2 := e.uuid(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5511900000001', 'Ana Lima') RETURNING id`, e.a.tenant)
	lote := e.uuid(t, `INSERT INTO lotes_minuta (tenant_id, titulo, contato_ids, estado, chave_idempotencia, criado_por)
		VALUES ($1, 'Lote', ARRAY[$2::uuid, $3::uuid], 'gerando', uuidv7(), $4) RETURNING id`, e.a.tenant, e.a.contato, c2, e.a.usuario)
	primeira := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c36")
	segunda := e.uuid(t, `INSERT INTO minutas (tenant_id, contato_id, titulo, chave_idempotencia, lote_id)
		VALUES ($1, $2, 'Lote', uuidv7(), $3) RETURNING id`, e.a.tenant, c2, lote)
	e.exec(t, "UPDATE minutas SET lote_id = $1 WHERE id = $2", lote, primeira.ID)
	estadoLote := func() (s string) {
		if err := e.pool.QueryRow(t.Context(), "SELECT estado FROM lotes_minuta WHERE id = $1", lote).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	e.gerar(t, primeira.ID)
	if s := estadoLote(); s != "gerando" {
		t.Fatalf("lote = %s com uma minuta ainda gerando", s)
	}
	e.gerar(t, segunda.String())
	if s := estadoLote(); s != "concluido" {
		t.Errorf("lote = %s depois da última (falhou), quero concluido", s)
	}
}
