package minutas

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// pedirStatus faz o POST com as opções e devolve só o status.
func (e ambiente) pedirStatus(t *testing.T, cookie, chave string, extra map[string]any) int {
	t.Helper()
	corpo := map[string]any{"contatoId": e.a.contato.String(), "titulo": "Petição", "instrucao": "Cobrança",
		"documentoIds": []string{}, "chaveIdempotencia": chave}
	for k, v := range extra {
		corpo[k] = v
	}
	b, _ := json.Marshal(corpo)
	return e.chamar(t, http.MethodPost, "/v1/minutas", cookie, string(b)).Code
}

// Spec 056-A2: chat sem instrução, Planejada fora do modo minuta, origem fora do modo minuta ou de outro contato e
// modo desconhecido → 422; origem de outro tenant ou sigilosa alheia → 404 (o caso de uso, por causa do limite de 10/min).
func TestPedirModoInvalido(t *testing.T) {
	e := novoAmbiente(t)
	chat := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea100", nil)
	var origem, minuta, chatOutro pgtype.UUID
	_ = origem.Scan(chat.ID)
	_ = minuta.Scan(e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea101", nil).ID)
	_ = chatOutro.Scan(e.chatDeOutroContato(t))
	casos := map[string]struct {
		mudar func(*Pedido)
		quero error
	}{
		"chat sem instrução":      {func(p *Pedido) { p.Modo, p.Instrucao = ModoChat, "  " }, ErrPedidoInvalido},
		"chat planejada":          {func(p *Pedido) { p.Modo, p.Planejamento = ModoChat, PlanejamentoPlanejada }, ErrPedidoInvalido},
		"análise planejada":       {func(p *Pedido) { p.Modo, p.Planejamento = ModoAnalise, PlanejamentoPlanejada }, ErrPedidoInvalido},
		"origem no chat":          {func(p *Pedido) { p.Modo, p.OrigemID = ModoChat, origem }, ErrPedidoInvalido},
		"origem na análise":       {func(p *Pedido) { p.Modo, p.OrigemID = ModoAnalise, origem }, ErrPedidoInvalido},
		"modo desconhecido":       {func(p *Pedido) { p.Modo = "parecer" }, ErrPedidoInvalido},
		"origem não é chat":       {func(p *Pedido) { p.OrigemID = minuta }, ErrOrigemInvalida},
		"origem de outro contato": {func(p *Pedido) { p.OrigemID = chatOutro }, ErrOrigemInvalida},
		"origem de outro tenant": {func(p *Pedido) {
			p.TenantID, p.ContatoID, p.CriadaPor, p.OrigemID = e.b.tenant, e.b.contato, e.b.usuario, origem
		}, ErrNaoEncontrada},
	}
	for nome, c := range casos {
		p := Pedido{TenantID: e.a.tenant, ContatoID: e.a.contato, Titulo: "Petição", Instrucao: "Cobrança", DocumentoIDs: []pgtype.UUID{},
			Chave: pgtype.UUID{Bytes: [16]byte{9}, Valid: true}, CriadaPor: e.a.usuario}
		c.mudar(&p)
		if _, err := e.m.Pedir(t.Context(), p); !errors.Is(err, c.quero) {
			t.Errorf("%s = %v, quero %v", nome, err, c.quero)
		}
	}
	if s := e.pedirStatus(t, "sessao-a", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea1ff", map[string]any{"origemId": chatOutro.String()}); s != http.StatusUnprocessableEntity {
		t.Errorf("origem de outro contato = %d, quero 422", s)
	}
	if s := e.pedirStatus(t, "sessao-b", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea1fe", map[string]any{"contatoId": e.b.contato.String(),
		"origemId": chat.ID}); s != http.StatusNotFound {
		t.Errorf("origem de outro tenant = %d, quero 404", s)
	}
	conferirOrigemSigilosaEDescartada(t, e, origem)
}

// conferirOrigemSigilosaEDescartada: a origem sigilosa de outro advogado é 404 (o admin vê); a descartada é 422.
func conferirOrigemSigilosaEDescartada(t *testing.T, e ambiente, origem pgtype.UUID) {
	t.Helper()
	p := Pedido{TenantID: e.a.tenant, ContatoID: e.a.contato, Titulo: "Petição", Instrucao: "Cobrança", DocumentoIDs: []pgtype.UUID{},
		Chave: pgtype.UUID{Bytes: [16]byte{8}, Valid: true}, CriadaPor: e.a.usuario, OrigemID: origem}
	e.exec(t, "UPDATE minutas SET sigilosa = true, criada_por = NULL WHERE id = $1", origem)
	if _, err := e.m.Pedir(t.Context(), p); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("origem sigilosa alheia = %v, quero não encontrada", err)
	}
	e.exec(t, "UPDATE minutas SET estado = 'descartada' WHERE id = $1", origem)
	p.Admin = true
	if _, err := e.m.Pedir(t.Context(), p); !errors.Is(err, ErrOrigemInvalida) {
		t.Errorf("origem descartada (admin) = %v, quero origem inválida", err)
	}
}

