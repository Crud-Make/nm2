package minutas

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ErrLoteNaoAnalise é a planilha pedida de um lote que não é de análise: vira 409.
var ErrLoteNaoAnalise = errors.New("minutas: o lote não é de análise")

// bomUTF8 faz o Excel em pt-BR abrir o CSV como UTF-8 (decisão 024).
const bomUTF8 = "\ufeff"

// situacaoLinha é a última coluna da planilha, como o advogado lê.
var situacaoLinha = map[string]string{EstadoGerando: "Gerando", EstadoPronta: "Pronta", EstadoFalhou: "Falhou"}

// ExportarPlanilhaLote exporta a tabela da análise em lote em CSV: Contato;<colunas>;Situação (decisão 024).
func (m *Modulo) ExportarPlanilhaLote(ctx context.Context, q Quem, id pgtype.UUID) ([]byte, error) {
	l, err := m.VerLote(ctx, q, id)
	if err != nil {
		return nil, err
	}
	if l.Tipo != TipoLoteAnalise {
		return nil, ErrLoteNaoAnalise
	}
	return planilhaCSV(l.Colunas, l.Linhas)
}

// planilhaCSV escreve o CSV UTF-8 com BOM e ';', com cada célula protegida contra fórmula.
func planilhaCSV(colunas []string, linhas []LinhaLote) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(bomUTF8)
	w := csv.NewWriter(&b)
	w.Comma, w.UseCRLF = ';', true
	registro := append(append([]string{"Contato"}, colunas...), "Situação")
	if err := w.Write(protegerCelulas(registro)); err != nil {
		return nil, fmt.Errorf("escrever cabeçalho da planilha: %w", err)
	}
	for _, l := range linhas {
		registro = registro[:0]
		registro = append(registro, l.ContatoNome)
		for _, c := range colunas {
			registro = append(registro, l.Valores[c])
		}
		situacao := situacaoLinha[l.Estado]
		if l.Motivo != "" && (l.Estado == EstadoFalhou || l.Motivo == motivoSigilosa) {
			situacao += ": " + l.Motivo
		}
		if err := w.Write(protegerCelulas(append(registro, situacao))); err != nil {
			return nil, fmt.Errorf("escrever linha da planilha: %w", err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("fechar planilha: %w", err)
	}
	return b.Bytes(), nil
}

// protegerCelulas põe ' na frente da célula que começa com =, +, -, @, tab ou CR (injeção de fórmula, decisão 024).
func protegerCelulas(celulas []string) []string {
	for i, c := range celulas {
		if c != "" && strings.ContainsRune("=+-@\t\r", rune(c[0])) {
			celulas[i] = "'" + c
		}
	}
	return celulas
}

func (m *Modulo) planilhaLoteHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	csv, err := m.ExportarPlanilhaLote(r.Context(), quemDe(r), id)
	switch {
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "lote nao encontrado")
	case errors.Is(err, ErrLoteNaoAnalise):
		problemaComDetalhe(w, http.StatusConflict, "lote nao e de analise", "so o lote de analise tem planilha")
	case err != nil:
		responderErro(w, r, "planilha do lote", err)
	default:
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="analise-lote-`+id.String()+`.csv"`)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(csv) // o cliente que caiu no meio não tem a quem avisar
	}
}
