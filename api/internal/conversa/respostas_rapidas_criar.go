package conversa

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// eventoRespostaCriada mede o uso da feature (spec 059, Valor e medição): só ids, nunca o texto.
var eventoRespostaCriada = eventos.Declarar("resposta_rapida.criada.v1")

// NovaResposta é o pedido de criação; Chave nula = sem repetição protegida.
type NovaResposta struct {
	Titulo, Texto, Atalho string
	Compartilhada         bool
	Chave                 pgtype.UUID
}

// CriarRespostaRapida grava e publica o evento na mesma transação (regras 9 a 11 e 13). A mesma chave com o mesmo
// corpo devolve a já criada; com outro corpo é ErrChaveComOutroCorpo.
func CriarRespostaRapida(ctx context.Context, b Transacional, quem sessao.Identidade, n NovaResposta) (RespostaRapida, error) {
	if n.Compartilhada && !quem.Papel.Alcanca(sessao.Gestor) {
		return RespostaRapida{}, ErrSoGestorCompartilha
	}
	if !campoValido(&n.Titulo, tituloRespostaMax) || !campoValido(&n.Texto, textoRespostaMax) ||
		(n.Atalho != "" && !campoValido(&n.Atalho, atalhoRespostaMax)) {
		return RespostaRapida{}, ErrRespostaInvalida
	}
	p := db.CriarRespostaRapidaParams{TenantID: quem.TenantID, Titulo: n.Titulo, Texto: n.Texto, CriadaPor: quem.UsuarioID,
		Atalho: pgtype.Text{String: n.Atalho, Valid: n.Atalho != ""}, ChaveIdempotencia: n.Chave}
	if !n.Compartilhada {
		p.DonoID = quem.UsuarioID
	}
	var nova RespostaRapida
	err := pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		l, err := db.New(tx).CriarRespostaRapida(ctx, p)
		if atalhoRepetido(err) {
			return ErrAtalhoRepetido
		}
		if err != nil {
			return fmt.Errorf("criar resposta rápida: %w", err)
		}
		// A chave repetida devolve a linha já criada: serve só com o mesmo corpo e a mesma pessoa.
		if l.DonoID != p.DonoID || l.Titulo != p.Titulo || l.Texto != p.Texto || l.Atalho != p.Atalho || l.CriadaPor != p.CriadaPor {
			return ErrChaveComOutroCorpo
		}
		nova = paraResposta(l)
		// Repetir a chave publica o mesmo (tenant, nome, chave): o barramento ignora.
		return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: eventoRespostaCriada, Chave: nova.ID.String(),
			Dados: eventos.Dados{"respostaRapidaId": nova.ID.String()}})
	})
	return nova, err
}

// criarRespostaHTTP é o POST /v1/respostas-rapidas.
func criarRespostaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var n NovaResposta
		if chave := r.Header.Get("Idempotency-Key"); chave != "" && n.Chave.Scan(chave) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key invalida")
			return
		}
		var corpo struct {
			Titulo, Texto, Atalho string
			Compartilhada         bool
		}
		if !lerJSON(w, r, corpoMaxResposta, &corpo) {
			return
		}
		n.Titulo, n.Texto, n.Atalho, n.Compartilhada = corpo.Titulo, corpo.Texto, corpo.Atalho, corpo.Compartilhada
		quem, _ := sessao.Ler(r.Context())
		nova, err := CriarRespostaRapida(r.Context(), b, quem, n)
		if err != nil {
			recusarResposta(w, r, err)
			return
		}
		responder(w, http.StatusCreated, nova.JSON())
	}
}
