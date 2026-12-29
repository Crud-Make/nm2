package tarefa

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

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// tokenMinimoConexao é o minLength do contrato no cadastro: com menos, os 4 últimos entregariam meio token.
const tokenMinimoConexao = 8

// ConexaoClickUp é o schema ConexaoClickUp do contrato; o token nunca volta, só os 4 últimos caracteres.
type ConexaoClickUp struct {
	Cadastrada    bool       `json:"cadastrada"`
	TokenFinal    string     `json:"tokenFinal,omitempty"`
	CadastradaPor string     `json:"cadastradaPor,omitempty"`
	CadastradaEm  *time.Time `json:"cadastradaEm,omitempty"`
}

// rotasConexaoClickUp: o gestor vê que há token; só o administrador cadastra, troca e remove (spec 102, cenário 12).
func rotasConexaoClickUp(v sessao.Validador, im Importacoes, caminho string) []rota.Rota {
	proteger := func(p sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, p, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: caminho, Handler: proteger(sessao.Gestor, 60, im.verConexaoHTTP)},
		{Metodo: http.MethodPut, Caminho: caminho, Handler: LimitarCorpo(corpoMaxImportacao, proteger(sessao.Admin, 5, im.cadastrarConexaoHTTP))},
		{Metodo: http.MethodDelete, Caminho: caminho, Handler: proteger(sessao.Admin, 30, im.removerConexaoHTTP)},
	}
}

func (im Importacoes) verConexaoHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	c, err := im.verConexao(r.Context(), quem.TenantID)
	if err != nil {
		falharImportacao(w, r, "ver conexão do ClickUp", err)
		return
	}
	Responder(w, http.StatusOK, c)
}

func (im Importacoes) verConexao(ctx context.Context, tenant pgtype.UUID) (ConexaoClickUp, error) {
	l, err := db.New(im.Banco).BuscarConexaoClickUp(ctx, tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return ConexaoClickUp{}, nil
	}
	if err != nil {
		return ConexaoClickUp{}, fmt.Errorf("buscar conexão do ClickUp: %w", err)
	}
	return ConexaoClickUp{Cadastrada: true, TokenFinal: l.TokenFinal, CadastradaPor: l.CadastradaPor.String,
		CadastradaEm: Instante(l.CadastradaEm)}, nil
}

func (im Importacoes) cadastrarConexaoHTTP(w http.ResponseWriter, r *http.Request) {
	var c struct {
		Token string `json:"token"`
	}
	err := LerCorpo(r, &c)
	token := strings.TrimSpace(c.Token)
	if err != nil || !tokenValido(token) || utf8.RuneCountInString(token) < tokenMinimoConexao {
		RecusarCorpo(w, err)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	conexao, err := im.cadastrarConexao(r.Context(), quem, token)
	if err != nil {
		falharImportacao(w, r, "cadastrar conexão do ClickUp", err)
		return
	}
	Responder(w, http.StatusOK, conexao)
}

// cadastrarConexao só troca o token depois que o ClickUp aceita o novo; recusado ou fora do ar, o anterior continua.
func (im Importacoes) cadastrarConexao(ctx context.Context, quem sessao.Identidade, token string) (ConexaoClickUp, error) {
	if _, err := im.Cliente(token).Workspaces(ctx); err != nil {
		return ConexaoClickUp{}, erroDoClickUp(err)
	}
	cifrado, err := im.Cifra.Cifrar([]byte(token), quem.TenantID.Bytes[:])
	if err != nil {
		return ConexaoClickUp{}, fmt.Errorf("cifrar token: %w", err)
	}
	letras := []rune(token)
	if err := db.New(im.Banco).GravarConexaoClickUp(ctx, db.GravarConexaoClickUpParams{TenantID: quem.TenantID,
		TokenCifrado: cifrado, TokenFinal: string(letras[len(letras)-4:]), CadastradaPor: quem.UsuarioID}); err != nil {
		return ConexaoClickUp{}, fmt.Errorf("gravar conexão do ClickUp: %w", err)
	}
	auditarConexaoClickUp(ctx, "conexao.trocada.v1", quem)
	return im.verConexao(ctx, quem.TenantID)
}

func (im Importacoes) removerConexaoHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	if err := im.removerConexao(r.Context(), quem); err != nil {
		falharImportacao(w, r, "remover conexão do ClickUp", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// removerConexao apaga o token cadastrado e os das importações juntos. O DELETE vem antes da conferência: espera quem
// está copiando o token (TravarTokenDaConexaoClickUp), e a importação dele já aparece como ativa.
func (im Importacoes) removerConexao(ctx context.Context, quem sessao.Identidade) error {
	var apagados int64
	err := pgx.BeginFunc(ctx, im.Banco, func(tx pgx.Tx) error {
		q := db.New(tx)
		conexoes, err := q.ApagarConexaoClickUp(ctx, quem.TenantID)
		if err != nil {
			return fmt.Errorf("apagar conexão do ClickUp: %w", err)
		}
		if _, err := q.ImportacaoAtiva(ctx, quem.TenantID); err == nil {
			return errRemoverComAtiva
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("conferir importação ativa: %w", err)
		}
		guardados, err := q.ApagarTokensImportacoes(ctx, quem.TenantID)
		if err != nil {
			return fmt.Errorf("apagar tokens das importações: %w", err)
		}
		apagados = conexoes + guardados
		return nil
	})
	if err == nil && apagados > 0 {
		auditarConexaoClickUp(ctx, "conexao.removida.v1", quem)
	}
	return err
}

// auditarConexaoClickUp registra quem mexeu no token, como as outras conexões (conexao.TrocarToken); nunca o token.
func auditarConexaoClickUp(ctx context.Context, fato string, quem sessao.Identidade) {
	slog.InfoContext(ctx, fato, "canal", FonteClickUp, "tenant_id", quem.TenantID.String(), "usuario_id", quem.UsuarioID.String())
}
