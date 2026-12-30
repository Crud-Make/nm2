package tarefa

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Fixtures do falso: 1 espaço privado (Ana e Bruno), 1 pasta com status próprios, 2 listas (uma com próprios),
// 2 tags e 16 campos, um deles botão (sem par) e uma fórmula que cita a moeda.
var estruturaEsperada = [6]int{1, 1, 2, 3 + 4 + 2, 2, 15}

// anaNaEquipe dá ao usuário do escritório o e-mail da Ana das fixtures (e-mail é único no banco inteiro).
func anaNaEquipe(t *testing.T, it *importacaoTeste) {
	t.Helper()
	ctx := t.Context()
	if _, err := it.pool.Exec(ctx, `UPDATE usuarios SET email = 'x' || uuidv7() || '@teste.br' WHERE email = 'ana@escritorio.test'`); err != nil {
		t.Fatal(err)
	}
	if _, err := it.pool.Exec(ctx, `UPDATE usuarios SET email = 'ana@escritorio.test' WHERE id = $1`, it.e.usuario); err != nil {
		t.Fatal(err)
	}
}

func (it *importacaoTeste) concluida(t *testing.T) ([9]int, relatorioImportacao) {
	t.Helper()
	l, r := it.rodarAteOFim(t)
	n := it.estruturaNoBanco(t)
	if l.Estado != "concluida" || [6]int(n[:6]) != estruturaEsperada || n[6] == 0 || n[8] == 0 {
		t.Fatalf("estado %s, no banco %v; quer concluida, estrutura %v, tarefas e comentários", l.Estado, n, estruturaEsperada)
	}
	return n, r
}

