package conhecimento

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// RaioXTarefa é o que o PostgreSQL guarda de uma tarefa do ClickUp (spec 091, 2ª rodada), lido pelo tarefa_id e não
// pela busca: os trechos dela, as menções ao ID em trechos de outra tarefa e os problemas. Texto sempre mascarado.
type RaioXTarefa struct {
	Tarefa    string              `json:"tarefa"`
	Fontes    int                 `json:"fontes"`
	Trechos   []FragmentoDaTarefa `json:"trechos"`
	Mencoes   []MencaoDaTarefa    `json:"mencoes"`
	Problemas []ProblemaFragmento `json:"problemas"`
}

// FragmentoDaTarefa resume um trecho ativo da tarefa, sem o texto inteiro.
type FragmentoDaTarefa struct {
	FonteID       string   `json:"fonteId"`
	Fonte         string   `json:"fonte"`
	Parte         int      `json:"parte"`
	Titulo        string   `json:"titulo"`
	Caracteres    int      `json:"caracteres"`
	PrimeiraLinha string   `json:"primeiraLinha"`
	UltimaLinha   string   `json:"ultimaLinha"`
	IDsCitados    []string `json:"idsCitados"`
}

// MencaoDaTarefa é um trecho que cita o ID no texto e é de outra tarefa (Tarefa) ou de nenhuma (Tarefa vazia).
type MencaoDaTarefa struct {
	Fonte  string `json:"fonte"`
	Parte  int    `json:"parte"`
	Tarefa string `json:"tarefa,omitempty"`
}

// trechoDaTarefa é o trecho ativo lido para o raio-X, com a fonte e a chave do conteúdo normalizado (chaveSQL).
type trechoDaTarefa struct {
	trechoGravado
	fonteID      pgtype.UUID
	fonte, chave string
}

// RaioXDaTarefa lê os trechos ativos (fonte não arquivada, versão ativa) com tarefa_id = tarefa e os que citam o ID
// sem ser dela. A tarefa chega validada pelo formato do contrato (^[0-9a-z]{7,12}$): sem curinga do ILIKE.
func (s *Servico) RaioXDaTarefa(ctx context.Context, tenant pgtype.UUID, tarefa string) (RaioXTarefa, error) {
	r := RaioXTarefa{Tarefa: tarefa, Trechos: []FragmentoDaTarefa{}, Mencoes: []MencaoDaTarefa{}, Problemas: []ProblemaFragmento{}}
	ts, err := s.trechosDaTarefa(ctx, tenant, tarefa)
	if err != nil {
		return r, err
	}
	fontes := map[pgtype.UUID]bool{}
	for _, t := range ts {
		fontes[t.fonteID] = true
		r.Trechos = append(r.Trechos, fragmentoDaTarefa(t))
		r.Problemas = append(r.Problemas, problemasDoRaioX(t, ts)...)
	}
	r.Fontes = len(fontes)
	if r.Mencoes, err = s.mencoesDaTarefa(ctx, tenant, tarefa); err != nil {
		return r, err
	}
	return r, nil
}

// trechosDaTarefa usa o índice (tenant_id, tarefa_id) da 0221: filtro exato, sem embedding.
func (s *Servico) trechosDaTarefa(ctx context.Context, tenant pgtype.UUID, tarefa string) ([]trechoDaTarefa, error) {
	rows, err := s.pool.Query(ctx, `SELECT t.fonte_id, f.nome, t.posicao, t.conteudo, t.tarefa_id, `+chaveSQL+`
		FROM trechos_conhecimento t
		JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
		WHERE t.tenant_id = $1 AND t.tarefa_id = $2::text AND f.estado <> 'arquivada'
		ORDER BY f.nome, t.posicao`, tenant, tarefa)
	if err != nil {
		return nil, fmt.Errorf("trechos da tarefa: %w", err)
	}
	ts, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (trechoDaTarefa, error) {
		var t trechoDaTarefa
		return t, r.Scan(&t.fonteID, &t.fonte, &t.posicao, &t.conteudo, &t.tarefa, &t.chave)
	})
	if err != nil {
		return nil, fmt.Errorf("trechos da tarefa: %w", err)
	}
	return ts, nil
}

