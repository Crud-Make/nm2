package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/analise"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 117: a pergunta cai no acervo, a leitura da operação traz o fato e o modelo responde com ele.
func TestAcervo_LeituraBoaDaOperacaoChegaAPessoa(t *testing.T) {
	for nome, c := range map[string]struct{ entrada, resposta string }{
		"pasta arquivada": {`{"assunto":"pendencias","termo":"Ivo Quaresma"}`, "A pasta do Ivo Quaresma está arquivada."},
		"tarefa solta":    {`{"assunto":"pendencias","termo":"Zuleica Caruaru"}`, "Há uma tarefa sem pasta que cita a Zuleica Caruaru."},
		"nada pendente":   {`{"assunto":"atrasadas","pessoa":"todos"}`, "Não há tarefa atrasada no escritório."},
	} {
		t.Run(nome, func(t *testing.T) {
			modelo := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "1", Nome: analise.VerOperacao.Nome, Entrada: json.RawMessage(c.entrada)}), iateste.Texto(c.resposta))
			d, quem := cacoMontado(t, modelo)
			gravarTeste(t, d.pool, `INSERT INTO clientes (tenant_id, nome, arquivado_em) VALUES ($1, 'Ivo Quaresma', now())`, quem.TenantID)
			gravarTeste(t, d.pool, `INSERT INTO tarefas (tenant_id, descricao, origem) VALUES ($1, 'Pedir extrato de Zuleica Caruaru', 'pessoa')`, quem.TenantID)
			a := agentesDoCaco(d.cfg, d.pool, d.m)
			r, err := a.Acervo.ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(), Leituras: a.Leituras,
				Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "e aí?"}}})
			if err != nil {
				t.Fatal(err)
			}
			if r.Texto != c.resposta {
				t.Errorf("a resposta certa do modelo virou %q", r.Texto)
			}
		})
	}
}
