// Package eventos é o barramento entre módulos (spec 043): publica na transação de quem muda o estado e distribui aos assinantes.
package eventos

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrEventoInvalido é nome fora de entidade.fato.vN ou dado não permitido (cenário 12): o caso de uso volta atrás.
var ErrEventoInvalido = errors.New("evento inválido")

// Nome é o nome declarado de um evento (entidade.fato.vN), o mesmo do campo evento do x-agente no contrato.
type Nome string

var padraoNome = regexp.MustCompile(`^[a-z_]+\.[a-z_]+\.v[0-9]+$`)

// padraoEnum aceita só valor de enum (canal, tipo, resultado): minúsculas e sublinhado, nunca texto livre.
var padraoEnum = regexp.MustCompile(`^[a-z_]{1,40}$`)

// enums são as únicas chaves que não são id; o resto tem de terminar em Id e trazer um UUID. resultado é o código do
// fim de uma consulta (processo.consultado.v1), sempre de uma lista fechada; origem é quem criou a tarefa (spec 045);
// area, periodo e cartao medem o Meu Painel (spec 049); grupo é o do status da tarefa (spec 055); fonte é quem causou
// o fato de tarefa que a automação lê (spec 055-E0); entrada é voz ou texto na pergunta ao agente da equipe (spec 063); de e para são a situação da fonte
// da base antes e depois da mudança (spec 106).
var enums = map[string]bool{"canal": true, "tipo": true, "resultado": true, "origem": true, "motivo": true, "area": true, "periodo": true, "cartao": true, "grupo": true, "formato": true, "fonte": true, "entrada": true, "de": true, "para": true}

// Dados é só id ou enum para o evento guardado nunca ter dado pessoal (cenário 2); mapa para cada módulo publicar
// os ids que tem sem mexer neste pacote.
type Dados map[string]string

// Evento é o fato publicado. Extra fica em memória porque o corpo do webhook (spec 017) tem dado pessoal, que a
// tabela eventos não pode guardar.
type Evento struct {
	Nome  Nome
	Chave string
	Dados Dados
	Extra any
}

// Recebido é o evento como o assinante o vê.
type Recebido struct {
	TenantID pgtype.UUID
	ID       pgtype.UUID
	Nome     Nome
	Chave    string
	Dados    Dados
	CriadoEm time.Time
	Extra    any
}

// ID devolve o id guardado na chave, inválido se não houver.
func (d Dados) ID(chave string) pgtype.UUID {
	var id pgtype.UUID
	if err := id.Scan(d[chave]); err != nil {
		return pgtype.UUID{}
	}
	return id
}

// ComID põe o id na chave só se for válido (id opcional do fato).
func (d Dados) ComID(chave string, id pgtype.UUID) Dados {
	if id.Valid {
		d[chave] = id.String()
	}
	return d
}

func validar(e Evento) error {
	if !padraoNome.MatchString(string(e.Nome)) {
		return fmt.Errorf("%w: nome %q fora de entidade.fato.vN", ErrEventoInvalido, e.Nome)
	}
	if e.Chave == "" {
		return fmt.Errorf("%w: %s sem chave", ErrEventoInvalido, e.Nome)
	}
	for k, v := range e.Dados {
		if !dadoPermitido(k, v) {
			return fmt.Errorf("%w: %s com campo %q não permitido", ErrEventoInvalido, e.Nome, k)
		}
	}
	return nil
}

// padraoContagem aceita só um número de 0 a 999 (parcelas do honorário, spec 038; artigos achados, spec 054; falas da
// ligação por voz com o Caco).
var padraoContagem = regexp.MustCompile(`^[0-9]{1,3}$`)

// padraoData aceita só o dia (até quando vale uma fonte da base, spec 106).
var padraoData = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

func dadoPermitido(chave, valor string) bool {
	if chave == "valeAte" || chave == "valiaAte" {
		return padraoData.MatchString(valor)
	}
	if chave == "parcelas" || chave == "artigos" || chave == "falas" {
		return padraoContagem.MatchString(valor)
	}
	if enums[chave] {
		return padraoEnum.MatchString(valor)
	}
	if len(chave) < 3 || chave[len(chave)-2:] != "Id" {
		return false
	}
	var id pgtype.UUID
	return id.Scan(valor) == nil
}

type chaveRegra struct{}

// PorRegra marca o contexto de quem executa ação de regra (anti-laço da spec 018); a marca atravessa os jobs.
func PorRegra(ctx context.Context) context.Context { return context.WithValue(ctx, chaveRegra{}, true) }

// CausadoPorRegra diz se o contexto vem de ação de regra.
func CausadoPorRegra(ctx context.Context) bool { v, _ := ctx.Value(chaveRegra{}).(bool); return v }

type chaveUltima struct{}

// ComTentativa marca no contexto se o job está na última tentativa (o Entregador marca; os testes simulam).
func ComTentativa(ctx context.Context, ultima bool) context.Context {
	return context.WithValue(ctx, chaveUltima{}, ultima)
}

// UltimaTentativa diz se o erro do assinante em job encerra as tentativas (fora de job: true, ninguém repete).
func UltimaTentativa(ctx context.Context) bool {
	v, ok := ctx.Value(chaveUltima{}).(bool)
	return !ok || v
}
