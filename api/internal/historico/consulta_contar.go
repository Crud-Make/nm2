package historico

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

var (
	agrupamentos = []string{"espaco", "pasta", "lista", "status", "prioridade", "responsavel", "situacao_prazo",
		"mes_prazo", "validacao_operacional"}
	ordens = []string{"linha", "prazo", "id"}
)

// validarConsulta confere entidade, base, agrupamento, ordem e tamanho e põe os padrões do contrato.
func validarConsulta(c *Consulta, lista bool) error {
	padraoDaConsulta(c, lista)
	switch {
	case c.Entidade != EntidadeTarefa, c.Base != BaseHistorico && c.Base != BaseAtual:
		return fmt.Errorf("%w: entidade ou base", ErrConsultaInvalida)
	case c.AgruparPor != "" && !slices.Contains(agrupamentos, c.AgruparPor):
		return fmt.Errorf("%w: agruparPor", ErrConsultaInvalida)
	case c.Base == BaseAtual && c.FotografiaID != "":
		return fmt.Errorf("%w: fotografia só na base histórica", ErrConsultaInvalida)
	}
	return validarPaginacao(c, lista)
}

// padraoDaConsulta põe a base histórica e, na lista, a ordem e o tamanho padrão do contrato.
func padraoDaConsulta(c *Consulta, lista bool) {
	if c.Base == "" {
		c.Base = BaseHistorico
	}
	if !lista {
		return
	}
	if c.Ordenar == "" {
		c.Ordenar = "linha"
	}
	if c.Tamanho == 0 {
		c.Tamanho = tamanhoPadrao
	}
}

// validarPaginacao: ordenar, cursor e tamanho só valem na lista, e dentro dos limites do contrato.
func validarPaginacao(c *Consulta, lista bool) error {
	if !lista && (c.Ordenar != "" || c.Cursor != "" || c.Tamanho != 0) {
		return fmt.Errorf("%w: ordenar, cursor e tamanho só na lista", ErrConsultaInvalida)
	}
	if lista && (!slices.Contains(ordens, c.Ordenar) || c.Tamanho < 1 || c.Tamanho > tamanhoPadrao || len(c.Cursor) > 1000) {
		return fmt.Errorf("%w: ordenar, tamanho ou cursor", ErrConsultaInvalida)
	}
	return nil
}

// Contar conta IDs distintos no que a pessoa pode ver, com agrupamento opcional (spec 094, cenários 18 a 23).
// Não audita nem confere a chave: quem chama faz.
func (m *Modulo) Contar(ctx context.Context, quem sessao.Identidade, c Consulta) (Contagem, error) {
	if err := validarConsulta(&c, false); err != nil {
		return Contagem{}, err
	}
	foto, err := lerUUID(c.FotografiaID)
	if err != nil {
		return Contagem{}, err
	}
	esc, err := m.lerEscopo(ctx, quem)
	if err != nil {
		return Contagem{}, err
	}
	if c.Base == BaseHistorico {
		return m.contarHistorico(ctx, quem, c, foto, esc)
	}
	linhas, err := m.carregarAtual(ctx, quem, esc)
	if err != nil {
		return Contagem{}, err
	}
	return contarEmMemoria(c, linhas, esc.hash(quem.Papel))
}

// contarEmMemoria responde a base atual; nos testes, é o oráculo da base histórica sobre os mesmos registros.
func contarEmMemoria(c Consulta, linhas []linhaConsulta, escopoHash string) (Contagem, error) {
	fr, err := resolver(c.Filtros, permitidosDe(linhas))
	if err != nil {
		return Contagem{}, err
	}
	sel := filtrar(linhas, fr, "linha")
	norm := consultaNormalizada{Entidade: c.Entidade, Base: c.Base, Filtros: fr, AgruparPor: c.AgruparPor}
	saida := Contagem{Total: len(sel), Base: c.Base, FiltrosAplicados: aplicados(fr), Avisos: avisosDe(sel),
		Assinatura: assinar("", "", norm, escopoHash, hashConteudo(sel), len(sel))}
	if c.Base == BaseAtual {
		saida.Avisos = append(saida.Avisos, avisoNaoReproduz)
	}
	if c.AgruparPor != "" {
		if saida.Grupos, saida.MultiValor, err = agrupar(sel, c.AgruparPor, fr.pessoas); err != nil {
			return Contagem{}, err
		}
	}
	return saida, nil
}

// aplicados devolve os filtros resolvidos (valores do arquivo, nunca o texto livre) como objeto.
func aplicados(fr filtroResolvido) map[string]any {
	saida := map[string]any{}
	b, err := json.Marshal(fr)
	if err == nil {
		_ = json.Unmarshal(b, &saida) // mesmo tipo de ida e volta: não falha
	}
	return saida
}
