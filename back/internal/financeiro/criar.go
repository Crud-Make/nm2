package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Novo é o honorário já conferido; Chave vazia = sem repetição protegida.
type Novo struct {
	ContatoID          pgtype.UUID
	Descricao, Forma   string
	Observacao, Chave  string
	ValorTotalCentavos int64
	Parcelas           int
	PrimeiroVencimento time.Time
}

// Criar grava honorário e parcelas numa transação só e publica honorario.criado.v1 (itens 1 a 4, cenário 42);
// a mesma chave devolve o já criado sem gravar de novo (cenário 40).
func Criar(ctx context.Context, b Transacional, quem sessao.Identidade, n Novo) (Honorario, error) {
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		id, err = gravar(ctx, tx, quem, n)
		return err
	})
	if err != nil {
		return Honorario{}, err
	}
	return Ver(ctx, b, quem.TenantID, id)
}

func gravar(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, n Novo) (pgtype.UUID, error) {
	q := db.New(tx)
	r, err := q.CriarHonorario(ctx, db.CriarHonorarioParams{
		TenantID: quem.TenantID, ContatoID: n.ContatoID, Descricao: n.Descricao, ValorTotalCentavos: n.ValorTotalCentavos,
		Forma: n.Forma, Observacao: texto(n.Observacao), ChaveIdempotencia: texto(n.Chave), CriadoPor: quem.UsuarioID,
	})
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" {
		return pgtype.UUID{}, ErrContatoNaoEncontrado // a FK composta recusa o contato de outro escritório
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("criar honorário: %w", err)
	}
	if !r.Criado {
		return r.ID, nil
	}
	if err := q.CriarParcelas(ctx, parcelasDe(quem.TenantID, r.ID, n)); err != nil {
		return pgtype.UUID{}, fmt.Errorf("criar parcelas: %w", err)
	}
	dados := eventos.Dados{"honorarioId": r.ID.String(), "contatoId": n.ContatoID.String(), "tipo": n.Forma, "parcelas": strconv.Itoa(n.Parcelas)}
	err = eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoHonorarioCriado, Chave: r.ID.String(), Dados: dados})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("publicar honorário criado: %w", err)
	}
	return r.ID, nil
}

// parcelasDe monta a divisão e os vencimentos; êxito não tem parcela (item 3).
func parcelasDe(tenant, honorario pgtype.UUID, n Novo) db.CriarParcelasParams {
	p := db.CriarParcelasParams{TenantID: tenant, HonorarioID: honorario}
	if n.Forma == "exito" {
		return p
	}
	datas := vencimentos(n.PrimeiroVencimento, n.Parcelas)
	for i, v := range dividirParcelas(n.ValorTotalCentavos, n.Parcelas) {
		p.Numeros = append(p.Numeros, int32(i+1))
		p.Valores = append(p.Valores, v)
		p.Vencimentos = append(p.Vencimentos, pgtype.Date{Time: datas[i], Valid: true})
	}
	return p
}

type corpoCriar struct {
	ContatoID          string  `json:"contatoId"`
	Descricao          string  `json:"descricao"`
	ValorTotalCentavos int64   `json:"valorTotalCentavos"`
	Forma              string  `json:"forma"`
	Parcelas           *int    `json:"parcelas"`
	PrimeiroVencimento *string `json:"primeiroVencimento"`
	Observacao         *string `json:"observacao"`
}

// novo devolve o honorário conferido ou o status e o título do erro (400 formato, 422 regra, cenário 41).
func (c corpoCriar) novo() (Novo, int, string) {
	n := Novo{Descricao: strings.TrimSpace(c.Descricao), Forma: c.Forma, ValorTotalCentavos: c.ValorTotalCentavos, Parcelas: 1}
	if n.ContatoID.Scan(c.ContatoID) != nil {
		return n, http.StatusBadRequest, "Contato inválido"
	}
	if l := utf8.RuneCountInString(n.Descricao); l < 1 || l > 500 || temNUL(n.Descricao) {
		return n, http.StatusUnprocessableEntity, "Descrição deve ter de 1 a 500 caracteres"
	}
	if c.Observacao != nil {
		n.Observacao = strings.TrimSpace(*c.Observacao)
		if utf8.RuneCountInString(n.Observacao) > 2000 || temNUL(n.Observacao) {
			return n, http.StatusUnprocessableEntity, "Observação deve ter até 2000 caracteres"
		}
	}
	if n.ValorTotalCentavos <= 0 {
		return n, http.StatusUnprocessableEntity, "O valor deve ser maior que zero"
	}
	if !formas[n.Forma] {
		return n, http.StatusUnprocessableEntity, "Forma de pagamento inválida"
	}
	return c.parcelamento(n)
}

// parcelamento confere quantidade e primeiro vencimento: à vista é 1 parcela, êxito nenhuma (item 3).
func (c corpoCriar) parcelamento(n Novo) (Novo, int, string) {
	switch n.Forma {
	case "exito":
		n.Parcelas = 0
		return n, 0, ""
	case "parcelado":
		if c.Parcelas == nil || *c.Parcelas < 1 || *c.Parcelas > 120 {
			return n, http.StatusUnprocessableEntity, "Parcelas devem ser de 1 a 120"
		}
		n.Parcelas = *c.Parcelas
	}
	if n.ValorTotalCentavos < int64(n.Parcelas) {
		return n, http.StatusUnprocessableEntity, "O valor não cobre um centavo por parcela"
	}
	if c.PrimeiroVencimento == nil {
		return n, http.StatusUnprocessableEntity, "Informe o primeiro vencimento"
	}
	t, err := time.Parse(time.DateOnly, *c.PrimeiroVencimento)
	if err != nil {
		return n, http.StatusUnprocessableEntity, "Primeiro vencimento inválido"
	}
	n.PrimeiroVencimento = t
	return n, 0, ""
}

func criarHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var chave pgtype.UUID
		if h := r.Header.Get("Idempotency-Key"); h != "" && chave.Scan(h) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key inválida")
			return
		}
		var c corpoCriar
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		n, st, titulo := c.novo()
		if titulo != "" {
			sessao.Problema(w, st, titulo)
			return
		}
		n.Chave = idOuVazio(chave)
		quem, _ := sessao.Ler(r.Context())
		h, err := Criar(r.Context(), b, quem, n)
		if err != nil {
			falhar(w, r, "criar honorário", err)
			return
		}
		responder(w, http.StatusCreated, h)
	}
}

// temNUL acusa o byte 0, que o Postgres recusa em text: vira 422 na borda, não 500.
func temNUL(s string) bool { return strings.IndexByte(s, 0) >= 0 }

func texto(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