// De ponta a ponta: o job roda da estrutura ao fim, e rodar de novo atualiza pelo mapa sem duplicar nada.
func TestImportarDePontaAPontaDuasVezesNaoDuplica(t *testing.T) {
	it := novaImportacaoTeste(t)
	anaNaEquipe(t, it)
	primeira, r := it.concluida(t)
	conferirEstrutura(t, it)
	conferirRelatorioImportacao(t, r)
	it.retomar(t)
	segunda, r := it.concluida(t)
	if segunda != primeira {
		t.Fatalf("segunda rodada mudou as contagens: %v, antes %v", segunda, primeira)
	}
	if c := r.Contagens[tipoMapaEspaco]; c == nil || c.Importados != 0 || c.Atualizados != 1 {
		t.Fatalf("contagem do espaço na segunda rodada = %+v, quer 0 importados e 1 atualizado", c)
	}
	if n := it.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = 'importacao.concluida.v1'`); n != 1 {
		t.Fatalf("eventos importacao.concluida.v1 = %d, quer 1 (mesma chave)", n)
	}
}

func conferirRelatorioImportacao(t *testing.T, r relatorioImportacao) {
	t.Helper()
	semPar := map[string]bool{}
	for _, p := range r.PessoasSemPar {
		semPar[p.Email] = true
	}
	if !semPar["bruno@escritorio.test"] || !semPar["carla@fora.test"] || semPar["ana@escritorio.test"] {
		t.Fatalf("pessoas sem par = %+v, quer Bruno e Carla, sem a Ana", r.PessoasSemPar)
	}
	if len(r.CamposSemPar) != 1 || r.CamposSemPar[0].Tipo != "button" {
		t.Fatalf("campos sem par = %+v, quer o botão", r.CamposSemPar)
	}
	grande := false
	for _, f := range r.Falhas {
		grande = grande || f.Motivo == falhaAnexoGrande && f.TarefaIDExterno != ""
	}
	if !grande {
		t.Fatalf("falhas = %+v, quer o anexo de 101 MB", r.Falhas)
	}
}

func conferirEstrutura(t *testing.T, it *importacaoTeste) {
	t.Helper()
	var privado bool
	var membros int
	if err := it.pool.QueryRow(t.Context(), `SELECT e.privado, (SELECT count(*) FROM espacos_membros m WHERE m.tenant_id = e.tenant_id
		AND m.espaco_id = e.id) FROM espacos e WHERE e.tenant_id = $1`, it.e.tenant).Scan(&privado, &membros); err != nil {
		t.Fatal(err)
	}
	if !privado || membros != 1 {
		t.Fatalf("espaço privado %v com %d membros, quer privado com a Ana", privado, membros)
	}
	var expr string
	if err := it.pool.QueryRow(t.Context(), `SELECT config->>'expressao' FROM campos WHERE tenant_id = $1 AND tipo = 'formula'`,
		it.e.tenant).Scan(&expr); err != nil || !strings.HasSuffix(expr, "} * 0.2") {
		t.Fatalf("fórmula = %q, %v; quer {id da moeda} * 0.2", expr, err)
	}
	if n := it.contar(t, `SELECT count(*) FROM status_tarefa s JOIN pastas p ON p.tenant_id = s.tenant_id AND p.id = s.pasta_id
		WHERE s.tenant_id = $1 AND s.grupo = 'fechado' AND p.status_proprios`); n != 2 {
		t.Fatalf("status fechados da pasta = %d, quer 2 (closed e done)", n)
	}
	if n := it.contar(t, `SELECT count(*) FROM listas WHERE tenant_id = $1 AND status_proprios`); n != 1 {
		t.Fatalf("listas com status próprios = %d, quer 1", n)
	}
}

func TestImportarRetomaDoCursorDepoisDaQueda(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.pularPrevia(t)
	it.t.falharNo = 13 // os 12 primeiros leem e conferem o espaço, ativos e arquivados; o 13º são os campos, já com a estrutura gravada
	if err := it.rodar(t, 1); err == nil {
		t.Fatal("queda no meio devia devolver erro para o River tentar de novo")
	}
	l, _ := it.estado(t)
	if l.Estado != "rodando" || it.estruturaNoBanco(t)[0] != 1 {
		t.Fatalf("depois da queda: estado %s, estrutura %v", l.Estado, it.estruturaNoBanco(t))
	}
	antes := it.t.pedidos("/tag") // só a fase de estrutura lê as tags
	if err := it.rodar(t, 2); err != nil {
		t.Fatal(err)
	}
	if it.t.pedidos("/tag") != antes {
		t.Fatal("a segunda tentativa releu o espaço: não retomou do cursor")
	}
	n := it.estruturaNoBanco(t)
	if l, _ := it.estado(t); l.Estado != "concluida" || [6]int(n[:6]) != estruturaEsperada {
		t.Fatalf("depois de retomar: estado %s, estrutura %v", l.Estado, it.estruturaNoBanco(t))
	}
}

func TestImportarTokenRecusadoFalhaComAviso(t *testing.T) {
	it := novaImportacaoTeste(t)
	var logs bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	it.s.Falhar(401, 1)
	if err := it.rodar(t, 1); err != nil {
		t.Fatal(err)
	}
	l, _ := it.estado(t)
	if l.Estado != "falhou" || l.Motivo.String != motivoTokenInvalido || avisosDaImportacao(t, it.pool, it.e.tenant) != 1 {
		t.Fatalf("estado %s/%s, avisos %d; quer falhou/token_invalido com 1 aviso", l.Estado, l.Motivo.String,
			avisosDaImportacao(t, it.pool, it.e.tenant))
	}
	if strings.Contains(logs.String(), clickupteste.Token) {
		t.Fatal("o token apareceu no log")
	}
}

func TestImportarLimiteAdiaAteOReset(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Limitar(time.Now().Add(30 * time.Second))
	if err := it.rodar(t, 1); !ehSnooze(err) {
		t.Fatalf("429 = %v, quer snooze", err)
	}
	if l, _ := it.estado(t); l.Estado != "rodando" {
		t.Fatalf("estado %s depois do 429, quer rodando", l.Estado)
	}
}

func TestImportarForaDoArNaUltimaTentativaFalha(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Falhar(503, 1)
	if err := it.rodar(t, tentativasImportacao); err != nil {
		t.Fatal(err)
	}
	if l, _ := it.estado(t); l.Estado != "falhou" || l.Motivo.String != motivoClickUpFora {
		t.Fatalf("estado %s/%s, quer falhou/clickup_fora", l.Estado, l.Motivo.String)
	}
}

func TestImportarTokenApagadoParaNoProximoPasso(t *testing.T) {
	it := novaImportacaoTeste(t)
	if _, err := it.q.ApagarTokenImportacao(t.Context(), db.ApagarTokenImportacaoParams{TenantID: it.e.tenant, ID: it.id}); err != nil {
		t.Fatal(err)
	}
	if err := it.rodar(t, 1); err != nil {
		t.Fatal(err)
	}
	if l, _ := it.estado(t); l.Estado != "falhou" || l.Motivo.String != motivoTokenInvalido || it.t.pedidos("/") != 0 {
		t.Fatalf("estado %s/%s com %d pedidos, quer falhou/token_invalido sem chamar o ClickUp", l.Estado, l.Motivo.String, it.t.pedidos("/"))
	}
}

func TestImportarDeOutroTenantNaoRoda(t *testing.T) {
	it := novaImportacaoTeste(t)
	b := novoEscritorio(t, it.pool)
	it.e.tenant, it.e.usuario = b.tenant, b.usuario
	if err := it.rodar(t, 1); err != nil || it.t.pedidos("/") != 0 || it.estruturaNoBanco(t)[0] != 0 {
		t.Fatalf("job com o tenant B = %v, %d pedidos, %d espaços no B; quer nada", err, it.t.pedidos("/"), it.estruturaNoBanco(t)[0])
	}
}
