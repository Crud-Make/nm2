package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Títulos do 422 da hierarquia.
const (
	tituloNomeNo  = "Nome deve ter de 1 a 100 caracteres"
	tituloCorNo   = "Cor inválida"
	tituloIcone   = "Ícone deve ter até 40 caracteres"
	tituloMembros = "Membro inválido"
)

// corpoEspaco é o corpo do POST e do PATCH de espaço; ponteiro nulo = campo ausente.
type corpoEspaco struct {
	Nome           *string  `json:"nome"`
	Cor            *string  `json:"cor"`
	Icone          *string  `json:"icone"`
	Privado        *bool    `json:"privado"`
	Membros        []string `json:"membros"`
	ModeloStatusID *string  `json:"modeloStatusId"`
	Posicao        *Posicao `json:"posicao"`
	// ModeloEstruturaID aplica o template de estrutura (spec 055-A2); só no POST.
	ModeloEstruturaID *string `json:"modeloEstruturaId"`
	// Chave é a Idempotency-Key do POST (nula = sem repetição protegida).
	Chave pgtype.UUID `json:"-"`
}

// conferirNomeCor devolve o título do 422 do nome ou da cor dados (ausentes passam).
func conferirNomeCor(nome, cor *string) string {
	if nome != nil {
		*nome = strings.TrimSpace(*nome)
		if n := utf8.RuneCountInString(*nome); n < 1 || n > 100 || TemNUL(*nome) {
			return tituloNomeNo
		}
	}
	if cor != nil && !PadraoCor.MatchString(*cor) {
		return tituloCorNo
	}
	return ""
}

func (c corpoEspaco) conferir() string {
	if t := conferirNomeCor(c.Nome, c.Cor); t != "" {
		return t
	}
	if c.Icone != nil && (utf8.RuneCountInString(*c.Icone) > 40 || TemNUL(*c.Icone)) {
		return tituloIcone
	}
	if len(c.Membros) > 200 {
		return tituloMembros
	}
	return ""
}

// membrosDe converte os ids; o criador entra sempre no espaço privado.
func membrosDe(ids []string, criador pgtype.UUID) ([]pgtype.UUID, error) {
	saida := []pgtype.UUID{}
	if criador.Valid {
		saida = append(saida, criador)
	}
	for _, s := range ids {
		var id pgtype.UUID
		if id.Scan(s) != nil {
			return nil, Regra422(tituloMembros)
		}
		saida = append(saida, id)
	}
	return saida, nil
}

// CriarEspaco cria o espaço no fim da ordem com os status do template (ausente = Simples) ou com a estrutura do
// template de estrutura; a mesma chave devolve o já criado sem copiar status nem avisar de novo.
func CriarEspaco(ctx context.Context, b Transacional, quem sessao.Identidade, c corpoEspaco) (EspacoClickNM, error) {
	if c.ModeloEstruturaID != nil {
		_, id, err := criarDoModelo(ctx, b, quem, novoDoModelo{tipo: NoEspaco, modelo: *c.ModeloEstruturaID, nome: *c.Nome,
			cor: c.Cor, icone: c.Icone, privado: *c.Privado, membros: c.Membros, chave: c.Chave})
		if err != nil {
			return EspacoClickNM{}, err
		}
		return espacoUnico(ctx, db.New(b), quem, id)
	}
	var modelo pgtype.UUID
	if c.ModeloStatusID != nil && modelo.Scan(*c.ModeloStatusID) != nil {
		return EspacoClickNM{}, Regra422("Template de status não encontrado")
	}
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		id, err = gravarEspaco(ctx, db.New(tx), quem, c, modelo)
		return err
	})
	if err != nil {
		return EspacoClickNM{}, err
	}
	return espacoUnico(ctx, db.New(b), quem, id)
}

func gravarEspaco(ctx context.Context, q *db.Queries, quem sessao.Identidade, c corpoEspaco, modelo pgtype.UUID) (pgtype.UUID, error) {
	if err := q.SemearModelosStatus(ctx, quem.TenantID); err != nil {
		return pgtype.UUID{}, fmt.Errorf("semear modelos: %w", err)
	}
	ordem, err := ordemNoFimEspaco(ctx, q, quem.TenantID)
	if err != nil {
		return pgtype.UUID{}, err
	}
	id, err := q.CriarEspaco(ctx, db.CriarEspacoParams{
		TenantID: quem.TenantID, Nome: *c.Nome, Cor: TextoDe(c.Cor), Icone: TextoDe(c.Icone),
		Privado: *c.Privado, Ordem: ordem, CriadoPor: quem.UsuarioID, Chave: c.Chave,
	})
	if errors.Is(err, pgx.ErrNoRows) && c.Chave.Valid {
		return q.EspacoPorChave(ctx, db.EspacoPorChaveParams{TenantID: quem.TenantID, Chave: c.Chave})
	}
	if err != nil {
		return id, fmt.Errorf("criar espaço: %w", err)
	}
	if err := copiarModelo(ctx, q, quem.TenantID, id, modelo); err != nil {
		return id, err
	}
	if *c.Privado {
		if err := trocarMembros(ctx, q, quem.TenantID, id, c.Membros, quem.UsuarioID); err != nil {
			return id, err
		}
	}
	return id, avisarClickNM(ctx, q, quem.TenantID, id, pgtype.UUID{})
}

func trocarMembros(ctx context.Context, q *db.Queries, tenant, espaco pgtype.UUID, ids []string, criador pgtype.UUID) error {
	membros, err := membrosDe(ids, criador)
	if err != nil {
		return err
	}
	err = q.TrocarMembrosEspaco(ctx, db.TrocarMembrosEspacoParams{TenantID: tenant, EspacoID: espaco, UsuarioIds: membros})
	if err != nil {
		return fmt.Errorf("trocar membros: %w", err)
	}
	return nil
}

// TextoDe é o texto do corpo como text; nil é nulo.
func TextoDe(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// ChaveValidaOuRecusa lê a Idempotency-Key (ausente = nula) e recusa com 400 a fora do formato do contrato.
func ChaveValidaOuRecusa(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var chave pgtype.UUID
	if h := r.Header.Get("Idempotency-Key"); h != "" && chave.Scan(h) != nil {
		sessao.Problema(w, http.StatusBadRequest, tituloChave)
		return chave, false
	}
	return chave, true
}

func criarEspacoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chave, ok := ChaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		var c corpoEspaco
		if err := LerCorpo(r, &c); err != nil || c.Nome == nil || c.Cor == nil || c.Privado == nil || c.Posicao != nil {
			RecusarCorpo(w, err)
			return
		}
		if t := c.conferir(); t != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, t)
			return
		}
		c.Chave = chave
		quem, _ := sessao.Ler(r.Context())
		e, err := CriarEspaco(r.Context(), b, quem, c)
		if err != nil {
			FalharClickNM(w, r, "criar espaço", err)
			return
		}
		Responder(w, http.StatusCreated, e)
	}
}
