package automacao

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao/acao"
	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
)

// Limites do contrato (EntradaAutomacao).
const (
	maxCondicoes = 10
	maxAcoes     = 10
	maxValor     = 200
)

var (
	operadores = []string{"e", "nao_e", "contem"}
	direcoes   = []string{"do_cliente", "da_equipe", "qualquer"}
)

// CamposDoGatilho são os campos de condição que o motor preenche para o gatilho: canal, origem e etiquetas vêm da
// conversa; o texto, só da mensagem recebida. A tela oferece só estes (item 3).
func CamposDoGatilho(g gatilho.Gatilho) []string {
	campos := []string{"canal", "origem", "etiquetas"}
	if g == gatilho.MensagemRecebida {
		campos = append(campos, "texto_mensagem")
	}
	return campos
}

// formaValida confere o formato do contrato; fora dele é 400.
func formaValida(e Entrada) bool {
	n := utf8.RuneCountInString(e.Nome)
	return n >= 1 && n <= 80 && gatilho.Valido(e.Gatilho) && len(e.Condicoes) <= maxCondicoes &&
		len(e.Acoes) >= 1 && len(e.Acoes) <= maxAcoes
}

// validar recusa a regra que o motor não saberia rodar (422): condição incompleta, configuração que não é do gatilho,
// ação que o pacote acao recusa. Nada é descartado em silêncio (item 2).
func (m *Modulo) validar(ctx context.Context, tenantID pgtype.UUID, e Entrada, cfg ConfigGatilho) error {
	if err := validarConfig(gatilho.Gatilho(e.Gatilho), cfg); err != nil {
		return err
	}
	for i, c := range e.Condicoes {
		if motivo := motivoDaCondicao(gatilho.Gatilho(e.Gatilho), c); motivo != "" {
			return &InvalidaError{Motivo: fmt.Sprintf("Condição %d: %s", i+1, motivo)}
		}
	}
	for i, a := range e.Acoes {
		err := m.acoes.Validar(ctx, tenantID, a)
		if invalida, ok := errors.AsType[*acao.ErrInvalida](err); ok {
			return &InvalidaError{Motivo: rotuloDoCampo(invalida.Campo, i) + invalida.Motivo}
		}
		if err != nil {
			return fmt.Errorf("validar ação %d: %w", i+1, err)
		}
	}
	return nil
}

// rotuloDoCampo começa o title do 422 pela palavra que a tela usa para achar o campo (template, destino).
func rotuloDoCampo(campo string, i int) string {
	switch campo {
	case "templateId":
		return "Template: "
	case "destinoId":
		return "Destino: "
	}
	return fmt.Sprintf("Ação %d: ", i+1)
}

func validarConfig(g gatilho.Gatilho, c ConfigGatilho) error {
	if g == gatilho.SemResposta {
		if c.Horas < 1 || c.Horas > 8760 || !slices.Contains(direcoes, c.Direcao) || c.FonteID.Valid {
			return &InvalidaError{Motivo: "Sem resposta pede horas (1 a 8760) e de quem se espera a resposta"}
		}
		return nil
	}
	if c.Horas != 0 || c.Direcao != "" {
		return &InvalidaError{Motivo: "Horas e direção são só do gatilho sem resposta"}
	}
	if c.FonteID.Valid && g != gatilho.LeadRecebido {
		return &InvalidaError{Motivo: "A fonte filtra só o gatilho lead novo"}
	}
	return nil
}

// motivoDaCondicao diz o que falta na condição; vazio é condição válida.
func motivoDaCondicao(g gatilho.Gatilho, c Condicao) string {
	switch {
	case c.Campo == "" || c.Operador == "" || strings.TrimSpace(c.Valor) == "":
		return "falta campo, operador ou valor"
	case !slices.Contains(CamposDoGatilho(g), c.Campo):
		return "o campo " + c.Campo + " não existe para este gatilho"
	case !slices.Contains(operadores, c.Operador):
		return "operador desconhecido"
	case utf8.RuneCountInString(c.Valor) > maxValor:
		return "valor acima de 200 caracteres"
	}
	return ""
}
