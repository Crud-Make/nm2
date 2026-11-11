package conversa

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/midia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 009, itens 8 e 9: a ordem das conferências antes da Meta, a idempotência e o texto dos erros.

type modelosFalsos map[pgtype.UUID]Modelo

func (m modelosFalsos) Modelo(_ context.Context, _, id pgtype.UUID) (Modelo, error) {
	if mod, ok := m[id]; ok {
		return mod, nil
	}
	return Modelo{}, ErrModeloNaoEncontrado
}

func (e escritorio) novoModelo(t *testing.T, modelos modelosFalsos, situacao string) pgtype.UUID {
	t.Helper()
	id := novaChave(t, e)
	modelos[id] = Modelo{
		ID: id, Nome: "retorno", Idioma: "pt_BR", Situacao: situacao, Suportado: true,
		Texto: "Olá {{1}}, sobre o processo {{2}}.", Variaveis: []string{"1", "2"},
	}
	return id
}

func novoTemplateDeTeste(t *testing.T, e escritorio, modelos modelosFalsos) envioDeTeste {
	t.Helper()
	midias, err := midia.New(e.pool, midia.Config{Dir: t.TempDir(), ChaveURL: []byte("chave-de-teste-com-32-bytes-ok!!"), URLPublica: "https://teste.invalid"})
	if err != nil {
		t.Fatal(err)
	}
	s, f := sessoesFalsas{}, &metaFalsa{}
	nomes := func(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) { return nil, nil }
	m := New(e.pool, midias)
	rotas := append(m.RotasCaixa(s, nomes), m.RotasEnvio(s, map[string]Enviador{"whatsapp": f})...)
	rotas = append(rotas, m.RotasEnvioTemplate(s, modelos)...)
	return envioDeTeste{caixaDeTeste: caixaDeTeste{h: servidor.New(e.pool, "teste", rotas...), sessao: s}, meta: f}
}

func (c envioDeTeste) template(t *testing.T, token string, conversa pgtype.UUID, corpo map[string]any) (int, map[string]any) {
	t.Helper()
	bruto, _ := json.Marshal(corpo) // só strings e bools
	return c.postar(t, token, "/v1/conversas/"+conversa.String()+"/mensagens/template", "application/json", bruto)
}

func TestEnviarTemplate_OrdemDasConferenciasEMensagemGravada(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa, ana := e.assumidaAgora(t, "5511988887777")
	e.fecharJanela(t, conversa)
	modelos := modelosFalsos{}
	aprovado := e.novoModelo(t, modelos, "aprovado")
	emAnalise := e.novoModelo(t, modelos, "em_analise")
	c := novoTemplateDeTeste(t, e, modelos)
	c.logar("ana", e, ana)
	c.logar("bia", e, e.atendente(t, "Bia"))
	pedido := func(id pgtype.UUID, vars map[string]string) map[string]any {
		return map[string]any{"templateId": id.String(), "variaveis": vars, "chaveIdempotencia": novaChave(t, e).String()}
	}
	cheias := map[string]string{"1": "Maria", "2": "123"}

	if st, _ := c.template(t, "", conversa, pedido(aprovado, cheias)); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	if st, corpo := c.template(t, "bia", conversa, pedido(aprovado, cheias)); st != http.StatusConflict || !strings.Contains(corpo["title"].(string), "Assuma") {
		t.Errorf("quem não assumiu = %d %v, quero 409", st, corpo)
	}
	if st, corpo := c.template(t, "ana", conversa, pedido(emAnalise, cheias)); st != http.StatusConflict || !strings.Contains(corpo["title"].(string), "aprovado") {
		t.Errorf("template em análise = %d %v, quero 409", st, corpo)
	}
	if st, corpo := c.template(t, "ana", conversa, pedido(aprovado, map[string]string{"1": "Maria", "2": "  "})); st != http.StatusUnprocessableEntity || !strings.Contains(corpo["detail"].(string), "2") {
		t.Errorf("variável em branco = %d %v, quero 422 dizendo qual", st, corpo)
	}
	if st, _ := c.template(t, "ana", conversa, pedido(novaChave(t, e), cheias)); st != http.StatusNotFound {
		t.Errorf("template que não existe = %d, quero 404", st)
	}
	if c.meta.quantos() != 0 {
		t.Fatalf("a Meta foi chamada %d vezes em pedido recusado", c.meta.quantos())
	}
}

