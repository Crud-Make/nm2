package atendimento

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrRecusada é a ação aceita que não pode mais ser feita (papel, janela, conversa); a mensagem diz o porquê.
var ErrRecusada = errors.New("ação recusada")

// ExecutarAcao roda a ação aceita com a identidade de quem aceitou: valida e confere o papel de novo e chama o
// caso de uso do módulo dono. Devolve a frase de confirmação.
func (a *Agente) ExecutarAcao(ctx context.Context, quem sessao.Identidade, ac equipe.Acao) (string, error) {
	var d dados
	if err := json.Unmarshal(ac.Dados, &d); err != nil {
		return "", fmt.Errorf("ler dados da ação %s: %w", ac.Tipo, err)
	}
	resumo, err := a.conferir(ctx, quem, ac.Tipo, &d)
	if errors.Is(err, errSemPermissao) {
		return "", fmt.Errorf("%w: isso não dá para fazer com o seu acesso; peça a alguém da equipe", ErrRecusada)
	}
	if r, ok := errors.AsType[recusa](err); ok {
		return "", fmt.Errorf("%w: %s", ErrRecusada, string(r))
	}
	if err != nil {
		return "", err
	}
	if err := a.executar(ctx, quem, ac.Tipo, d); err != nil {
		return "", fmt.Errorf("executar %s: %w", ac.Tipo, err)
	}
	return "Feito. " + resumo, nil
}

func (a *Agente) executar(ctx context.Context, quem sessao.Identidade, tipo string, d dados) error {
	alvo := d.ConversaID
	if tipo == TipoAutomacao {
		alvo = d.AutomacaoID
	}
	var id pgtype.UUID
	if err := id.Scan(alvo); err != nil {
		return err
	}
	switch tipo {
	case TipoEtiqueta:
		return a.etiquetar(ctx, quem.TenantID, id, d)
	case TipoNota:
		return pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
			_, err := conversa.CriarNota(ctx, tx, quem.TenantID, id, quem.UsuarioID, d.Texto)
			return err
		})
	case TipoMensagem:
		var chave pgtype.UUID
		if err := chave.Scan(d.Chave); err != nil {
			return err
		}
		_, err := a.envio.Enviar(ctx, conversa.Pedido{TenantID: quem.TenantID, ConversaID: id, UsuarioID: quem.UsuarioID,
			Chave: chave, Texto: d.Texto})
		return err
	case TipoAutomacao:
		if d.Ligar {
			_, err := a.automacoes.Ligar(ctx, quem.TenantID, quem.UsuarioID, id)
			return err
		}
		_, err := a.automacoes.Pausar(ctx, quem.TenantID, quem.UsuarioID, id)
		return err
	}
	return fmt.Errorf("tipo de ação desconhecido: %q", tipo)
}

// etiquetar aplica o pôr e tirar sobre as etiquetas de agora: a rota troca a lista inteira.
func (a *Agente) etiquetar(ctx context.Context, tenant, id pgtype.UUID, d dados) error {
	c, err := conversa.VerConversa(ctx, a.pool, tenant, id)
	if err != nil {
		return err
	}
	lista := slices.DeleteFunc(slices.Clone(c.Etiquetas), func(e string) bool { return slices.Contains(d.Remover, e) })
	for _, e := range d.Adicionar {
		if !slices.Contains(lista, e) {
			lista = append(lista, e)
		}
	}
	_, err = conversa.DefinirEtiquetas(ctx, a.pool, tenant, id, lista)
	return err
}
