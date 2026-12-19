package controladoria

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxEditar é o corpo-max do PATCH /v1/clientes/{id} no contrato.
const corpoMaxEditar = 4096

const (
	tituloStatusInvalido   = "Status inválido"
	tituloUrgenciaInvalida = "Urgência inválida"
	tituloPrazoInvalido    = "Prazo estimado inválido"
)

var urgencias = map[string]bool{"sem_pressa": true, "normal": true, "alta": true, "urgente": true}

// Editar grava só os campos listados em p.Campos e devolve a pasta (cenários 16, 17 e 46).
func Editar(ctx context.Context, b Banco, p db.EditarPastaParams) (PastaCliente, error) {
	if slices.Contains(p.Campos, "area") {
		if err := areaAtiva(ctx, b, p.TenantID, p.Area.String); err != nil {
			return PastaCliente{}, err
		}
	}
	n, err := db.New(b).EditarPasta(ctx, p)
	if err = erroDeChave(err); err != nil {
		return PastaCliente{}, fmt.Errorf("editar pasta: %w", err)
	}
	if n == 0 {
		return PastaCliente{}, ErrClienteNaoEncontrado
	}
	return Ver(ctx, b, p.TenantID, p.ID)
}

// campo separa o ausente (presente false) do null (nulo true) no JSON do PATCH.
type campo struct {
	presente, nulo bool
	valor          string
}

func (c *campo) UnmarshalJSON(b []byte) error {
	c.presente = true
	if string(b) == "null" {
		c.nulo = true
		return nil
	}
	return json.Unmarshal(b, &c.valor)
}

type corpoEditar struct {
	Nome           campo `json:"nome"`
	Area           campo `json:"area"`
	Status         campo `json:"status"`
	Urgencia       campo `json:"urgencia"`
	Titulo         campo `json:"titulo"`
	Descricao      campo `json:"descricao"`
	PrazoEstimado  campo `json:"prazoEstimado"`
	CpfCnpj        campo `json:"cpfCnpj"`
	Nascimento     campo `json:"nascimento"`
	Telefone       campo `json:"telefone"`
	Email          campo `json:"email"`
	Rg             campo `json:"rg"`
	EstadoCivil    campo `json:"estadoCivil"`
	Profissao      campo `json:"profissao"`
	Endereco       campo `json:"endereco"`
	Cep            campo `json:"cep"`
	NumeroContrato campo `json:"numeroContrato"`
	PalavrasChave  campo `json:"palavrasChave"`
	AdvogadoID     campo `json:"advogadoId"`
	EstagiarioID   campo `json:"estagiarioId"`
	Cor            campo `json:"cor"`
	GrupoID        campo `json:"grupoId"`
}

// textoLivre é um campo de texto que aceita null, com o maxLength do contrato.
type textoLivre struct {
	nome    string
	c       campo
	max     int
	destino *pgtype.Text
}

func (c corpoEditar) textos(p *db.EditarPastaParams) []textoLivre {
	return []textoLivre{
		{"titulo", c.Titulo, 200, &p.Titulo}, {"descricao", c.Descricao, 2000, &p.Descricao},
		{"telefone", c.Telefone, 30, &p.Telefone}, {"email", c.Email, 200, &p.Email}, {"rg", c.Rg, 30, &p.Rg},
		{"estadoCivil", c.EstadoCivil, 40, &p.EstadoCivil}, {"profissao", c.Profissao, 100, &p.Profissao},
		{"endereco", c.Endereco, 300, &p.Endereco}, {"cep", c.Cep, 10, &p.Cep},
		{"numeroContrato", c.NumeroContrato, 60, &p.NumeroContrato}, {"palavrasChave", c.PalavrasChave, 300, &p.PalavrasChave},
	}
}

