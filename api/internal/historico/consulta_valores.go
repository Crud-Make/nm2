package historico

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ValoresDosFiltros devolve os valores de cada filtro com contagem, só do conjunto permitido, para resolver nomes
// sem chute (spec 094, cenário 17). Não audita nem confere a chave.
func (m *Modulo) ValoresDosFiltros(ctx context.Context, quem sessao.Identidade, entidade, base string,
	fotografia pgtype.UUID) (Valores, error) {
	if base == "" {
		base = BaseHistorico
	}
	if entidade != EntidadeTarefa || (base != BaseHistorico && base != BaseAtual) || (base == BaseAtual && fotografia.Valid) {
		return Valores{}, fmt.Errorf("%w: entidade ou base", ErrConsultaInvalida)
	}
	esc, err := m.lerEscopo(ctx, quem)
	if err != nil {
		return Valores{}, err
	}
	if base == BaseAtual {
		linhas, err := m.carregarAtual(ctx, quem, esc)
		if err != nil {
			return Valores{}, err
		}
		return valoresDe(linhas), nil
	}
	var v Valores
	err = m.naFotografia(ctx, quem.TenantID, fotografia, esc, func(l leitura) error {
		linhas, err := l.q.ValoresDosFiltrosHistoricos(ctx, db.ValoresDosFiltrosHistoricosParams{TenantID: l.foto.TenantID,
			FotografiaID: l.foto.ID, EhAdmin: esc.admin, EspacosVisiveis: naoNulos(esc.espacos),
			AreasUsuario: naoNulos(esc.areas), ClientesTravados: naoNulos(esc.travados), ClientesValidos: naoNulos(esc.validos)})
		if err != nil {
			return fmt.Errorf("valores dos filtros: %w", err)
		}
		v = Valores{Dimensoes: map[string][]ValorContado{}}
		for _, r := range linhas {
			if nome, ok := nomesDoBanco[r.Dimensao]; ok {
				valor := r.Valor
				v.Dimensoes[nome] = append(v.Dimensoes[nome], ValorContado{Valor: &valor, Total: int(r.Total)})
			}
		}
		return nil
	})
	return v, err
}

// valoresDe conta cada valor (nulo à parte) por dimensão; responsável conta a tarefa em cada nome.
func valoresDe(linhas []linhaConsulta) Valores {
	v := Valores{Dimensoes: map[string][]ValorContado{}}
	for _, d := range dimensoesTexto {
		conta := map[string]int{}
		nulos := 0
		for _, l := range linhas {
			if p := d.valor(l.item); p != nil {
				conta[*p]++
			} else {
				nulos++
			}
		}
		v.Dimensoes[d.nome] = contados(conta, nulos)
	}
	resp, sitResp, sitPrazo := map[string]int{}, map[string]int{}, map[string]int{}
	for _, l := range linhas {
		for _, n := range ordenados(l.item.Responsaveis) {
			resp[n]++
		}
		sitResp[situacaoResponsaveis(l.item)]++
		sitPrazo[situacaoDoPrazo(l.item.PrazoTexto, l.item.PrazoEm)]++
	}
	v.Dimensoes["responsaveis"] = contados(resp, 0)
	v.Dimensoes["situacaoResponsaveis"] = contados(sitResp, 0)
	v.Dimensoes["situacaoPrazo"] = contados(sitPrazo, 0)
	return v
}

func contados(conta map[string]int, nulos int) []ValorContado {
	chaves := make([]string, 0, len(conta))
	for k := range conta {
		chaves = append(chaves, k)
	}
	slices.Sort(chaves)
	saida := make([]ValorContado, 0, len(chaves)+1)
	for _, k := range chaves {
		saida = append(saida, ValorContado{Valor: &k, Total: conta[k]})
	}
	if nulos > 0 {
		saida = append(saida, ValorContado{Total: nulos})
	}
	return saida
}
