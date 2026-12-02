package atendimento

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Tipos de ação do Atendimento (equipe.Acao.Tipo).
const (
	TipoEtiqueta  = "atendimento.etiqueta"
	TipoNota      = "atendimento.nota"
	TipoMensagem  = "atendimento.mensagem_ao_cliente"
	TipoAutomacao = "atendimento.automacao"
)

// tipoDa liga a ferramenta ao tipo da ação; papelDo é o x-papel da rota de origem.
var (
	tipoDa  = map[string]string{ProporEtiqueta.Nome: TipoEtiqueta, ProporNota.Nome: TipoNota, ProporMensagem.Nome: TipoMensagem, ProporAutomacao.Nome: TipoAutomacao}
	papelDo = map[string]sessao.Papel{TipoEtiqueta: sessao.Atendente, TipoNota: sessao.Atendente, TipoMensagem: sessao.Atendente, TipoAutomacao: sessao.Admin}
)

// dados é a entrada da proposta e o Dados da ação; a execução confere tudo de novo.
type dados struct {
	ConversaID  string   `json:"conversaId,omitempty"`
	Contato     string   `json:"contato,omitempty"`
	Adicionar   []string `json:"adicionar,omitempty"`
	Remover     []string `json:"remover,omitempty"`
	Texto       string   `json:"texto,omitempty"`
	Chave       string   `json:"chave,omitempty"` // idempotência do envio: o mesmo aceite não manda duas vezes
	AutomacaoID string   `json:"automacaoId,omitempty"`
	Ligar       bool     `json:"ligar,omitempty"`
}

// recusa é o motivo, para a pessoa, de a ação não poder ser feita; não é falha do sistema.
type recusa string

func (r recusa) Error() string { return string(r) }

var errSemPermissao = errors.New("sem permissão")

// propor valida, confere o papel e resolve a conversa; guarda a ação e nada grava nem envia. Uma por resposta.
func (v *vez) propor(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	if v.acao != nil {
		return equipe.Recusar(ctx, ch.Nome, t, "Já propus uma ação nesta resposta; responda à pessoa.")
	}
	var d dados
	if !ler(ch.Entrada, &d) {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida.")
	}
	tipo := tipoDa[ch.Nome]
	if tipo == TipoMensagem {
		d.Chave = novaChave()
	}
	resumo, err := v.a.conferir(ctx, v.p.Quem, tipo, &d)
	if errors.Is(err, errSemPermissao) {
		return semPermissao(ctx, ch.Nome, t)
	}
	if r, ok := errors.AsType[recusa](err); ok {
		return equipe.Recusar(ctx, ch.Nome, t, string(r))
	}
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui preparar isso agora.")
	}
	b, err := json.Marshal(d)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui preparar isso agora.")
	}
	v.acao = &equipe.Acao{Tipo: tipo, Resumo: resumo, Dados: b}
	return equipe.Devolver(ctx, ch.Nome, t, map[string]any{"proposta": true, "resumo": resumo}, nil, "")
}

// conferir é a validação da proposta e da execução: papel, entrada e alvo; devolve a frase do que será feito.
// Na conversa resolvida pelo nome, d.ConversaID passa a ser o id, para a execução não resolver de novo.
func (a *Agente) conferir(ctx context.Context, quem sessao.Identidade, tipo string, d *dados) (string, error) {
	papel, ok := papelDo[tipo]
	if !ok {
		return "", fmt.Errorf("tipo de ação desconhecido: %q", tipo)
	}
	if !quem.Papel.Alcanca(papel) {
		return "", errSemPermissao
	}
	if tipo == TipoAutomacao {
		return a.conferirAutomacao(ctx, quem.TenantID, d)
	}
	c, err := a.conversaDe(ctx, quem, d)
	if err != nil {
		return "", err
	}
	d.ConversaID, d.Contato = c.ID.String(), ""
	switch tipo {
	case TipoEtiqueta:
		return conferirEtiqueta(c, d)
	case TipoNota:
		return conferirNota(c, d)
	}
	return conferirMensagem(c, quem, d)
}

