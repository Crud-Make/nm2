package registros

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Textos fixos da troca (spec 094, Fase 2, item 7, e a correção do CACO).
const (
	FraseMontada  = "Resposta montada a partir dos dados da consulta."
	MotivoTrocada = "resposta_conferida_trocada"
	// MotivoRastreioRemovido: a resposta ficou, mas o modelo escreveu linha de rastreio com hash que não valia.
	MotivoRastreioRemovido = "rastreio_do_modelo_removido"
	FerramentaConferir     = "conferir_resposta"
	maxItensMontados       = 10
)

// lidoDaConsulta é o que a versão montada usa de ContagemRegistros, PaginaRegistros e da reconciliação.
type lidoDaConsulta struct {
	Total  int    `json:"total"`
	Base   string `json:"base"`
	Grupos []struct {
		Rotulo string `json:"rotulo"`
		Total  int    `json:"total"`
	} `json:"grupos"`
	Itens []struct {
		IDExterno string     `json:"idExterno"`
		Titulo    *string    `json:"titulo"`
		Status    *string    `json:"statusHistorico"`
		PrazoEm   *time.Time `json:"prazoEm"`
	} `json:"itens"`
	Resumo map[string]int `json:"resumo"`
	Avisos []string       `json:"avisos"`
}

// conferida confere a resposta do modelo. As linhas de rastreio que ele escreveu (fotografia, sha256, assinatura,
// hash) saem sempre e só anotam a falha, sem trocar (o rodapé é do código, comFontes); o resto é conferido, e a
// recusa com classe só fica se o modelo a disse (recusaDita). Falhou, grava a troca (só as falhas) e devolve a montada.
func conferida(ctx context.Context, texto string, p equipe.Pedido, c *colhido) string {
	if p.Quem.Papel != sessao.Admin && pedeRastreioDaFotografia(ultimaPergunta(p.Mensagens)) {
		c.anotarRecusa(RastrearFotografia.Nome, nil, FraseSemPermissaoRastreio) // a recusa vale mesmo sem a ferramenta
	}
	corpo, doRastreio := semLinhasDeRastreio(texto, p.Quem.Papel, c)
	falhas := conferir(corpo, ultimaPergunta(p.Mensagens), c)
	falhas = append(falhas, classeIndevida(corpo, c)...)
	if falhaTecnicaDoModelo(corpo) {
		falhas = append(falhas, FalhaTecnicaDoModelo)
	}
	if c.recusou() && !recusaDita(corpo, c) {
		falhas = append(falhas, FalhaRecusaPerdida)
	}
	if len(falhas)+len(doRastreio) > 0 {
		params, _ := json.Marshal(map[string][]string{"falhas": append(slices.Clone(falhas), doRastreio...)})
		reg := equipe.Registro{Ferramenta: FerramentaConferir, Resultado: equipe.ResultadoRecusada,
			Motivo: MotivoTrocada, Origem: origemCaco, Parametros: params}
		if len(falhas) == 0 {
			reg.Resultado, reg.Motivo = equipe.ResultadoOk, MotivoRastreioRemovido
		}
		equipe.Anotar(ctx, reg)
	}
	if len(falhas) > 0 {
		return montar(corpo, c)
	}
	return comRecusas(semRastreio(corpo), c)
}

// falhaTecnicaDoModelo: só o código diz falha técnica; o modelo que escreve "tente de novo" nunca é aceito.
func falhaTecnicaDoModelo(t string) bool {
	n := normalizar(t)
	return strings.Contains(n, "tente de novo") || strings.Contains(n, "nao consegui consultar")
}

// recusaDita: o texto traz a frase exata de uma recusa que conta e, sem ela, não tem dígito.
func recusaDita(texto string, c *colhido) bool {
	disse := false
	for _, f := range c.recusasQueContam() {
		if strings.Contains(texto, f) {
			disse, texto = true, strings.ReplaceAll(texto, f, " ")
		}
	}
	return disse && strings.IndexFunc(texto, unicode.IsDigit) < 0
}

// recusou: a resposta final é uma recusa com classe, porque nenhuma consulta deu resultado ou houve permissão negada
// (soRecusa); com resultado, a recusa de informação ou de falha é só uma linha (comRecusas).
func (c *colhido) recusou() bool { return len(c.recusasQueContam()) > 0 && c.soRecusa() }

// recusasQueContam: permissão e ausência sempre; falha técnica e chave desligada só se nenhuma consulta deu resultado.
func (c *colhido) recusasQueContam() []string {
	var rs []string
	for _, r := range c.recusas {
		if strings.HasPrefix(r, PrefixoSemPermissao) || strings.HasPrefix(r, PrefixoSemInformacao) || len(c.fontes) == 0 {
			rs = append(rs, r)
		}
	}
	return rs
}

// montar responde só a recusa quando houve permissão negada (montarComPermissao; nunca uma contagem anterior) ou
// nenhuma consulta deu resultado. Senão, monta das fontes válidas (montarDasFontes) com uma linha por recusa.
func montar(corpo string, c *colhido) string {
	switch {
	case c.negado:
		return montarComPermissao(corpo, c)
	case c.soRecusa():
		if f := recusaPrincipal(c.recusasQueContam()); f != "" {
			return f
		}
	}
	return comRecusas(montarDasFontes(corpo, c), c)
}

