package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"github.com/Crud-Make/nm2/api/internal/agente/leis"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// falasDoHistorico é quanto da conversa o agente lê (spec 057, Fluxo item 2).
const falasDoHistorico = 6

// maxRunasFala corta a fala longa do histórico (documento colado, resposta extensa) para o prompt não pesar.
const maxRunasFala = 1500

// maxRunasPergunta é o teto da pergunta de agora, que vai inteira: umas 15 páginas, cerca de 10 mil tokens. O chat aceita
// 100 mil caracteres, mas a pergunta volta ao modelo a cada passo das ferramentas (até 6) dentro do prazoDoAgente.
const maxRunasPergunta = 40000

// prazoRetomar é quanto o job repetido espera antes de dar por perdida a tentativa anterior (passa o prazo do agente).
const prazoRetomar = 2 * time.Minute

var (
	errEventoSemIDs      = errors.New("evento sem conversaId, mensagemId ou usuarioId")
	errPedidoEmAndamento = errors.New("pedido do agente interno ainda sem resposta")
)

// saida é o que o pedido vira: o texto da resposta, a proposta ou a tarefa criada e a auditoria.
type saida struct {
	dominio, resultado, texto string
	ferramentas               []string
	custo                     float64
	proposta                  *equipe.PropostaNova
	acao                      *equipe.Acao
	tarefa                    pgtype.UUID
	entrada                   string // voz ou texto, só para a medição (spec 063)
}

// Responder é o assinante em job de chat.pergunta_ao_agente.v1: o mesmo evento duas vezes responde uma vez só
// (idempotência por mensagem_id); falha do provedor responde que não deu e não repete. "confirma" ou "cancela" com
// proposta aberta decide o cartão sem chamar o modelo (spec 063).
func (n *Interno) Responder(ctx context.Context, r eventos.Recebido) error {
	params := db.CriarPedidoInternoParams{TenantID: r.TenantID, UsuarioID: r.Dados.ID("usuarioId"),
		ConversaID: r.Dados.ID("conversaId"), MensagemID: r.Dados.ID("mensagemId")}
	if !params.UsuarioID.Valid || !params.ConversaID.Valid || !params.MensagemID.Valid {
		return river.JobCancel(fmt.Errorf("evento %s: %w", r.ID.String(), errEventoSemIDs))
	}
	pedido, err := db.New(n.pool).CriarPedidoInterno(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return n.retomar(ctx, r, params.MensagemID)
	}
	if err != nil {
		return fmt.Errorf("criar pedido do agente interno: %w", err)
	}
	return n.processar(ctx, pedido, r)
}

// processar responde o pedido aberto. Job interrompido (shutdown, prazo do job) não grava falha: devolve o erro e o
// River repete; só na última tentativa a falha vira resposta.
func (n *Interno) processar(ctx context.Context, pedido db.PedidosAgenteInterno, r eventos.Recebido) error {
	suspenso, err := agente.CacoSuspenso(ctx, n.pool, pedido.TenantID)
	var s saida
	ok := false
	if err == nil && !suspenso {
		s, ok = n.comando(ctx, pedido)
	}
	switch {
	case err != nil: // sem saber se está suspenso, não age (o freio de emergência falha fechado)
		logFalha(ctx, pedido, "suspensao", err)
		s = saida{resultado: resultadoFalhou, texto: textoFalhou}
	case suspenso: // spec 092: sem modelo nem ferramenta enquanto a administração mantém o Caco suspenso
		s = saida{resultado: resultadoRespondeu, texto: agente.TextoCacoSuspenso}
	case ok:
	case n.teto.Estourado(ctx, r.TenantID):
		s = saida{resultado: resultadoFalhou, texto: textoSemLimite}
	default:
		feito := feitas{q: db.New(n.pool), tenant: pedido.TenantID, pedido: pedido.ID}         // job repetido não escreve de novo
		reg := registro{q: db.New(n.pool), tenant: pedido.TenantID, usuario: pedido.UsuarioID} // spec 089, item 7
		s = n.decidir(equipe.ComRegistro(equipe.ComFeitas(ctx, feito), reg.gravar), pedido, r.Dados.ID("clienteId"))
		if s.custo > 0 {
			n.teto.Somar(ctx, r.TenantID, s.custo)
		}
	}
	if err := ctx.Err(); err != nil && !eventos.UltimaTentativa(ctx) {
		return fmt.Errorf("agente interno interrompido: %w", err)
	}
	s.entrada = r.Dados["entrada"]
	return n.fechar(ctx, pedido, s)
}

