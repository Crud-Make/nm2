// Package sessao protege as rotas x-auth: sessao e entrega a identidade da requisição aos módulos (spec 002).
package sessao

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// NomeCookie usa o prefixo __Host-: o navegador exige Secure, Path=/ e nenhum Domain.
const NomeCookie = "__Host-nm_sessao"

// Papel é o nível de acesso de quem está logado.
type Papel string

// Papéis do menor para o maior; gestor tem os poderes de atendente até uma spec dar mais (spec 040, decisão 1).
const (
	Atendente Papel = "atendente"
	Gestor    Papel = "gestor"
	Admin     Papel = "admin"
)

var nivel = map[Papel]int{Atendente: 1, Gestor: 2, Admin: 3}

// Alcanca diz se o papel cobre o mínimo exigido; papel desconhecido nunca cobre.
func (p Papel) Alcanca(minimo Papel) bool {
	return nivel[p] > 0 && nivel[p] >= nivel[minimo]
}

// Identidade é quem fez a requisição; o tenant sai daqui e de nenhum outro lugar (decisão 006).
type Identidade struct {
	SessaoID  pgtype.UUID
	TenantID  pgtype.UUID
	UsuarioID pgtype.UUID
	Papel     Papel
	Email     string
	Areas     []string // áreas do escritório (usuarios.areas): liberam a fonte de conhecimento dessas áreas
	// DonoPlataforma é o e-mail em DONOS_PLATAFORMA (decisão 013): acima do escritório, só para a tela Chaves.
	DonoPlataforma bool
}

// ErrSemSessao é a sessão desconhecida, vencida ou revogada: todas dão 401.
var ErrSemSessao = errors.New("sessão inválida")

type chaveIdentidade struct{}

// ComIdentidade guarda a identidade no contexto; só o middleware e os testes chamam.
func ComIdentidade(ctx context.Context, id Identidade) context.Context {
	return context.WithValue(ctx, chaveIdentidade{}, id)
}

// Ler devolve a identidade da requisição; false fora de rota protegida.
func Ler(ctx context.Context) (Identidade, bool) {
	id, ok := ctx.Value(chaveIdentidade{}).(Identidade)
	return id, ok
}

// TenantID é o atalho dos módulos para filtrar a query pelo escritório da sessão.
func TenantID(ctx context.Context) (pgtype.UUID, bool) {
	id, ok := Ler(ctx)
	return id.TenantID, ok
}

// HashToken é o que o banco guarda: o token tem 256 bits de entropia, SHA-256 basta.
func HashToken(token string) []byte {
	soma := sha256.Sum256([]byte(token))
	return soma[:]
}

// GravarCookie entrega o token só no cookie, nunca no corpo.
func GravarCookie(w http.ResponseWriter, token string, expira time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name: NomeCookie, Value: token, Path: "/", MaxAge: int(expira.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

// ApagarCookie manda o navegador esquecer a sessão.
func ApagarCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: NomeCookie, Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

// AreasDoEscritorio é a lista fixa de áreas do escritório (CHECK da migration 0224).
var AreasDoEscritorio = []string{"juridico", "comercial", "marketing", "financeiro", "atendimento"}

// AreasValidas diz se todas estão na lista fixa.
func AreasValidas(areas []string) bool {
	for _, a := range areas {
		if !slices.Contains(AreasDoEscritorio, a) {
			return false
		}
	}
	return true
}