func TestEnviarTemplate_ComJanelaFechadaGravaOTextoPreenchido(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa, ana := e.assumidaAgora(t, "5511988887777")
	e.fecharJanela(t, conversa)
	modelos := modelosFalsos{}
	aprovado := e.novoModelo(t, modelos, "aprovado")
	c := novoTemplateDeTeste(t, e, modelos)
	c.logar("ana", e, ana)
	cheias := map[string]string{"1": "Maria", "2": "123"}
	pedido := map[string]any{"templateId": aprovado.String(), "variaveis": cheias, "chaveIdempotencia": novaChave(t, e).String()}
	st, corpo := c.template(t, "ana", conversa, pedido)
	if st != http.StatusCreated || corpo["status"] != "enviada" || corpo["texto"] != "Olá Maria, sobre o processo 123." {
		t.Fatalf("enviar com a janela fechada = %d %v, quero 201 enviada com o texto preenchido", st, corpo)
	}
	tpl := c.meta.envios[0].Template
	if tpl == nil || tpl.Nome != "retorno" || tpl.Idioma != "pt_BR" || len(tpl.Parametros) != 2 || tpl.Parametros[1].Valor != "123" {
		t.Errorf("envio à Meta = %+v, quero o template com os 2 parâmetros na ordem", tpl)
	}
}

func TestEnviarTemplate_MesmaChaveEnviaUmaVezEOutroEscritorioNaoEnxerga(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa, ana := e.assumidaAgora(t, "5511988887777")
	modelos := modelosFalsos{}
	aprovado := e.novoModelo(t, modelos, "aprovado")
	c := novoTemplateDeTeste(t, e, modelos)
	c.logar("ana", e, ana)
	corpo := map[string]any{"templateId": aprovado.String(), "variaveis": map[string]string{"1": "M", "2": "1"}, "chaveIdempotencia": novaChave(t, e).String()}
	var ids []any
	for range 2 {
		st, resp := c.template(t, "ana", conversa, corpo)
		if st != http.StatusCreated {
			t.Fatalf("enviar = %d %v", st, resp)
		}
		ids = append(ids, resp["id"])
	}
	if ids[0] != ids[1] || c.meta.quantos() != 1 {
		t.Errorf("mesma chave: ids %v e %d envios, quero o mesmo id e 1 envio", ids, c.meta.quantos())
	}
	outro := novoEscritorio(t, e.pool)
	c.logar("de-fora", outro, outro.atendente(t, "Caio"))
	if st, _ := c.template(t, "de-fora", conversa, corpo); st != http.StatusNotFound {
		t.Errorf("conversa de outro escritório = %d, quero 404", st)
	}
}

func TestEnviarTemplate_BloqueioEErrosDaMeta(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	conversa, ana := e.assumidaAgora(t, "5511988887777")
	modelos := modelosFalsos{}
	aprovado := e.novoModelo(t, modelos, "aprovado")
	c := novoTemplateDeTeste(t, e, modelos)
	c.logar("ana", e, ana)
	pedido := func(extra map[string]any) map[string]any {
		p := map[string]any{"templateId": aprovado.String(), "variaveis": map[string]string{"1": "M", "2": "1"}, "chaveIdempotencia": novaChave(t, e).String()}
		for k, v := range extra {
			p[k] = v
		}
		return p
	}
	if _, err := e.pool.Exec(t.Context(), `UPDATE contatos SET bloqueado_em = now(), bloqueio_motivo = 'pediu_para_parar' WHERE tenant_id = $1`, e.tenant); err != nil {
		t.Fatal(err)
	}
	if st, corpo := c.template(t, "ana", conversa, pedido(nil)); st != http.StatusConflict || !strings.Contains(corpo["title"].(string), "não receber") {
		t.Fatalf("cliente bloqueado = %d %v, quero 409", st, corpo)
	}
	if c.meta.quantos() != 0 {
		t.Fatal("a Meta foi chamada para cliente bloqueado")
	}
	for codigo, trecho := range map[int32]string{132000: "quantidade de variáveis", 132012: "formato", meta.CodigoJanelaFechada: "Janela", meta.CodigoAcessoVencido: "reconecte"} {
		c.meta.erro = &meta.ErroEnvio{Codigo: codigo, Status: http.StatusBadRequest}
		st, corpo := c.template(t, "ana", conversa, pedido(map[string]any{"confirmarBloqueado": true}))
		if st != http.StatusCreated || corpo["status"] != "falhou" || !strings.Contains(corpo["erro"].(string), trecho) {
			t.Errorf("erro %d = %d %v, quero 201 falhou dizendo %q", codigo, st, corpo, trecho)
		}
	}
}
