package marketing

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/marketing/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Títulos do 422 da conferência (cenários 14 e 16).
const (
	tituloForaDaConferencia = "Só dá para conferir o que está aguardando conferência"
	tituloQuatroOlhos       = "Peça a outra pessoa do escritório para conferir"
	tituloObservacaoAdmin   = "Escreva a observação para conferir o próprio conteúdo"
	tituloObservacao        = "Observação deve ter até 500 caracteres"
)

// Conferir registra quem conferiu, quando e a observação e passa a Publicado, publicando conteudo.conferido.v1 na
// mesma transação. Já publicado devolve a primeira conferência sem mudar (cenários 13, 14, 16 e 21).
func Conferir(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID, observacao string) (Conteudo, error) {
	observacao = strings.TrimSpace(observacao)
	if utf8.RuneCountInString(observacao) > 500 || temNUL(observacao) {
		return Conteudo{}, &ErrRegra{tituloObservacao}
	}
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		atual, err := buscar(ctx, tx, quem.TenantID, id)
		if err != nil || atual.Situacao == Publicado {
			return err
		}
		if err := podeConferir(quem, atual, observacao); err != nil {
			return err
		}
		n, err := db.New(tx).ConferirConteudo(ctx, db.ConferirConteudoParams{
			TenantID: quem.TenantID, ID: id, ConferidoPor: quem.UsuarioID, Observacao: textoOuNulo(observacao),
		})
		if err != nil {
			return fmt.Errorf("conferir conteúdo: %w", err)
		}
		if n == 0 {
			return conferidoAntes(ctx, tx, quem.TenantID, id)
		}
		dados := eventos.Dados{"conteudoId": id.String(), "canal": atual.Canal, "tipo": atual.Formato}.
			ComID("conferidoPorId", quem.UsuarioID)
		return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoConferido, Chave: id.String() + "|" + time.Now().UTC().Format(time.RFC3339Nano), Dados: dados})
	})
	if err != nil {
		return Conteudo{}, err
	}
	return Ver(ctx, b, quem.TenantID, id)
}

// conferidoAntes é a corrida: se outra pessoa conferiu primeiro, vale a primeira conferência (cenário 21).
func conferidoAntes(ctx context.Context, tx pgx.Tx, tenant, id pgtype.UUID) error {
	atual, err := buscar(ctx, tx, tenant, id)
	if err != nil || atual.Situacao == Publicado {
		return err
	}
	return ErrMudouAntes
}

// podeConferir aplica os quatro olhos: quem criou não confere, salvo o admin com observação (cenário 16).
func podeConferir(quem sessao.Identidade, atual db.ConteudosMarketing, observacao string) error {
	if atual.Situacao != AguardandoRevisao {
		return &ErrRegra{tituloForaDaConferencia}
	}
	if atual.CriadoPor != quem.UsuarioID {
		return nil
	}
	if quem.Papel != sessao.Admin {
		return &ErrRegra{tituloQuatroOlhos}
	}
	if observacao == "" {
		return &ErrRegra{tituloObservacaoAdmin}
	}
	return nil
}

func conferirHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := conteudoDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c struct {
			Observacao string `json:"observacao"`
		}
		if err := lerCorpo(r, &c); err != nil && !errors.Is(err, io.EOF) {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		conteudo, err := Conferir(r.Context(), b, quem, id, c.Observacao)
		if err != nil {
			falhar(w, r, "conferir conteúdo", err)
			return
		}
		responder(w, http.StatusOK, conteudo)
	}
}
