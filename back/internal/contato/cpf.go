package contato

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato/internal/db"
)

// tamanhoChaveCPF é o tamanho da CPF_CHAVE depois do base64.
const tamanhoChaveCPF = 32

var (
	// ErrCPFInvalido vira 400: não são 11 dígitos ou os verificadores não conferem.
	ErrCPFInvalido = errors.New("cpf inválido")
	// ErrSemChaveCPF quer dizer que a CPF_CHAVE não veio: gravar e conferir CPF ficam desligados.
	ErrSemChaveCPF = errors.New("cpf desligado: CPF_CHAVE ausente")
)

// ChaveCPF é a chave do HMAC do CPF; o CPF puro nunca é guardado (spec 026, "Dados").
type ChaveCPF struct {
	chave []byte
}

// NovaChaveCPF lê a CPF_CHAVE em base64; vazia devolve a chave zero, com o CPF desligado e o resto do sistema no ar.
func NovaChaveCPF(chaveBase64 string) (ChaveCPF, error) {
	if chaveBase64 == "" {
		return ChaveCPF{}, nil
	}
	chave, err := base64.StdEncoding.DecodeString(chaveBase64)
	if err != nil {
		return ChaveCPF{}, fmt.Errorf("CPF_CHAVE em base64 inválido: %w", err)
	}
	if len(chave) != tamanhoChaveCPF {
		return ChaveCPF{}, fmt.Errorf("CPF_CHAVE com %d bytes, precisa de %d", len(chave), tamanhoChaveCPF)
	}
	return ChaveCPF{chave: chave}, nil
}

// HMAC é o HMAC-SHA256 do tenant e dos 11 dígitos, como fica em contatos.cpf_hash; CPF inválido dá ErrCPFInvalido.
func (k ChaveCPF) HMAC(tenantID pgtype.UUID, cpf string) ([]byte, error) {
	hash, _, err := k.hash(tenantID, cpf)
	return hash, err
}

// hash devolve também os dígitos, para o final que a tela mostra. O tenant entra na mensagem (dado associado,
// seguranca.md): o mesmo CPF dá hash diferente em cada escritório, e um hash copiado de um não serve no outro.
func (k ChaveCPF) hash(tenantID pgtype.UUID, cpf string) ([]byte, string, error) {
	if len(k.chave) == 0 {
		return nil, "", ErrSemChaveCPF
	}
	digitos := soDigitos(cpf)
	if !digitosValidos(digitos) {
		return nil, "", ErrCPFInvalido
	}
	mac := hmac.New(sha256.New, k.chave)
	mac.Write(tenantID.Bytes[:])
	mac.Write([]byte(digitos))
	return mac.Sum(nil), digitos, nil
}

// DefinirCPF grava só o HMAC e os 2 últimos dígitos, que devolve; contato de outro tenant dá ErrNaoEncontrado. CPF
// diferente do gravado derruba a confirmação das conversas do contato, que precisam confirmar de novo.
func DefinirCPF(ctx context.Context, b Banco, k ChaveCPF, tenantID, contatoID pgtype.UUID, cpf string) (string, error) {
	hash, digitos, err := k.hash(tenantID, cpf)
	if err != nil {
		return "", err
	}
	final, err := db.New(b).DefinirCpf(ctx, db.DefinirCpfParams{
		TenantID: tenantID, ID: contatoID, CpfHash: hash, CpfFinal: pgtype.Text{String: digitos[9:], Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNaoEncontrado
	}
	if err != nil {
		return "", fmt.Errorf("gravar cpf: %w", err)
	}
	return final.String, nil
}

// PeloCPF acha o contato do tenant com esse CPF. Nenhum ou mais de um dá ErrNaoEncontrado: chutar o contato é
// pior do que não ligar (spec 026, cenário 29a).
func PeloCPF(ctx context.Context, b Banco, k ChaveCPF, tenantID pgtype.UUID, cpf string) (pgtype.UUID, error) {
	hash, _, err := k.hash(tenantID, cpf)
	if err != nil {
		return pgtype.UUID{}, err
	}
	ids, err := db.New(b).ContatosPeloCpf(ctx, db.ContatosPeloCpfParams{TenantID: tenantID, CpfHash: hash})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("procurar contato pelo cpf: %w", err)
	}
	if len(ids) != 1 {
		return pgtype.UUID{}, ErrNaoEncontrado
	}
	return ids[0], nil
}

// CPFValido confere 11 dígitos e os dois verificadores; aceita pontos, traço e espaços.
func CPFValido(cpf string) bool { return digitosValidos(soDigitos(cpf)) }

var tiraPontuacao = strings.NewReplacer(".", "", "-", "", " ", "")

// soDigitos tira só a pontuação aceita; qualquer outro caractere fica e reprova o CPF.
func soDigitos(cpf string) string { return tiraPontuacao.Replace(strings.TrimSpace(cpf)) }

// digitosValidos aplica o módulo 11 da Receita; 11 dígitos repetidos passam na conta, mas não são CPF.
func digitosValidos(d string) bool {
	if len(d) != 11 || strings.Count(d, d[:1]) == 11 {
		return false
	}
	for _, c := range d {
		if c < '0' || c > '9' {
			return false
		}
	}
	return verificador(d[:9]) == d[9] && verificador(d[:10]) == d[10]
}

// verificador calcula o próximo dígito: pesos de len+1 até 2, resto da soma por 11.
func verificador(d string) byte {
	soma := 0
	for i, c := range d {
		soma += int(c-'0') * (len(d) + 1 - i)
	}
	resto := soma % 11
	if resto < 2 {
		return '0'
	}
	return byte('0' + 11 - resto)
}
