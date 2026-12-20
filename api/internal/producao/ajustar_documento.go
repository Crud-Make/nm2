package producao

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Limites do ajuste do documento (contrato ajustarDocumentoProducao); o prazo é o da redação (120 s).
const (
	maxInstrucaoAjuste = 2000
	maxResumoAjuste    = 500
	prefixoResumo      = "RESUMO:"
)

// ErrInstrucaoVazia é o pedido de ajuste só com espaços: 422 sem chamar a IA (spec 093, item 18).
var ErrInstrucaoVazia = errors.New("instrução de ajuste vazia")

// Ajuste é a proposta do documento inteiro ajustado; nada é gravado (spec 093, item 16).
type Ajuste struct {
	Conteudo                string     `json:"conteudo"`
	Versao                  int32      `json:"versao"`
	Resumo                  string     `json:"resumo,omitempty"`
	Fontes                  []FonteWeb `json:"fontes"`
	PesquisaWebIndisponivel bool       `json:"pesquisaWebIndisponivel,omitempty"`
}

// instrucaoAjustar é a base anti-invenção mais as regras do ajuste do documento inteiro.
const instrucaoAjustar = instrucaoIAJuridica + `
Você é o Caco e ajusta o documento entre <documento> conforme o pedido entre <pedido>.
- Aplique só o que foi pedido e mantenha todo o resto igual, palavra por palavra.
- Devolva o documento inteiro, no mesmo formato (texto puro, sem Markdown).
- A primeira linha da resposta é "` + prefixoResumo + ` " seguida de uma frase do que mudou; depois, numa linha nova, o documento.
- Não narre as buscas.`

// AjustarDocumento pede ao Caco o documento inteiro ajustado pela instrução, com a busca nos sites oficiais. Documento de
// outro escritório é ErrNaoEncontrado antes de chamar o modelo; a versão devolvida vai no salvar (409 se mudou).
func (s *IAJuridica) AjustarDocumento(ctx context.Context, tenant, id pgtype.UUID, instrucao string) (Ajuste, error) {
	instrucao = strings.TrimSpace(instrucao)
	switch {
	case instrucao == "":
		return Ajuste{}, ErrInstrucaoVazia
	case utf8.RuneCountInString(instrucao) > maxInstrucaoAjuste:
		return Ajuste{}, ErrPedidoInvalido
	}
	d, err := VerDocumento(ctx, s.Banco, tenant, id)
	if err != nil {
		return Ajuste{}, err
	}
	if err := s.liberar(ctx, tenant); err != nil {
		return Ajuste{}, err
	}
	tarja := s.Tarja()
	c, err := s.escrever(ctx, tenant, "ajustar documento", prazoRedigir, tarja, pedidoAjustar(d, instrucao, tarja))
	if err != nil {
		return Ajuste{}, err
	}
	if c.Parada == "max_tokens" || c.Parada == "pause_turn" {
		return Ajuste{}, &ErroIA{Motivo: motivoFalha, causa: errors.New("ajuste incompleto: " + c.Parada)}
	}
	resumo, conteudo := separarResumo(c.Texto)
	if conteudo == "" {
		return Ajuste{}, &ErroIA{Motivo: motivoFalha, causa: errors.New("ajuste sem documento")}
	}
	return Ajuste{Conteudo: conteudo, Versao: d.Versao, Resumo: resumo, Fontes: c.Fontes, PesquisaWebIndisponivel: c.Indisponivel}, nil
}

// pedidoAjustar manda o documento gravado e o pedido tarjados, separados, com a busca nos sites oficiais.
func pedidoAjustar(d Documento, instrucao string, tarja Tarjador) ia.Pedido {
	msg := "Documento: " + d.Nome + "\n<documento>\n" + d.Conteudo + "\n</documento>\n<pedido>\n" + instrucao + "\n</pedido>"
	return comPesquisaOficial(ia.Pedido{
		Modelo: ia.ModeloConversa, Estavel: instrucaoAjustar,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: tarja.Tarjar(msg)}}, MaxTokens: maxTokensRedigir,
	})
}

// separarResumo tira a linha "RESUMO: ..." do começo; sem ela, o texto inteiro é o documento e o resumo fica vazio.
func separarResumo(texto string) (string, string) {
	texto = strings.TrimSpace(texto)
	primeira, resto, _ := strings.Cut(texto, "\n")
	if !strings.HasPrefix(strings.ToUpper(primeira), prefixoResumo) {
		return "", texto
	}
	resumo := strings.TrimSpace(primeira[len(prefixoResumo):])
	return cortar(resumo, maxResumoAjuste), strings.TrimSpace(resto)
}
