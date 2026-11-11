package marketing

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/funil"
	"github.com/Crud-Make/nm2/back/internal/marketing/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// periodos são os dias do seletor (cenário 1).
var periodos = map[int32]bool{30: true, 90: true, 180: true, 365: true}

// GrupoDireto é o "Chegou direto": conversa sem fonte (cenários 3 e 5).
const GrupoDireto = "direto"

// DetalheOrigem é o indicador ou a fonte dentro do grupo.
type DetalheOrigem struct {
	Nome      string `json:"nome"`
	Contatos  int    `json:"contatos"`
	ContatoID string `json:"contatoId,omitempty"` // o indicador, quando é contato do sistema (037-C)
}

// GrupoOrigem é um grupo do "De onde vêm" (cenário 4); só aparece grupo com contatos.
type GrupoOrigem struct {
	Grupo           string          `json:"grupo"`
	Contatos        int             `json:"contatos"`
	Fecharam        int             `json:"fecharam"`
	ParadosLeadNovo int             `json:"paradosLeadNovo"`
	Detalhes        []DetalheOrigem `json:"detalhes"`
}

// Origem é o schema OrigemDosContatos do contrato; ChegouDireto alimenta o aviso do ponto cego (cenário 5).
type Origem struct {
	Dias         int32         `json:"dias"`
	Total        int           `json:"total"`
	ChegouDireto int           `json:"chegouDireto"`
	Grupos       []GrupoOrigem `json:"grupos"`
}

// OrigemDosContatos agrupa os contatos criados nos últimos dias por origem, com quantos fecharam e quantos estão
// parados em Lead novo, este pela consulta exportada do funil (cenários 2 a 5).
func OrigemDosContatos(ctx context.Context, b Banco, tenant pgtype.UUID, dias int32) (Origem, error) {
	linhas, err := db.New(b).OrigemDosContatos(ctx, db.OrigemDosContatosParams{TenantID: tenant, Dias: dias})
	if err != nil {
		return Origem{}, fmt.Errorf("origem dos contatos: %w", err)
	}
	parados, err := paradosEmLeadNovo(ctx, b, tenant, linhas)
	if err != nil {
		return Origem{}, err
	}
	o := Origem{Dias: dias, Total: len(linhas), Grupos: []GrupoOrigem{}}
	por := map[string]*GrupoOrigem{}
	for _, l := range linhas {
		g := por[l.Grupo]
		if g == nil {
			g = &GrupoOrigem{Grupo: l.Grupo}
			por[l.Grupo] = g
		}
		g.Contatos++
		g.Fecharam += btoi(l.Fechou)
		g.ParadosLeadNovo += btoi(parados[l.ContatoID])
		if l.Detalhe != "" {
			g.Detalhes = somarDetalhe(g.Detalhes, l.Detalhe, idDoContato(l.DetalheContatoID))
		}
	}
	for _, g := range por {
		slices.SortFunc(g.Detalhes, func(a, b DetalheOrigem) int { return cmp.Or(b.Contatos-a.Contatos, cmp.Compare(a.Nome, b.Nome)) })
		if g.Detalhes == nil {
			g.Detalhes = []DetalheOrigem{}
		}
		o.Grupos = append(o.Grupos, *g)
	}
	slices.SortFunc(o.Grupos, func(a, b GrupoOrigem) int { return cmp.Or(b.Contatos-a.Contatos, cmp.Compare(a.Grupo, b.Grupo)) })
	if g := por[GrupoDireto]; g != nil {
		o.ChegouDireto = g.Contatos
	}
	return o, nil
}

// paradosEmLeadNovo marca os contatos que o funil tem como lead na etapa de chave lead_novo.
func paradosEmLeadNovo(ctx context.Context, b Banco, tenant pgtype.UUID, linhas []db.OrigemDosContatosRow) (map[pgtype.UUID]bool, error) {
	if len(linhas) == 0 {
		return nil, nil
	}
	etapas, err := funil.Etapas(ctx, b, tenant)
	if err != nil {
		return nil, fmt.Errorf("etapas do funil: %w", err)
	}
	i := slices.IndexFunc(etapas, func(e funil.Etapa) bool { return e.Chave == "lead_novo" })
	if i < 0 {
		return nil, nil
	}
	ids := make([]pgtype.UUID, 0, len(linhas))
	for _, l := range linhas {
		ids = append(ids, l.ContatoID)
	}
	situacao, err := funil.SituacaoDosContatos(ctx, b, tenant, ids)
	if err != nil {
		return nil, fmt.Errorf("situação no funil: %w", err)
	}
	parados := make(map[pgtype.UUID]bool, len(situacao))
	for id, s := range situacao {
		parados[id] = s.Lead && s.EtapaID.Valid && s.EtapaID.String() == etapas[i].ID
	}
	return parados, nil
}

// somarDetalhe junta por nome e contato: dois indicadores com o mesmo nome não se misturam.
func somarDetalhe(d []DetalheOrigem, nome, contatoID string) []DetalheOrigem {
	if i := slices.IndexFunc(d, func(x DetalheOrigem) bool { return x.Nome == nome && x.ContatoID == contatoID }); i >= 0 {
		d[i].Contatos++
		return d
	}
	return append(d, DetalheOrigem{Nome: nome, Contatos: 1, ContatoID: contatoID})
}

func idDoContato(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return id.String()
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// diasDaURL lê ?dias, que só vale 30, 90, 180 ou 365 (cenário 1); fora disso devolve false (400).
func diasDaURL(r *http.Request, padrao int32) (int32, bool) {
	s := r.URL.Query().Get("dias")
	if s == "" {
		return padrao, true
	}
	d, err := strconv.ParseInt(s, 10, 32)
	return int32(d), err == nil && periodos[int32(d)]
}

func origemHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dias, ok := diasDaURL(r, 90)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Período inválido")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		o, err := OrigemDosContatos(r.Context(), b, tenant, dias)
		if err != nil {
			falhar(w, r, "origem dos contatos", err)
			return
		}
		responder(w, http.StatusOK, o)
	}
}
