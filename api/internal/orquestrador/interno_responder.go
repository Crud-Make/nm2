package orquestrador

import (
	"context"
	"errors"
	"fmt"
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
	aviso                     string // o que a área não consultou: vale também para quem responde no lugar dela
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

// pergunta é o estado de uma pergunta da equipe enquanto o Caco a responde.
type pergunta struct {
	*Interno
	pedido         db.PedidosAgenteInterno
	quem           sessao.Identidade
	cliente        pgtype.UUID // a pasta aberta na tela
	conversa       []ia.Mensagem
	leitura        *equipe.Leitura // o que esta pergunta leu, para conferir as citações da resposta (spec 109, item 8)
	registros      bool            // o domínio registros existe para o escritório
	escolha        escolha
	conta, dominio string // o nome de quem pergunta, só para o modelo, e a área que responde, já trocada pelo areaDe
	material       string // o que a base do escritório trouxe
	internet       pesquisa
	custo          float64 // do classificador e da internet
}

// responderConversa escolhe a área, junta o material e responde; nenhum erro sobe: vira falhou.
func (n *Interno) responderConversa(ctx context.Context, p db.PedidosAgenteInterno, cliente pgtype.UUID, conversa []ia.Mensagem) saida {
	quem, err := n.pessoas.Identidade(ctx, p.TenantID, p.UsuarioID) // antes da prévia do acervo: o papel decide a fonte da direção
	if err != nil {
		logFalha(ctx, p, "identidade", err)
		return saida{resultado: resultadoFalhou, texto: textoFalhou}
	}
	acervoPronto, reformularAcervo := n.anteciparAcervo(ctx, quem, cliente, conversa)
	base, cancelarBase := n.anteciparBase(ctx, quem, conversa)
	defer cancelarBase()
	a := pergunta{Interno: n, pedido: p, quem: quem, conta: n.pessoas.nomeDaConta(ctx, p), cliente: cliente, conversa: conversa, leitura: &equipe.Leitura{}}
	ctx = equipe.ComLeitura(ctx, a.leitura)
	if a.registros = n.registrosLigado(ctx, p.TenantID); a.registros {
		ctx = acervo.ComConsultaEstruturada(ctx)
	}
	if err := a.escolherArea(ctx, reformularAcervo); err != nil && !errors.Is(err, errSemJSON) {
		return saida{resultado: resultadoFalhou, texto: textoDaFalha(err), custo: a.custo}
	}
	a.juntarMaterial(ctx, base)
	if a.dominio == dominioNenhum {
		return a.responderSemArea(ctx, acervoPronto)
	}
	return a.responderPelaArea(ctx, acervoPronto)
}

// escolherArea classifica a pergunta; a reformulação vai só para a busca que a área usa (spec 104).
func (a *pergunta) escolherArea(ctx context.Context, reformularAcervo func(completa string, buscas []string)) error {
	inicio := time.Now()
	e, uso, err := classificar(ctx, a.modelo, a.conversa, a.registros, a.coordena)
	logDuracao(ctx, a.pedido, "classificar", inicio)
	a.escolha, a.dominio, a.custo = e, a.agentes.areaDe(e.dominio, a.conversa), uso.CustoCentavos
	if a.dominio == dominioAcervo || a.podeIrAoAcervo() {
		reformularAcervo(e.completa, e.buscas)
	} else {
		reformularAcervo("", nil)
	}
	if err != nil {
		logFalha(ctx, a.pedido, "classificar", err)
	}
	return err
}

// juntarMaterial acha o cliente de que se fala e traz a base do escritório e a internet, que correm juntas.
func (a *pergunta) juntarMaterial(ctx context.Context, base func(context.Context, db.PedidosAgenteInterno, string, []string) string) {
	// de que cliente é a memória que entra (spec 108)
	a.pedido.ClienteID = anotarCliente(ctx, a.pool, a.pedido, a.cliente, a.conversa, a.escolha.completa)
	esperarInternet := a.navegador().pesquisarInternet(ctx, a.pedido, a.dominio, a.escolha, a.conversa)
	a.material = base(ctx, a.pedido, a.dominio, a.escolha.buscas)
	a.internet = esperarInternet().comLinksDe(append(textosDe(a.conversa), a.material)...)
	a.custo += a.internet.custo
	equipe.Leu(ctx, ia.Chamada{Nome: acervo.ConsultarAcervo.Nome}, ia.Resultado{Conteudo: a.material})
	if len(a.internet.fontes) > 0 {
		equipe.Leu(ctx, ia.Chamada{Nome: ferramentaDaInternet}, ia.Resultado{Conteudo: a.internet.bloco})
	}
}

// responderLivre é a pergunta fora dos domínios: chat livre com a memória do escritório.
func (a *pergunta) responderLivre(ctx context.Context) saida {
	s := a.conversaLivre(a.comParcial(ctx, a.pedido, a.internet.parcial), a.pedido, a.quem, a.conversa, equipe.QuemPergunta(a.conta)+a.material+a.internet.bloco, a.custo, a.lembrar())
	return a.internet.aplicar(s.conferida(a.conversa, a.leitura), time.Now())
}

// responderPelaArea leva a pergunta ao agente da área e confere e completa o que ele trouxe.
func (a *pergunta) responderPelaArea(ctx context.Context, acervoPronto func(context.Context, equipe.Pedido) (equipe.Resposta, error)) saida {
	identidade, err := agente.IdentidadePublicada(ctx, a.pool, a.pedido.TenantID)
	if err != nil {
		logFalha(ctx, a.pedido, "identidade do escritorio", err)
		return saida{resultado: resultadoFalhou, texto: textoFalhou, custo: a.custo}
	}
	identidade += blocoDoContexto(ctx, a.pool, a.pedido, a.quem, a.conversa) // o que o Caco lembra para a pergunta (spec 078)
	pe := equipe.Pedido{Quem: a.quem, Conta: a.conta, Mensagens: a.conversa, Agora: time.Now(), Identidade: identidade, ClienteID: a.cliente, Base: a.material + a.internet.bloco, Lembrar: a.lembrar()}
	principal := a.agentes.principalDe(a.escolha.principal, a.registros)
	resp, err := a.chamarArea(ctx, pe, principal, acervoPronto)
	s := a.semCartaoDeCaso(ctx, a.pedido, saidaDoDominio(resp, err))
	s.dominio, s.ferramentas, s.custo = a.dominio, resp.Ferramentas, a.custo+resp.Uso.CustoCentavos
	if vazio := acervoVazio(s, a.dominio); vazio != "" && len(a.internet.fontes) > 0 { // o acervo não responde sem trecho seu
		s = a.conversaLivre(a.comParcial(ctx, a.pedido, a.internet.parcial), a.pedido, a.quem, a.conversa, equipe.QuemPergunta(a.conta)+vazio+a.internet.bloco, s.custo, nil)
		s.dominio, s.ferramentas, s.texto = a.dominio, resp.Ferramentas, comAviso(resp.Aviso, s.texto)
	}
	s.aviso = resp.Aviso
	s = s.conferida(a.conversa, a.leitura)
	s = a.internet.comLinksDe(linksPossiveis(a.leitura)...).aplicar(s, time.Now())
	s.dominio = dominioGravado(a.dominio, principal)
	return s
}

// chamarArea chama o coordenador, a busca antecipada do acervo ou o agente da área, com o portão de nível e suspensão no
// despacho de toda ferramenta (spec 092).
func (a *pergunta) chamarArea(ctx context.Context, pe equipe.Pedido, principal string, acervoPronto func(context.Context, equipe.Pedido) (equipe.Resposta, error)) (equipe.Resposta, error) {
	var responder func(context.Context, equipe.Pedido) (equipe.Resposta, error)
	switch {
	case a.dominio == dominioCoord:
		responder = a.coordenar(a.pedido, principal, a.registros, a.escolha.acao)
	case a.dominio == dominioAcervo && acervoPronto != nil:
		responder = acervoPronto
	default:
		responder = a.agentes.de(a.dominio).ResponderEquipe
	}
	inicio := time.Now()
	pt := a.portao(ctx, a.pedido.TenantID, a.dominio)
	if a.cliente.Valid {
		pt.Cliente = a.cliente.String()
	}
	// página da internet não aciona gravação (spec 107, item 5); ação pedida junto de outras áreas sai em cartão (spec 111).
	// Ordem para a IA na página deixa a pergunta só para ler; no material do escritório, que volta em toda pergunta parecida, nada grava
	// sem o cartão (spec 092, regra 7).
	pt.SoPropoe = a.internet.saiu || a.escolha.acao || ia.OrdemQueTrava.MatchString(a.material)
	pt.LeuOrdem = ia.OrdemQueTrava.MatchString(a.internet.bloco)
	resp, err := responder(equipe.ComPortao(a.comParcial(ctx, a.pedido, a.internet.parcial), pt), pe)
	if resp.Acao == nil && pt.Proposta != nil {
		resp.Acao = pt.Proposta
	}
	logDuracao(ctx, a.pedido, "responder_"+a.dominio, inicio)
	if err != nil {
		logFalha(ctx, a.pedido, "responder", err)
	}
	return resp, err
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
