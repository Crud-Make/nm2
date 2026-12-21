package registros

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/historico"
)

const f3Entidade = "clickup_tarefa"

// f3Historico é a base histórica, na fotografia de referência.
var f3Historico = map[string]any{"entidade": f3Entidade, "base": "historico"}

// f3Permissoes é o bloco 3: sem permissão validada, a equipe não vê nada; o admin vê tudo; nada de outro tenant.
func (a *f3Ambiente) f3Permissoes(t *testing.T, br f3Bruto) *f3Bloco {
	b := &f3Bloco{n: 3, nome: "Permissões"}
	ctx := t.Context()
	adm := a.chamar(ctx, a.admin, ContarRegistros.Nome, f3Historico)
	b.igual("admin conta", f3Total(adm), len(br.ids))
	b.conta("admin", f3Total(adm))
	at := a.chamar(ctx, a.atendente, ContarRegistros.Nome, f3Historico)
	b.conta("atendente", f3Total(at))
	b.igual("atendente conta", f3Total(at), 0)
	vals := a.chamar(ctx, a.atendente, ValoresDosFiltros.Nome, f3Historico)
	b.conta("valores_atendente", f3ValoresVistos(vals))
	b.igual("valores que o atendente vê", f3ValoresVistos(vals), 0)
	pend := a.f3Pendentes(ctx)
	b.conta("pendentes", pend)
	b.igual("permissões pendentes", pend, len(br.ids))
	ras := a.chamar(ctx, a.atendente, RastrearFotografia.Nome, map[string]any{})
	if !ras.erro || !strings.HasPrefix(ras.conteudo, PrefixoSemPermissao) || strings.Contains(ras.conteudo, br.sha256) {
		b.falha("rastrear pelo atendente não foi recusado")
	}
	rec := a.chamar(ctx, a.atendente, ReconciliarFotografia.Nome, map[string]any{"fotografiaId": a.foto.String()})
	if !rec.erro || !strings.HasPrefix(rec.conteudo, PrefixoSemPermissao) {
		b.falha("reconciliar pelo atendente não foi recusado")
	}
	if _, err := a.m.Reconciliar(ctx, a.atendente, a.foto, "", "", 10); err == nil {
		b.falha("o módulo reconciliou para o atendente")
	}
	out := a.chamar(ctx, a.outro, ContarRegistros.Nome, f3Historico)
	b.conta("outro_tenant", f3Total(out))
	b.igual("outro tenant conta", f3Total(out), 0)
	alheia := map[string]any{"entidade": f3Entidade, "base": "historico", "fotografiaId": a.foto.String()}
	if s := a.chamar(ctx, a.outro, ContarRegistros.Nome, alheia); f3Total(s) != 0 {
		b.falha("outro tenant contou %d na fotografia deste", f3Total(s))
	}
	if s := a.chamar(ctx, a.outro, RastrearFotografia.Nome, map[string]any{"fotografiaId": a.foto.String()}); !s.erro {
		b.falha("outro tenant rastreou a fotografia deste")
	}
	return b
}

// f3Total é o total devolvido; recusa ou erro conta 0 (nada visto).
func f3Total(s f3Saida) int {
	if s.erro || s.Total == nil {
		return 0
	}
	return *s.Total
}

// f3ValoresVistos soma os totais de todos os valores de filtro devolvidos.
func f3ValoresVistos(s f3Saida) int {
	n := 0
	for _, vs := range s.Dimensoes {
		for _, v := range vs {
			var c historico.ValorContado
			if json.Unmarshal(v, &c) != nil || c.Total > 0 {
				n += max(c.Total, 1)
			}
		}
	}
	return n
}

// f3Pendentes conta, pela listagem da tela do admin, as permissões restritas da fotografia.
func (a *f3Ambiente) f3Pendentes(ctx context.Context) int {
	n, cursor := 0, ""
	for range 100 {
		p, err := a.m.ListarPermissoes(ctx, a.admin, a.foto, "restrito", cursor, 100)
		if err != nil {
			return -1
		}
		n += len(p.Itens)
		if cursor = p.ProximoCursor; cursor == "" {
			return n
		}
	}
	return -1
}

