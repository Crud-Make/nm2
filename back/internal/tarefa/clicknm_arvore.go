package tarefa

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Schemas do contrato (spec 055, item 1).
type (
	// ListaClickNM é o schema ListaClickNM.
	ListaClickNM struct {
		ID             string `json:"id"`
		EspacoID       string `json:"espacoId"`
		PastaID        string `json:"pastaId,omitempty"`
		Nome           string `json:"nome"`
		Cor            string `json:"cor"`
		Entrada        bool   `json:"entrada"`
		StatusProprios bool   `json:"statusProprios"`
		Abertas        int64  `json:"abertas"`
		// ArquivadoEm só no arquivado (spec 055-A2, ?incluirArquivados=true).
		ArquivadoEm *time.Time `json:"arquivadoEm"`
		// Sprint só na lista de sprint (spec 055-J).
		Sprint *SprintNaArvore `json:"sprint,omitempty"`
	}
	// SprintNaArvore é o ListaClickNM.sprint: a árvore marca a atual.
	SprintNaArvore struct {
		Numero int    `json:"numero"`
		Inicio string `json:"inicio"`
		Fim    string `json:"fim"`
		Estado string `json:"estado"`
	}
	// PastaClickNM é o schema PastaClickNM.
	PastaClickNM struct {
		ID             string         `json:"id"`
		EspacoID       string         `json:"espacoId"`
		Nome           string         `json:"nome"`
		Cor            string         `json:"cor"`
		StatusProprios bool           `json:"statusProprios"`
		ArquivadoEm    *time.Time     `json:"arquivadoEm"`
		Listas         []ListaClickNM `json:"listas"`
	}
	// EspacoClickNM é o schema EspacoClickNM.
	EspacoClickNM struct {
		ID      string   `json:"id"`
		Nome    string   `json:"nome"`
		Cor     string   `json:"cor"`
		Icone   string   `json:"icone,omitempty"`
		Privado bool     `json:"privado"`
		Padrao  bool     `json:"padrao"`
		Membros []string `json:"membros"`
		// ArquivadoEm só no arquivado (spec 055-A2).
		ArquivadoEm *time.Time     `json:"arquivadoEm"`
		Pastas      []PastaClickNM `json:"pastas"`
		Listas      []ListaClickNM `json:"listas"`
	}
)

// Arvore devolve os espaços que a pessoa vê, com pastas e listas na ordem; na primeira vez cria o espaço padrão. O nó
// arquivado só vem com incluirArquivados; o da lixeira nunca (spec 055-A2).
func Arvore(ctx context.Context, b Transacional, quem sessao.Identidade, incluirArquivados bool) ([]EspacoClickNM, error) {
	if err := PrimeiraExecucao(ctx, b, quem.TenantID); err != nil {
		return nil, err
	}
	return montarArvore(ctx, db.New(b), quem, pgtype.UUID{}, incluirArquivados)
}

// montarArvore lê espaços visíveis (só o dado, se so for válido), pastas e listas, e encaixa cada uma no pai.
func montarArvore(ctx context.Context, q *db.Queries, quem sessao.Identidade, so pgtype.UUID, incluirArquivados bool) ([]EspacoClickNM, error) {
	es, err := q.ListarEspacosVisiveis(ctx, db.ListarEspacosVisiveisParams{
		TenantID: quem.TenantID, VeTodos: podeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID,
		IncluirArquivados: incluirArquivados,
	})
	if err != nil {
		return nil, fmt.Errorf("listar espaços: %w", err)
	}
	ids := make([]pgtype.UUID, 0, len(es))
	saida := make([]EspacoClickNM, 0, len(es))
	for _, e := range es {
		if so.Valid && e.ID != so {
			continue
		}
		ids = append(ids, e.ID)
		saida = append(saida, espacoDe(e))
	}
	pastas, err := q.ListarPastasDosEspacos(ctx, db.ListarPastasDosEspacosParams{TenantID: quem.TenantID, EspacoIds: ids,
		IncluirArquivados: incluirArquivados})
	if err != nil {
		return nil, fmt.Errorf("listar pastas: %w", err)
	}
	listas, err := q.ListarListasDosEspacos(ctx, db.ListarListasDosEspacosParams{TenantID: quem.TenantID, EspacoIds: ids,
		IncluirArquivados: incluirArquivados})
	if err != nil {
		return nil, fmt.Errorf("listar listas: %w", err)
	}
	encaixar(saida, pastas, listas)
	return saida, nil
}

func encaixar(saida []EspacoClickNM, pastas []db.ListarPastasDosEspacosRow, listas []db.ListarListasDosEspacosRow) {
	espacoIdx := map[string]int{}
	for i, e := range saida {
		espacoIdx[e.ID] = i
	}
	pastaIdx := map[string][2]int{}
	for _, p := range pastas {
		i := espacoIdx[p.EspacoID.String()]
		pastaIdx[p.ID.String()] = [2]int{i, len(saida[i].Pastas)}
		saida[i].Pastas = append(saida[i].Pastas, PastaClickNM{
			ID: p.ID.String(), EspacoID: p.EspacoID.String(), Nome: p.Nome, Cor: p.Cor,
			StatusProprios: p.StatusProprios, ArquivadoEm: quandoOuNulo(p.ArquivadoEm), Listas: []ListaClickNM{},
		})
	}
	for _, l := range listas {
		item := listaDe(l)
		if pi, ok := pastaIdx[item.PastaID]; ok {
			saida[pi[0]].Pastas[pi[1]].Listas = append(saida[pi[0]].Pastas[pi[1]].Listas, item)
			continue
		}
		if item.PastaID != "" { // a pasta ficou de fora (arquivada): a lista some com ela
			continue
		}
		i := espacoIdx[item.EspacoID]
		saida[i].Listas = append(saida[i].Listas, item)
	}
}

func espacoDe(e db.ListarEspacosVisiveisRow) EspacoClickNM {
	membros := make([]string, 0, len(e.Membros))
	for _, m := range e.Membros {
		membros = append(membros, m.String())
	}
	return EspacoClickNM{
		ID: e.ID.String(), Nome: e.Nome, Cor: e.Cor, Icone: e.Icone.String, Privado: e.Privado, Padrao: e.Padrao,
		Membros: membros, ArquivadoEm: quandoOuNulo(e.ArquivadoEm), Pastas: []PastaClickNM{}, Listas: []ListaClickNM{},
	}
}

func listaDe(l db.ListarListasDosEspacosRow) ListaClickNM {
	r := ListaClickNM{
		ID: l.ID.String(), EspacoID: l.EspacoID.String(), PastaID: idOuVazio(l.PastaID), Nome: l.Nome, Cor: l.Cor,
		Entrada: l.Entrada, StatusProprios: l.StatusProprios, Abertas: l.Abertas, ArquivadoEm: quandoOuNulo(l.ArquivadoEm),
	}
	if l.SprintNumero.Valid {
		r.Sprint = &SprintNaArvore{Numero: int(l.SprintNumero.Int32), Inicio: dataTexto(l.SprintInicio),
			Fim: dataTexto(l.SprintFim), Estado: l.SprintEstado.String}
	}
	return r
}

func arvoreHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		es, err := Arvore(r.Context(), b, quem, r.URL.Query().Get("incluirArquivados") == "true")
		if err != nil {
			falharClickNM(w, r, "árvore", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"espacos": es})
	}
}

// quandoOuNulo traduz o instante nulo para o null do contrato.
func quandoOuNulo(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}