// retomar trata o job repetido: pedido já respondido não faz nada (sem resposta duplicada); o que ficou aberto (o job
// caiu antes de responder) espera o prazo da tentativa anterior e processa a pergunta de novo.
func (n *Interno) retomar(ctx context.Context, r eventos.Recebido, mensagem pgtype.UUID) error {
	p, err := db.New(n.pool).BuscarPedidoInterno(ctx, db.BuscarPedidoInternoParams{TenantID: r.TenantID, MensagemID: mensagem})
	if err != nil {
		return fmt.Errorf("buscar pedido do agente interno: %w", err)
	}
	if p.Resultado.Valid {
		slog.InfoContext(ctx, "agente_interno.repetido", "tenant_id", r.TenantID.String(), "pedido_id", p.ID.String())
		return nil
	}
	if time.Since(p.CriadaEm.Time) < prazoRetomar && !eventos.UltimaTentativa(ctx) {
		return errPedidoEmAndamento // o River tenta de novo depois do prazo
	}
	return n.processar(ctx, p, r)
}

// decidir lê a conversa e a responde, tudo dentro do prazoDoAgente; pergunta acima do teto avisa que só o começo foi lido.
func (n *Interno) decidir(ctx context.Context, p db.PedidosAgenteInterno, cliente pgtype.UUID) saida {
	ctx, cancelar := context.WithTimeout(ctx, prazoDoAgente)
	defer cancelar()
	falas, err := chat.Historico(ctx, n.pool, p.TenantID, p.ConversaID, p.MensagemID, falasDoHistorico)
	if err != nil {
		logFalha(ctx, p, "historico", err)
		return saida{resultado: resultadoFalhou, texto: textoFalhou}
	}
	s := n.responderConversa(ctx, p, cliente, mensagensDe(falas))
	if n := len(falas); n > 0 && s.resultado != resultadoFalhou && utf8.RuneCountInString(falas[n-1].Texto) > maxRunasPergunta {
		s.texto = textoPerguntaCortada + "\n\n" + s.texto
	}
	return s
}

