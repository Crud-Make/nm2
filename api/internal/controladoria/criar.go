package controladoria

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/listas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// EventoPastaCriada sai uma vez por pasta nova, só com tenant e id (spec 031, "Valor e medição": sem nome nem CPF).
const EventoPastaCriada = "cliente.pasta_criada.v1"

var eventoPastaCriada = eventos.Declarar(EventoPastaCriada)

// ErrResponsavelForaDaEquipe vira 422: advogado ou estagiário que não é usuário do escritório.
var ErrResponsavelForaDaEquipe = errors.New("responsável fora da equipe")

// ErrAreaInvalida vira 422: área fora da lista area_direito ligada do escritório.
var ErrAreaInvalida = errors.New("área fora da lista")

// areaAtiva confere a área contra a lista do tenant (listas da plataforma).
// areaOpcional deixa a pasta sem área (NULL) quando ninguém informou: a pasta aberta pelo Caco (spec 077).
func areaOpcional(ctx context.Context, b Banco, tenantID pgtype.UUID, area string) error {
	if area == "" {
		return nil
	}
	return areaAtiva(ctx, b, tenantID, area)
}

func areaAtiva(ctx context.Context, b Banco, tenantID pgtype.UUID, area string) error {
	ok, err := listas.Ativa(ctx, b, tenantID, "area_direito", area)
	if err != nil {
		return fmt.Errorf("ler áreas: %w", err)
	}
	if !ok {
		return ErrAreaInvalida
	}
	return nil
}

// Títulos que a tela mostra; os de 422 dizem o campo (cenário 44).
const (
	tituloDadosInvalidos = "Dados da pasta inválidos"
	tituloNomeVazio      = "Nome do cliente é obrigatório"
	tituloAreaInvalida   = "Área jurídica inválida"
	tituloDocInvalido    = "CPF/CNPJ inválido: confira os dígitos"
	tituloDataInvalida   = "Data de nascimento inválida"
	tituloResponsavel    = "Responsável não é da equipe do escritório"
	tituloChaveInvalida  = "Idempotency-Key inválida"
	tituloNaoEncontrado  = "Pasta não encontrada"
)

// NovoCliente é a pasta nova, já conferida; ChaveIdempotencia vazia = sem repetição protegida.
type NovoCliente struct {
	Nome, Area, CpfCnpj, Telefone, Email, NumeroContrato string
	Nascimento                                           pgtype.Date
	AdvogadoID, EstagiarioID, GrupoID                    pgtype.UUID
	ChaveIdempotencia                                    string
}

// Nomes resolve o nome dos usuários do tenant (porta do módulo usuario).
type Nomes func(ctx context.Context, tenantID pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)

// Criar abre a pasta em falta_documento com o barema base; a mesma chave devolve a pasta já criada (cenários 8, 10 e 43).
func Criar(ctx context.Context, b Transacional, nomes Nomes, tenantID pgtype.UUID, n NovoCliente) (ClienteDaCarteira, error) {
	if err := areaOpcional(ctx, b, tenantID, n.Area); err != nil {
		return ClienteDaCarteira{}, err
	}
	var c db.CriarClienteRow
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		if c, err = criarCliente(ctx, tx, tenantID, n); err != nil || !c.Criada {
			return err // repetir a Idempotency-Key não publica de novo
		}
		if err = db.New(tx).CopiarBaremaBase(ctx, db.CopiarBaremaBaseParams{TenantID: tenantID, ClienteID: c.ID}); err != nil {
			return fmt.Errorf("copiar barema base: %w", err) // cenário 11: a pasta nasce com o base
		}
		return eventos.Publicar(ctx, tx, tenantID, eventos.Evento{Nome: eventoPastaCriada, Chave: c.ID.String(), Dados: eventos.Dados{"clienteId": c.ID.String()}})
	})
	if err != nil {
		return ClienteDaCarteira{}, err
	}
	if c.Criada {
		slog.InfoContext(ctx, EventoPastaCriada, "tenant_id", tenantID.String(), "cliente_id", c.ID.String())
	}
	quem, err := nomes(ctx, tenantID, []pgtype.UUID{c.AdvogadoID, c.EstagiarioID})
	if err != nil {
		return ClienteDaCarteira{}, fmt.Errorf("nomes dos responsáveis: %w", err)
	}
	return ClienteDaCarteira{
		ID: c.ID.String(), Nome: c.Nome, CpfCnpj: c.CpfCnpj.String, Area: c.Area.String, Status: c.Status,
		Advogado: responsavel(c.AdvogadoID, quem[c.AdvogadoID]), Estagiario: responsavel(c.EstagiarioID, quem[c.EstagiarioID]),
	}, nil
}