// mencoesDaTarefa lista os trechos ativos de outra tarefa, ou sem tarefa, que trazem o ID no texto.
func (s *Servico) mencoesDaTarefa(ctx context.Context, tenant pgtype.UUID, tarefa string) ([]MencaoDaTarefa, error) {
	rows, err := s.pool.Query(ctx, `SELECT f.nome, t.posicao + 1, coalesce(t.tarefa_id, '')
		FROM trechos_conhecimento t
		JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
		WHERE t.tenant_id = $1 AND t.tarefa_id IS DISTINCT FROM $2::text AND f.estado <> 'arquivada'
			AND t.conteudo ILIKE '%' || $2::text || '%'
		ORDER BY f.nome, t.posicao`, tenant, tarefa)
	if err != nil {
		return nil, fmt.Errorf("menções da tarefa: %w", err)
	}
	ms, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (MencaoDaTarefa, error) {
		var m MencaoDaTarefa
		return m, r.Scan(&m.Fonte, &m.Parte, &m.Tarefa)
	})
	if err != nil {
		return nil, fmt.Errorf("menções da tarefa: %w", err)
	}
	return ms, nil // CollectRows parte de []T{}: sem menção sai [] no JSON
}

// fragmentoDaTarefa resume o trecho: título do cabeçalho, primeira linha do corpo e última linha, mascarados.
func fragmentoDaTarefa(t trechoDaTarefa) FragmentoDaTarefa {
	return FragmentoDaTarefa{FonteID: t.fonteID.String(), Fonte: t.fonte, Parte: t.posicao + 1,
		Titulo: TituloDoCabecalho(t.conteudo), Caracteres: utf8.RuneCountInString(t.conteudo),
		PrimeiraLinha: primeiraLinha(corpoDoTrecho(t.trechoGravado)), UltimaLinha: ultimaLinha(t.conteudo),
		IDsCitados: idsCitados(t.conteudo, t.tarefa)}
}

// idsCitados são os IDs do ClickUp de outras tarefas no trecho: rotulados, citados (link, (id), [id]) e de marcador.
func idsCitados(conteudo, propria string) []string {
	ids := []string{}
	anotar := func(id string) {
		if id != "" && id != propria && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	for _, m := range idClickUp.FindAllStringSubmatch(conteudo, -1) {
		for _, g := range m[1:] {
			if strings.ContainsAny(g, "0123456789") && strings.ContainsAny(g, "abcdefghijklmnopqrstuvwxyz") {
				anotar(g)
			}
		}
	}
	for _, id := range idsDosMarcadores(conteudo) {
		anotar(id)
	}
	return ids
}

// problemasDoRaioX aplica as regras da validação que não pedem o original (cabeçalho e ID de outra tarefa) e acusa o
// mesmo conteúdo normalizado em outra fonte. Como a chave leva o tarefa_id, a cópia só pode estar entre os trechos dela.
func problemasDoRaioX(t trechoDaTarefa, todos []trechoDaTarefa) []ProblemaFragmento {
	ps := problemasDoFragmento(t.trechoGravado, "", false)
	var outras []string
	for _, o := range todos {
		if o.chave == t.chave && o.fonteID != t.fonteID && !slices.Contains(outras, o.fonte) {
			outras = append(outras, o.fonte)
		}
	}
	if outras != nil {
		ps = append(ps, ProblemaFragmento{Parte: t.posicao + 1, Tarefa: t.tarefa, Tipo: ProblemaDuplicado, OutrasFontes: outras})
	}
	for i := range ps {
		ps[i].Fonte = t.fonte
	}
	return ps
}
