package clickup_test

import (
	"errors"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

func TestBaixarAnexo(t *testing.T) {
	srv := clickupteste.Novo(t)
	c := srv.Cliente(clickupteste.Token)
	t1, err := c.Tarefa(t.Context(), "t1")
	if err != nil || len(t1.Anexos) != 2 {
		t.Fatalf("anexos de t1 = %+v, %v; quer 2", t1.Anexos, err)
	}
	anexos := t1.Anexos
	dados, tipo, err := c.BaixarAnexo(t.Context(), anexos[0].URL)
	if err != nil || string(dados) != clickupteste.ConteudoAnexo || tipo != "application/pdf" {
		t.Fatalf("anexo = %q %q %v", dados, tipo, err)
	}
	if _, _, err := c.BaixarAnexo(t.Context(), anexos[1].URL); !errors.Is(err, clickup.ErrGrande) {
		t.Fatalf("anexo grande: erro = %v", err)
	}
}

func TestAnexoSemSSRF(t *testing.T) {
	srv := clickupteste.Novo(t)
	casos := map[string]string{
		"http em vez de https": "http://t1.p.clickup-attachments.com/a.pdf",
		"host fora da lista":   "https://exemplo.com/a.pdf",
		"host parecido":        "https://clickup.com.exemplo.com/a.pdf",
		"metadados da nuvem":   "https://169.254.169.254/latest/meta-data",
		"usuário na url":       "https://x@t1.p.clickup-attachments.com/a.pdf",
	}
	c := clickup.Novo(srv.Base(), clickupteste.Token)
	for nome, url := range casos {
		t.Run(nome, func(t *testing.T) {
			if _, _, err := c.BaixarAnexo(t.Context(), url); !errors.Is(err, clickup.ErrAnexoRecusado) {
				t.Fatalf("erro = %v", err)
			}
		})
	}
	t.Run("host aceito que resolve para loopback", func(t *testing.T) {
		// O host passa na lista, mas o discador recusa o IP 127.0.0.1 na hora de conectar.
		c := clickup.Novo(srv.Base(), clickupteste.Token, clickup.ComAnexos(nil, "127.0.0.1"))
		_, _, err := c.BaixarAnexo(t.Context(), srv.URL+"/anexos/procuracao.pdf")
		if !errors.Is(err, clickup.ErrAnexoRecusado) {
			t.Fatalf("erro = %v", err)
		}
	})
}
