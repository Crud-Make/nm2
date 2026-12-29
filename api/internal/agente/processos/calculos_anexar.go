package processos

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// AcaoAnexarCalculo é o tipo da ação de anexar o arquivo do cálculo à pasta do cliente (com-aprovacao).
const AcaoAnexarCalculo = "processos.anexar_calculo"

var nomesDeFormato = map[string]string{"pdf": "PDF", "docx": "Word", "xlsx": "Excel"}

// ErrCalculosIndisponiveis é o aceite chegando sem o serviço de cálculos ligado.
var ErrCalculosIndisponiveis = errors.New("processos: cálculos indisponíveis")

// dadosAnexar é o que o cartão guarda; a chave é a Idempotency-Key do anexar, fixada na proposta.
type dadosAnexar struct {
	CalculoID pgtype.UUID `json:"calculoId"`
	Formato   string      `json:"formato"`
	Chave     pgtype.UUID `json:"chave"`
}

// proporAnexar confere o cálculo (do tenant e com processo ou cliente) e só guarda a ação para o cartão: nada é
// anexado antes de a pessoa confirmar.
func (v *vez) proporAnexar(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	if v.acao != nil || equipe.JaPropos(ctx) {
		return equipe.Recusar(ctx, ch.Nome, t, "Já há uma proposta nesta resposta; a próxima vem depois da confirmação.")
	}
	var e struct{ CalculoID, Formato string }
	d := dadosAnexar{Chave: NovaChave()}
	if !ler(ch.Entrada, &e) || d.CalculoID.Scan(e.CalculoID) != nil || nomesDeFormato[e.Formato] == "" {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: calculoId do cálculo e formato pdf, docx ou xlsx.")
	}
	d.Formato = e.Formato
	c, err := v.e.calculos.servico.Obter(ctx, v.p.Quem, d.CalculoID)
	if err == nil && !c.ProcessoID.Valid && !c.ClienteID.Valid {
		err = motor.ErrSemVinculo
	}
	if err != nil {
		return v.falhou(ctx, ch.Nome, err)
	}
	dados, err := json.Marshal(d)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui preparar a proposta agora.")
	}
	v.acao = &equipe.Acao{Tipo: AcaoAnexarCalculo, Dados: dados,
		Resumo: fmt.Sprintf("Anexar o cálculo %q em %s à pasta do cliente, no processo do cálculo.", c.Resultado.Titulo, nomesDeFormato[d.Formato])}
	equipe.Propor(ctx, v.acao)
	return equipe.Devolver(ctx, ch.Nome, t, map[string]string{"proposta": v.acao.Resumo + " A pessoa confirma no cartão."}, nil, "")
}

// executarAnexar roda o anexar aceito com a identidade de quem aceitou, papel conferido de novo.
func (e *Equipe) executarAnexar(ctx context.Context, quem sessao.Identidade, ac equipe.Acao) (string, error) {
	if !quem.Papel.Alcanca(papelDaEscrita) {
		return "", ErrSemPermissao
	}
	if e.calculos == nil || e.calculos.servico == nil {
		return "", ErrCalculosIndisponiveis
	}
	var d dadosAnexar
	if err := json.Unmarshal(ac.Dados, &d); err != nil {
		return "", fmt.Errorf("ler ação %s: %w", ac.Tipo, err)
	}
	a, err := e.calculos.servico.Anexar(ctx, quem, d.CalculoID, d.Formato, d.Chave)
	if err != nil {
		return "", fmt.Errorf("anexar cálculo: %w", err)
	}
	return fmt.Sprintf("Anexei %q à pasta do cliente.", a.Nome), nil
}

// NovaChave é um UUID v4: crypto/rand.Read não falha (Go 1.24+).
func NovaChave() pgtype.UUID {
	u := pgtype.UUID{Valid: true}
	_, _ = rand.Read(u.Bytes[:])
	u.Bytes[6] = u.Bytes[6]&0x0f | 0x40
	u.Bytes[8] = u.Bytes[8]&0x3f | 0x80
	return u
}
