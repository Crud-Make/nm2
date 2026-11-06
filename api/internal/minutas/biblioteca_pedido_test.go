package minutas

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// bibliotecaItemIds no pedido (spec 056, item 21): só documento ou peça pronta que a pessoa vê; o texto entra no
// contexto como documento do processo, com a mesma tarja.

// itemDocumento grava no escritório uma pasta do usuário com um documento da Biblioteca e devolve o item.
func (e ambiente) itemDocumento(t *testing.T, esc escritorio, estado, texto string) pgtype.UUID {
	t.Helper()
	return e.uuid(t, `WITH ar AS (INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256, estado,
			texto, criado_por) VALUES ($1, 'biblioteca', 'peca.pdf', 'application/pdf', 1, uuidv7()::text, $2, $3, $4)
			RETURNING id),
		pa AS (INSERT INTO biblioteca_pastas (tenant_id, dono_id, nome, chave_idempotencia)
			VALUES ($1, $4, uuidv7()::text, uuidv7()) RETURNING id)
		INSERT INTO biblioteca_itens (tenant_id, pasta_id, tipo, nome, arquivo_id, dono_id, chave_idempotencia)
		SELECT $1, pa.id, 'peca', 'Peça pronta', ar.id, $4, uuidv7() FROM pa, ar RETURNING id`,
		esc.tenant, estado, texto, esc.usuario)
}

func (e ambiente) pedirComBiblioteca(t *testing.T, itens ...pgtype.UUID) *http.Response {
	t.Helper()
	ids := make([]string, 0, len(itens))
	for _, i := range itens {
		ids = append(ids, i.String())
	}
	corpo, _ := json.Marshal(map[string]any{"contatoId": e.a.contato.String(), "titulo": "Petição inicial",
		"instrucao": "Ação de cobrança", "bibliotecaItemIds": ids, "chaveIdempotencia": novaChave(t)})
	return e.chamar(t, http.MethodPost, "/v1/minutas", "sessao-a", string(corpo)).Result()
}

// Dado um item de outro escritório, de outro advogado sem compartilhamento ou ainda extraindo, quando pedido, então
// 404, 404 e 409.
func TestBibliotecaNoPedidoSoItemVisivelEPronto(t *testing.T) {
	e := novoAmbiente(t)
	colega := e.colega(t)
	doColega := e.itemDocumento(t, escritorio{tenant: e.a.tenant, usuario: colega}, arqPronto, "texto")
	casos := []struct {
		nome  string
		item  pgtype.UUID
		quero int
	}{
		{"outro tenant", e.itemDocumento(t, e.b, arqPronto, "texto"), http.StatusNotFound},
		{"sem compartilhamento", doColega, http.StatusNotFound},
		{"extraindo", e.itemDocumento(t, e.a, arqExtraindo, ""), http.StatusConflict},
	}
	for _, c := range casos {
		resp := e.pedirComBiblioteca(t, c.item)
		_ = resp.Body.Close()
		if resp.StatusCode != c.quero {
			t.Errorf("%s = %d, quero %d", c.nome, resp.StatusCode, c.quero)
		}
	}
}

// Dado uma peça pronta da Biblioteca com o CPF do cliente, quando a minuta é gerada, então o texto vai à IA e o CPF
// não (mesma tarja do documento do processo).
func TestBibliotecaNoContextoComATarja(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	item := e.itemDocumento(t, e.a, arqPronto, "Cláusula penal de dez por cento. Devedor CPF "+cpfCliente+".")
	resp := e.pedirComBiblioteca(t, item, item) // regressão: o repetido não derruba a geração
	var m Minuta
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil || resp.StatusCode != http.StatusAccepted {
		t.Fatalf("pedir = %d %v", resp.StatusCode, err)
	}
	_ = resp.Body.Close()
	e.gerar(t, m.ID)
	var levou bool
	for _, p := range e.falso.Pedidos() {
		tudo := p.Estavel + p.Volatil + p.Mensagens[0].Texto
		if strings.Contains(tudo, cpfCliente) {
			t.Errorf("CPF do documento da Biblioteca chegou à IA")
		}
		levou = levou || strings.Contains(tudo, "Cláusula penal de dez por cento")
	}
	if !levou {
		t.Errorf("o texto da Biblioteca não entrou no contexto")
	}
}