// montarDasFontes: a tarefa pedida que não veio em nenhuma fonte e a ausência que o modelo declarou, com a base;
// senão, um bloco numerado por consulta com resultado (fontesDoCorpo). Sem nenhuma: a falha técnica só se nada foi
// consultado, senão o nome não confirmado.
func montarDasFontes(corpo string, c *colhido) string {
	if f := naoLocalizado(c); f != "" {
		return f
	}
	if f := ausenciaComBase(fraseDeAusencia(corpo, c), c); f != "" {
		return f
	}
	switch {
	case len(c.fontes) > 0:
	case c.ambiguo():
		return FraseAmbiguo
	case c.chamou:
		if l := ValoresListados(corpo, c); l != "" {
			return l
		}
		return FraseNomeNaoConfirmado
	}
	var blocos []string
	for _, i := range fontesDoCorpo(corpo, c) {
		if b := bloco(i+1, c.fontes[i]); b != "" {
			blocos = append(blocos, b)
		}
	}
	if len(blocos) == 0 {
		return FraseFalhaSemConsulta
	}
	return FraseMontada + "\n" + strings.Join(blocos, "\n")
}

// fontesDoCorpo: as fontes que o modelo marcou com [n] (sem marca válida, todas), a reconciliação primeiro; sem
// marca, a contagem não entra ao lado da reconciliação, que a pessoa pediu no lugar dela.
func fontesDoCorpo(corpo string, c *colhido) []int {
	marcadas := map[int]bool{}
	for _, m := range reMarcaFonte.FindAllStringSubmatch(corpo, -1) {
		if n, err := strconv.Atoi(m[1]); err == nil && n >= 1 && n <= len(c.fontes) {
			marcadas[n-1] = true
		}
	}
	reconcilia := slices.ContainsFunc(c.fontes, func(f fonte) bool { return f.ferramenta == ReconciliarFotografia.Nome })
	var primeiro, depois []int
	for i, f := range c.fontes {
		switch {
		case len(marcadas) > 0 && !marcadas[i]:
		case f.ferramenta == ReconciliarFotografia.Nome:
			primeiro = append(primeiro, i)
		case len(marcadas) == 0 && reconcilia && f.ferramenta == ContarRegistros.Nome:
		default:
			depois = append(depois, i)
		}
	}
	return append(primeiro, depois...)
}

// recusaPrincipal: permissão antes de ausência, ausência antes de falha técnica e de chave desligada.
func recusaPrincipal(rs []string) string {
	for _, prefixo := range []string{PrefixoSemPermissao, PrefixoSemInformacao, ""} {
		for _, r := range rs {
			if strings.HasPrefix(r, prefixo) {
				return r
			}
		}
	}
	return ""
}

// bloco escreve o resultado de uma fonte começando por "[n]": total e grupos, itens até o limite, resumo da
// reconciliação e os avisos.
func bloco(n int, f fonte) string {
	var r lidoDaConsulta
	if json.Unmarshal(f.dado, &r) != nil {
		return ""
	}
	if f.ferramenta == RastrearFotografia.Nome {
		return fmt.Sprintf("[%d] Rastreio da fotografia (%s).", n, f.base)
	}
	if f.ferramenta == ReconciliarFotografia.Nome {
		var partes []string
		for _, k := range slices.Sorted(maps.Keys(r.Resumo)) {
			partes = append(partes, fmt.Sprintf("%s %d", limpo(k), r.Resumo[k]))
		}
		return fmt.Sprintf("[%d] Reconciliação (%s): %s.", n, f.base, strings.Join(partes, "; "))
	}
	linhas := []string{fmt.Sprintf("[%d] Total: %d registros (%s).", n, r.Total, f.base)}
	for _, g := range r.Grupos {
		linhas = append(linhas, fmt.Sprintf("- %s: %d", limpo(g.Rotulo), g.Total))
	}
	for i, it := range r.Itens {
		if i == maxItensMontados {
			linhas = append(linhas, fmt.Sprintf("(mostrando %d de %d)", maxItensMontados, len(r.Itens)))
			break
		}
		linha := "- " + limpo(it.IDExterno) + " — " + limpo(valorOu(it.Titulo)) + " — " + limpo(valorOu(it.Status))
		if it.PrazoEm != nil {
			linha += " — prazo " + it.PrazoEm.In(fusoBrasilia).Format("02/01/2006")
		}
		linhas = append(linhas, linha)
	}
	for _, av := range r.Avisos {
		linhas = append(linhas, limpo(av))
	}
	return strings.Join(linhas, "\n")
}

func valorOu(s *string) string {
	if s == nil {
		return "(sem valor)"
	}
	return *s
}

func ultimaPergunta(ms []ia.Mensagem) string {
	for i := len(ms) - 1; i >= 0; i-- {
		if ms[i].Papel == ia.PapelUsuario && ms[i].Texto != "" {
			return ms[i].Texto
		}
	}
	return ""
}