// conversaDe acha a conversa pelo id ou pelo nome do contato; com mais de uma, pede qual e nunca escolhe.
func (a *Agente) conversaDe(ctx context.Context, quem sessao.Identidade, d *dados) (conversa.Resumo, error) {
	var id pgtype.UUID
	if d.ConversaID != "" {
		if id.Scan(d.ConversaID) != nil {
			return conversa.Resumo{}, recusa("conversaId inválido.")
		}
		c, err := conversa.VerConversa(ctx, a.pool, quem.TenantID, id)
		if errors.Is(err, conversa.ErrNaoEncontrada) {
			return c, recusa(naoAchou)
		}
		return c, err
	}
	if strings.TrimSpace(d.Contato) == "" {
		return conversa.Resumo{}, recusa("Diga de qual conversa: o conversaId ou o nome do contato.")
	}
	pg, err := conversa.ListarConversas(ctx, a.pool, quem.TenantID,
		conversa.Filtro{Aba: conversa.AbaTodas, Busca: d.Contato, UsuarioID: quem.UsuarioID, Limite: 2})
	switch {
	case err != nil:
		return conversa.Resumo{}, fmt.Errorf("listar conversas pelo nome: %w", err)
	case len(pg.Conversas) == 0:
		return conversa.Resumo{}, recusa(naoAchou)
	case len(pg.Conversas) > 1:
		return conversa.Resumo{}, recusa("Há mais de uma conversa com esse nome; pergunte à pessoa qual (liste as conversas).")
	}
	return pg.Conversas[0], nil
}

func conferirEtiqueta(c conversa.Resumo, d *dados) (string, error) {
	if len(d.Adicionar)+len(d.Remover) == 0 {
		return "", recusa("Diga que etiqueta pôr ou tirar.")
	}
	var partes []string
	if len(d.Adicionar) > 0 {
		partes = append(partes, "pôr "+strings.Join(d.Adicionar, ", "))
	}
	if len(d.Remover) > 0 {
		partes = append(partes, "tirar "+strings.Join(d.Remover, ", "))
	}
	return fmt.Sprintf("Etiquetas da conversa com %s: %s.", nomeDe(c), strings.Join(partes, "; ")), nil
}

func conferirNota(c conversa.Resumo, d *dados) (string, error) {
	d.Texto = strings.TrimSpace(d.Texto)
	if d.Texto == "" || len([]rune(d.Texto)) > 4096 {
		return "", recusa("A nota precisa de texto, até 4096 caracteres.")
	}
	return fmt.Sprintf("Deixar nota interna na conversa com %s: “%s”", nomeDe(c), d.Texto), nil
}

// conferirMensagem segue o envio da tela: conversa assumida por quem pede, janela de 24 h aberta, cliente sem bloqueio.
func conferirMensagem(c conversa.Resumo, quem sessao.Identidade, d *dados) (string, error) {
	d.Texto = strings.TrimSpace(d.Texto)
	switch {
	case d.Texto == "" || len([]rune(d.Texto)) > 4096:
		return "", recusa("A mensagem precisa de texto, até 4096 caracteres.")
	case !c.JanelaAbertaAte.After(time.Now()):
		return "", recusa("A janela de 24 h da Meta com esse cliente está fechada: só dá para mandar template aprovado, pela caixa. Nada foi enviado.")
	case c.Atendimento != "humano" || c.AssumidaPor != quem.UsuarioID:
		return "", recusa("Para mandar mensagem, a pessoa precisa assumir a conversa na caixa antes. Nada foi enviado.")
	case c.ClienteBloqueado:
		return "", recusa("Esse cliente pediu para não receber mensagens. Nada foi enviado.")
	}
	return fmt.Sprintf("Enviar a %s (%s) a mensagem: “%s”", nomeDe(c), c.Canal, d.Texto), nil
}

func (a *Agente) conferirAutomacao(ctx context.Context, tenant pgtype.UUID, d *dados) (string, error) {
	rs, err := a.automacoes.Listar(ctx, tenant)
	if err != nil {
		return "", fmt.Errorf("listar automações: %w", err)
	}
	for _, r := range rs {
		if r.ID.String() == d.AutomacaoID {
			if d.Ligar {
				return fmt.Sprintf("Ligar a automação “%s”.", r.Nome), nil
			}
			return fmt.Sprintf("Pausar a automação “%s”.", r.Nome), nil
		}
	}
	return "", recusa("Não achei essa automação.")
}

func nomeDe(c conversa.Resumo) string {
	if c.ContatoNome == "" {
		return "o contato sem nome"
	}
	return c.ContatoNome
}

func novaChave() string {
	var u pgtype.UUID
	_, _ = rand.Read(u.Bytes[:]) // crypto/rand.Read nunca falha (documentação do pacote, Go 1.24+)
	u.Bytes[6], u.Bytes[8] = u.Bytes[6]&0x0f|0x40, u.Bytes[8]&0x3f|0x80
	u.Valid = true
	return u.String()
}
