package main

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// reprocessarAnexos refaz, em ordem, o Guardar dos anexos de arquivo do chat do agente entre de e ate (timestamptz)
// e posta a resposta do agente; usado quando o envio original foi recusado (ex.: nome repetido, 16/12/2026).
func reprocessarAnexos(ctx context.Context, cfg config.Config, de, ate string) error {
	pool, err := banco.Abrir(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	e, err := montarEnvio(cfg, pool)
	if err != nil {
		return err
	}
	m, err := montarModulos(cfg, pool, e)
	if err != nil {
		return err
	}
	ouvido := montarOuvido(cfg, pool, m, e.midias)
	rows, err := pool.Query(ctx, `SELECT a.tenant_id, a.caminho, a.nome_arquivo, me.conversa_id, me.autor_id, u.papel
		FROM chat_anexos a JOIN chat_mensagens me ON me.tenant_id = a.tenant_id AND me.id = a.mensagem_id
		JOIN usuarios u ON u.tenant_id = a.tenant_id AND u.id = me.autor_id
		WHERE a.criado_em BETWEEN $1 AND $2 AND me.tipo = 'arquivo' ORDER BY a.criado_em`, de, ate)
	if err != nil {
		return fmt.Errorf("listar anexos: %w", err)
	}
	type item struct {
		quem              sessao.Identidade
		caminho, conversa pgtype.UUID
		nome              string
	}
	var itens []item
	for rows.Next() {
		var i item
		var caminho string
		if err := rows.Scan(&i.quem.TenantID, &caminho, &i.nome, &i.conversa, &i.quem.UsuarioID, &i.quem.Papel); err != nil {
			return fmt.Errorf("ler anexo: %w", err)
		}
		if err := i.caminho.Scan(caminho); err != nil {
			return fmt.Errorf("caminho do anexo: %w", err)
		}
		itens = append(itens, i)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("listar anexos: %w", err)
	}
	for _, i := range itens {
		dados, err := e.midias.Ler(i.quem.TenantID, i.caminho, 1<<30)
		if err != nil {
			return fmt.Errorf("ler arquivo %s: %w", i.caminho.String(), err)
		}
		arquivo, err := e.midias.GravarParcial(i.quem.TenantID, bytes.NewReader(dados), int64(len(dados)))
		if err != nil {
			return fmt.Errorf("reabrir arquivo %s: %w", i.caminho.String(), err)
		}
		resposta, _ := ouvido.Guardar(ctx, i.quem, pgtype.UUID{}, i.nome, arquivo) // reprocesso sem mensagem nova: sem cartão
		arquivo.Fechar()
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			_, err := chat.ResponderComoAgente(ctx, tx, i.quem.TenantID, i.conversa, resposta, pgtype.UUID{})
			return err
		}); err != nil {
			return fmt.Errorf("responder anexo: %w", err)
		}
		slog.InfoContext(ctx, "reprocessar_anexos", "anexo", i.caminho.String())
	}
	slog.InfoContext(ctx, "reprocessar_anexos.fim", "total", len(itens))
	return nil
}