// responderConversa classifica e chama o agente do domínio; nenhum erro sobe: vira falhou.
func (n *Interno) responderConversa(ctx context.Context, p db.PedidosAgenteInterno, cliente pgtype.UUID, conversa []ia.Mensagem) saida {
	falhou := saida{resultado: resultadoFalhou, texto: textoFalhou}
	quem, err := n.pessoas.Identidade(ctx, p.TenantID, p.UsuarioID) // antes da prévia do acervo: o papel decide a fonte da direção
	if err != nil {
		logFalha(ctx, p, "identidade", err)
		return falhou
	}
	acervoPronto, reformularAcervo := n.anteciparAcervo(ctx, quem, cliente, conversa)
	base, cancelarBase := n.anteciparBase(ctx, quem, conversa)
	defer cancelarBase()
	leitura := &equipe.Leitura{} // o que esta pergunta leu, para conferir as citações da resposta (spec 109, item 8)
	ctx = equipe.ComLeitura(ctx, leitura)
	registros := n.registrosLigado(ctx, p.TenantID)
	if registros {
		ctx = acervo.ComConsultaEstruturada(ctx)
	}
	inicio := time.Now()
	e, uso, err := classificar(ctx, n.modelo, conversa, registros, n.coordena)
	logDuracao(ctx, p, "classificar", inicio)
	dominio := n.areaDe(e.dominio, conversa)
	if dominio != dominioAcervo { // cada reformulação vai só para a busca que a área usa (spec 104)
		reformularAcervo("", nil)
	} else {
		reformularAcervo(e.completa, e.buscas)
	}
	falhou.custo = uso.CustoCentavos
	if err != nil {
		logFalha(ctx, p, "classificar", err)
		falhou.texto = textoDaFalha(err)
		return falhou
	}
	// de que cliente é a memória que entra (spec 108)
	p.ClienteID = n.anotarCliente(ctx, p, cliente, conversa, e.completa)
	esperarInternet := n.pesquisarInternet(ctx, p, dominio, e, conversa) // corre junto com a busca na base
	material := base(ctx, p, dominio, e.buscas)
	internet := esperarInternet().comLinksDe(append(textosDe(conversa), material)...)
	falhou.custo += internet.custo
	equipe.Leu(ctx, ia.Chamada{Nome: acervo.ConsultarAcervo.Nome}, ia.Resultado{Conteudo: material})
	if len(internet.fontes) > 0 {
		equipe.Leu(ctx, ia.Chamada{Nome: ferramentaDaInternet}, ia.Resultado{Conteudo: internet.bloco})
	}
	if dominio == dominioNenhum { // fora dos domínios: chat livre com a memória do escritório
		s := n.conversaLivre(n.comParcial(ctx, p, internet.parcial), p, quem, conversa, material+internet.bloco, falhou.custo, !internet.saiu)
		s = s.conferida(conversa, leitura)
		return internet.aplicar(s, time.Now())
	}
	identidade, err := agente.IdentidadePublicada(ctx, n.pool, p.TenantID)
	if err != nil {
		logFalha(ctx, p, "identidade do escritorio", err)
		return falhou
	}
	identidade += n.blocoDoContexto(ctx, p, quem, conversa) // o que o Caco lembra para a pergunta (spec 078)
	pe := equipe.Pedido{Quem: quem, Mensagens: conversa, Agora: time.Now(), Identidade: identidade, ClienteID: cliente, Base: material + internet.bloco}
	var responder func(context.Context, equipe.Pedido) (equipe.Resposta, error)
	principal := n.principalDe(e.principal, registros)
	switch {
	case dominio == dominioCoord:
		responder = n.coordenar(p, principal, registros, e.acao)
	case dominio == dominioAcervo && acervoPronto != nil:
		responder = acervoPronto
	default:
		responder = n.agente(dominio).ResponderEquipe
	}
	inicio = time.Now()
	pt := n.portao(ctx, p.TenantID, dominio) // nível e suspensão no despacho de toda ferramenta (spec 092)
	if cliente.Valid {
		pt.Cliente = cliente.String()
	}
	// página da internet não aciona gravação (spec 107, item 5); ação pedida junto de outras áreas sai em cartão (spec 111)
	pt.SoPropoe = internet.saiu || e.acao
	resp, err := responder(equipe.ComPortao(n.comParcial(ctx, p, internet.parcial), pt), pe)
	if resp.Acao == nil && pt.Proposta != nil {
		resp.Acao = pt.Proposta
	}
	logDuracao(ctx, p, "responder_"+dominio, inicio)
	if err != nil {
		logFalha(ctx, p, "responder", err)
	}
	s := n.semCartaoDeCaso(ctx, p, saidaDoDominio(resp, err))
	s.dominio, s.ferramentas, s.custo = dominio, resp.Ferramentas, falhou.custo+resp.Uso.CustoCentavos
	if vazio := acervoVazio(s, dominio); vazio != "" && len(internet.fontes) > 0 { // o acervo não responde sem trecho seu
		s = n.conversaLivre(n.comParcial(ctx, p, internet.parcial), p, quem, conversa, vazio+internet.bloco, s.custo, false)
		s.dominio, s.ferramentas = dominio, resp.Ferramentas
		s = s.conferida(conversa, leitura)
	}
	if dominio == dominioCoord || dominio == dominioLeis || dominio == dominioJurisp {
		s = s.conferida(conversa, leitura)
	}
	s = internet.comLinksDe(linksPossiveis(leitura)...).aplicar(s, time.Now())
	s.dominio = dominioGravado(dominio, principal)
	return s
}

// acervoVazio é o bloco que diz a quem responde pela internet o que houve com a base: consultada sem achar nada ou fora
// do ar; vazio quando o acervo respondeu.
func acervoVazio(s saida, dominio string) string {
	switch {
	case dominio != dominioAcervo || s.resultado != resultadoRespondeu:
		return ""
	case strings.HasPrefix(s.texto, acervo.SemAcervo):
		return tituloDaBase + "A base do escritório foi consultada e não trouxe nada para a pergunta; diga isso."
	case s.texto == acervo.SemBusca:
		return blocoBaseFalhou
	}
	return ""
}

// areaDe troca o domínio do classificador pelo que vai responder: a conversa livre que cita lei responde pelo texto oficial
// (spec 080), e o domínio sem agente ligado cai na conversa livre.
func (n *Interno) areaDe(dominio string, conversa []ia.Mensagem) string {
	if dominio == dominioNenhum && len(conversa) > 0 && leis.CitaLei.MatchString(conversa[len(conversa)-1].Texto) {
		dominio = dominioLeis
	}
	if dominio != dominioCoord && n.agente(dominio) == nil {
		return dominioNenhum
	}
	return dominio
}

