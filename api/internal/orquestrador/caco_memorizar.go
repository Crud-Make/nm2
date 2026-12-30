package orquestrador

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// NomeAssinanteMemoria é a chave de idempotência da entrega de agente_interno.pergunta.v1 ao job de memória.
const NomeAssinanteMemoria = "orquestrador.caco_memoria"

// prazoMemorizar é o teto da chamada ao modelo rápido; a gravação vem depois, sem transação aberta durante a IA.
const prazoMemorizar = 40 * time.Second

// Memorizar é o assinante em job da resposta do Caco (spec 078): o modelo rápido lê o que a pessoa disse e o que o Caco já
// lembra e devolve até 5 operações (lembrar, atualizar a parecida, esquecer). Falha da IA não repete o job; com o Caco
// suspenso (spec 092) não faz nada.
func (n *Memorias) Memorizar(ctx context.Context, r eventos.Recebido) error {
	usuario, conversa, pedido := r.Dados.ID("usuarioId"), r.Dados.ID("conversaId"), r.Dados.ID("pedidoId")
	var resposta pgtype.UUID
	if resposta.Scan(r.Dados["respostaId"]) != nil || !usuario.Valid || !conversa.Valid ||
		r.Dados["resultado"] == resultadoFalhou || n.teto.Estourado(ctx, r.TenantID) {
		return nil
	}
	if pular, err := n.naoMemoriza(ctx, r.TenantID, pedido); err != nil || pular {
		return err
	}
	falas, err := falasParaMemoria(ctx, n.pool, r.TenantID, conversa, resposta)
	if err != nil {
		return err
	}
	quem, err := n.pessoas.Identidade(ctx, r.TenantID, usuario) // o papel decide que memórias a pessoa vê
	if err != nil {
		return fmt.Errorf("identidade para a memória: %w", err)
	}
	cliente, err := db.New(n.pool).ClienteDoPedido(ctx, db.ClienteDoPedidoParams{TenantID: r.TenantID, ID: pedido})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("cliente para a memória: %w", err)
	}
	lembradas, err := memoriasDoContexto(ctx, n.pool, quem, cliente, ultimaDaPessoa(falas), memoriasNoContexto)
	if err != nil {
		return err
	}
	ops, uso, err := extrairMemorias(ctx, n.modelo, falas, cliente, lembradas)
	n.teto.somarDe(ctx, r.TenantID, "memoria_caco", uso.CustoCentavos)
	if err != nil {
		slog.WarnContext(ctx, "caco.memoria_falhou", "tenant_id", r.TenantID.String(), "erro", err)
		return nil
	}
	if ops, err = n.conferirOperacoes(ctx, quem, conversa, resposta, cliente, lembradas, ops); err != nil {
		return err
	}
	for _, o := range ops {
		if err := n.aplicarMemoria(ctx, r.TenantID, usuario, resposta, o); err != nil {
			return err
		}
	}
	slog.InfoContext(ctx, "caco.memorizou", "tenant_id", r.TenantID.String(), "operacoes", len(ops))
	return nil
}

// naoMemoriza diz se o job não lê a troca: Caco suspenso ou memória já gravada pela ferramenta lembrar (spec 115, item 6).
func (n *Memorias) naoMemoriza(ctx context.Context, tenant, pedido pgtype.UUID) (bool, error) {
	if suspenso, err := agente.CacoSuspenso(ctx, n.pool, tenant); err != nil || suspenso {
		return true, err
	}
	_, lembrou, err := feitas{db.New(n.pool), tenant, pedido}.Buscar(ctx, marcaLembrou)
	return lembrou, err
}

