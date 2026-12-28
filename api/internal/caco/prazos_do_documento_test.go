package caco

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

func TestDocumentoDataIncertaViraPendenciaEIdempotente(t *testing.T) {
	var tipos []string
	w := &Documentos{Modelo: modeloFixo{chamadas: []ia.Chamada{
		{Nome: "criar_tarefa", Entrada: json.RawMessage(`{"alvo":"x","resumo":"r","titulo":"Contestação","prazo":"2027-01-20"}`)},
		{Nome: "criar_tarefa", Entrada: json.RawMessage(`{"alvo":"x","resumo":"r","titulo":"Réplica em 15 dias"}`)},
	}}, Portas: Portas{
		TetoEstourado: func(context.Context, pgtype.UUID) bool { return false },
		TetoNivel:     func(context.Context, pgtype.UUID) (int16, error) { return 3, nil },
		SomarGasto:    func(context.Context, pgtype.UUID, float64) {},
		Executar:      gravador(map[string]bool{}, &tipos),
		Avisar:        func(context.Context, Alvo, pgtype.UUID, string) error { return nil },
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

// Spec 084: a gravação que falha não marca o documento; na 3ª vez ele para de voltar ao modelo e o responsável recebe
// no chat o que foi achado.
func TestDocumentoQueNaoGravaAvisaNaTerceira(t *testing.T) {
	marcas := 0
	var avisos []string
	w := &Documentos{Modelo: modeloFixo{chamadas: []ia.Chamada{
		{Nome: "criar_tarefa", Entrada: json.RawMessage(`{"titulo":"Contestação","prazo":"2027-01-20"}`)},
	}}, Portas: Portas{
		TetoEstourado: func(context.Context, pgtype.UUID) bool { return false },
		TetoNivel:     func(context.Context, pgtype.UUID) (int16, error) { return 3, nil },
		SomarGasto:    func(context.Context, pgtype.UUID, float64) {},
		Registrar: func(context.Context, Alvo, pgtype.UUID, Acao, string) (pgtype.UUID, bool, error) {
			marcas++
			return pgtype.UUID{Valid: true}, true, nil
		},
		Executar: func(context.Context, Alvo, pgtype.UUID, []Lancamento) ([]pgtype.UUID, error) {
			return nil, errors.New("banco fora")
		},
		Avisar: func(_ context.Context, _ Alvo, _ pgtype.UUID, texto string) error {
			avisos = append(avisos, texto)
			return nil
		},
	}}
	d := Documento{Hash: "abcdef0123456789abcdef", Nome: "intimacao.pdf", Texto: "..."}
	for i := 1; i <= maxFalhasDoDocumento; i++ {
		if err := w.Ler(t.Context(), d); err == nil {
			t.Fatalf("leitura %d não gravou e terminou sem erro", i)
		}
		if quer := i / maxFalhasDoDocumento; marcas != quer || len(avisos) != quer {
			t.Fatalf("leitura %d: %d marcas e avisos %q; quer %d de cada", i, marcas, avisos, quer)
		}
	}
	if !strings.Contains(avisos[0], "Contestação") || !strings.Contains(avisos[0], "2027-01-20") {
		t.Errorf("aviso = %q; quer o item e a data", avisos[0])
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