// f3Rastreio é o bloco 5: fotografia e assinatura em toda resposta, assinatura estável, sha256 do rastreio e
// reconciliação sem mudar nada.
func (a *f3Ambiente) f3Rastreio(t *testing.T, br f3Bruto) *f3Bloco {
	b := &f3Bloco{n: 5, nome: "Rastreabilidade"}
	ctx := t.Context()
	cons := []map[string]any{f3Historico, {"entidade": f3Entidade, "base": "historico", "agruparPor": "lista"}}
	for i, c := range cons {
		s1, s2 := a.chamar(ctx, a.admin, ContarRegistros.Nome, c), a.chamar(ctx, a.admin, ContarRegistros.Nome, c)
		if f3SemOrigem(s1) || s1.Assinatura != s2.Assinatura {
			b.falha("contagem %d: sem fotografia/assinatura ou assinatura instável", i+1)
		}
	}
	l := map[string]any{"entidade": f3Entidade, "base": "historico", "tamanho": 50, "ordenar": "id"}
	l1, l2 := a.chamar(ctx, a.admin, ListarRegistros.Nome, l), a.chamar(ctx, a.admin, ListarRegistros.Nome, l)
	if f3SemOrigem(l1) || l1.Assinatura != l2.Assinatura {
		b.falha("listagem: sem fotografia/assinatura ou assinatura instável")
	}
	r := a.chamar(ctx, a.admin, RastrearFotografia.Nome, map[string]any{})
	if r.erro || r.Sha256 != br.sha256 || r.FotografiaID != a.foto.String() {
		b.falha("rastrear_fotografia não devolveu o SHA256 do arquivo")
	}
	antes, err := a.f3Retrato(ctx)
	if err != nil {
		b.falha("retrato das tabelas: %s", f3Erro(err))
		return b
	}
	for _, cat := range categorias {
		if s := a.chamar(ctx, a.admin, ReconciliarFotografia.Nome, map[string]any{"fotografiaId": a.foto.String(), "categoria": cat}); s.erro {
			b.falha("reconciliar (categoria %q) falhou", cat)
		}
	}
	depois, err := a.f3Retrato(ctx)
	if err != nil || depois != antes {
		b.falha("a reconciliação alterou as tabelas do histórico")
	}
	b.conta("consultas_repetidas", len(cons)+1)
	b.conta("categorias_reconciliadas", len(categorias))
	return b
}

func f3SemOrigem(s f3Saida) bool {
	return s.erro || s.Assinatura == "" || s.Fotografia == nil || s.Fotografia.ID == ""
}

// f3Retrato é a contagem e um resumo do conteúdo das tabelas do histórico do escritório.
func (a *f3Ambiente) f3Retrato(ctx context.Context) (string, error) {
	var out strings.Builder
	for _, tab := range []string{"fotografias_historicas", "registros_historicos_clickup", "permissoes_registros_historicos",
		"versoes_permissoes_historicas", "revisoes_registros_historicos", "eventos_permissoes_historicas"} {
		var n int
		var h string
		err := a.pool.QueryRow(ctx, `SELECT count(*), md5(coalesce(string_agg(x::text, '|' ORDER BY x::text), ''))
			FROM `+tab+` x WHERE tenant_id = $1`, a.admin.TenantID).Scan(&n, &h)
		if err != nil {
			return "", err
		}
		out.WriteString(tab + ":" + h + ";")
	}
	return out.String(), nil
}

// f3Listagem é o bloco 6: listar_registros paginado percorre todos os IDs uma vez só.
func (a *f3Ambiente) f3Listagem(t *testing.T, br f3Bruto) *f3Bloco {
	b := &f3Bloco{n: 6, nome: "Listagem paginada"}
	vistos, repetidos, paginas := map[string]bool{}, 0, 0
	e := map[string]any{"entidade": f3Entidade, "base": "historico", "tamanho": 50, "ordenar": "id"}
	for range 1000 {
		s := a.chamar(t.Context(), a.admin, ListarRegistros.Nome, e)
		paginas++
		if f3SemOrigem(s) {
			b.falha("página %d sem fotografia/assinatura ou recusada", paginas)
			break
		}
		for _, it := range s.Itens {
			if vistos[it.IDExterno] {
				repetidos++
			}
			vistos[it.IDExterno] = true
		}
		if s.ProximoCursor == "" {
			break
		}
		e["cursor"] = s.ProximoCursor
	}
	faltam := 0
	for id := range br.ids {
		if !vistos[id] {
			faltam++
		}
	}
	b.conta("paginas", paginas)
	b.conta("ids_listados", len(vistos))
	b.conta("repetidos", repetidos)
	b.conta("faltando", faltam)
	b.igual("IDs listados", len(vistos), len(br.ids))
	b.igual("IDs repetidos entre páginas", repetidos, 0)
	b.igual("IDs do arquivo que a lista pulou", faltam, 0)
	return b
}
