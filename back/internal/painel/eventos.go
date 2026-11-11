package painel

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Eventos de medição da spec 049 ("Valor e medição"): só enums, sem dado pessoal.
var (
	EventoAberto        = eventos.Declarar("painel.aberto.v1")
	EventoCartaoClicado = eventos.Declarar("painel.cartao_clicado.v1")
)

// Cartoes são os cartões que a tela pode informar como clicados (enum do contrato).
var Cartoes = map[string]bool{"entrou": true, "comprovantes": true, "contatos_novos": true, "em_atraso": true}

// registrar grava o evento de medição; a chave é a sessão mais o instante, cada abertura conta uma vez.
func registrar(ctx context.Context, b Banco, quem sessao.Identidade, nome eventos.Nome, dados eventos.Dados) error {
	chave := quem.SessaoID.String() + "/" + strconv.FormatInt(time.Now().UnixNano(), 10)
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: nome, Chave: chave, Dados: dados})
	})
	if err != nil {
		return fmt.Errorf("publicar %s: %w", nome, err)
	}
	return nil
}