// chatDeOutroContato abre um chat no mesmo escritório, de outro cliente.
func (e ambiente) chatDeOutroContato(t *testing.T) string {
	t.Helper()
	c2 := e.uuid(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5511900000009', 'Ana Lima') RETURNING id`, e.a.tenant)
	return e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea102", map[string]any{"contatoId": c2.String()}).ID
}

// Spec 056-A2, Análise: fatos → parecer sem a estrutura, versão 1 com as seções, aviso minuta_pronta e
// minuta.analise.v1 no lugar de minuta.gerada.v1; minuta.pedida.v1 não sai.
func TestAnaliseFatosParecer(t *testing.T) {
	fatos := iateste.Texto("- [NOME_0001] deve aluguéis")
	e := novoAmbiente(t, fatos, iateste.Texto("# Resumo\n\n[NOME_0001] cobra aluguéis.\n\n# Riscos\n\nNenhum."))
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea110", map[string]any{"modo": ModoAnalise, "esforco": EsforcoProfundo})
	if m.Modo != ModoAnalise || m.Estado != EstadoGerando || e.jobsGerar(t) != 1 {
		t.Fatalf("análise = %+v", m)
	}
	e.gerar(t, m.ID)
	pedidos := e.falso.Pedidos()
	if len(pedidos) != 2 || !strings.Contains(pedidos[1].Estavel, "Pontos fortes") || !strings.Contains(pedidos[1].Estavel, "Próximos passos") ||
		pedidos[1].Modelo != ia.ModeloConversa || pedidos[1].Esforco != ia.EsforcoAlto {
		t.Fatalf("pedidos da análise = %d, %+v", len(pedidos), pedidos)
	}
	conferirAnalisePronta(t, e, m.ID)
}

// conferirAnalisePronta: versão 1 com os dados reais, os eventos da análise, o aviso e o .docx.
func conferirAnalisePronta(t *testing.T, e ambiente, id string) {
	t.Helper()
	v := e.ver(t, id)
	if v.Estado != EstadoPronta || v.VersaoAtual != 1 || !strings.Contains(string(v.Conteudo), nomeCliente+" cobra aluguéis") {
		t.Fatalf("análise pronta = %+v", v)
	}
	if e.eventos(t, "minuta.analise.v1", id) != 1 || e.eventos(t, "minuta.gerada.v1", id) != 0 || e.eventos(t, "minuta.pedida.v1", id) != 0 {
		t.Error("eventos da análise errados")
	}
	if e.avisosProntos(t) != 1 {
		t.Error("análise pronta sem aviso minuta_pronta")
	}
	if r := e.chamar(t, http.MethodGet, "/v1/minutas/"+id+"/docx", "sessao-a", ""); r.Code != http.StatusOK {
		t.Errorf("docx da análise = %d", r.Code)
	}
}

// Spec 056-A2, Virar minuta: a minuta com origem em chat leva a "Conversa anterior" (só os pares respondidos) e, em
// análise, a "Análise anterior", tarjadas; minuta.pedida.v1 sai.
func TestMinutaComOrigem(t *testing.T) {
	passos := append([]iateste.Passo{iateste.Texto("[NOME_0001] tem 15 dias para contestar.")}, redacao("# Peça")...)
	passos = append(passos, iateste.Texto("- fatos"), iateste.Texto("# Resumo\n\nRisco alto para "+"[NOME_0001]."))
	e := novoAmbiente(t, append(passos, redacao("# Peça 2")...)...)
	chat := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea120", nil)
	e.responderChat(t, chat.ID)
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea121", map[string]any{"origemId": chat.ID})
	if m.OrigemID != chat.ID || e.eventos(t, "minuta.pedida.v1", m.ID) != 1 {
		t.Fatalf("minuta da conversa = %+v", m)
	}
	e.gerar(t, m.ID)
	fatos := e.falso.Pedidos()[1].Mensagens[0].Texto
	if !strings.Contains(fatos, "Conversa anterior") || !strings.Contains(fatos, "[NOME_0001] tem 15 dias") || strings.Contains(fatos, nomeCliente) {
		t.Fatalf("contexto sem a conversa tarjada: %s", fatos)
	}
	analise := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea122", map[string]any{"modo": ModoAnalise})
	e.gerar(t, analise.ID)
	m2 := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea123", map[string]any{"origemId": analise.ID})
	e.gerar(t, m2.ID)
	fatos = e.falso.Pedidos()[6].Mensagens[0].Texto
	if !strings.Contains(fatos, "Análise anterior") || !strings.Contains(fatos, "Risco alto para [NOME_0001]") || strings.Contains(fatos, nomeCliente) {
		t.Fatalf("contexto sem a análise tarjada: %s", fatos)
	}
}
