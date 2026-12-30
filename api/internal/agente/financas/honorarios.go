package financas

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// ConsultarHonorarios é a ferramenta do GET /v1/honorarios (decisão 007: nome e descrição do contrato).
var ConsultarHonorarios = ia.Ferramenta{
	Nivel:     1,
	Nome:      "consultar_honorarios",
	Descricao: "Lê os honorários que os clientes devem ao escritório, com o que venceu, o que ainda vai vencer e o que já foi pago, de um cliente ou de todos os atrasados; só leitura, nunca cobra nem dá baixa",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
		"cliente":{"type":"string","description":"o nome do cliente ou parte dele"},
		"soAtrasados":{"type":"boolean","description":"true traz só quem tem parcela vencida em aberto"}}}`),
}

// consultarHonorarios lê o que os clientes devem ao escritório; sem filtro, os mais novos.
func (a *Agente) consultarHonorarios(ctx context.Context, c ia.Chamada, p equipe.Pedido) ia.Resultado {
	t := p.Quem.TenantID
	var e struct {
		Cliente     string
		SoAtrasados bool
	}
	if json.Unmarshal(c.Entrada, &e) != nil {
		return equipe.Recusar(ctx, c.Nome, t, "Entrada inválida: cliente é o nome ou parte dele; soAtrasados é true ou false.")
	}
	lidos, err := financeiro.LerHonorariosDaEquipe(ctx, a.pool, t, strings.TrimSpace(e.Cliente), e.SoAtrasados, p.Agora)
	onde := "honorários lançados no Financeiro, pelo nome do contato, pelo da pasta do cliente ou pela descrição"
	if e.SoAtrasados {
		onde += "; só os que têm parcela vencida em aberto"
	}
	return equipe.DevolverConteudo(ctx, c.Nome, t, "honorários do escritório", struct {
		Onde string `json:"onde"`
		financeiro.HonorariosDaEquipe
	}{onde, lidos}, err, "Não consegui ler os honorários agora.")
}
