package caco

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

type modeloFixo struct{ chamadas []ia.Chamada }

func (m modeloFixo) Conversar(context.Context, ia.Pedido) (ia.Resposta, error) {
	return ia.Resposta{Chamadas: m.chamadas}, nil
}

// gravador é o Executar em memória: registra a chave uma vez só e anota em feitas o tipo do que não é só registro.
func gravador(chaves map[string]bool, feitas *[]string) func(context.Context, Alvo, pgtype.UUID, []Lancamento) ([]pgtype.UUID, error) {
	return func(_ context.Context, _ Alvo, _ pgtype.UUID, ls []Lancamento) ([]pgtype.UUID, error) {
		ids := make([]pgtype.UUID, len(ls))
		for i, l := range ls {
			if chaves[l.Chave] && i == 0 {
				return ids, nil
			}
			if chaves[l.Chave] {
				continue
			}
			chaves[l.Chave], ids[i].Valid = true, true
			if !l.SoRegistrar {
				*feitas = append(*feitas, l.Acao.Tipo)
			}
		}
		return ids, nil
	}
}

func novaRodada(teto bool, chamadas ...ia.Chamada) (*Rodada, *[]string, *[]string) {
	var feitas, avisos []string
	return &Rodada{Modelo: modeloFixo{chamadas}, Portas: Portas{
		Contexto:      func(context.Context, Alvo, time.Time) (string, error) { return "prazo p1 amanhã", nil },
		Executar:      gravador(map[string]bool{}, &feitas),
		Avisar:        func(_ context.Context, _ Alvo, _ pgtype.UUID, t string) error { avisos = append(avisos, t); return nil },
		TetoEstourado: func(context.Context, pgtype.UUID) bool { return teto },
		SomarGasto:    func(context.Context, pgtype.UUID, float64) {},
		TetoNivel:     func(context.Context, pgtype.UUID) (int16, error) { return 3, nil }, // estes testes são da execução
	}}, &feitas, &avisos
}

func chamada(nome string) ia.Chamada {
	e, _ := json.Marshal(map[string]string{"alvo": "p1", "resumo": "Criei a tarefa do prazo p1"})
	return ia.Chamada{Nome: nome, Entrada: e}
}

func TestRodadaNaoRepeteNoDia(t *testing.T) {
	r, feitas, avisos := novaRodada(false, chamada("criar_tarefa"), chamada("enviar_email"))
	agora := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	for range 2 {
		if err := r.Rodar(context.Background(), Alvo{}, agora); err != nil {
			t.Fatal(err)
		}
	}
	if len(*feitas) != 1 || (*feitas)[0] != "criar_tarefa" || len(*avisos) != 1 {
		t.Fatalf("feitas=%v avisos=%v, quero uma criar_tarefa e um aviso", *feitas, *avisos)
	}
}

// Teto padrão (2): criar_tarefa não grava, vira proposta ao responsável; suspenso não faz nem propõe (spec 092).
func TestRodadaTetoPadraoPropoeESuspensoPara(t *testing.T) {
	r, feitas, avisos := novaRodada(false, chamada("criar_tarefa"))
	r.TetoNivel = nil
	if err := r.Rodar(context.Background(), Alvo{}, time.Now()); err != nil || len(*feitas) != 0 || len(*avisos) != 1 {
		t.Fatalf("err=%v feitas=%v avisos=%v", err, *feitas, *avisos)
	}
	r, feitas, avisos = novaRodada(false, chamada("criar_tarefa"))
	r.Suspenso = func(context.Context, pgtype.UUID) (bool, error) { return true, nil }
	if err := r.Rodar(context.Background(), Alvo{}, time.Now()); err != nil || len(*feitas)+len(*avisos) != 0 {
		t.Fatalf("suspenso: err=%v feitas=%v avisos=%v", err, *feitas, *avisos)
	}
}

// Suspenso, ou sem dar para saber, nem a rodada nem a leitura de documento chamam o modelo (spec 092).
func TestSuspensoNaoChamaOModelo(t *testing.T) {
	for nome, falha := range map[string]error{"suspenso": nil, "sem leitura": errors.New("fora")} {
		r, _, _ := novaRodada(false)
		r.Suspenso = func(context.Context, pgtype.UUID) (bool, error) { return falha == nil, falha }
		r.Modelo = modeloProibido{t}
		if err := r.Rodar(t.Context(), Alvo{}, time.Now()); err != nil {
			t.Errorf("%s: rodada = %v", nome, err)
		}
		if err := (&Documentos{Modelo: r.Modelo, Portas: r.Portas}).Ler(t.Context(), Documento{Hash: "abcdef0123456789abcdef", Texto: "..."}); err != nil {
			t.Errorf("%s: documento = %v", nome, err)
		}
	}
}

type modeloProibido struct{ t *testing.T }

func (m modeloProibido) Conversar(context.Context, ia.Pedido) (ia.Resposta, error) {
	m.t.Error("chamou o modelo")
	return ia.Resposta{}, nil
}

// Escritório sem nada pendente não gasta chamada nem a vez dos outros (spec 101, cenário 14).
func TestRodadaPulaEscritorioVazio(t *testing.T) {
	r, feitas, avisos := novaRodada(false, chamada("avisar"))
	r.Contexto = func(context.Context, Alvo, time.Time) (string, error) { return "", nil }
	if err := r.Rodar(context.Background(), Alvo{}, time.Now()); err != nil || len(*feitas)+len(*avisos) != 0 {
		t.Fatalf("err=%v feitas=%v avisos=%v, quero nada", err, *feitas, *avisos)
	}
}

func TestRodadaPulaComTetoEstourado(t *testing.T) {
	r, feitas, _ := novaRodada(true, chamada("criar_tarefa"))
	if err := r.Rodar(context.Background(), Alvo{}, time.Now()); err != nil || len(*feitas) != 0 {
		t.Fatalf("err=%v feitas=%v", err, *feitas)
	}
}
