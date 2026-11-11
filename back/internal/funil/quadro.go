package funil

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// maxBusca é o maxLength do parâmetro busca no contrato.
const maxBusca = 100

// Responsavel é quem assumiu a conversa; nulo enquanto o agente atende.
type Responsavel struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// Cartao é o schema CartaoFunil do contrato (item 5).
type Cartao struct {
	ContatoID   string       `json:"contatoId"`
	ConversaID  string       `json:"conversaId,omitempty"`
	Nome        string       `json:"nome"`
	Telefone    string       `json:"telefone"`
	Responsavel *Responsavel `json:"responsavel,omitempty"`
	EtapaID     string       `json:"etapaId"`
	EtapaDesde  time.Time    `json:"etapaDesde"`
}

// Coluna é uma etapa ligada com o total sem a busca e os cartões que passam nela (item 8).
type Coluna struct {
	Etapa   Etapa    `json:"etapa"`
	Total   int64    `json:"total"`
	Cartoes []Cartao `json:"cartoes"`
}

// Quadro monta as colunas das etapas ligadas, na ordem; contato em etapa desligada não aparece (item 2).
func Quadro(ctx context.Context, b Banco, tenant pgtype.UUID, busca string) ([]Coluna, error) {
	etapas, err := Etapas(ctx, b, tenant)
	if err != nil {
		return nil, err
	}
	q := db.New(b)
	totais, err := q.ContarPorEtapa(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("contar por etapa: %w", err)
	}
	linhas, err := q.ListarCartoes(ctx, db.ListarCartoesParams{TenantID: tenant, Busca: busca})
	if err != nil {
		return nil, fmt.Errorf("listar cartões: %w", err)
	}
	porEtapa := map[string]*Coluna{}
	colunas := make([]Coluna, 0, len(etapas))
	for _, e := range etapas {
		if e.Ativa {
			colunas = append(colunas, Coluna{Etapa: e, Cartoes: []Cartao{}})
		}
	}
	for i := range colunas {
		porEtapa[colunas[i].Etapa.ID] = &colunas[i]
	}
	for _, t := range totais {
		if c := porEtapa[t.EtapaID.String()]; c != nil {
			c.Total = t.Total
		}
	}
	for _, l := range linhas {
		if c := porEtapa[l.EtapaID.String()]; c != nil {
			c.Cartoes = append(c.Cartoes, cartaoDe(l))
		}
	}
	return colunas, nil
}

func cartaoDe(l db.ListarCartoesRow) Cartao {
	c := Cartao{ContatoID: l.ContatoID.String(), Nome: l.Nome, Telefone: l.IDExterno, EtapaID: l.EtapaID.String(), EtapaDesde: l.EtapaDesde.Time}
	if l.ConversaID.Valid {
		c.ConversaID = l.ConversaID.String()
	}
	if l.AssumidaPor.Valid {
		c.Responsavel = &Responsavel{l.AssumidaPor.String(), l.ResponsavelNome.String}
	}
	return c
}

func quadroHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		busca := strings.TrimSpace(r.URL.Query().Get("busca"))
		if utf8.RuneCountInString(busca) > maxBusca || strings.ContainsRune(busca, 0) {
			sessao.Problema(w, http.StatusBadRequest, "Busca inválida")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		colunas, err := Quadro(r.Context(), b, tenant, busca)
		if err != nil {
			falhar(w, r, "montar quadro", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"colunas": colunas})
	}
}

func etapasHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		etapas, err := Etapas(r.Context(), b, tenant)
		if err != nil {
			falhar(w, r, "listar etapas", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": etapas})
	}
}
