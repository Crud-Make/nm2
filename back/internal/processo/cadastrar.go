package processo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Erros do cadastro que viram 400 e 404 na rota.
var (
	ErrCNJInvalido          = errors.New("número CNJ inválido")
	ErrContatoNaoEncontrado = errors.New("contato não encontrado")
)

// Títulos que a tela mostra (combinados com o front).
const (
	tituloCNJInvalido   = "Número do processo inválido: confira os 20 dígitos e o dígito verificador"
	tituloDadosInvalido = "Dados do processo inválidos"
)

// NovoProcesso é o cadastro da equipe; Situacao vazia = ativo.
type NovoProcesso struct {
	NumeroCNJ      string
	ContatoID      pgtype.UUID
	Area           string
	ParteContraria string
	Situacao       string
	SegredoJustica bool
	CriadoPor      pgtype.UUID
}

// Cadastrar cria o processo; número que o escritório já tem devolve o existente sem mudar nada (criado = false).
func Cadastrar(ctx context.Context, b Banco, tenantID pgtype.UUID, n NovoProcesso) (Processo, bool, error) {
	cnj, ok := NormalizarCNJ(n.NumeroCNJ)
	if !ok {
		return Processo{}, false, ErrCNJInvalido
	}
	if n.ContatoID.Valid {
		nomes, err := contato.Nomes(ctx, b, tenantID, []pgtype.UUID{n.ContatoID})
		if err != nil {
			return Processo{}, false, fmt.Errorf("conferir contato: %w", err)
		}
		if _, achou := nomes[n.ContatoID]; !achou {
			return Processo{}, false, ErrContatoNaoEncontrado
		}
	}
	q := db.New(b)
	id, err := q.CadastrarProcesso(ctx, db.CadastrarProcessoParams{
		TenantID: tenantID, NumeroCnj: cnj, ContatoID: n.ContatoID, Area: textoOuNulo(n.Area),
		ParteContraria: textoOuNulo(n.ParteContraria), Situacao: n.Situacao, SegredoJustica: n.SegredoJustica,
		CriadoPor: n.CriadoPor,
	})
	criado := err == nil
	if errors.Is(err, pgx.ErrNoRows) {
		id, err = q.ProcessoPorNumero(ctx, db.ProcessoPorNumeroParams{TenantID: tenantID, NumeroCnj: cnj})
	}
	if err != nil {
		return Processo{}, false, fmt.Errorf("cadastrar processo: %w", err)
	}
	p, err := VerProcesso(ctx, b, tenantID, id)
	return p, criado, err
}

func textoOuNulo(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

type corpoCadastro struct {
	NumeroCnj      string `json:"numeroCnj"`
	ContatoID      string `json:"contatoId"`
	Area           string `json:"area"`
	ParteContraria string `json:"parteContraria"`
	Situacao       string `json:"situacao"`
	SegredoJustica bool   `json:"segredoJustica"`
}

// novo confere os limites do contrato; o número é conferido no caso de uso.
func (c corpoCadastro) novo() (NovoProcesso, bool) {
	n := NovoProcesso{NumeroCNJ: c.NumeroCnj, Area: c.Area, ParteContraria: c.ParteContraria,
		Situacao: c.Situacao, SegredoJustica: c.SegredoJustica}
	if n.Situacao == "" {
		n.Situacao = Ativo
	}
	if c.ContatoID != "" && n.ContatoID.Scan(c.ContatoID) != nil {
		return NovoProcesso{}, false
	}
	return n, situacaoValida(n.Situacao) && utf8.RuneCountInString(c.NumeroCnj) <= 30 &&
		utf8.RuneCountInString(n.Area) <= 80 && utf8.RuneCountInString(n.ParteContraria) <= 200
}

func cadastrarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c corpoCadastro
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, tituloDadosInvalido)
			return
		}
		n, ok := c.novo()
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, tituloDadosInvalido)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		n.CriadoPor = quem.UsuarioID
		p, criado, err := Cadastrar(r.Context(), b, quem.TenantID, n)
		switch {
		case errors.Is(err, ErrCNJInvalido):
			sessao.Problema(w, http.StatusBadRequest, tituloCNJInvalido)
		case errors.Is(err, ErrContatoNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Contato não encontrado")
		case err != nil:
			falhar(w, r, "cadastrar processo", err)
		case criado:
			responderCom(w, http.StatusCreated, p.paraJSON())
		default:
			responder(w, p.paraJSON())
		}
	}
}