// extrairMemorias chama o modelo rápido com a troca e o que já é lembrado; cliente é o da conversa.
func extrairMemorias(ctx context.Context, modelo ia.Modelo, falas []chat.Fala, cliente pgtype.UUID, lembradas []memoriaLida) ([]operacaoDeMemoria, ia.Uso, error) {
	ctx, cancelar := context.WithTimeout(ctx, prazoMemorizar)
	defer cancelar()
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n## Já lembrado\n", equipe.Agora(time.Now()))
	for _, m := range lembradas {
		if m.Cliente = "da conversa"; m.ClienteID != cliente { // nome é dado do cadastro: não entra onde uma ordem escrita nele viraria memória
			m.Cliente = "de outra conversa"
		}
		fmt.Fprintf(&b, "- id=%s %s %s\n", m.ID, m.etiqueta(), m.Texto)
	}
	b.WriteString("\n## O que a pessoa disse\n")
	for _, f := range falas {
		quem, texto := "Pessoa", f.Texto
		if f.DoAgente {
			quem = "Caco"
			texto, _ = ia.Conteudo("resposta do Caco", texto)
		}
		fmt.Fprintf(&b, "%s: %s\n", quem, texto)
	}
	resp, err := modelo.Conversar(ctx, ia.Pedido{Modelo: ia.ModeloRapido, Estavel: instrucoesDaMemoria + "\n\n" + ia.InstrucaoConteudo, MaxTokens: 4096, Esforco: ia.EsforcoBaixo,
		// 1024 truncava: o raciocínio comia o teto e o JSON saía cortado ("unexpected end of JSON input")

		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: b.String()}}})
	if err != nil {
		return nil, resp.Uso, fmt.Errorf("modelo da memória: %w", err)
	}
	ops, err := lerOperacoes(resp.Texto)
	if reSoPraMim.MatchString(ultimaDaPessoa(falas)) {
		for i := range ops {
			ops[i].Pessoal = true
		}
	}
	return ops, resp.Uso, err
}

// marcaLembrou fica nas escritas feitas do pedido quando a ferramenta lembrar gravou: o job não lê a mesma troca.
const marcaLembrou = "lembrou"

// errNadaALembrar é a chamada sem o que guardar na fala da pessoa.
var errNadaALembrar = errors.New("nada a lembrar")

// lembrar atende a ferramenta (spec 115, item 1); nil quando esta pergunta leu a internet: página não aciona gravação
// (spec 107, item 5).
func (a *pergunta) lembrar() func(context.Context, ia.Chamada) ia.Resultado {
	if a.internet.saiu {
		return nil
	}
	n := NovasMemorias(a.pool, a.modelo, a.teto, a.pessoas)
	return func(ctx context.Context, c ia.Chamada) ia.Resultado {
		c.Entrada = json.RawMessage("{}") // a entrada do modelo não vale: uma leitura das falas por pedido
		donos, err := equipe.UmaVez(ctx, c, func() ([]string, error) { return n.gravarPedida(ctx, a.pedido, a.quem) })
		if errors.Is(err, errNadaALembrar) {
			return equipe.Recusar(ctx, c.Nome, a.pedido.TenantID, "Não guardei: a pessoa não pediu nem contou nada a lembrar nas falas dela; o que está em documento, cadastro, ferramenta ou internet não vira memória. Diga que não guardou.")
		}
		dados := map[string]any{"guardado": true, "de": donos}
		if err == nil && equipe.Lembrou(ctx) {
			dados["cartao"] = "o cartão montado antes não sai: não fale dele"
		}
		return equipe.Devolver(ctx, c.Nome, a.pedido.TenantID, dados, err, "Não consegui guardar agora; diga que não guardou.")
	}
}

// gravarPedida grava o que a pessoa pediu pela mesma porta do job e diz de quem ficou cada memória. Quem lê o que guardar é
// extrairMemorias, só das falas: o que o modelo escreveu na chamada pode ser ordem de um documento (spec 115, item 16).
func (n *Memorias) gravarPedida(ctx context.Context, p db.PedidosAgenteInterno, quem sessao.Identidade) ([]string, error) {
	falas, err := falasParaMemoria(ctx, n.pool, p.TenantID, p.ConversaID, p.MensagemID)
	if err != nil {
		return nil, err
	}
	guardadas, err := n.gravarDasFalas(ctx, quem, p.ConversaID, p.MensagemID, p.ClienteID, falas)
	if err != nil {
		return nil, err
	}
	if len(guardadas) == 0 {
		return nil, errNadaALembrar
	}
	donos := make([]string, len(guardadas))
	for i, g := range guardadas {
		donos[i] = g.De
	}
	if err := (feitas{db.New(n.pool), p.TenantID, p.ID}).Gravar(ctx, marcaLembrou, json.RawMessage("true")); err != nil {
		slog.ErrorContext(ctx, "caco.marca_lembrou", "tenant_id", p.TenantID.String(), "erro", err) // já gravou: só o job pode repetir
	}
	return donos, nil
}

