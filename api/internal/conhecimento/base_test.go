package conhecimento

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

type base struct {
	pool  *pgxpool.Pool
	s     *Servico
	falso *embedderFalso
	a, b  sessao.Identidade
}

func novaBase(t *testing.T) base {
	t.Helper()
	pool := testebanco.Pool(t)
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	f := &embedderFalso{}
	s, err := New(pool, f, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.LigarFila(fila)
	return base{pool: pool, s: s, falso: f, a: novoEscritorio(t, pool), b: novoEscritorio(t, pool)}
}

// novoEscritorio cria tenant, admin e o agente de Atendimento.
func novoEscritorio(t *testing.T, pool *pgxpool.Pool) sessao.Identidade {
	t.Helper()
	id := sessao.Identidade{Papel: sessao.Admin}
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('conhecimento') RETURNING id),
		ag AS (INSERT INTO agentes (tenant_id, papel) SELECT id, 'atendimento' FROM tn)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, uuidv7()::text || '@c.com', 'Admin', 'admin', 'h' FROM tn RETURNING tenant_id, id`).Scan(&id.TenantID, &id.UsuarioID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// indexada cria a fonte e roda a indexação na hora, como o job faria.
func (b base) indexada(t *testing.T, quem sessao.Identidade, nome, tipo, texto string) pgtype.UUID {
	t.Helper()
	f, err := b.s.criar(t.Context(), quem, nome, tipo, texto, false, false)
	if err != nil {
		t.Fatal(err)
	}
	var id pgtype.UUID
	if err := id.Scan(f.ID); err != nil {
		t.Fatal(err)
	}
	if err := b.s.Indexar(t.Context(), quem.TenantID, id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (b base) estado(t *testing.T, quem sessao.Identidade, id pgtype.UUID) string {
	t.Helper()
	f, err := lerFonte(t.Context(), b.pool, quem.TenantID, id)
	if err != nil {
		t.Fatal(err)
	}
	return f.Estado
}

const faqHonorarios = "## Pergunta: Quanto custam os honorários?\n## Resposta: Seguem a tabela da OAB.\n" +
	"## P: Quais documentos levar?\n## R: RG, CPF e comprovante."

func TestBuscar_SoNoTenantENaVersaoAtiva(t *testing.T) {
	b := novaBase(t)
	b.indexada(t, b.a, "FAQ do A", tipoFAQ, faqHonorarios)
	b.indexada(t, b.b, "FAQ do B", tipoFAQ, faqHonorarios)
	r, err := b.s.Buscar(t.Context(), b.a.TenantID, "", "e os honorários?", 5, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Itens) != 1 || r.Itens[0].Fonte != "FAQ do A" || r.Itens[0].Nota < 0.99 {
		t.Fatalf("itens = %+v", r.Itens)
	}
	var consultas int
	if err := b.pool.QueryRow(t.Context(), "SELECT count(*) FROM consultas_conhecimento WHERE tenant_id = $1 AND acertos = 1",
		b.a.TenantID).Scan(&consultas); err != nil || consultas != 1 {
		t.Fatalf("consultas gravadas = %d (%v)", consultas, err)
	}
	if n := testebanco.Eventos(t, b.pool, b.a.TenantID, EventoConsultado); n != 1 {
		t.Errorf("%s no barramento = %d, quero 1", EventoConsultado, n)
	}
	if n := testebanco.Eventos(t, b.pool, b.b.TenantID, EventoConsultado); n != 0 {
		t.Errorf("%s vazou para o B: %d", EventoConsultado, n)
	}
}

func TestIndexar_MesmoHashNaoGastaChave(t *testing.T) {
	b := novaBase(t)
	id := b.indexada(t, b.a, "FAQ", tipoFAQ, faqHonorarios)
	antes := b.falso.chamadas.Load()
	nome, texto := "FAQ renomeado", faqHonorarios
	if _, err := b.s.Editar(t.Context(), b.a.TenantID, id, &nome, &texto); err != nil {
		t.Fatal(err)
	}
	if err := b.s.Indexar(t.Context(), b.a.TenantID, id); err != nil {
		t.Fatal(err)
	}
	if depois := b.falso.chamadas.Load(); depois != antes || b.estado(t, b.a, id) != estadoPronta {
		t.Fatalf("chamadas %d -> %d, estado %s", antes, depois, b.estado(t, b.a, id))
	}
}

func TestIndexar_SemChaveMarcaEAvisaEAnteriorSegue(t *testing.T) {
	b := novaBase(t)
	id := b.indexada(t, b.a, "FAQ", tipoFAQ, faqHonorarios)
	texto := faqHonorarios + "\n## P: Atendem sábado?\n## R: Não."
	if _, err := b.s.Editar(t.Context(), b.a.TenantID, id, nil, &texto); err != nil {
		t.Fatal(err)
	}
	b.falso.err = embedding.ErrSemChave
	if err := b.s.Indexar(t.Context(), b.a.TenantID, id); !errors.Is(err, ErrSemChave) {
		t.Fatalf("erro = %v, quero ErrSemChave", err)
	}
	if e := b.estado(t, b.a, id); e != estadoSemCredencial {
		t.Fatalf("estado = %s", e)
	}
	var avisos int
	if err := b.pool.QueryRow(t.Context(), "SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'conhecimento_sem_chave'",
		b.a.TenantID).Scan(&avisos); err != nil || avisos != 1 {
		t.Fatalf("avisos = %d (%v)", avisos, err)
	}
	b.falso.err = nil
	if r, err := b.s.Buscar(t.Context(), b.a.TenantID, "", "honorários", 5, false); err != nil || len(r.Itens) != 1 {
		t.Fatalf("a versão anterior saiu do ar: %+v %v", r, err)
	}
}

func TestFontesDoAgenteSoDoTenant(t *testing.T) {
	b := novaBase(t)
	doA := b.indexada(t, b.a, "Honorários", tipoDocumento, "Os honorários seguem a tabela da OAB.")
	b.indexada(t, b.a, "Documentos", tipoDocumento, "Traga os documentos pessoais.")
	doB := b.indexada(t, b.b, "Do B", tipoDocumento, "Honorários do B.")
	ctx, tenant := t.Context(), b.a.TenantID
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, agente.PapelAtendimento, []pgtype.UUID{doA, doB}); !errors.Is(err, errFonteInvalida) {
		t.Fatalf("fonte do B aceita: %v", err)
	}
	if tem, err := b.s.TemFontes(ctx, tenant, agente.PapelAtendimento); err != nil || tem {
		t.Fatalf("agente sem material diz ter: %v %v", tem, err)
	}
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, agente.PapelAtendimento, []pgtype.UUID{doA}); err != nil {
		t.Fatal(err)
	}
	ids, err := b.s.FontesDoAgente(ctx, tenant, agente.PapelAtendimento)
	if err != nil || len(ids) != 1 || ids[0] != doA {
		t.Fatalf("fontes do agente = %v %v", ids, err)
	}
	if r, err := b.s.Buscar(ctx, tenant, agente.PapelAtendimento, "documentos", 5, false); err != nil || len(r.Itens) != 0 {
		t.Fatalf("buscou fora das fontes do agente: %+v %v", r, err)
	}
	if err := b.s.Arquivar(ctx, tenant, doA); err != nil {
		t.Fatal(err)
	}
	if r, err := b.s.Buscar(ctx, tenant, "", "honorários", 5, false); err != nil || len(r.Itens) != 0 {
		t.Fatalf("arquivada segue na busca: %+v %v", r, err)
	}
	if err := b.s.Arquivar(ctx, b.b.TenantID, doA); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("B arquivou a fonte do A: %v", err)
	}
}

func TestCriar_NomeRepetidoEFAQVazio(t *testing.T) {
	b := novaBase(t)
	if _, err := b.s.Criar(t.Context(), b.a, "FAQ", tipoFAQ, faqHonorarios); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.Criar(t.Context(), b.a, "faq", tipoFAQ, faqHonorarios); !errors.Is(err, errNomeRepetido) {
		t.Fatalf("nome repetido = %v", err)
	}
	if _, err := b.s.Criar(t.Context(), b.b, "FAQ", tipoFAQ, faqHonorarios); err != nil {
		t.Fatalf("outro escritório não pode usar o mesmo nome: %v", err)
	}
	if _, err := b.s.Criar(t.Context(), b.a, "Outro", tipoFAQ, "sem marcadores"); !errors.Is(err, errFAQVazio) {
		t.Fatalf("FAQ vazio = %v", err)
	}
}

func TestIndexar_EdicaoNoMeioNaoAtivaTextoVelho(t *testing.T) {
	b := novaBase(t)
	id := b.indexada(t, b.a, "FAQ", tipoFAQ, faqHonorarios)
	velho := faqHonorarios + "\n## P: Atendem sábado?\n## R: Não."
	if _, err := b.s.Editar(t.Context(), b.a.TenantID, id, nil, &velho); err != nil {
		t.Fatal(err)
	}
	lida, err := lerFonte(t.Context(), b.pool, b.a.TenantID, id) // o que o job leu antes de embedar
	if err != nil {
		t.Fatal(err)
	}
	novo := faqHonorarios + "\n## P: Atendem domingo?\n## R: Não."
	if _, err := b.s.Editar(t.Context(), b.a.TenantID, id, nil, &novo); err != nil {
		t.Fatal(err)
	}
	trechos := dividirFAQ(lida.Texto)
	vetores, _, err := b.s.embedar(t.Context(), trechos)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.s.ativar(t.Context(), lida, trechos, vetores, 0, ""); !errors.Is(err, errAtivacaoPerdeu) {
		t.Fatalf("ativou o texto velho: %v", err)
	}
	if e := b.estado(t, b.a, id); e != estadoIndexando {
		t.Fatalf("estado = %s, quero indexando até o job rodar de novo", e)
	}
	if err := b.s.Indexar(t.Context(), b.a.TenantID, id); err != nil {
		t.Fatal(err)
	}
	f, err := lerFonte(t.Context(), b.pool, b.a.TenantID, id)
	if err != nil || f.HashAtivo.String != hashDe([]byte(novo)) || f.Estado != estadoPronta {
		t.Fatalf("no ar ficou %q (%s), quero o texto novo: %v", f.HashAtivo.String, f.Estado, err)
	}
}

func TestIndexar_ProvedorForaRepeteEAnteriorSegue(t *testing.T) {
	b := novaBase(t)
	id := b.indexada(t, b.a, "FAQ", tipoFAQ, faqHonorarios)
	texto := faqHonorarios + "\n## P: Atendem sábado?\n## R: Não."
	if _, err := b.s.Editar(t.Context(), b.a.TenantID, id, nil, &texto); err != nil {
		t.Fatal(err)
	}
	b.falso.err = embedding.ErrIndisponivel
	if err := b.s.Indexar(t.Context(), b.a.TenantID, id); !errors.Is(err, errProvedorFora) {
		t.Fatalf("erro = %v, quero errProvedorFora para o River repetir", err)
	}
	b.falso.err = nil
	if r, err := b.s.Buscar(t.Context(), b.a.TenantID, "", "honorários", 5, false); err != nil || len(r.Itens) != 1 {
		t.Fatalf("a versão anterior saiu do ar: %+v %v", r, err)
	}
}
