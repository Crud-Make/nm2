package controladoria

import (
	"context"
	"crypto/rand"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/midia"
)

// A chave vale por cliente (Thiago, 04/11): a mesma chave em outra pasta do escritório cria outro anexo.
func TestAnexos_MesmaChaveOutroClienteCria(t *testing.T) {
	p := novaPastaComAnexos(t)
	maria := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	joao := p.criar(t, "a", `{"nome":"João","area":"civel"}`)
	chave := "0190a0b0-0000-7000-8000-0000000000d2"
	st1, r1 := p.enviar(t, "a", maria, "rg.pdf", []byte(pdfMinimo), "Idempotency-Key", chave)
	st2, r2 := p.enviar(t, "a", joao, "rg.pdf", []byte(pdfMinimo), "Idempotency-Key", chave)
	if st1 != http.StatusCreated || st2 != http.StatusCreated || r1["id"] == r2["id"] {
		t.Fatalf("mesma chave em pastas diferentes = %d %v, %d %v; quero dois anexos", st1, r1, st2, r2)
	}
	if n := len(p.anexos(t, "a", maria)) + len(p.anexos(t, "a", joao)); n != 2 {
		t.Errorf("anexos nas duas pastas = %d, quero 2", n)
	}
}

// arquivosQueSomem provoca a corrida: um envio concorrente com a mesma chave grava durante a transação e o anexo
// dele é apagado entre o rollback e a releitura.
type arquivosQueSomem struct {
	Arquivos
	t              *testing.T
	p              pastaComAnexos
	cliente, chave pgtype.UUID
	outro          pgtype.UUID
}

func (a *arquivosQueSomem) GuardarAvulsa(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, dados []byte, mime, nome string) (pgtype.UUID, error) {
	if !a.outro.Valid {
		a.outro = a.p.inserir(a.t, `WITH m AS (INSERT INTO midias (tenant_id, mime, tamanho, sha256, estado)
			VALUES ($1, 'application/pdf', 1, 'x', 'disponivel') RETURNING id)
			INSERT INTO anexos_cliente (tenant_id, cliente_id, nome, midia_id, chave_idempotencia)
			SELECT $1, $2, 'concorrente.pdf', id, $3 FROM m RETURNING id`, tenant, a.cliente, a.chave)
	}
	return a.Arquivos.GuardarAvulsa(ctx, tx, tenant, dados, mime, nome)
}

func (a *arquivosQueSomem) RemoverArquivo(tenant, id pgtype.UUID) error {
	if _, err := a.p.pool.Exec(a.t.Context(), `DELETE FROM anexos_cliente WHERE tenant_id = $1 AND id = $2`, tenant, a.outro); err != nil {
		a.t.Fatal(err)
	}
	return a.Arquivos.RemoverArquivo(tenant, id)
}

// O anexo da chave sumiu entre o rollback e a releitura: grava de novo em vez de responder 201 com id vazio.
func TestAnexos_ChaveQueSomeNaoDevolveIDVazio(t *testing.T) {
	p := novaPastaComAnexos(t)
	var cliente, chave pgtype.UUID
	if err := cliente.Scan(p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)); err != nil {
		t.Fatal(err)
	}
	if err := chave.Scan("0190a0b0-0000-7000-8000-0000000000d3"); err != nil {
		t.Fatal(err)
	}
	segredo := make([]byte, 32)
	if _, err := rand.Read(segredo); err != nil {
		t.Fatal(err)
	}
	m, err := midia.New(p.pool, midia.Config{Dir: p.dir, ChaveURL: segredo, URLPublica: "http://teste.local"})
	if err != nil {
		t.Fatal(err)
	}
	arq := &arquivosQueSomem{Arquivos: m, t: t, p: p, cliente: cliente, chave: chave}
	var usuario pgtype.UUID
	id, err := EnviarAnexo(t.Context(), p.pool, arq, p.tenant["a"], usuario, cliente,
		NovoAnexo{Nome: "rg.pdf", Origem: "upload", Dados: []byte(pdfMinimo), Chave: chave})
	if err != nil || !id.Valid {
		t.Fatalf("enviar depois do anexo sumir = %v, %v; quero um id novo", id, err)
	}
	var n int
	if err := p.pool.QueryRow(t.Context(), `SELECT count(*) FROM anexos_cliente WHERE tenant_id = $1 AND id = $2 AND chave_idempotencia = $3`,
		p.tenant["a"], id, chave).Scan(&n); err != nil || n != 1 {
		t.Errorf("anexo gravado com a chave = %d, %v; quero 1", n, err)
	}
}
