package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

const (
	tituloNomeCampo      = "Nome do campo deve ter de 1 a 100 caracteres"
	tituloDescricaoCampo = "Descrição deve ter até 500 caracteres"
	tituloNomeRepetido   = "Já existe um campo com esse nome aqui"
)

// tiposCampo são os 19 tipos do contrato (TipoCampo).
var tiposCampo = map[string]bool{
	tipoCampoTexto: true, tipoCampoTextoLongo: true, tipoCampoNumero: true, tipoCampoMoeda: true, tipoCampoData: true,
	tipoCampoListaSuspensa: true, tipoCampoEtiquetas: true, tipoCampoCaixa: true, tipoCampoEmail: true,
	tipoCampoTelefone: true, tipoCampoURL: true, tipoCampoPessoas: true, tipoCampoArquivos: true,
	tipoCampoAvaliacao: true, tipoCampoProgresso: true, tipoCampoLocal: true, tipoCampoFormula: true,
	tipoCampoRelacao: true, tipoCampoVotacao: true,
}

// corpoCriarCampo é o corpo do POST /v1/clicknm/campos.
type corpoCriarCampo struct {
	Nome        *string      `json:"nome"`
	Tipo        string       `json:"tipo"`
	Config      *ConfigCampo `json:"config"`
	Descricao   *string      `json:"descricao"`
	Obrigatorio bool         `json:"obrigatorio"`
	Dono        *DonoCampo   `json:"dono"`
}

// conferirNomeDescricao confere nome e descrição dados (ausentes passam) e devolve o título do 422.
func conferirNomeDescricao(nome, descricao *string) string {
	if nome != nil {
		*nome = strings.TrimSpace(*nome)
		if n := utf8.RuneCountInString(*nome); n < 1 || n > 100 || temNUL(*nome) {
			return tituloNomeCampo
		}
	}
	if descricao != nil && (utf8.RuneCountInString(*descricao) > 500 || temNUL(*descricao)) {
		return tituloDescricaoCampo
	}
	return ""
}

// CriarCampo cria o campo no dono (escritório, espaço, pasta ou lista); a mesma chave devolve o já criado.
func CriarCampo(ctx context.Context, b Banco, quem sessao.Identidade, c corpoCriarCampo, chave pgtype.UUID) (CampoPersonalizado, error) {
	q := db.New(b)
	p, err := paramsDoDonoCampo(ctx, q, quem, *c.Dono)
	if err != nil {
		return CampoPersonalizado{}, err
	}
	cfg := ConfigCampo{}
	if c.Config != nil {
		cfg = *c.Config
	}
	if cfg, err = conferirConfig(ctx, q, quem, c.Tipo, cfg, nil); err != nil {
		return CampoPersonalizado{}, err
	}
	bruta, err := json.Marshal(cfg)
	if err != nil {
		return CampoPersonalizado{}, fmt.Errorf("config do campo: %w", err)
	}
	p.Nome, p.Tipo, p.Config, p.Descricao, p.Obrigatorio = *c.Nome, c.Tipo, bruta, textoDe(c.Descricao), c.Obrigatorio
	p.CriadoPor, p.Chave = quem.UsuarioID, chave
	linha, err := q.CriarCampo(ctx, p)
	if semLinha(err) && chave.Valid {
		linha, err = q.CampoPorChave(ctx, db.CampoPorChaveParams{TenantID: quem.TenantID, Chave: chave})
	}
	if err != nil {
		return CampoPersonalizado{}, erroDoNome(err, "criar campo")
	}
	return campoDe(linha)
}

// paramsDoDonoCampo confere o dono (o nó do B ou o privado sem acesso é 404) e preenche a coluna dele.
func paramsDoDonoCampo(ctx context.Context, q *db.Queries, quem sessao.Identidade, d DonoCampo) (db.CriarCampoParams, error) {
	p := db.CriarCampoParams{TenantID: quem.TenantID}
	if d.Tipo == donoEscritorio {
		return p, nil
	}
	var id pgtype.UUID
	_ = id.Scan(d.ID) // donoValido já conferiu o formato
	_, err := carregarNo(ctx, q, quem, d.Tipo, id)
	switch d.Tipo {
	case noEspaco:
		p.EspacoID = id
	case noPasta:
		p.PastaID = id
	default:
		p.ListaID = id
	}
	return p, err
}

// erroDoNome traduz o nome repetido no dono (índice único) para o 409.
func erroDoNome(err error, onde string) error {
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok && pe.Code == "23505" {
		return &ErrRegraClickNM{Status: http.StatusConflict, Titulo: tituloNomeRepetido}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoNaoEncontrado
	}
	return fmt.Errorf("%s: %w", onde, err)
}

// donoValido confere o formato do dono: o escritório sem id, os nós com id.
func donoValido(d *DonoCampo) bool {
	if d == nil {
		return false
	}
	if d.Tipo == donoEscritorio {
		return d.ID == ""
	}
	var id pgtype.UUID
	return (d.Tipo == noEspaco || d.Tipo == noPasta || d.Tipo == noLista) && id.Scan(d.ID) == nil
}

func criarCampoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chave, ok := chaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		var c corpoCriarCampo
		if err := lerCorpo(r, &c); err != nil || c.Nome == nil || !tiposCampo[c.Tipo] || !donoValido(c.Dono) {
			recusarCorpo(w, err)
			return
		}
		if t := conferirNomeDescricao(c.Nome, c.Descricao); t != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, t)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		campo, err := CriarCampo(r.Context(), b, quem, c, chave)
		if err != nil {
			falharClickNM(w, r, "criar campo", err)
			return
		}
		responder(w, http.StatusCreated, campo)
	}
}
