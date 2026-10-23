package usuario

import (
	"errors"
	"testing"
)

func TestHashConfere(t *testing.T) {
	hash := gerarHash("senha-certa-123")
	if ok, err := conferir(hash, "senha-certa-123"); err != nil || !ok {
		t.Errorf("senha certa = %v, %v; quero true", ok, err)
	}
	if ok, err := conferir(hash, "senha-errada-123"); err != nil || ok {
		t.Errorf("senha errada = %v, %v; quero false", ok, err)
	}
	if _, err := conferir("texto-qualquer", "x"); err == nil {
		t.Error("hash fora do formato PHC passou sem erro")
	}
}

// Spec 002, cenários 3 e 4: os três casos de falha dão o mesmo erro e rodam o argon2 exatamente uma vez.
func TestFalhaDeLoginTemMesmoErroEMesmoCusto(t *testing.T) {
	hash := gerarHash("senha-certa-123")
	casos := map[string]credencial{
		"senha errada": {achou: true, ativo: true, hash: hash},
		"inexistente":  {achou: false},
		"desativado":   {achou: true, ativo: false, hash: hash},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			m := New(nil)
			chamadas := 0
			m.conferir = func(h, s string) (bool, error) {
				chamadas++
				if h == "" {
					t.Error("verificou contra hash vazio: o custo seria diferente")
				}
				return conferir(h, s)
			}
			senha := "senha-certa-123"
			if nome == "senha errada" {
				senha = "senha-errada-123"
			}
			if err := m.verificar(t.Context(), c, senha); !errors.Is(err, errCredenciais) {
				t.Errorf("erro = %v, quero errCredenciais", err)
			}
			if chamadas != 1 {
				t.Errorf("argon2 rodou %d vezes, quero 1", chamadas)
			}
		})
	}
}
