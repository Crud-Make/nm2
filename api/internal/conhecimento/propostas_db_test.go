package conhecimento

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const perguntaAdmissao = "Quais documentos pedir na admissão?"

func novaBasePropostas(t *testing.T) base {
	t.Helper()
	b := novaBase(t)
	b.s.LigarNomes(func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		m := map[pgtype.UUID]string{}
		for _, id := range ids {
			var nome string
			if err := b.pool.QueryRow(ctx, "SELECT nome FROM usuarios WHERE tenant_id = $1 AND id = $2", tenant, id).Scan(&nome); err != nil {
				return nil, err
			}
			m[id] = nome
		}
		return m, nil
	})
	return b
}

func (b base) membro(t *testing.T, nome string) sessao.Identidade {
	t.Helper()
	q := sessao.Identidade{TenantID: b.a.TenantID, Papel: sessao.Atendente}
	if err := b.pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@c.com', $2, 'atendente', 'h') RETURNING id`, q.TenantID, nome).Scan(&q.UsuarioID); err != nil {
		t.Fatal(err)
	}
	return q
}

func (b base) sugerir(t *testing.T, quem sessao.Identidade, pergunta, resposta string) {
	t.Helper()
	foi, err := b.s.Sugerir(t.Context(), quem, Sugestao{Pergunta: pergunta, RespostaDada: "Não sei.", Resposta: resposta})
	if err != nil || !foi {
		t.Fatalf("sugerir %q = %v, %v", pergunta, foi, err)
	}
}

