package orquestrador

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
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

// antigaDoCliente acha a memória do cliente que a correção de uma resposta substitui (spec 116, item 29): a única que a resposta trouxe
// inteira. Vazio = nenhuma, ou na dúvida: duas, uma palavra sozinha, ou a correção é de outra parte da resposta.
func antigaDoCliente(ctx context.Context, b db.DBTX, quem sessao.Identidade, cliente pgtype.UUID, disse, certa string) (id pgtype.UUID, err error) {
	ms, err := memoriasDoContexto(ctx, b, quem, cliente, "", memoriasNoContexto)
	if err != nil {
		return id, err
	}
	ms = slices.DeleteFunc(ms, func(m memoriaLida) bool {
		dela := queContam(m.Texto, m.Cliente)
		return m.ClienteID != cliente || !tiposDeMemoria[m.Tipo] || len(dela) == 0 || !contem(queContam(disse, m.Cliente), dela)
	})
	if len(ms) != 1 {
		return id, nil
	}
	dela, correcao := queContam(ms[0].Texto, ms[0].Cliente), queContam(certa, ms[0].Cliente)
	deOutraParte := temAlguma(correcao, queContam(disse, ms[0].Cliente)) && !temAlguma(correcao, dela) || !conhecimento.SobreARegra(disse, certa, ms[0].Texto)
	if deOutraParte || len(dela) == 1 && !reNumeros.MatchString(dela[0]) {
		return id, nil
	}
	return id, id.Scan(ms[0].ID)
}

var reNumeros = regexp.MustCompile(`\d+`)

// queContam são os números do texto, sem a unidade ("14h" e "14 horas" dão 14), e as palavras de quatro letras ou mais, fora as do nome
// do cliente.
func queContam(texto, nome string) (ps []string) {
	doNome, antes := tarefa.Palavras(nome), ""
	for _, p := range tarefa.Palavras(texto) {
		unidade := antes != "" && reNumeros.FindString(antes) == antes
		if numeros := reNumeros.FindAllString(p, -1); numeros != nil {
			ps = append(ps, numeros...)
		} else if len(p) > 3 && !unidade && !slices.Contains(doNome, p) {
			ps = append(ps, p)
		}
		antes = p
	}
	return ps
}

func temAlguma(ps, outras []string) bool {
	return slices.ContainsFunc(ps, func(p string) bool { return slices.Contains(outras, p) })
}

func contem(ps, todas []string) bool {
	return !slices.ContainsFunc(todas, func(p string) bool { return !slices.Contains(ps, p) })
}

// anotarCliente grava no pedido o cliente de que a pergunta fala, para a resposta, o job da memória e a avaliação usarem o
// mesmo. A pergunta de continuação ("e o que decidimos com ela?") e o nome curto valem pela forma completa, que traz o nome
// já dito. Falha não derruba a resposta: segue sem memória de cliente. Nome de mais de um cliente deixa o aviso em a.homonimos.
func (a *pergunta) anotarCliente(ctx context.Context) pgtype.UUID {
	fala := ultimaFala(a.conversa)
	id, citou, err := clienteDe(ctx, a.pool, a.pedido.TenantID, a.cliente, fala, a.pessoas.Equipe)
	if err == nil && !citou && a.escolha.completa != "" { // as duas juntas: uma pode mostrar que o nome curto da outra é de outra pessoa
		fala += "\n.\n" + a.escolha.completa
		id, _, err = clienteDe(ctx, a.pool, a.pedido.TenantID, a.cliente, fala, a.pessoas.Equipe)
	}
	switch {
	case err == nil && id.Valid:
		id, err = db.New(a.pool).AnotarClienteDoPedido(ctx, db.AnotarClienteDoPedidoParams{TenantID: a.pedido.TenantID, ID: a.pedido.ID, ClienteID: id})
	case err == nil:
		a.homonimos, err = avisoDeHomonimos(ctx, a.pool, a.quem, fala, a.pessoas.Equipe)
	}
	if err != nil {
		logFalha(ctx, a.pedido, "cliente da pergunta", err)
		return pgtype.UUID{}
	}
	return id
}

// nomeDeMaisDeUm não traz o que as anotações dizem nem de qual cliente são. Quem já disse nome e sobrenome não tem mais o que dizer:
// recebe a regra geral com a ressalva, e a pasta aberta é o que desempata (spec 117).
const nomeDeMaisDeUm = "\n\n## Falta saber de qual cliente se fala\n" +
	"O sistema conferiu: o nome dito na conversa é de mais de um cliente do escritório, e há anotação sobre cliente com esse nome (combinado ou " +
	"preferência) que pode mudar como, quando ou com quem tratar com ele. Ela só vem quando se sabe qual é o cliente.\n" +
	"- Se a pessoa só disse o primeiro nome, a regra geral do material do escritório pode não valer para ele, então não a dê como resposta: diga que " +
	"há mais de um cliente com esse nome e pergunte o nome completo.\n" +
	"- Se ela já disse nome e sobrenome, ou você já perguntou o nome completo nesta conversa, não pergunte o nome de novo: dê a regra geral, avise que " +
	"pode haver exceção anotada para um dos clientes com esse nome, sem dizer de qual, e peça que ela pergunte de novo com a pasta do cliente aberta.\n" +
	"Isto só vale para combinado e preferência. O que as ferramentas mostram (audiência, prazo, tarefa, responsável) você responde normalmente, de todos " +
	"os clientes com esse nome, dizendo qual é de quem.\n"

// avisoDeHomonimos é o que vai a quem responde quando o nome dito serve a mais de um cliente e algum deles tem memória que quem
// pergunta pode ver. A que ele não pode ver não muda nada: nem a existência dela aparece.
func avisoDeHomonimos(ctx context.Context, b db.DBTX, quem sessao.Identidade, texto string, equipe controladoria.NomesDaEquipe) (string, error) {
	citados, err := controladoria.ClientesCitados(ctx, b, quem.TenantID, texto, equipe)
	if err != nil {
		return "", fmt.Errorf("homônimos: %w", err)
	}
	var ids []pgtype.UUID
	for _, c := range citados {
		if len(c.IDs) > 1 {
			ids = append(ids, c.IDs...)
		}
	}
	if len(ids) == 0 {
		return "", nil
	}
	vistas, err := soVisiveis(ctx, b, quem, 1, func(pagina, pular int32) ([]string, error) {
		return db.New(b).TextosDasMemoriasDeClientes(ctx, db.TextosDasMemoriasDeClientesParams{TenantID: quem.TenantID, Clientes: ids,
			Direcao: quem.Papel.Alcanca(sessao.Admin), Limite: pagina, Pular: pular})
	}, func(t string) string { return t })
	if err != nil {
		return "", fmt.Errorf("memórias dos homônimos: %w", err)
	}
	if len(vistas) == 0 {
		return "", nil
	}
	return nomeDeMaisDeUm, nil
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