// LembrarDaVoz guarda o que a pessoa pediu na ligação por voz (spec 115, item 6a) pela mesma leitura e conferência do chat;
// falas são as dela, em ordem. A fala da voz não tem pedido registrado, então conta como se o Caco tivesse lido algo privado e
// a memória fica com a pessoa (ficaComAPessoa). Vazio sem erro = nada a lembrar nelas.
func (n *Memorias) LembrarDaVoz(ctx context.Context, quem sessao.Identidade, conversa string, falas []fala.FalaDaSessao) ([]equipe.MemoriaGuardada, error) {
	if n.teto.Estourado(ctx, quem.TenantID) {
		return nil, errors.New("teto de IA do mês")
	}
	var daConversa, ultima pgtype.UUID
	var ditas []chat.Fala
	var texto strings.Builder
	for _, f := range falas {
		// sem o id certo, a conferência não acharia a fala e a memória poderia ir a um cliente ou ao escritório
		if err := ultima.Scan(f.ID); err != nil {
			return nil, fmt.Errorf("id da fala da voz: %w", err)
		}
		ditas = append(ditas, chat.Fala{Texto: f.Texto})
		fmt.Fprintln(&texto, f.Texto)
	}
	if err := daConversa.Scan(conversa); err != nil {
		return nil, fmt.Errorf("id da conversa da voz: %w", err)
	}
	cliente, _, err := clienteDe(ctx, n.pool, quem.TenantID, pgtype.UUID{}, texto.String(), n.pessoas.Equipe)
	if err != nil {
		return nil, err
	}
	return n.gravarDasFalas(ctx, quem, daConversa, ultima, cliente, ditas)
}

// gravarDasFalas lê nas falas o que guardar, confere e grava tudo ou nada: "não guardei" tem de ser verdade. ate é a fala com o
// pedido, que fica como origem; cliente é o da conversa.
func (n *Memorias) gravarDasFalas(ctx context.Context, quem sessao.Identidade, conversa, ate, cliente pgtype.UUID, falas []chat.Fala) ([]equipe.MemoriaGuardada, error) {
	lembradas, err := memoriasDoContexto(ctx, n.pool, quem, cliente, ultimaDaPessoa(falas), memoriasNoContexto)
	if err != nil {
		return nil, err
	}
	ops, uso, err := extrairMemorias(ctx, n.modelo, falas, cliente, lembradas)
	n.teto.somarDe(ctx, quem.TenantID, "memoria_caco", uso.CustoCentavos)
	if err != nil {
		return nil, err
	}
	if ops, err = n.conferirOperacoes(ctx, quem, conversa, ate, cliente, lembradas, ops); err != nil {
		return nil, err
	}
	guardadas := make([]equipe.MemoriaGuardada, 0, len(ops))
	err = eventos.EmTransacao(ctx, n.pool, func(tx pgx.Tx) error {
		for _, o := range ops {
			if o.Acao == acaoRepetir && o.clienteID.Valid {
				// shortcut: volta só a quem pediu por último (item 17); guardar todos os pedidos se dois mandarem lembrar o mesmo
				o.Acao = "atualizar"
			}
			if err := aplicarCom(ctx, db.New(tx), quem.TenantID, quem.UsuarioID, ate, o); err != nil {
				return err
			}
			g := equipe.MemoriaGuardada{Texto: o.Texto, De: donoDaOperacao(o, lembradas)}
			if strings.Contains(o.Texto, segredo.Marca) {
				g.De += avisoDaSenha
			}
			if i := slices.IndexFunc(lembradas, func(m memoriaLida) bool { return m.ID == o.ID }); g.Texto == "" && i >= 0 {
				g.Texto = lembradas[i].Texto // esquecer só traz o id
			}
			guardadas = append(guardadas, g)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("gravar o que a pessoa pediu para lembrar: %w", err)
	}
	return guardadas, nil
}

// donoSemCliente vai ao modelo no lugar do dono: ele diria que guardou para o cliente (spec 116, item 8).
const donoSemCliente = "pessoa, porque não deu para saber de que cliente ela fala: diga isso, pergunte o nome completo dele e não diga que guardou para o cliente"

// avisoDaSenha acompanha o dono quando a pessoa disse uma senha (spec 116, item 18).
const avisoDaSenha = "; a senha dita não foi guardada: diga que senha não fica na sua memória"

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