func (b base) fila(t *testing.T, historico bool) []Proposta {
	t.Helper()
	ps, err := b.s.ListarPropostas(t.Context(), b.a.TenantID, historico)
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

// unica devolve o id da única proposta que espera decisão.
func (b base) unica(t *testing.T) (id pgtype.UUID) {
	t.Helper()
	ps := b.fila(t, false)
	if len(ps) != 1 {
		t.Fatalf("fila = %+v, quero uma", ps)
	}
	if err := id.Scan(ps[0].ID); err != nil {
		t.Fatal(err)
	}
	return id
}

func (b base) aprovar(t *testing.T, d Decisao) pgtype.UUID {
	t.Helper()
	id := b.unica(t)
	if err := b.s.AprovarProposta(t.Context(), b.a, id, d); err != nil {
		t.Fatal(err)
	}
	return id
}

// indexarFAQ roda o job de indexar das correções e devolve o texto da FAQ.
func (b base) indexarFAQ(t *testing.T) string {
	t.Helper()
	var id pgtype.UUID
	var texto string
	if err := b.pool.QueryRow(t.Context(), "SELECT id, texto FROM fontes_conhecimento WHERE tenant_id = $1 AND nome = $2 AND estado <> 'arquivada'",
		b.a.TenantID, FonteCorrecoes).Scan(&id, &texto); err != nil {
		t.Fatal(err)
	}
	if err := b.s.Indexar(t.Context(), b.a.TenantID, id); err != nil {
		t.Fatal(err)
	}
	return texto
}

func (b base) responde(t *testing.T, quem sessao.Identidade, pergunta, resposta string) bool {
	t.Helper()
	r, err := b.s.Buscar(t.Context(), quem.TenantID, "", pergunta, 5, true)
	if err != nil {
		t.Fatal(err)
	}
	return slices.ContainsFunc(r.Itens, func(i Trecho) bool { return strings.Contains(i.Conteudo, resposta) })
}

func (b base) contar(t *testing.T, sql string, args ...any) (n int) {
	t.Helper()
	if err := b.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Itens 1, 3, 4 e 10: espera a direção, responde a todos com outras palavras depois de aprovada e quem sugeriu fica sabendo.
func TestProposta_SoRespondeDepoisDeAprovada(t *testing.T) {
	b := novaBasePropostas(t)
	membro := b.membro(t, "Bia Teste")
	b.sugerir(t, membro, perguntaAdmissao, "RG e comprovante de residência.")
	if n := b.contar(t, "SELECT count(*) FROM fontes_conhecimento WHERE tenant_id = $1", b.a.TenantID); n != 0 {
		t.Fatalf("a sugestão entrou na base sem a direção: %d fontes", n)
	}
	p := b.fila(t, false)[0]
	if p.Estado != propostaAberta || p.RespostaDada != "Não sei." || !slices.Equal(p.Autores, []string{"Bia Teste"}) {
		t.Fatalf("proposta = %+v", p)
	}
	b.aprovar(t, Decisao{Resposta: "RG, CPF e comprovante de residência."})
	b.indexarFAQ(t)
	if !b.responde(t, membro, "que documentação levar no primeiro dia", "RG, CPF e") {
		t.Fatal("aprovada não respondeu a pergunta com outras palavras")
	}
	if b.responde(t, b.b, perguntaAdmissao, "RG") {
		t.Fatal("respondeu a outro escritório")
	}
	if s := b.situacoes(t)[FonteCorrecoes]; s != situacaoOficial {
		t.Fatalf("situação = %q, quero oficial", s)
	}
	h := b.fila(t, true)
	if len(h) != 1 || h[0].DecididaPor != "Admin" || h[0].DecididaEm == nil || h[0].Autores[0] != "Bia Teste" {
		t.Fatalf("histórico = %+v", h)
	}
	if n := b.recados(t, membro, "%aprovou%RG, CPF e%"); n != 1 {
		t.Fatalf("recados a quem sugeriu = %d, quero 1", n)
	}
}

func (b base) recados(t *testing.T, quem sessao.Identidade, texto string) int {
	t.Helper()
	return b.contar(t, `SELECT count(*) FROM chat_mensagens m JOIN chat_participantes p ON p.tenant_id = m.tenant_id AND p.conversa_id = m.conversa_id
		WHERE m.tenant_id = $1 AND p.usuario_id = $2 AND m.do_agente AND m.texto LIKE $3`, quem.TenantID, quem.UsuarioID, texto)
}

func TestProposta_RecusadaContaOMotivoENaoEntra(t *testing.T) {
	b := novaBasePropostas(t)
	membro := b.membro(t, "Bia Teste")
	b.sugerir(t, membro, perguntaAdmissao, "Só o RG.")
	id := b.unica(t)
	if err := b.s.RecusarProposta(t.Context(), b.a, id, "Falta o CPF."); err != nil {
		t.Fatal(err)
	}
	if n := b.recados(t, membro, "%não aprovou%Falta o CPF.%"); n != 1 {
		t.Fatalf("recados = %d, quero 1", n)
	}
	if h := b.fila(t, true); len(h) != 1 || h[0].Motivo != "Falta o CPF." || len(b.fila(t, false)) != 0 {
		t.Fatalf("histórico = %+v", h)
	}
	if err := b.s.AprovarProposta(t.Context(), b.a, id, Decisao{}); !errors.Is(err, errJaDecidida) {
		t.Fatalf("aprovar a recusada = %v, quero já decidida", err)
	}
}

// Item 9: a mesma correção de duas pessoas, com outra caixa e pontuação, é uma proposta; reavaliar troca a da pessoa.
func TestProposta_RepetidaEReavaliada(t *testing.T) {
	b := novaBasePropostas(t)
	bia, caio := b.membro(t, "Bia Teste"), b.membro(t, "Caio Teste")
	b.sugerir(t, bia, perguntaAdmissao, "RG e CPF.")
	b.sugerir(t, caio, "quais documentos pedir na admissao", "rg e cpf")
	b.sugerir(t, caio, "quais documentos pedir na admissao", "rg e cpf")
	if p := b.fila(t, false); len(p) != 1 || !slices.Equal(p[0].Autores, []string{"Bia Teste", "Caio Teste"}) {
		t.Fatalf("fila = %+v", p)
	}
	var msg pgtype.UUID
	_ = msg.Scan("0190a000-0000-7000-8000-000000000001")
	for _, resposta := range []string{"Pagar no dia 5.", "Pagar no dia 6.", ""} {
		if _, err := b.s.Sugerir(t.Context(), bia, Sugestao{Pergunta: "Quando pagar o aluguel?", Resposta: resposta, Mensagem: msg}); err != nil {
			t.Fatal(err)
		}
		n := b.contar(t, "SELECT count(*) FROM conhecimentos_propostos WHERE mensagem_id = $1 AND resposta_sugerida = $2", msg, resposta)
		if total := b.contar(t, "SELECT count(*) FROM conhecimentos_propostos WHERE mensagem_id = $1", msg); total != n || (n == 1) != (resposta != "") {
			t.Fatalf("depois de %q: %d da resposta, %d da mensagem", resposta, n, total)
		}
	}
}

// Item 7: cliente, processo e tarefa de espaço privado não viram proposta, nem pelo ajuste da direção.
func TestProposta_NaoCitaCaso(t *testing.T) {
	b := novaBasePropostas(t)
	b.gravar(t, "INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Fulana de Tal Fictícia'), ($2, 'Beltrana Alheia Fictícia')", b.a.TenantID, b.b.TenantID)
	membro := b.membro(t, "Bia Teste")
	for texto, vale := range map[string]bool{
		"A FULANA DE TAL paga dia 5.":                     false,
		"O CPF dela é 529.982.247-25.":                    false,
		"Veja o processo 0001234-55.2026.8.05.0001.":      false,
		"Veja o processo 00012345520268050001.":           false,
		"Beltrana Alheia não é cliente deste escritório.": true,
		"Pagar no dia 5.":                                 true,
	} {
		foi, err := b.s.Sugerir(t.Context(), membro, Sugestao{Pergunta: "Quando pagar?", Resposta: texto})
		if err != nil || foi != vale {
			t.Errorf("sugerir %q = %v (%v), quero %v", texto, foi, err, vale)
		}
	}
	b.gravar(t, "DELETE FROM conhecimentos_propostos WHERE tenant_id = $1", b.a.TenantID)
	b.sugerir(t, membro, "Quando pagar?", "Dia 5.")
	if err := b.s.AprovarProposta(t.Context(), b.a, b.unica(t), Decisao{Resposta: "Fulana Fictícia paga dia 5."}); !errors.Is(err, errCitaCaso) {
		t.Fatalf("ajuste com cliente = %v, quero recusa", err)
	}
}

// Item 5: a mesma pergunta troca direto, o mesmo assunto só quando a direção diz, e o antigo para na hora de responder.
func TestProposta_SubstituiEOAntigoParaDeResponder(t *testing.T) {
	b := novaBasePropostas(t)
	membro := b.membro(t, "Bia Teste")
	if err := b.s.AnotarCorrecao(t.Context(), b.a, Sugestao{Pergunta: perguntaAdmissao, Resposta: "Só o RG."}); err != nil {
		t.Fatal(err)
	}
	b.indexarFAQ(t)
	b.sugerir(t, membro, "Que documentação o novato traz?", "RG e CPF.")
	ps, err := b.s.Parecidos(t.Context(), b.a.TenantID, b.unica(t))
	if err != nil || len(ps) == 0 || ps[0].Pergunta != perguntaAdmissao || ps[0].Conteudo != "Só o RG." || ps[0].Situacao != situacaoOficial {
		t.Fatalf("parecidos = %+v (%v)", ps, err)
	}
	b.falso.err = errors.New("embedding fora")
	id := b.aprovar(t, Decisao{Substitui: perguntaAdmissao})
	b.falso.err = nil
	if b.responde(t, membro, perguntaAdmissao, "Só o RG.") {
		t.Fatal("o substituído ainda responde antes da indexação")
	}
	if texto := b.indexarFAQ(t); strings.Contains(texto, "Só o RG.") || !b.responde(t, membro, perguntaAdmissao, "RG e CPF.") {
		t.Fatalf("FAQ = %q", texto)
	}
	if n := b.contar(t, "SELECT count(*) FROM conhecimentos_propostos WHERE estado = 'substituida' AND substituido_por = $1", id); n != 1 {
		t.Fatalf("substituídas no histórico = %d", n)
	}
	b.sugerir(t, membro, "que documentacao o novato traz", "RG, CPF e carteira.")
	b.aprovar(t, Decisao{})
	if texto := b.indexarFAQ(t); strings.Contains(texto, "RG e CPF.") || len(dividirFAQ(texto)) != 1 {
		t.Fatalf("FAQ depois da mesma pergunta = %q", texto)
	}
}

// Item 6: vencido para de responder mesmo com o embedding fora, avisa uma vez só e pode ser renovado.
func TestProposta_VenceAvisaUmaVezERenova(t *testing.T) {
	b := novaBasePropostas(t)
	for _, p := range []string{perguntaAdmissao, "Quem assina?"} {
		if err := b.s.AnotarCorrecao(t.Context(), b.a, Sugestao{Pergunta: p, Resposta: "Resposta de " + p}); err != nil {
			t.Fatal(err)
		}
	}
	b.indexarFAQ(t)
	b.gravar(t, "UPDATE conhecimentos_propostos SET vale_ate = current_date - 2 WHERE tenant_id = $1 AND pergunta = $2", b.a.TenantID, perguntaAdmissao)
	b.falso.err = errors.New("embedding fora")
	for range 2 {
		if err := b.s.VencerEnsinamentos(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	b.falso.err = nil
	if b.responde(t, b.a, perguntaAdmissao, "Resposta de "+perguntaAdmissao) || !b.responde(t, b.a, "Quem assina?", "Resposta de Quem assina?") {
		t.Fatal("o vencido responde ou o vigente parou")
	}
	avisos := func(onde string) int {
		return b.contar(t, "SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'conhecimento_vencido'"+onde, b.a.TenantID)
	}
	if n := avisos(""); n != 1 {
		t.Fatalf("avisos = %d, quero 1", n)
	}
	b.aprovar(t, Decisao{})
	b.indexarFAQ(t)
	if !b.responde(t, b.a, perguntaAdmissao, "Resposta de "+perguntaAdmissao) || avisos(" AND resolvido_em IS NULL") != 0 {
		t.Fatal("o renovado não responde ou o aviso ficou aberto")
	}
}

// Os pares de antes da spec 112 e os que a direção mexeu na tela continuam na FAQ.
func TestProposta_PreservaOsParesAntigosDaFAQ(t *testing.T) {
	b := novaBasePropostas(t)
	antiga := "## Pergunta: Quem assina?\n## Resposta: O sócio.\n\n## P: Qual o horário?\n## R: Das 9h às 18h.\n\n## Pergunta: quem assina\n## Resposta: Ou o gerente.\n"
	id := b.indexada(t, b.a, FonteCorrecoes, tipoFAQ, antiga)
	b.sugerir(t, b.membro(t, "Bia Teste"), perguntaAdmissao, "RG e CPF.")
	b.aprovar(t, Decisao{})
	texto := b.indexarFAQ(t)
	for _, quer := range []string{"O sócio.", "Ou o gerente.", "Das 9h às 18h.", "RG e CPF."} {
		if !strings.Contains(texto, quer) {
			t.Errorf("sumiu %q de %q", quer, texto)
		}
	}
	editada := strings.Replace(texto, "Das 9h às 18h.", "Das 8h às 17h.", 1)
	if _, err := b.s.Editar(t.Context(), b.a.TenantID, id, nil, &editada); err != nil {
		t.Fatal(err)
	}
	if err := b.s.AnotarCorrecao(t.Context(), b.a, Sugestao{Pergunta: "Tem estacionamento?", Resposta: "Não."}); err != nil {
		t.Fatal(err)
	}
	if texto = b.indexarFAQ(t); !strings.Contains(texto, "Das 8h às 17h.") || strings.Contains(texto, "18h") || len(paresDaFAQ(texto)) != 4 {
		t.Fatalf("FAQ depois da edição = %q", texto)
	}
}

func TestProposta_DuasAprovacoesAoMesmoTempo(t *testing.T) {
	b := novaBasePropostas(t)
	membro := b.membro(t, "Bia Teste")
	perguntas := []string{"Pergunta A?", "Pergunta B?", "Pergunta C?"}
	for _, p := range perguntas {
		b.sugerir(t, membro, p, "Resposta "+p)
	}
	var wg sync.WaitGroup
	erros := make(chan error, 6)
	for _, p := range b.fila(t, false) {
		var id pgtype.UUID
		_ = id.Scan(p.ID)
		for range 2 {
			wg.Go(func() { erros <- b.s.AprovarProposta(t.Context(), b.a, id, Decisao{}) })
		}
	}
	wg.Wait()
	close(erros)
	repetidas := 0
	for err := range erros {
		if errors.Is(err, errJaDecidida) {
			repetidas++
		} else if err != nil {
			t.Fatal(err)
		}
	}
	if texto := b.indexarFAQ(t); repetidas != 3 || len(paresDaFAQ(texto)) != 3 {
		t.Fatalf("repetidas = %d, FAQ = %q", repetidas, texto)
	}
	if n := b.recados(t, membro, "%aprovou%"); n != 3 {
		t.Fatalf("recados = %d, quero 3", n)
	}
}

// Item 8: a da direção vale na hora, com autor e histórico, e quem já tinha sugerido o mesmo fica sabendo.
func TestAnotarCorrecao_FicaComAutorEHistorico(t *testing.T) {
	b := novaBasePropostas(t)
	membro := b.membro(t, "Bia Teste")
	b.sugerir(t, membro, perguntaAdmissao, "RG e CPF.")
	for _, r := range []string{"RG e CPF.", "RG, CPF e carteira."} {
		if err := b.s.AnotarCorrecao(t.Context(), b.a, Sugestao{Pergunta: perguntaAdmissao, Resposta: r}); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.s.AnotarCorrecao(t.Context(), b.a, Sugestao{Pergunta: " ", Resposta: "Sem pergunta."}); err != nil {
		t.Fatal(err)
	}
	h := b.fila(t, true)
	if len(h) != 2 || h[0].Estado != "aprovada" || h[0].Autores[0] != "Admin" || h[1].Estado != "substituida" || h[1].DecididaPor != "Admin" {
		t.Fatalf("histórico = %+v", h)
	}
	if b.recados(t, membro, "%aprovou%") != 1 || len(b.fila(t, false)) != 0 {
		t.Fatal("quem já tinha sugerido não ficou sabendo ou a proposta sobrou na fila")
	}
}

// Spec 116, item 18: a senha dita ao ensinar não fica na fila, no que a direção aprova nem na FAQ, venha de quem vier.
func TestEnsinado_SemSenha(t *testing.T) {
	const pergunta, senha = "Qual a senha do portal?", "abacate-123"
	for nome, ensinar := range map[string]func(base){
		"sugestão": func(b base) {
			if _, err := b.s.Sugerir(t.Context(), b.membro(t, "Bia Teste"), Sugestao{Pergunta: pergunta, RespostaDada: "É " + senha, Resposta: senha}); err != nil {
				t.Fatal(err)
			}
		},
		"aprovação com outro texto": func(b base) {
			b.sugerir(t, b.membro(t, "Bia Teste"), pergunta, "Peça ao cliente.")
			b.aprovar(t, Decisao{Resposta: "É " + senha + ", tudo minúsculo"})
		},
		"direção": func(b base) {
			if err := b.s.AnotarCorrecao(t.Context(), b.a, Sugestao{Pergunta: pergunta, Resposta: "É " + senha}); err != nil {
				t.Fatal(err)
			}
		},
	} {
		b := novaBasePropostas(t)
		ensinar(b)
		if n := b.contar(t, `SELECT (SELECT count(*) FROM conhecimentos_propostos p WHERE tenant_id = $1 AND strpos(p::text, $2) > 0)
			+ (SELECT count(*) FROM fontes_conhecimento WHERE tenant_id = $1 AND strpos(texto, $2) > 0)
			+ (SELECT count(*) FROM chat_mensagens WHERE tenant_id = $1 AND strpos(texto, $2) > 0)`, b.a.TenantID, senha); n != 0 {
			t.Errorf("%s: a senha ficou em %d lugares", nome, n)
		}
		if n := b.contar(t, "SELECT count(*) FROM conhecimentos_propostos p WHERE tenant_id = $1 AND strpos(p::text, $2) > 0", b.a.TenantID, segredo.Marca); n != 1 {
			t.Errorf("%s: %d ensinamentos com a marca, quero 1", nome, n)
		}
	}
}