func criarCliente(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, n NovoCliente) (db.CriarClienteRow, error) {
	c, err := db.New(tx).CriarCliente(ctx, db.CriarClienteParams{
		TenantID: tenantID, Nome: n.Nome, CpfCnpj: textoOuNulo(n.CpfCnpj), Nascimento: n.Nascimento,
		Telefone: textoOuNulo(n.Telefone), Email: textoOuNulo(n.Email), Area: textoOuNulo(n.Area),
		AdvogadoID: n.AdvogadoID, EstagiarioID: n.EstagiarioID, NumeroContrato: textoOuNulo(n.NumeroContrato),
		ChaveIdempotencia: textoOuNulo(n.ChaveIdempotencia), GrupoID: n.GrupoID,
	})
	if err = erroDeChave(err); err != nil {
		return c, fmt.Errorf("criar cliente: %w", err)
	}
	return c, nil
}

type corpoCriar struct {
	Nome           string `json:"nome"`
	Area           string `json:"area"`
	CpfCnpj        string `json:"cpfCnpj"`
	Telefone       string `json:"telefone"`
	Email          string `json:"email"`
	Nascimento     string `json:"nascimento"`
	AdvogadoID     string `json:"advogadoId"`
	EstagiarioID   string `json:"estagiarioId"`
	NumeroContrato string `json:"numeroContrato"`
	GrupoID        string `json:"grupoId"`
}

// formatoValido confere tamanhos e uuids do contrato (400).
func (c corpoCriar) formatoValido(n *NovoCliente) bool {
	tamanhos := utf8.RuneCountInString(c.Nome) <= 200 && utf8.RuneCountInString(c.CpfCnpj) <= 20 &&
		utf8.RuneCountInString(c.Telefone) <= 30 && utf8.RuneCountInString(c.Email) <= 200 &&
		utf8.RuneCountInString(c.NumeroContrato) <= 60
	return tamanhos && uuidOpcional(c.AdvogadoID, &n.AdvogadoID) && uuidOpcional(c.EstagiarioID, &n.EstagiarioID) &&
		uuidOpcional(c.GrupoID, &n.GrupoID)
}

// novo devolve a pasta conferida ou o título do 422 (cenário 44).
func (c corpoCriar) novo(n *NovoCliente) string {
	n.Nome, n.Area = strings.TrimSpace(c.Nome), c.Area
	n.Telefone, n.Email, n.NumeroContrato = strings.TrimSpace(c.Telefone), strings.TrimSpace(c.Email), strings.TrimSpace(c.NumeroContrato)
	switch {
	case n.Nome == "":
		return tituloNomeVazio
	case !areaFormato(n.Area):
		return tituloAreaInvalida
	}
	if c.CpfCnpj != "" {
		doc, ok := NormalizarDocumento(c.CpfCnpj)
		if !ok {
			return tituloDocInvalido
		}
		n.CpfCnpj = doc
	}
	if c.Nascimento != "" {
		d, err := time.Parse(time.DateOnly, c.Nascimento)
		if err != nil {
			return tituloDataInvalida
		}
		n.Nascimento = pgtype.Date{Time: d, Valid: true}
	}
	return ""
}

func criarHTTP(b Transacional, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var n NovoCliente
		if chave := r.Header.Get("Idempotency-Key"); chave != "" {
			var u pgtype.UUID
			if u.Scan(chave) != nil {
				sessao.Problema(w, http.StatusBadRequest, tituloChaveInvalida)
				return
			}
			n.ChaveIdempotencia = u.String()
		}
		var c corpoCriar
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, tituloDadosInvalidos)
			return
		}
		if !c.formatoValido(&n) {
			sessao.Problema(w, http.StatusBadRequest, tituloDadosInvalidos)
			return
		}
		if titulo := c.novo(&n); titulo != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, titulo)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		cliente, err := Criar(r.Context(), b, nomes, tenant, n)
		switch {
		case errors.Is(err, ErrAreaInvalida):
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloAreaInvalida)
		case errors.Is(err, ErrResponsavelForaDaEquipe):
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloResponsavel)
		case errors.Is(err, ErrGrupoNaoEncontrado):
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloGrupoNaoEncontrado)
		case err != nil:
			falhar(w, r, "criar cliente", err)
		default:
			var id pgtype.UUID
			if id.Scan(cliente.ID) == nil {
				quem, _ := sessao.Ler(r.Context())
				vincularSemFalhar(r.Context(), b, tenant, id, Autor{UsuarioID: quem.UsuarioID})
			}
			responder(w, http.StatusCreated, cliente)
		}
	}
}
