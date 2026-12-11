package minutas

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/minutas/drive"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Drive liga o MinutoNM ao Google Drive de cada pessoa (spec 066-I); sem credencial do Google, google é nil e as rotas
// respondem 503.
type Drive struct {
	m      *Modulo
	a      *Arquivos
	google *drive.Cliente
	cifra  *cifra.Cifra
	chave  []byte // HMAC do state do OAuth
}

const (
	validadeStateDrive = 10 * time.Minute
	prazoDrive         = 60 * time.Second
	destinoDrive       = "/minutonm?drive="
)

var (
	errDriveDesligado    = errors.New("google drive sem credencial configurada")
	errDriveNaoConectado = errors.New("google drive não conectado")
	errStateDrive        = errors.New("state do drive inválido")
)

// NovoDrive monta a conexão; google nil deixa o Drive desligado.
func NovoDrive(m *Modulo, a *Arquivos, google *drive.Cliente, c *cifra.Cifra, chave []byte) *Drive {
	return &Drive{m: m, a: a, google: google, cifra: c, chave: chave}
}

// state = validade.HMAC(sessão, validade): outra sessão ou o prazo vencido o invalida.
func (d *Drive) assinar(s sessao.Identidade) string {
	validade := strconv.FormatInt(time.Now().Add(validadeStateDrive).Unix(), 10)
	return validade + "." + d.mac(s, validade)
}

func (d *Drive) mac(s sessao.Identidade, validade string) string {
	h := hmac.New(sha256.New, d.chave)
	h.Write(s.SessaoID.Bytes[:])
	h.Write([]byte(validade))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func (d *Drive) conferir(s sessao.Identidade, state string) error {
	validade, mac, ok := strings.Cut(state, ".")
	if !ok || !hmac.Equal([]byte(mac), []byte(d.mac(s, validade))) {
		return errStateDrive
	}
	if ate, err := strconv.ParseInt(validade, 10, 64); err != nil || time.Now().Unix() > ate {
		return errStateDrive
	}
	return nil
}

// Conectar troca o code e grava o token cifrado da pessoa com o tenant como dado associado.
func (d *Drive) Conectar(ctx context.Context, quem sessao.Identidade, code string) error {
	if d.google == nil {
		return errDriveDesligado
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoDrive)
	defer cancelar()
	token, err := d.google.Trocar(ctx, code)
	if err != nil {
		return fmt.Errorf("trocar code: %w", err)
	}
	cifrado, err := d.cifra.Cifrar(token, quem.TenantID.Bytes[:])
	if err != nil {
		return fmt.Errorf("cifrar token: %w", err)
	}
	err = db.New(d.a.pool).GravarConexaoDrive(ctx, db.GravarConexaoDriveParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID, TokenCifrado: cifrado})
	if err != nil {
		return fmt.Errorf("gravar conexão do drive: %w", err)
	}
	slog.InfoContext(ctx, "minutas.drive.conectado", "tenant_id", quem.TenantID.String())
	return nil
}

// sessaoDrive abre o Drive da pessoa; sem conexão, errDriveNaoConectado.
func (d *Drive) sessaoDrive(ctx context.Context, q Quem) (*drive.Sessao, error) {
	if d.google == nil {
		return nil, errDriveDesligado
	}
	cifrado, err := db.New(d.a.pool).TokenDrive(ctx, db.TokenDriveParams{TenantID: q.TenantID, UsuarioID: q.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errDriveNaoConectado
	}
	if err != nil {
		return nil, fmt.Errorf("ler conexão do drive: %w", err)
	}
	token, err := d.cifra.Decifrar(cifrado, q.TenantID.Bytes[:])
	if err != nil {
		return nil, fmt.Errorf("decifrar token do drive: %w", err)
	}
	return d.google.Sessao(ctx, token)
}

// verDrive é o GET /v1/minutas/drive.
func (d *Drive) verDrive(w http.ResponseWriter, r *http.Request) {
	q := quemDe(r)
	_, err := db.New(d.a.pool).TokenDrive(r.Context(), db.TokenDriveParams{TenantID: q.TenantID, UsuarioID: q.UsuarioID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		erroInternoArquivo(w, r, "ver drive", err)
		return
	}
	escreverJSONArquivos(w, http.StatusOK, map[string]bool{"configurado": d.google != nil, "conectado": d.google != nil && err == nil})
}

// conectarDrive é o GET /v1/minutas/drive/conectar: leva ao consentimento do Google.
func (d *Drive) conectarDrive(w http.ResponseWriter, r *http.Request) {
	if d.google == nil {
		responderDrive(w, r, "conectar drive", errDriveDesligado)
		return
	}
	http.Redirect(w, r, d.google.URLAutorizacao(d.assinar(identidade(r))), http.StatusFound)
}

// retornoDrive é o GET /v1/minutas/drive/retorno: o front só vê /minutonm?drive=ok|erro.
func (d *Drive) retornoDrive(w http.ResponseWriter, r *http.Request) {
	quem, c := identidade(r), r.URL.Query()
	if err := d.conferir(quem, c.Get("state")); err != nil {
		sessao.Problema(w, http.StatusBadRequest, "state invalido")
		return
	}
	destino := destinoDrive + "ok"
	if c.Get("error") != "" || c.Get("code") == "" {
		destino = destinoDrive + "erro"
	} else if err := d.Conectar(r.Context(), quem, c.Get("code")); err != nil {
		slog.WarnContext(r.Context(), "minutas: conectar drive", "erro", err)
		destino = destinoDrive + "erro"
	}
	http.Redirect(w, r, destino, http.StatusFound)
}

// desconectarDrive é o DELETE /v1/minutas/drive: apaga o token da pessoa.
func (d *Drive) desconectarDrive(w http.ResponseWriter, r *http.Request) {
	q := quemDe(r)
	if err := db.New(d.a.pool).ApagarConexaoDrive(r.Context(), db.ApagarConexaoDriveParams{TenantID: q.TenantID, UsuarioID: q.UsuarioID}); err != nil {
		erroInternoArquivo(w, r, "desconectar drive", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// responderDrive traduz os erros do Drive no status do contrato.
func responderDrive(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, errDriveDesligado):
		sessao.Problema(w, http.StatusServiceUnavailable, "google drive nao configurado neste servidor")
	case errors.Is(err, errDriveNaoConectado), errors.Is(err, drive.ErrRevogado), errors.Is(err, drive.ErrEscopo):
		sessao.Problema(w, http.StatusConflict, "conecte o google drive de novo")
	case errors.Is(err, drive.ErrNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "arquivo nao encontrado no drive")
	case errors.Is(err, drive.ErrTipo):
		recusarArquivo(w, "Tipo não aceito", "importe Google Docs, PDF ou texto")
	case errors.Is(err, drive.ErrGrande):
		recusarArquivo(w, "Arquivo grande demais", "o arquivo passa do teto de 100 MB")
	case errors.Is(err, drive.ErrIndisponivel), errors.Is(err, context.DeadlineExceeded):
		slog.WarnContext(r.Context(), "minutas: "+onde, "erro", err)
		sessao.Problema(w, http.StatusBadGateway, "google drive indisponivel")
	default:
		responderErro(w, r, onde, err)
	}
}
