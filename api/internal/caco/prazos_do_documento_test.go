package caco

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

func TestDocumentoDataIncertaViraPendenciaEIdempotente(t *testing.T) {
	chaves := map[string]bool{}
	var tipos []string
	w := &Documentos{Modelo: modeloFixo{chamadas: []ia.Chamada{
		{Nome: "criar_tarefa", Entrada: json.RawMessage(`{"alvo":"x","resumo":"r","titulo":"Contestação","prazo":"2027-01-20"}`)},
		{Nome: "criar_tarefa", Entrada: json.RawMessage(`{"alvo":"x","resumo":"r","titulo":"Réplica em 15 dias"}`)},
	}}, Portas: Portas{
		TetoEstourado: func(context.Context, pgtype.UUID) bool { return false },
		TetoNivel:     func(context.Context, pgtype.UUID) (int16, error) { return 3, nil },
		SomarGasto:    func(context.Context, pgtype.UUID, float64) {},
		Registrar: func(_ context.Context, _ Alvo, _ pgtype.UUID, _ Acao, chave string) (pgtype.UUID, bool, error) {
			novo := !chaves[chave]
			chaves[chave] = true
			return pgtype.UUID{Valid: true}, novo, nil
		},
		Executar: func(_ context.Context, _ Alvo, _ pgtype.UUID, a Acao) error {
			tipos = append(tipos, a.Tipo)
			return nil
		},
		Avisar: func(context.Context, Alvo, pgtype.UUID, string) error { return nil },
	}}
	d := Documento{Hash: "abcdef0123456789abcdef", Nome: "intimacao.pdf", Texto: "..."}
	for range 2 {
		if err := w.Ler(t.Context(), d); err != nil {
			t.Fatal(err)
		}
	}
	if len(tipos) != 2 || tipos[0] != "criar_tarefa" || tipos[1] != "registrar_pendencia" {
		t.Fatalf("tipos = %v; quer tarefa e pendência, uma vez só", tipos)
	}
}

func TestDocumentoSemTextoAvisaUmaVez(t *testing.T) {
	chaves := map[string]bool{}
	avisos := 0
	w := &Documentos{Modelo: modeloFixo{}, Portas: Portas{
		TetoEstourado: func(context.Context, pgtype.UUID) bool { return false },
		Registrar: func(_ context.Context, _ Alvo, _ pgtype.UUID, _ Acao, chave string) (pgtype.UUID, bool, error) {
			novo := !chaves[chave]
			chaves[chave] = true
			return pgtype.UUID{Valid: true}, novo, nil
		},
		Avisar: func(context.Context, Alvo, pgtype.UUID, string) error { avisos++; return nil },
	}}
	d := Documento{Hash: "abcdef0123456789abcdef", Nome: "foto.jpg"}
	for range 2 {
		if err := w.Ler(t.Context(), d); err != nil {
			t.Fatal(err)
		}
	}
	if avisos != 1 {
		t.Fatalf("avisos = %d; quer 1", avisos)
	}
}

func TestPendenciaMesmoFatoEmDoisDocumentosUmaVez(t *testing.T) {
	proc := pgtype.UUID{Valid: true}
	mk := func(titulo string) Acao {
		dados, _ := json.Marshal(map[string]string{"titulo": titulo, "chave": "Intimacao_requerido_videoconferencia"})
		return Acao{Tipo: "registrar_pendencia", Dados: dados}
	}
	a := chaveItem(Documento{Hash: "aaaaaaaaaaaaaaaaaaaa", Processo: proc}, mk("conferir data da intimação"), 0)
	b := chaveItem(Documento{Hash: "bbbbbbbbbbbbbbbbbbbb", Processo: proc}, mk("data da intimação a conferir"), 3)
	if a != b {
		t.Fatalf("chaves diferentes: %q x %q", a, b)
	}
}
