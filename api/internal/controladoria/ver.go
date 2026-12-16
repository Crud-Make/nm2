package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ContatoDaPasta é o contato do WhatsApp ou Instagram ligado à pasta.
type ContatoDaPasta struct {
	ID    string `json:"id"`
	Nome  string `json:"nome"`
	Canal string `json:"canal"`
}

// PastaCliente é a pasta /controladoria/:id (schema PastaCliente do contrato).
type PastaCliente struct {
	ID                      string           `json:"id"`
	Nome                    string           `json:"nome"`
	Area                    string           `json:"area"`
	Status                  string           `json:"status"`
	Urgencia                string           `json:"urgencia"`
	Cor                     string           `json:"cor,omitempty"`
	Titulo                  string           `json:"titulo,omitempty"`
	Descricao               string           `json:"descricao,omitempty"`
	PrazoEstimado           string           `json:"prazoEstimado,omitempty"`
	CpfCnpj                 string           `json:"cpfCnpj,omitempty"`
	Nascimento              string           `json:"nascimento,omitempty"`
	Telefone                string           `json:"telefone,omitempty"`
	Email                   string           `json:"email,omitempty"`
	Rg                      string           `json:"rg,omitempty"`
	EstadoCivil             string           `json:"estadoCivil,omitempty"`
	Profissao               string           `json:"profissao,omitempty"`
	Endereco                string           `json:"endereco,omitempty"`
	Cep                     string           `json:"cep,omitempty"`
	NumeroContrato          string           `json:"numeroContrato,omitempty"`
	ProcessamentoAutorizado bool             `json:"processamentoAutorizado"`
	PalavrasChave           string           `json:"palavrasChave,omitempty"`
	Advogado                *Responsavel     `json:"advogado,omitempty"`
	Estagiario              *Responsavel     `json:"estagiario,omitempty"`
	Contatos                []ContatoDaPasta `json:"contatos"`
	CriadoEm                time.Time        `json:"criadoEm"`
	AtualizadoEm            time.Time        `json:"atualizadoEm"`
}

// Ver lê a pasta e os contatos ligados; de outro tenant, arquivada ou inexistente é ErrClienteNaoEncontrado (cenário 23).
func Ver(ctx context.Context, b Banco, tenantID, id pgtype.UUID) (PastaCliente, error) {
	q := db.New(b)
	p, err := q.VerPasta(ctx, db.VerPastaParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return PastaCliente{}, ErrClienteNaoEncontrado
	}
	if err != nil {
		return PastaCliente{}, fmt.Errorf("ver pasta: %w", err)
	}
	contatos, err := q.ListarContatosDaPasta(ctx, db.ListarContatosDaPastaParams{TenantID: tenantID, ClienteID: id})
	if err != nil {
		return PastaCliente{}, fmt.Errorf("contatos da pasta: %w", err)
	}
	pasta := pastaDe(p)
	if pasta.ProcessamentoAutorizado, err = ProcessamentoAutorizado(ctx, b, tenantID, id); err != nil {
		return PastaCliente{}, err
	}
	for _, c := range contatos {
		pasta.Contatos = append(pasta.Contatos, ContatoDaPasta{ID: c.ID.String(), Nome: c.Nome, Canal: c.Canal})
	}
	return pasta, nil
}

func pastaDe(p db.VerPastaRow) PastaCliente {
	return PastaCliente{
		ID: p.ID.String(), Nome: p.Nome, Area: p.Area.String, Status: p.Status, Urgencia: p.Urgencia, Cor: p.Cor.String,
		Titulo: p.Titulo.String, Descricao: p.Descricao.String, PrazoEstimado: data(p.PrazoEstimado),
		CpfCnpj: p.CpfCnpj.String, Nascimento: data(p.Nascimento), Telefone: p.Telefone.String, Email: p.Email.String,
		Rg: p.Rg.String, EstadoCivil: p.EstadoCivil.String, Profissao: p.Profissao.String, Endereco: p.Endereco.String,
		Cep: p.Cep.String, NumeroContrato: p.NumeroContrato.String, PalavrasChave: p.PalavrasChave.String,
		Advogado:   responsavel(p.AdvogadoID, p.AdvogadoNome.String),
		Estagiario: responsavel(p.EstagiarioID, p.EstagiarioNome.String),
		Contatos:   []ContatoDaPasta{}, CriadoEm: p.CriadoEm.Time, AtualizadoEm: p.AtualizadoEm.Time,
	}
}

func data(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return d.Time.Format(time.DateOnly)
}

// idsDoCaminho lê os uuids do caminho; malformado é tratado como inexistente (404).
func idsDoCaminho(r *http.Request, nomes ...string) ([]pgtype.UUID, bool) {
	ids := make([]pgtype.UUID, len(nomes))
	for i, n := range nomes {
		if ids[i].Scan(r.PathValue(n)) != nil {
			return nil, false
		}
	}
	return ids, true
}

func verHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := idsDoCaminho(r, "id")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		pasta, err := Ver(r.Context(), b, tenant, ids[0])
		switch {
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case err != nil:
			falhar(w, r, "ver pasta", err)
		default:
			responder(w, http.StatusOK, pasta)
		}
	}
}
