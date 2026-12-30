package clickup_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// As passagens saem em ordem de data, sem a entrada sem nome ou sem data e sem repetir o status atual; a tarefa sem
// histórico fica fora do mapa. O falso só aceita o lote de 2 a 100.
func TestPassagens(t *testing.T) {
	srv := clickupteste.Novo(t)
	srv.PassouPor("t1", clickupteste.Entrada{Status: "em análise", Ms: 3000}, clickupteste.Entrada{Status: "novo", Ms: 1000},
		clickupteste.Entrada{Status: " ", Ms: 500}, clickupteste.Entrada{Status: "pronto"})
	srv.PassouPor("t1a")
	c := srv.Cliente(clickupteste.Token)
	const quero = "[{novo 1970-01-01 00:00:01 +0000 UTC} {em análise 1970-01-01 00:00:03 +0000 UTC}]"
	lote := deve(c.Passagens(t.Context(), []string{"t1", "t1a", "t2"}))(t)
	igual(t, "t1 no lote", fmt.Sprint(lote["t1"]), quero)
	igual(t, "tarefas com histórico", len(lote), 2)
	igual(t, "t1 sozinha", fmt.Sprint(deve(c.Passagens(t.Context(), []string{"t1"}))(t)["t1"]), quero)

	ids, antes := []string{"t1"}, srv.Pedidos()
	for i := range 100 {
		ids = append(ids, fmt.Sprintf("x%d", i))
	}
	igual(t, "de 101", len(deve(c.Passagens(t.Context(), ids))(t)), 1)
	igual(t, "pedidos de 101", srv.Pedidos()-antes, 2)
	igual(t, "de nenhuma", len(deve(c.Passagens(t.Context(), nil))(t)), 0)
	igual(t, "pedidos de nenhuma", srv.Pedidos()-antes, 2)
}

// O pedido passa pela mesma classificação de erro e pelo mesmo controle de ritmo dos outros.
func TestPassagensErroERitmo(t *testing.T) {
	srv := clickupteste.Novo(t)
	r := novoRelogio()
	c := srv.Cliente(clickupteste.Token, clickup.ComRelogio(r.Agora, r.Dormir))
	pedir := func(status int) error {
		srv.SemHistorico(status)
		_, err := c.Passagens(t.Context(), []string{"t1", "t2"})
		return err
	}
	recusa, ok := errors.AsType[*clickup.ErrResposta](pedir(http.StatusBadRequest))
	igual(t, "400", ok && recusa.Status == http.StatusBadRequest, true)
	igual(t, "401", errors.Is(pedir(http.StatusUnauthorized), clickup.ErrTokenInvalido), true)
	igual(t, "503", errors.Is(pedir(http.StatusServiceUnavailable), clickup.ErrForaDoAr), true)
	igual(t, "sem falha, sem espera", len(r.esperas), 0)
	_, ok = errors.AsType[*clickup.ErrLimite](pedir(http.StatusTooManyRequests))
	igual(t, "429", ok, true)
	igual(t, "ligado", pedir(0), nil)
	igual(t, "esperas depois do 429", fmt.Sprint(r.esperas), fmt.Sprint([]time.Duration{time.Minute}))
}
