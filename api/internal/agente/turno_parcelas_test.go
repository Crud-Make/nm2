package agente

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 038-D: consultar_parcelas lê só as parcelas em aberto do cliente da conversa, depois do CPF confirmado.

// honorarioDe cria um honorário de três parcelas para o contato (uma paga, duas abertas) e, se pedido, um cancelado.
func (c *cenario) honorarioDe(t *testing.T, tenant, contatoID pgtype.UUID, situacao string) {
	t.Helper()
	_, err := c.pool.Exec(t.Context(), `
		WITH h AS (INSERT INTO honorarios (tenant_id, contato_id, descricao, valor_total_centavos, forma, situacao)
		           VALUES ($1, $2, 'Observação sigilosa', 450000, 'parcelado', $3) RETURNING id)
		INSERT INTO parcelas_honorario (tenant_id, honorario_id, numero, valor_centavos, vencimento, situacao, pago_em)
		SELECT $1, h.id, v.n, 150000, current_date + v.dias, v.sit, CASE WHEN v.sit = 'paga' THEN now() END
		FROM h, (VALUES (1, -40, 'paga'), (2, -10, 'aberta'), (3, 20, 'aberta')) AS v (n, dias, sit)`,
		tenant, contatoID, situacao)
	if err != nil {
		t.Fatalf("criar honorário: %v", err)
	}
}

// comCPF dá CPF ao contato e, se confirmado, confirma na conversa; bloqueado trava o dia.
func (c *cenario) comCPF(t *testing.T, conv pgtype.UUID, confirmado, bloqueado bool) {
	t.Helper()
	_, err := c.pool.Exec(t.Context(), `
		WITH cv AS (UPDATE conversas SET
		              cpf_confirmado_ate = CASE WHEN $2 THEN now() + interval '1 day' END,
		              cpf_bloqueado_ate = CASE WHEN $3 THEN now() + interval '1 day' END
		            WHERE id = $1 RETURNING tenant_id, contato_id)
		UPDATE contatos ct SET cpf_hash = decode(repeat('ab', 32), 'hex'), cpf_final = '47'
		FROM cv WHERE ct.tenant_id = cv.tenant_id AND ct.id = cv.contato_id`, conv, confirmado, bloqueado)
	if err != nil {
		t.Fatalf("dar cpf: %v", err)
	}
}

func TestParcelas_SoAsAbertasDoCliente(t *testing.T) {
	c := novoCenario(t)
	conv := c.receber(t, "5511900440001", "quanto falta pagar?")
	c.comCPF(t, conv, true, false)
	c.honorarioDe(t, c.tenant, c.contatoDa(t, conv), "ativo")
	c.honorarioDe(t, c.tenant, c.contatoDa(t, conv), "cancelado")
	vizinho := c.receber(t, "5511900440002", "oi")
	c.honorarioDe(t, c.tenant, c.contatoDa(t, vizinho), "ativo")
	r := c.ferramenta(t, &execucao{tenant: c.tenant, conv: conv}, ferramentaParcelas, `{}`)
	var itens []struct{ Parcela, Valor, Vencimento, Situacao string }
	if err := json.Unmarshal([]byte(r.Conteudo), &itens); r.Erro || err != nil || len(itens) != 2 {
		t.Fatalf("parcelas = %+v (%s), quero as 2 abertas do honorário ativo", r, r.Conteudo)
	}
	if itens[0].Parcela != "2 de 3" || itens[0].Valor != "R$ 1.500,00" || !strings.HasPrefix(itens[0].Situacao, "venceu em") {
		t.Errorf("primeira = %+v, quero a vencida 2 de 3", itens[0])
	}
	var crus []map[string]any
	if err := json.Unmarshal([]byte(r.Conteudo), &crus); err != nil {
		t.Fatal(err)
	}
	for _, item := range crus {
		if len(item) != 4 || item["parcela"] == nil || item["valor"] == nil || item["vencimento"] == nil || item["situacao"] == nil {
			t.Errorf("item = %v, quero só parcela, valor, vencimento e situacao", item)
		}
	}
	if strings.Contains(r.Conteudo, "sigilosa") {
		t.Errorf("a descrição do honorário vai ao modelo: %s", r.Conteudo)
	}
}

func TestParcelas_TravaDoCPFEOutroTenant(t *testing.T) {
	c := novoCenario(t)
	semConfirmar := c.receber(t, "5511900440003", "oi")
	c.comCPF(t, semConfirmar, false, false)
	c.honorarioDe(t, c.tenant, c.contatoDa(t, semConfirmar), "ativo")
	nenhuma := c.receber(t, "5511900440004", "oi")
	c.comCPF(t, nenhuma, true, false)
	if r := c.ferramenta(t, &execucao{tenant: c.tenant, conv: semConfirmar}, ferramentaParcelas, `{}`); r.Conteudo != parcelasPedirCPF {
		t.Errorf("sem confirmar: %+v, quero pedir o CPF", r)
	}
	if r := c.ferramenta(t, &execucao{tenant: c.tenant, conv: nenhuma}, ferramentaParcelas, `{}`); r.Conteudo != parcelasNenhuma {
		t.Errorf("sem parcela: %+v", r)
	}
	if r := c.ferramenta(t, &execucao{tenant: c.tenant, conv: semConfirmar, ensaio: true}, ferramentaParcelas, `{}`); r.Conteudo != parcelasNoEnsaio {
		t.Errorf("ensaio: %+v", r)
	}
	outro := novoCenario(t)
	if r := c.ferramenta(t, &execucao{tenant: outro.tenant, conv: nenhuma}, ferramentaParcelas, `{}`); r.Conteudo != parcelasSemConversa {
		t.Errorf("tenant B na conversa de A: %+v, quero recusa sem ler", r)
	}
	semCPF := c.receber(t, "5511900440005", "oi")
	if r := c.ferramenta(t, &execucao{tenant: c.tenant, conv: semCPF}, ferramentaParcelas, `{}`); r.Conteudo != passada {
		t.Errorf("sem CPF no cadastro: %+v, quero passar", r)
	}
	if at, m := c.atendimento(t, semCPF); at != "aguardando_humano" || m != fimParcelasSemCPF.texto {
		t.Errorf("atendimento = %s (%s)", at, m)
	}
}
