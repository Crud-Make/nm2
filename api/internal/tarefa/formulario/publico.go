package formulario

import (
	"context"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Página pública do formulário (spec 055-F), como a do candidato (spec 048): o token resolve o escritório, não há
// sessão, e despublicado, apagado, inexistente ou de outro escritório dão o mesmo 404.

// formularioPorToken acha o publicado; o token fora do formato nem vai ao banco (mesmo 404 do inexistente).
func formularioPorToken(ctx context.Context, b tarefa.Banco, token string) (formularioPublicado, error) {
	if bs, err := base64.RawURLEncoding.DecodeString(token); err != nil || len(bs) != 32 {
		return formularioPublicado{}, ErrFormularioNaoEncontrado
	}
	r, err := db.New(b).FormularioPublicadoPorToken(ctx, token)
	if errors.Is(err, pgx.ErrNoRows) {
		return formularioPublicado{}, ErrFormularioNaoEncontrado
	}
	if err != nil {
		return formularioPublicado{}, fmt.Errorf("formulário pelo token: %w", err)
	}
	f := formularioPublicado{tenant: r.TenantID, id: r.ID, lista: r.ListaID, nome: r.Nome, descricao: r.Descricao}
	if err := json.Unmarshal(r.Perguntas, &f.perguntas); err != nil {
		return f, fmt.Errorf("ler perguntas do formulário: %w", err)
	}
	if err := json.Unmarshal(r.Config, &f.config); err != nil {
		return f, fmt.Errorf("ler config do formulário: %w", err)
	}
	return f, nil
}

// VerFormularioPublico devolve nome, descrição, perguntas sem destino (a de pessoas com a equipe ativa), o texto do
// botão, a capa sem o id da imagem, o tema, o captcha e a marca.
func VerFormularioPublico(ctx context.Context, b tarefa.Banco, token string) (FormularioPublico, error) {
	f, err := formularioPorToken(ctx, b, token)
	if err != nil {
		return FormularioPublico{}, err
	}
	equipe, err := equipeDoFormulario(ctx, b, f)
	if err != nil {
		return FormularioPublico{}, err
	}
	saida := publico(f.nome, f.descricao, f.perguntas, f.config, equipe)
	if saida.Perguntas == nil {
		saida.Perguntas = []PerguntaPublica{}
	}
	return saida, nil
}

// infoChaveIP separa a chave do ip_hash de qualquer outra derivada do mesmo segredo.
const infoChaveIP = "nm2/formularios/ip"

// ChaveIP é a chave do HMAC do ip_hash dos envios, derivada por HKDF do segredo do servidor (o CHAVE_CIFRA): sem ela,
// o hash não se refaz a partir de um IP (os 2^32 do IPv4 cabem numa força bruta de um sha256 puro).
type ChaveIP struct{ chave []byte }

// NovaChaveIP deriva a chave do segredo; o segredo não é usado direto como chave do HMAC.
func NovaChaveIP(segredo string) (ChaveIP, error) {
	if segredo == "" {
		return ChaveIP{}, errors.New("segredo da chave do ip_hash vazio")
	}
	k, err := hkdf.Key(sha256.New, []byte(segredo), nil, infoChaveIP, sha256.Size)
	if err != nil {
		return ChaveIP{}, fmt.Errorf("derivar chave do ip_hash: %w", err)
	}
	return ChaveIP{chave: k}, nil
}

// hashDoIP é o HMAC-SHA256 do id do escritório e do IP: o IP puro não é gravado e o mesmo IP em dois escritórios não
// se cruza.
func (k ChaveIP) hashDoIP(tenant pgtype.UUID, ip string) []byte {
	h := hmac.New(sha256.New, k.chave)
	h.Write(tenant.Bytes[:])
	h.Write([]byte(ip))
	return h.Sum(nil)
}
