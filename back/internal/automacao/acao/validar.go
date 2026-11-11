package acao

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// ErrInvalida é a ação recusada ao salvar a regra; vira 422 com o campo e o motivo.
type ErrInvalida struct{ Campo, Motivo string }

func (e *ErrInvalida) Error() string { return e.Campo + ": " + e.Motivo }

// Validar confere a ação ao salvar a regra: campos do tipo, template aprovado e destino do escritório.
func (e *Executor) Validar(ctx context.Context, tenantID pgtype.UUID, a Config) error {
	switch a.Tipo {
	case MandarMensagem:
		return e.validarMensagem(ctx, tenantID, a)
	case PorEtiqueta:
		return validarEtiquetas(a.Etiquetas)
	case DeixarNota:
		return exigirTexto("nota", a.Nota, 2000)
	case PassarHumano:
		return exigirTexto("motivo", a.Motivo, 200)
	case AvisarSistema:
		return e.validarDestino(ctx, tenantID, a.DestinoID)
	case MudarStatus, DefinirResponsavel, DefinirPrioridade, Comentar, MoverLista, PorTag, TirarTag, Triar, MandarParaSprintAtual:
		return e.validarDeTarefa(ctx, tenantID, a)
	}
	return &ErrInvalida{"tipo", "ação desconhecida"}
}

func (e *Executor) validarMensagem(ctx context.Context, tenantID pgtype.UUID, a Config) error {
	if err := exigirTexto("texto", a.Texto, 2000); err != nil {
		return err
	}
	if !a.TemplateID.Valid {
		return &ErrInvalida{"templateId", "escolha o template que sai fora da janela de 24 horas"}
	}
	m, err := e.conversas.Modelo(ctx, tenantID, a.TemplateID)
	if errors.Is(err, conversa.ErrModeloNaoEncontrado) {
		return &ErrInvalida{"templateId", "template não encontrado"}
	}
	if err != nil {
		return fmt.Errorf("buscar template: %w", err)
	}
	if motivo := recusaDoTemplate(m, nil); motivo != "" {
		return &ErrInvalida{"templateId", Frase(motivo)}
	}
	return nil
}

func validarEtiquetas(etiquetas []string) error {
	if len(etiquetas) == 0 || len(etiquetas) > 10 {
		return &ErrInvalida{"etiquetas", "escolha de 1 a 10 etiquetas"}
	}
	for _, et := range etiquetas { // 40: o limite da etiqueta na conversa (spec 012), menor que o do contrato
		if err := exigirTexto("etiquetas", et, 40); err != nil {
			return err
		}
	}
	return nil
}

func (e *Executor) validarDestino(ctx context.Context, tenantID, destinoID pgtype.UUID) error {
	if !destinoID.Valid {
		return &ErrInvalida{"destinoId", "escolha o sistema a avisar"}
	}
	existe, err := webhook.ExisteDestino(ctx, e.pool, tenantID, destinoID)
	if err != nil {
		return err
	}
	if !existe {
		return &ErrInvalida{"destinoId", "sistema a avisar não encontrado"}
	}
	return nil
}

func exigirTexto(campo, valor string, limite int) error {
	if n := utf8.RuneCountInString(strings.TrimSpace(valor)); n == 0 || n > limite {
		return &ErrInvalida{campo, fmt.Sprintf("preencha com até %d caracteres", limite)}
	}
	return nil
}