// saidaDoDominio vê primeiro o que o agente gravou ou propôs: tarefa criada ou cartão valem mesmo com erro do modelo,
// com texto fixo quando o dele não veio.
func saidaDoDominio(resp equipe.Resposta, err error) saida {
	texto := resp.Texto
	semTexto := err != nil || strings.TrimSpace(texto) == ""
	switch {
	case resp.TarefaCriada.Valid:
		if semTexto {
			texto = textoCriou
		}
		return saida{resultado: resultadoCriou, texto: texto, tarefa: resp.TarefaCriada}
	case resp.Acao != nil:
		if semTexto {
			texto = textoAcao
		}
		return saida{resultado: resultadoPropos, texto: texto, acao: resp.Acao}
	case resp.Proposta != nil:
		if semTexto {
			texto = textoPropos
		}
		return saida{resultado: resultadoPropos, texto: texto, proposta: resp.Proposta}
	case semTexto:
		return saida{resultado: resultadoFalhou, texto: textoDaFalha(err)}
	}
	return saida{resultado: resultadoRespondeu, texto: texto}
}

// semCreditoProvedor é como o ia escreve a falta de crédito no texto de ErrChaveRecusada.
const semCreditoProvedor = "status 402"

// textoDaFalha diz a causa quando ela é a chave do provedor; o resto é passageiro e pede para tentar de novo.
func textoDaFalha(err error) string {
	switch {
	case !errors.Is(err, ia.ErrChaveRecusada):
		return textoFalhou
	case strings.Contains(err.Error(), semCreditoProvedor):
		return textoSemCredito
	default:
		return textoSemChave
	}
}

// mensagensDe passa as falas para o formato do modelo: começa pela pessoa e junta falas seguidas do mesmo lado.
func mensagensDe(falas []chat.Fala) []ia.Mensagem {
	var out []ia.Mensagem
	for i, f := range falas {
		teto := maxRunasFala
		if i == len(falas)-1 && !f.DoAgente { // a pergunta de agora vai inteira
			teto = maxRunasPergunta
		}
		f.Texto = cortarFala(f, teto)
		if strings.TrimSpace(f.Texto) == "" { // anexo sem legenda: a IA recusa mensagem vazia
			continue
		}
		papel := ia.PapelUsuario
		if f.DoAgente {
			papel = ia.PapelAssistente
		}
		switch {
		case len(out) == 0 && papel == ia.PapelAssistente:
		case len(out) > 0 && out[len(out)-1].Papel == papel:
			out[len(out)-1].Texto += "\n" + f.Texto
		default:
			out = append(out, ia.Mensagem{Papel: papel, Texto: f.Texto})
		}
	}
	return out
}

// cortarFala corta a fala acima do teto, mas mantém o rodapé das fontes da resposta do agente: sem ele, o modelo via a própria
// resposta sem fonte e a punha em dúvida.
func cortarFala(f chat.Fala, teto int) string {
	corpo, rodape := f.Texto, ""
	if i := strings.LastIndex(corpo, equipe.RodapeFontes); f.DoAgente && i >= 0 {
		corpo, rodape = corpo[:i], corpo[i:]
	}
	if r := []rune(corpo); len(r) > teto {
		corpo = string(r[:teto]) + "…\n\n"
	}
	return strings.TrimRight(corpo+rodape, "\n")
}

// antecipador é o agente do acervo que começa a busca antes de saber o domínio.
type antecipador interface {
	Antecipar(ctx context.Context, quem sessao.Identidade, pasta pgtype.UUID, pergunta string) func(context.Context, equipe.Pedido) (equipe.Resposta, error)
}

// anteciparAcervo roda a busca do acervo em paralelo com o classificador (a busca é barata, o modelo não);
// nil quando o acervo não antecipa ou a conversa está vazia. A busca espera reformular, que se chama uma vez (spec 104).
func (n *Interno) anteciparAcervo(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, conversa []ia.Mensagem) (responder func(context.Context, equipe.Pedido) (equipe.Resposta, error), reformular func(completa string, buscas []string)) {
	ctx, r := conhecimento.ComReformulacao(ctx, len(conversa) > 1)
	a, ok := n.agentes.Acervo.(antecipador)
	if !ok || len(conversa) == 0 {
		return nil, r.Entregar
	}
	return a.Antecipar(ctx, quem, cliente, conversa[len(conversa)-1].Texto), r.Entregar
}
