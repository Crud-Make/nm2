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
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// NomeAssinanteMemoria é a chave de idempotência da entrega de agente_interno.pergunta.v1 ao job de memória.
const NomeAssinanteMemoria = "orquestrador.caco_memoria"

// prazoMemorizar é o teto da chamada ao modelo rápido; a gravação vem depois, sem transação aberta durante a IA.
const prazoMemorizar = 40 * time.Second

// Memorizar é o assinante em job da resposta do Caco (spec 078): o modelo rápido lê a última troca e o que o Caco já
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
	ops, uso, err := extrairMemorias(ctx, n.modelo, falas, lembradas)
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

func ultimaDaPessoa(falas []chat.Fala) string {
	for _, f := range slices.Backward(falas) {
		if !f.DoAgente {
			return f.Texto
		}
	}
	return ""
}

// extrairMemorias chama o modelo rápido com a troca e o que já é lembrado.
func extrairMemorias(ctx context.Context, modelo ia.Modelo, falas []chat.Fala, lembradas []memoriaLida) ([]operacaoDeMemoria, ia.Uso, error) {
	ctx, cancelar := context.WithTimeout(ctx, prazoMemorizar)
	defer cancelar()
	var b strings.Builder
	b.WriteString("## Já lembrado\n")
	for _, m := range lembradas {
		fmt.Fprintf(&b, "- id=%s %s %s\n", m.ID, m.etiqueta(), m.Texto)
	}
	b.WriteString("\n## Última troca\n")
	for _, f := range falas {
		quem := "Pessoa"
		if f.DoAgente {
			quem = "Caco"
		}
		fmt.Fprintf(&b, "%s: %s\n", quem, f.Texto)
	}
	resp, err := modelo.Conversar(ctx, ia.Pedido{Modelo: ia.ModeloRapido, Estavel: instrucoesDaMemoria, MaxTokens: 4096, Esforco: ia.EsforcoBaixo,
		// 1024 truncava: o raciocínio comia o teto e o JSON saía cortado ("unexpected end of JSON input")

		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: b.String()}}})
	if err != nil {
		return nil, resp.Uso, fmt.Errorf("modelo da memória: %w", err)
	}
	ops, err := lerOperacoes(resp.Texto)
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
		donos, err := equipe.UmaVez(ctx, c, func() ([]string, error) { return n.gravarPedida(ctx, a.pedido, a.quem, a.conversa, c.Entrada) })
		if errors.Is(err, errNadaALembrar) {
			return equipe.Recusar(ctx, c.Nome, a.pedido.TenantID, "Não guardei: não achei na fala da pessoa o que lembrar, e o que veio da internet não vira memória. Diga isso.")
		}
		return equipe.Devolver(ctx, c.Nome, a.pedido.TenantID, map[string]any{"guardado": true, "de": donos}, err, "Não consegui guardar agora; diga que não guardou.")
	}
}

// gravarPedida grava o que a pessoa pediu pela mesma porta do job e diz de quem ficou cada memória.
func (n *Memorias) gravarPedida(ctx context.Context, p db.PedidosAgenteInterno, quem sessao.Identidade, conversa []ia.Mensagem, entrada json.RawMessage) ([]string, error) {
	lembradas, err := memoriasDoContexto(ctx, n.pool, quem, p.ClienteID, ultimaFala(conversa), memoriasNoContexto)
	if err != nil {
		return nil, err
	}
	ops, err := n.operacoesPedidas(ctx, p, lembradas, entrada)
	if err != nil {
		return nil, err
	}
	if ops, err = n.conferirOperacoes(ctx, quem, p.ConversaID, p.MensagemID, p.ClienteID, lembradas, ops); err != nil {
		return nil, err
	}
	if len(ops) == 0 {
		return nil, errNadaALembrar
	}
	donos := make([]string, 0, len(ops))
	for _, o := range ops {
		if err := n.aplicarMemoria(ctx, p.TenantID, quem.UsuarioID, p.MensagemID, o); err != nil {
			return nil, err
		}
		donos = append(donos, donoDaOperacao(o, lembradas))
	}
	if err := (feitas{db.New(n.pool), p.TenantID, p.ID}).Gravar(ctx, marcaLembrou, json.RawMessage("true")); err != nil {
		slog.ErrorContext(ctx, "caco.marca_lembrou", "tenant_id", p.TenantID.String(), "erro", err) // já gravou: só o job pode repetir
	}
	return donos, nil
}

// operacoesPedidas lê a entrada da ferramenta. Na conversa que já leu a internet, o texto do modelo pode ser da página: aí
// vale só a leitura do que a pessoa disse, como no job (spec 107, item 12).
func (n *Memorias) operacoesPedidas(ctx context.Context, p db.PedidosAgenteInterno, lembradas []memoriaLida, entrada json.RawMessage) ([]operacaoDeMemoria, error) {
	daInternet, err := trocaLeuInternet(ctx, n.pool, p.TenantID, p.ConversaID, p.MensagemID)
	if err != nil {
		return nil, err
	}
	if daInternet {
		falas, err := falasParaMemoria(ctx, n.pool, p.TenantID, p.ConversaID, p.MensagemID)
		if err != nil {
			return nil, err
		}
		ops, uso, err := extrairMemorias(ctx, n.modelo, falas, lembradas)
		n.teto.somarDe(ctx, p.TenantID, "memoria_caco", uso.CustoCentavos)
		return ops, err
	}
	var e struct {
		operacaoDeMemoria
		Substitui string `json:"substitui"`
	}
	if err := json.Unmarshal(entrada, &e); err != nil {
		return nil, fmt.Errorf("ler o pedido de lembrar: %w", err)
	}
	o := e.operacaoDeMemoria
	o.Acao, o.ID, o.Texto = "lembrar", "", strings.TrimSpace(o.Texto)
	if !tiposDeMemoria[o.Tipo] || o.Texto == "" || utf8.RuneCountInString(o.Texto) > textoMaxMemoria {
		return nil, errNadaALembrar
	}
	if i := slices.IndexFunc(lembradas, func(m memoriaLida) bool { return m.Texto == o.Texto || m.Texto == e.Substitui }); i >= 0 {
		o.Acao, o.ID = "atualizar", lembradas[i].ID
	}
	return []operacaoDeMemoria{o}, nil
}

// donoDaOperacao é de quem a memória ficou depois de conferida, para a resposta dizer quem a recebe.
func donoDaOperacao(o operacaoDeMemoria, lembradas []memoriaLida) string {
	switch {
	case o.clienteID.Valid:
		return "cliente"
	case o.Escritorio || slices.ContainsFunc(lembradas, func(m memoriaLida) bool { return m.ID == o.ID && m.DoEscritorio }):
		return "escritório"
	}
	return "pessoa"
}
