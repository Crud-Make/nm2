package ensino

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ProporAjuste monta o ajuste do manual; nada publica antes do aceite (spec 064).
var ProporAjuste = ia.Ferramenta{
	Nivel:     4,
	Nome:      "propor_ajuste_do_manual",
	Descricao: "Propõe ajustar o manual do atendimento (identidade do escritório): troca trechos exatos e/ou acrescenta texto; vira cartão que a pessoa confirma antes de publicar (spec 064)",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["resumo"],"properties":{
		"resumo":{"type":"string","maxLength":600,"description":"o que muda, em linguagem simples"},
		"trocas":{"type":"array","maxItems":10,"items":{"type":"object","additionalProperties":false,"required":["de","para"],
			"properties":{"de":{"type":"string","description":"trecho exato do manual"},"para":{"type":"string"}}}},
		"acrescentar":{"type":"string","maxLength":4000}}}`),
}

type entrada struct {
	Resumo      string `json:"resumo"`
	Trocas      []struct{ De, Para string }
	Acrescentar string `json:"acrescentar"`
}

// propor aplica as trocas no manual publicado; trecho que não aparece uma vez só é recusado (spec 064, item 5).
func (a *Agente) propor(ctx context.Context, tenant pgtype.UUID, bruto json.RawMessage) (*equipe.Acao, string) {
	var e entrada
	if json.Unmarshal(bruto, &e) != nil || strings.TrimSpace(e.Resumo) == "" {
		return nil, "Entrada inválida: diga o resumo e as trocas ou o texto a acrescentar."
	}
	id, err := a.manual.VerIdentidade(ctx, tenant)
	if err != nil {
		return nil, "Não consegui ler o manual agora."
	}
	var texto string
	var versao int32
	if id.Publicada != nil {
		texto, versao = id.Publicada.Texto, id.Publicada.Versao
	}
	novo, frase := aplicar(texto, e)
	if frase != "" {
		return nil, frase
	}
	return &equipe.Acao{Tipo: TipoAjustar, Resumo: "Ajustar o manual do Dr. Carlos:\n" + e.Resumo,
		Dados: paraJSON(dados{Texto: novo, VersaoBase: versao})}, ""
}

func aplicar(texto string, e entrada) (string, string) {
	for _, t := range e.Trocas {
		if t.De == "" || strings.Count(texto, t.De) != 1 {
			return "", "Um trecho a trocar não aparece exatamente uma vez no manual; copie o trecho exato ou acrescente."
		}
		texto = strings.Replace(texto, t.De, t.Para, 1)
	}
	if s := strings.TrimSpace(e.Acrescentar); s != "" {
		texto = strings.TrimRight(texto, "\n") + "\n\n" + s
	}
	if len(e.Trocas) == 0 && strings.TrimSpace(e.Acrescentar) == "" {
		return "", "Nada a mudar: diga as trocas ou o texto a acrescentar."
	}
	return texto, ""
}

// ErrManualMudou é o manual publicado depois da proposta (spec 064, item 4).
var ErrManualMudou = errors.New("o manual mudou depois da proposta; peça o ajuste de novo")

// ExecutarAcao publica o manual ajustado com quem aceitou, só admin, ou leva o ensinamento do Caco adiante.
func (a *Agente) ExecutarAcao(ctx context.Context, quem sessao.Identidade, ac equipe.Acao) (string, error) {
	if ac.Tipo == TipoProporConhecimento && a.base != nil {
		return a.aprender(ctx, quem, ac.Dados)
	}
	if ac.Tipo != TipoAjustar {
		return "", fmt.Errorf("ensino: ação desconhecida %q", ac.Tipo)
	}
	if !quem.Papel.Alcanca(sessao.Admin) {
		return "", equipe.SemPermissao{}
	}
	var d dados
	if err := json.Unmarshal(ac.Dados, &d); err != nil {
		return "", fmt.Errorf("ensino: dados: %w", err)
	}
	id, err := a.manual.VerIdentidade(ctx, quem.TenantID)
	if err != nil {
		return "", fmt.Errorf("ensino: ler manual: %w", err)
	}
	var atual int32
	if id.Publicada != nil {
		atual = id.Publicada.Versao
	}
	if atual != d.VersaoBase {
		return "", ErrManualMudou
	}
	if _, err := a.manual.SalvarIdentidade(ctx, quem.TenantID, quem.UsuarioID, d.Texto); err != nil {
		return "", fmt.Errorf("ensino: publicar: %w", err)
	}
	return "Pronto: o Dr. Carlos já atende com o que você ensinou.", nil
}
