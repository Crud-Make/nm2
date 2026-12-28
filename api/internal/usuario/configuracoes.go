package usuario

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

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

// Configurações gerais (NM ONE GeneralSettings): nome e foto da pessoa, nome e logo do escritório, trocar senha.

// corpoMaxConfig é o corpo-max do contrato para nome, senha e nome do escritório.
const corpoMaxConfig = 1024

// RotasConfiguracoes entrega as rotas das configurações gerais; arq é a mídia, onde ficam foto e logo.
func (m *Modulo) RotasConfiguracoes(arq Arquivos) []rota.Rota {
	p := func(papel sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(m.validador, papel, limite.Novo(porMinuto, time.Minute), h)
	}
	img := func(h http.HandlerFunc) http.HandlerFunc { return limitarCorpo(corpoMaxImagem, h) }
	a, adm := sessao.Atendente, sessao.Admin
	return []rota.Rota{
		{Metodo: http.MethodPatch, Caminho: "/v1/eu", Handler: limitarCorpo(corpoMaxConfig, p(a, 30, m.trocarNome))},
		{Metodo: http.MethodGet, Caminho: "/v1/eu/foto", Handler: p(a, 120, m.verFoto(arq, true))},
		{Metodo: http.MethodPut, Caminho: "/v1/eu/foto", Handler: img(p(a, 10, m.trocarImagemHTTP(arq, fotoDoUsuario)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/eu/foto", Handler: p(a, 10, m.removerImagemHTTP(arq, fotoDoUsuario))},
		{Metodo: http.MethodPut, Caminho: "/v1/eu/avatar", Handler: limitarCorpo(corpoMaxAvatar, p(a, 30, m.trocarAvatar))},
		{Metodo: http.MethodPost, Caminho: "/v1/eu/senha", Handler: limitarCorpo(corpoMaxConfig, p(a, 5, m.trocarSenha))},
		{Metodo: http.MethodGet, Caminho: "/v1/usuarios/{id}/foto", Handler: p(a, 120, m.verFoto(arq, false))},
		{Metodo: http.MethodPatch, Caminho: "/v1/escritorio", Handler: limitarCorpo(corpoMaxConfig, p(adm, 30, m.trocarNomeEscritorio))},
		{Metodo: http.MethodGet, Caminho: "/v1/escritorio/logo", Handler: p(a, 120, m.verLogo(arq))},
		{Metodo: http.MethodPut, Caminho: "/v1/escritorio/logo", Handler: img(p(adm, 10, m.trocarImagemHTTP(arq, logoDoEscritorio)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/escritorio/logo", Handler: p(adm, 10, m.removerImagemHTTP(arq, logoDoEscritorio))},
	}
}

// limitarCorpo dá 413 antes da sessão quando o Content-Length já passa do teto.
func limitarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, errImagemGrande)
			return
		}
		h(w, r)
	}
}

func (m *Modulo) verFoto(arq Arquivos, minha bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		alvo := quem.UsuarioID
		if !minha && alvo.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, "sem imagem")
			return
		}
		id, err := db.New(m.pool).VerFoto(r.Context(), db.VerFotoParams{TenantID: quem.TenantID, ID: alvo})
		servirImagem(w, r, arq, quem.TenantID, id, err)
	}
}

func (m *Modulo) verLogo(arq Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		id, err := db.New(m.pool).VerLogo(r.Context(), quem.TenantID)
		servirImagem(w, r, arq, quem.TenantID, id, err)
	}
}

// nomeValido apara e confere 1 a 120 caracteres.
func nomeValido(nome string) (string, bool) {
	nome = strings.TrimSpace(nome)
	n := utf8.RuneCountInString(nome)
	return nome, n >= 1 && n <= 120
}

func (m *Modulo) trocarNome(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	var p struct{ Nome string }
	if !lerJSON(w, r, &p) {
		return
	}
	nome, ok := nomeValido(p.Nome)
	if !ok {
		sessao.Problema(w, http.StatusUnprocessableEntity, "O nome precisa ter de 1 a 120 caracteres")
		return
	}
	if _, err := db.New(m.pool).TrocarNome(r.Context(), db.TrocarNomeParams{Nome: nome, TenantID: quem.TenantID, ID: quem.UsuarioID}); err != nil {
		falharConfig(w, r, "trocar nome", err)
		return
	}
	m.responderEu(r.Context(), w, quem.TenantID, quem.UsuarioID)
}

func (m *Modulo) trocarNomeEscritorio(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	var p struct{ Nome string }
	if !lerJSON(w, r, &p) {
		return
	}
	nome, ok := nomeValido(p.Nome)
	if !ok {
		sessao.Problema(w, http.StatusUnprocessableEntity, "O nome precisa ter de 1 a 120 caracteres")
		return
	}
	if err := db.New(m.pool).TrocarNomeEscritorio(r.Context(), db.TrocarNomeEscritorioParams{Nome: nome, TenantID: quem.TenantID}); err != nil {
		falharConfig(w, r, "trocar nome do escritorio", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// errSenhaAtual é a mesma resposta para senha atual errada, sem dizer mais nada.
var errSenhaAtual = errors.New("senha atual incorreta")

// trocarSenha confere a atual com o mesmo argon2 do login (e o mesmo custo quando erra), grava o hash novo e encerra as
// outras sessões da pessoa (spec 002, item 14).
func (m *Modulo) trocarSenha(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	var p struct{ SenhaAtual, SenhaNova string }
	if !lerJSON(w, r, &p) {
		return
	}
	err := m.gravarSenhaNova(r.Context(), quem, p.SenhaAtual, p.SenhaNova)
	switch {
	case errors.Is(err, errSenhaAtual):
		sessao.Problema(w, http.StatusUnprocessableEntity, errSenhaAtual.Error())
	case errors.Is(err, ErrSenhaFraca):
		sessao.Problema(w, http.StatusUnprocessableEntity, "A senha precisa ter de 8 a 128 caracteres e ser diferente do email")
	case err != nil:
		falharConfig(w, r, "trocar senha", err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// gravarSenhaNova grava a senha e encerra as outras sessões na mesma transação: ou valem as duas, ou nenhuma.
func (m *Modulo) gravarSenhaNova(ctx context.Context, quem sessao.Identidade, atual, nova string) error {
	u, err := db.New(m.pool).SenhaDoUsuario(ctx, db.SenhaDoUsuarioParams{TenantID: quem.TenantID, ID: quem.UsuarioID})
	if err != nil {
		return fmt.Errorf("ler senha: %w", err)
	}
	certa, err := m.conferirLimitado(ctx, u.SenhaHash, atual)
	if err != nil {
		return err
	}
	if !certa {
		return errSenhaAtual
	}
	if senhaFraca(nova, normalizarEmail(u.Email)) {
		return ErrSenhaFraca
	}
	hash, err := m.gerarHashLimitado(ctx, nova)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := q.TrocarSenha(ctx, db.TrocarSenhaParams{SenhaHash: hash, TenantID: quem.TenantID, ID: quem.UsuarioID, SenhaConferida: u.SenhaHash})
		if err != nil {
			return fmt.Errorf("gravar senha: %w", err)
		}
		if n == 0 {
			return errSenhaAtual // outra troca gravou enquanto esta era conferida
		}
		err = q.RevogarOutrasSessoes(ctx, db.RevogarOutrasSessoesParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID, Atual: quem.SessaoID})
		if err != nil {
			return fmt.Errorf("encerrar as outras sessões: %w", err)
		}
		return nil
	})
}

func falharConfig(w http.ResponseWriter, r *http.Request, onde string, err error) {
	slog.ErrorContext(r.Context(), "usuario: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