// formato preenche os textos livres e os responsáveis; false é 400 (tamanho, uuid ou corpo vazio).
func (c corpoEditar) formato(p *db.EditarPastaParams) bool {
	for _, t := range c.textos(p) {
		if !t.c.presente {
			continue
		}
		if utf8.RuneCountInString(t.c.valor) > t.max {
			return false
		}
		p.Campos = append(p.Campos, t.nome)
		*t.destino = textoOuNulo(strings.TrimSpace(t.c.valor))
	}
	for nome, r := range map[string]struct {
		c       campo
		destino *pgtype.UUID
	}{"advogadoId": {c.AdvogadoID, &p.AdvogadoID}, "estagiarioId": {c.EstagiarioID, &p.EstagiarioID}, "grupoId": {c.GrupoID, &p.GrupoID}} {
		if !r.c.presente {
			continue
		}
		if !r.c.nulo && r.destino.Scan(r.c.valor) != nil {
			return false
		}
		p.Campos = append(p.Campos, nome)
	}
	return utf8.RuneCountInString(c.Nome.valor) <= 200 && utf8.RuneCountInString(c.CpfCnpj.valor) <= 20
}

// conferir preenche os campos com regra e devolve o título do 422 (cenário 44).
func (c corpoEditar) conferir(p *db.EditarPastaParams) string {
	obrigatorios := []struct {
		nome, titulo string
		c            campo
		valido       func(string) bool
	}{
		{"nome", tituloNomeVazio, c.Nome, func(s string) bool { return strings.TrimSpace(s) != "" }},
		{"area", tituloAreaInvalida, c.Area, func(s string) bool { return areaFormato(s) }},
		{"status", tituloStatusInvalido, c.Status, func(s string) bool { return status[s] }},
		{"urgencia", tituloUrgenciaInvalida, c.Urgencia, func(s string) bool { return urgencias[s] }},
	}
	for _, o := range obrigatorios {
		if o.c.presente && (o.c.nulo || !o.valido(o.c.valor)) {
			return o.titulo
		}
		if o.c.presente {
			p.Campos = append(p.Campos, o.nome)
		}
	}
	p.Nome, p.Area, p.Status, p.Urgencia = strings.TrimSpace(c.Nome.valor), textoOuNulo(c.Area.valor), c.Status.valor, c.Urgencia.valor
	if titulo := cmp.Or(c.conferirDatas(p), c.conferirCor(p)); titulo != "" {
		return titulo
	}
	if c.CpfCnpj.presente && !c.CpfCnpj.nulo && c.CpfCnpj.valor != "" {
		doc, ok := NormalizarDocumento(c.CpfCnpj.valor)
		if !ok {
			return tituloDocInvalido
		}
		p.CpfCnpj = textoOuNulo(doc)
	}
	if c.CpfCnpj.presente {
		p.Campos = append(p.Campos, "cpfCnpj")
	}
	return ""
}

func (c corpoEditar) conferirDatas(p *db.EditarPastaParams) string {
	datas := []struct {
		nome, titulo string
		c            campo
		destino      *pgtype.Date
	}{
		{"prazoEstimado", tituloPrazoInvalido, c.PrazoEstimado, &p.PrazoEstimado},
		{"nascimento", tituloDataInvalida, c.Nascimento, &p.Nascimento},
	}
	for _, d := range datas {
		if !d.c.presente {
			continue
		}
		p.Campos = append(p.Campos, d.nome)
		if d.c.nulo || d.c.valor == "" {
			continue
		}
		t, err := time.Parse(time.DateOnly, d.c.valor)
		if err != nil {
			return d.titulo
		}
		*d.destino = pgtype.Date{Time: t, Valid: true}
	}
	return ""
}

func editarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := idsDoCaminho(r, "id")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
			return
		}
		var c corpoEditar
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, tituloDadosInvalidos)
			return
		}
		p := db.EditarPastaParams{ID: ids[0]}
		if !c.formato(&p) {
			sessao.Problema(w, http.StatusBadRequest, tituloDadosInvalidos)
			return
		}
		if titulo := c.conferir(&p); titulo != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, titulo)
			return
		}
		if len(p.Campos) == 0 { // minProperties: 1
			sessao.Problema(w, http.StatusBadRequest, tituloDadosInvalidos)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		p.TenantID, p.AutorID = quem.TenantID, quem.UsuarioID
		pasta, err := Editar(r.Context(), b, p)
		switch {
		case errors.Is(err, ErrAreaInvalida):
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloAreaInvalida)
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case errors.Is(err, ErrResponsavelForaDaEquipe):
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloResponsavel)
		case errors.Is(err, ErrGrupoNaoEncontrado):
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloGrupoNaoEncontrado)
		case err != nil:
			falhar(w, r, "editar pasta", err)
		default:
			responder(w, http.StatusOK, pasta)
		}
	}
}
