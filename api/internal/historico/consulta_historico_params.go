package historico

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
)

// params monta o escopo e os filtros resolvidos; nulo no filtro é "sem filtro".
func (l leitura) params(fr filtroResolvido) db.ContarRegistrosHistoricosParams {
	p := db.ContarRegistrosHistoricosParams{TenantID: l.foto.TenantID, FotografiaID: l.foto.ID, EhAdmin: l.esc.admin,
		EspacosVisiveis: naoNulos(l.esc.espacos), AreasUsuario: naoNulos(l.esc.areas),
		ClientesTravados: naoNulos(l.esc.travados), ClientesValidos: naoNulos(l.esc.validos), Espacos: fr.Textos["espacos"], Pastas: fr.Textos["pastas"],
		Listas: fr.Textos["listas"], Status: fr.Textos["status"], Prioridades: fr.Textos["prioridades"],
		Arquivada: fr.Textos["arquivada"], Validacao: fr.Textos["validacaoOperacional"], Responsaveis: fr.Responsaveis,
		SituacaoResponsaveis: fr.SitResp, SituacaoPrazo: fr.SitPrazo, Ids: fr.IDs}
	if fr.Prazo != nil {
		p.PrazoDe, p.PrazoAte = instanteSQL(fr.Prazo.De), instanteSQL(fr.Prazo.Ate)
	}
	if fr.Inicio != nil {
		p.InicioDe, p.InicioAte = instanteSQL(fr.Inicio.De), instanteSQL(fr.Inicio.Ate)
	}
	return p
}

func agruparParams(p db.ContarRegistrosHistoricosParams, dimensao string) db.AgruparRegistrosHistoricosParams {
	return db.AgruparRegistrosHistoricosParams{Dimensao: dimensao, TenantID: p.TenantID, FotografiaID: p.FotografiaID,
		EhAdmin: p.EhAdmin, EspacosVisiveis: p.EspacosVisiveis, AreasUsuario: p.AreasUsuario,
		ClientesTravados: p.ClientesTravados, ClientesValidos: p.ClientesValidos, Espacos: p.Espacos, Pastas: p.Pastas, Listas: p.Listas, Status: p.Status,
		Prioridades: p.Prioridades, Arquivada: p.Arquivada, Validacao: p.Validacao, Responsaveis: p.Responsaveis,
		SituacaoResponsaveis: p.SituacaoResponsaveis, SituacaoPrazo: p.SituacaoPrazo, PrazoDe: p.PrazoDe,
		PrazoAte: p.PrazoAte, InicioDe: p.InicioDe, InicioAte: p.InicioAte, Ids: p.Ids}
}

func listarParams(p db.ContarRegistrosHistoricosParams, ordenar string, depois posicao, limite int) db.ListarRegistrosHistoricosParams {
	return db.ListarRegistrosHistoricosParams{Ordenar: ordenar, TenantID: p.TenantID, FotografiaID: p.FotografiaID,
		EhAdmin: p.EhAdmin, EspacosVisiveis: p.EspacosVisiveis, AreasUsuario: p.AreasUsuario,
		ClientesTravados: p.ClientesTravados, ClientesValidos: p.ClientesValidos, Espacos: p.Espacos, Pastas: p.Pastas, Listas: p.Listas, Status: p.Status,
		Prioridades: p.Prioridades, Arquivada: p.Arquivada, Validacao: p.Validacao, Responsaveis: p.Responsaveis,
		SituacaoResponsaveis: p.SituacaoResponsaveis, SituacaoPrazo: p.SituacaoPrazo, PrazoDe: p.PrazoDe,
		PrazoAte: p.PrazoAte, InicioDe: p.InicioDe, InicioAte: p.InicioAte, Ids: p.Ids, UltimaChave: depois.Chave,
		UltimaLinha: int32(depois.Linha), Limite: int32(limite)} //nolint:gosec // linha e limite cabem em int32 (573 linhas, até 51)
}

// grupos traduz o tipo da lacuna da query no rótulo; chave só para valor.
func (l leitura) grupos(ctx context.Context, p db.ContarRegistrosHistoricosParams, por string,
	pessoas identificacao) ([]Grupo, error) {
	ap := agruparParams(p, por)
	ap.Grafias, ap.Pessoas = pessoas.pares()
	linhas, err := l.q.AgruparRegistrosHistoricos(ctx, ap)
	if err != nil {
		return nil, fmt.Errorf("agrupar registros: %w", err)
	}
	rotulos := map[string]string{"nulo": rotuloNulo, "lista_vazia": rotuloListaVazia, "texto_nao_data": rotuloSemData}
	grupos := make([]Grupo, 0, len(linhas))
	for _, g := range linhas {
		grupo := Grupo{Rotulo: rotulos[g.Tipo], Total: int(g.Total)}
		if g.Tipo == "valor" {
			chave := g.Chave
			grupo.Chave, grupo.Rotulo = &chave, chave
		}
		grupos = append(grupos, grupo)
	}
	slices.SortFunc(grupos, compararGrupos)
	return grupos, nil
}

// itemDaLinha copia a linha como veio: nulo continua nulo, lista vazia continua vazia.
func itemDaLinha(r db.ListarRegistrosHistoricosRow) ItemRegistro {
	return ItemRegistro{IDExterno: r.IDExterno, Titulo: textoSQL(r.Titulo), Espaco: textoSQL(r.Espaco),
		Pasta: textoSQL(r.Pasta), Lista: textoSQL(r.Lista), StatusHistorico: textoSQL(r.StatusHistorico),
		PrioridadeHistorica: textoSQL(r.PrioridadeHistorica), InicioTexto: textoSQL(r.InicioTexto),
		InicioEm: instanteGo(r.InicioEm), PrazoTexto: textoSQL(r.PrazoTexto), PrazoEm: instanteGo(r.PrazoEm),
		ArquivadaHistorico: textoSQL(r.ArquivadaHistorico), Responsaveis: r.Responsaveis,
		ValidacaoOperacional: textoSQL(r.ValidacaoOperacional), LinkOriginal: textoSQL(r.LinkOriginal),
		FonteOrigem: textoSQL(r.FonteOrigem), Linha: int(r.Linha), HashLinha: r.HashLinha,
		CamposAusentes: naoNulos(r.CamposAusentes)}
}

func textoSQL(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func instanteGo(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}
