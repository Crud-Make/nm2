package orquestrador

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// De que cliente é a conversa e a memória (spec 108): quem decide é o código, pelo nome citado ou pela pasta aberta;
// nunca um id escrito pelo modelo.

// clienteDe acha o cliente de que o texto fala: o do nome citado e, sem nome nenhum, a pasta aberta. Nome que serve a mais
// de um cliente (e a pasta não desempata) ou nomes de clientes diferentes não identificam ninguém. citou diz se havia nome
// inteiro: o curto identifica, mas não troca o cliente da pasta aberta (spec 116, item 7).
func clienteDe(ctx context.Context, b db.DBTX, tenant, pasta pgtype.UUID, texto string, equipe controladoria.NomesDaEquipe) (id pgtype.UUID, citou bool, err error) {
	citados, err := controladoria.ClientesCitados(ctx, b, tenant, texto, equipe)
	if err != nil {
		return id, false, fmt.Errorf("cliente da memória: %w", err)
	}
	if len(citados) == 0 || citados[0].Curto && pasta.Valid {
		return pasta, false, nil
	}
	citou = !citados[0].Curto
	for i, c := range citados {
		este := c.IDs[0]
		if slices.Contains(c.IDs, pasta) {
			este = pasta
		} else if len(c.IDs) > 1 {
			return pgtype.UUID{}, citou, nil
		}
		if i > 0 && este != id {
			return pgtype.UUID{}, citou, nil
		}
		id = este
	}
	return id, citou, nil
}

// agoraDoCliente devolve o cliente que a pessoa disse ser o da memória dela, pelo nome inteiro; a que já dizia ficou com ela por vir
// de dado privado e não sai (spec 116, item 8).
func (n *Memorias) agoraDoCliente(ctx context.Context, tenant, cliente pgtype.UUID, citou bool, m memoriaLida) (pgtype.UUID, error) {
	if !citou {
		return pgtype.UUID{}, nil
	}
	_, dizia, err := clienteDe(ctx, n.pool, tenant, pgtype.UUID{}, m.Texto, nil)
	if err != nil || dizia {
		return pgtype.UUID{}, err
	}
	return cliente, nil
}

// anotarCliente grava no pedido o cliente de que a pergunta fala, para a resposta, o job da memória e a avaliação usarem o
// mesmo. A pergunta de continuação ("e o que decidimos com ela?") e o nome curto valem pela forma completa, que traz o nome
// já dito. Falha não derruba a resposta: segue sem memória de cliente.
func (a *pergunta) anotarCliente(ctx context.Context) pgtype.UUID {
	fala := ultimaFala(a.conversa)
	id, citou, err := clienteDe(ctx, a.pool, a.pedido.TenantID, a.cliente, fala, a.pessoas.Equipe)
	if err == nil && !citou && a.escolha.completa != "" { // as duas juntas: uma pode mostrar que o nome curto da outra é de outra pessoa
		id, _, err = clienteDe(ctx, a.pool, a.pedido.TenantID, a.cliente, fala+"\n.\n"+a.escolha.completa, a.pessoas.Equipe)
	}
	if err == nil && id.Valid {
		id, err = db.New(a.pool).AnotarClienteDoPedido(ctx, db.AnotarClienteDoPedidoParams{TenantID: a.pedido.TenantID, ID: a.pedido.ID, ClienteID: id})
	}
	if err != nil {
		logFalha(ctx, a.pedido, "cliente da pergunta", err)
		return pgtype.UUID{}
	}
	return id
}

func ultimaFala(conversa []ia.Mensagem) string {
	if len(conversa) == 0 {
		return ""
	}
	return conversa[len(conversa)-1].Texto
}

// donoSemCliente vai ao modelo no lugar do dono: ele diria que guardou para o cliente (spec 116, item 8).
const donoSemCliente = "pessoa, porque não deu para saber de que cliente ela fala: diga isso, pergunte o nome completo dele e não diga que guardou para o cliente"

// avisoDaSenha acompanha o dono quando a pessoa disse uma senha (spec 116, item 18).
const avisoDaSenha = "; a senha dita não foi guardada: diga que senha não fica na sua memória"

// avisoDoTravado acompanha o dono quando a memória é de cliente travado e quem pediu não a recebe de volta (spec 116, item 19).
const avisoDoTravado = ", mas ele está com o processamento travado e só a direção recebe a memória dele: diga isso"

// avisoDaAntiga acompanha a correção que ficou só com a pessoa: a memória do cliente ou do escritório não mudou (spec 116, item 29).
const avisoDaAntiga = "a antiga, do cliente ou do escritório, continua valendo para os outros: diga isso"

// dizerGuardada é o que a resposta diz da memória gravada: o texto, de quem ficou e o que a pessoa precisa saber.
func dizerGuardada(o operacaoDeMemoria, lembradas []memoriaLida, travados []pgtype.UUID) equipe.MemoriaGuardada {
	g := equipe.MemoriaGuardada{Texto: o.Texto, De: donoDaOperacao(o, lembradas)}
	if slices.Contains(travados, o.clienteID) {
		g.De += avisoDoTravado
	}
	if o.antigaFica {
		g.Aviso = avisoDaAntiga
	}
	if strings.Contains(o.Texto, segredo.Marca) {
		g.De += avisoDaSenha
	}
	if i := slices.IndexFunc(lembradas, func(m memoriaLida) bool { return m.ID == o.ID }); g.Texto == "" && i >= 0 {
		g.Texto = lembradas[i].Texto // esquecer só traz o id
	}
	return g
}

// donoDaOperacao é de quem a memória ficou depois de conferida, para a resposta dizer quem a recebe.
func donoDaOperacao(o operacaoDeMemoria, lembradas []memoriaLida) string {
	switch {
	case o.Acao == "esquecer":
		return "esquecida"
	case o.semCliente:
		return donoSemCliente
	case o.clienteID.Valid:
		return "cliente"
	case o.Escritorio || slices.ContainsFunc(lembradas, func(m memoriaLida) bool { return m.ID == o.ID && m.DoEscritorio }):
		return "escritório"
	}
	return "pessoa"
}
