package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/midia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-B, item 16, contra o Postgres: tipo pelos bytes, chave repetida, anexo no comentário, só quem enviou
// (ou o gestor) apaga, e o comentário apagado leva os anexos.

func midiaDeTeste(t *testing.T, pool *pgxpool.Pool) *midia.Modulo {
	t.Helper()
	arq, err := midia.New(pool, midia.Config{Dir: t.TempDir(), ChaveURL: []byte("chave-de-teste-da-midia-32-bytes"), URLPublica: "http://teste"})
	if err != nil {
		t.Fatal(err)
	}
	return arq
}

func TestAnexoSoQuemEnviouOuGestorApaga(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	arq := midiaDeTeste(t, pool)
	c := novoClickNM(t, pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	bia := atendenteNovo(t, pool, c.escritorio)
	solto, err := EnviarAnexo(ctx, pool, arq, bia, tarefa, NovoAnexo{Nome: "nota.txt", Dados: []byte("texto simples")})
	if err != nil {
		t.Fatal(err)
	}
	outra := atendenteNovo(t, pool, c.escritorio)
	if err := ApagarAnexo(ctx, pool, arq, outra, uuidDe(t, solto.ID)); !errors.Is(err, ErrSemPermissaoAnexo) {
		t.Fatalf("quem não enviou apagou: %v", err)
	}
	gestor := sessao.Identidade{TenantID: c.tenant, UsuarioID: outra.UsuarioID, Papel: sessao.Gestor}
	if err := ApagarAnexo(ctx, pool, arq, gestor, uuidDe(t, solto.ID)); err != nil {
		t.Fatalf("o gestor apaga: %v", err)
	}
}

func TestAnexoEnviarLigarEApagar(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	arq := midiaDeTeste(t, pool)
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	bia := atendenteNovo(t, pool, c.escritorio)
	chave := pgtype.UUID{Bytes: [16]byte{3}, Valid: true}
	pdf := []byte("%PDF-1.4\n%fim")
	a1, err := EnviarAnexo(ctx, pool, arq, bia, tarefa, NovoAnexo{Nome: "peca.pdf", Dados: pdf, Chave: chave})
	if err != nil || a1.Mime != "application/pdf" || a1.Tamanho != int64(len(pdf)) {
		t.Fatalf("anexo = %+v %v", a1, err)
	}
	if a2, err := EnviarAnexo(ctx, pool, arq, bia, tarefa, NovoAnexo{Nome: "peca.pdf", Dados: pdf, Chave: chave}); err != nil || a2.ID != a1.ID {
		t.Fatalf("a mesma chave devolve o mesmo anexo: %s %s %v", a1.ID, a2.ID, err)
	}
	com, err := CriarComentario(ctx, pool, d, bia, tarefa, NovoComentario{Texto: "Segue a peça", AnexoIDs: []pgtype.UUID{uuidDe(t, a1.ID)}})
	if err != nil || len(com.Anexos) != 1 {
		t.Fatalf("o comentário devia levar o anexo: %+v %v", com, err)
	}
	if soltos, err := anexosDaTarefa(ctx, pool, c.quem(), tarefa); err != nil || len(soltos) != 0 {
		t.Fatalf("o anexo do comentário não aparece na ficha: %d %v", len(soltos), err)
	}
	_, err = CriarComentario(ctx, pool, d, bia, tarefa, NovoComentario{Texto: "De novo", AnexoIDs: []pgtype.UUID{uuidDe(t, a1.ID)}})
	if campoDoDetalhe(err) != "anexoIds" {
		t.Fatalf("anexo já ligado a outro comentário é 422 anexoIds: %v", err)
	}
	if err := ApagarComentario(ctx, pool, arq, bia, uuidDe(t, com.ID)); err != nil {
		t.Fatal(err)
	}
	if _, err := anexoVisivel(ctx, pool, c.quem(), uuidDe(t, a1.ID)); !errors.Is(err, ErrAnexoNaoEncontrado) {
		t.Fatalf("apagar o comentário devia levar o anexo: %v", err)
	}
	outro := novoClickNM(t, pool)
	if _, err := EnviarAnexo(ctx, pool, arq, outro.quem(), tarefa, NovoAnexo{Nome: "x.txt", Dados: []byte("x")}); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("o tenant B anexou na tarefa de A: %v", err)
	}
}
