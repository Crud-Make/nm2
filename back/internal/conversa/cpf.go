package conversa

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// EventoCPFConfirmado é o evento do x-agente confirmar_cpf; vai ao log sem o CPF.
const EventoCPFConfirmado = "conversa.cpf_confirmado.v1"

var eventoCPFConfirmado = eventos.Declarar(EventoCPFConfirmado)

// Resultados do POST /v1/conversas/{id}/cpf, iguais ao enum do contrato; nenhum diz qual dígito errou.
const (
	CPFConfirmado    = "confirmado"
	CPFNaoConfere    = "nao_confere"
	CPFBloqueadoHoje = "bloqueado_hoje"
	CPFSemCadastro   = "sem_cpf_no_cadastro"
)

// ConfirmarCPF confere o CPF que o cliente informou com o do contato da conversa: bate, a conversa fica confirmada
// por 30 dias; não bate (ou nem é CPF), soma uma tentativa por update condicional e a 3ª bloqueia até o fim do dia
// em São Paulo (cenários 12-13). O CPF não vai ao log.
func ConfirmarCPF(ctx context.Context, b BancoTransacional, k contato.ChaveCPF, tenant, conversa pgtype.UUID, cpf string) (string, error) {
	q := db.New(b)
	c, err := q.CpfDaConversa(ctx, db.CpfDaConversaParams{TenantID: tenant, ID: conversa})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNaoEncontrada
	}
	if err != nil {
		return "", fmt.Errorf("ler cpf da conversa: %w", err)
	}
	switch {
	case c.Bloqueado:
		return CPFBloqueadoHoje, nil
	case !c.TemCpf:
		return CPFSemCadastro, nil
	}
	hash, err := k.HMAC(tenant, cpf)
	if err != nil && !errors.Is(err, contato.ErrCPFInvalido) {
		return "", err
	}
	if err == nil {
		confirmou, err := confirmarCPF(ctx, b, tenant, conversa, hash)
		if err != nil {
			return "", err
		}
		if confirmou {
			slog.InfoContext(ctx, EventoCPFConfirmado, "tenant_id", tenant.String(), "conversa_id", conversa.String())
			return CPFConfirmado, nil
		}
	}
	return somarTentativa(ctx, q, tenant, conversa)
}

// confirmarCPF grava a confirmação e publica o evento na mesma transação. Repetir o CPF certo com a confirmação ainda
// valendo só renova o prazo, sem evento; a chave é a conversa com o prazo gravado, determinística.
func confirmarCPF(ctx context.Context, b BancoTransacional, tenant, conversa pgtype.UUID, hash []byte) (bool, error) {
	var confirmou bool
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		r, err := db.New(tx).ConfirmarCpf(ctx, db.ConfirmarCpfParams{TenantID: tenant, ID: conversa, CpfHash: hash})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil || r.JaConfirmada {
			confirmou = err == nil
			return err
		}
		confirmou = true
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{
			Nome: eventoCPFConfirmado, Chave: conversa.String() + "|" + r.CpfConfirmadoAte.Time.UTC().Format(time.RFC3339Nano),
			Dados: eventos.Dados{"conversaId": conversa.String()},
		})
	})
	if err != nil {
		return false, fmt.Errorf("confirmar cpf da conversa: %w", err)
	}
	return confirmou, nil
}

// BancoTransacional é o pool ou a transação, para ler e abrir a transação de quem publica.
type BancoTransacional interface {
	Banco
	Transacional
}

// somarTentativa: sem linha de volta, outra tentativa já bloqueou o dia.
func somarTentativa(ctx context.Context, q *db.Queries, tenant, conversa pgtype.UUID) (string, error) {
	bloqueou, err := q.SomarTentativaCpf(ctx, db.SomarTentativaCpfParams{TenantID: tenant, ID: conversa})
	if errors.Is(err, pgx.ErrNoRows) {
		return CPFBloqueadoHoje, nil
	}
	if err != nil {
		return "", fmt.Errorf("somar tentativa de cpf: %w", err)
	}
	slog.InfoContext(ctx, "conversa: cpf não confere", "tenant_id", tenant.String(), "conversa_id", conversa.String(), "bloqueou", bloqueou)
	if bloqueou {
		return CPFBloqueadoHoje, nil
	}
	return CPFNaoConfere, nil
}

// CPFDaConsulta é o que a consulta do andamento precisa saber da conversa antes de ler processo (cenários 12-15).
type CPFDaConsulta struct {
	ContatoID  pgtype.UUID
	TemCPF     bool // o contato tem CPF no cadastro
	Confirmado bool // CPF confirmado nos últimos 30 dias
	Bloqueado  bool // 3ª tentativa errada hoje
}

// ContatoDaConsulta devolve o contato da conversa e a situação do CPF dela.
func ContatoDaConsulta(ctx context.Context, b Banco, tenant, conversa pgtype.UUID) (CPFDaConsulta, error) {
	c, err := db.New(b).CpfDaConversa(ctx, db.CpfDaConversaParams{TenantID: tenant, ID: conversa})
	if errors.Is(err, pgx.ErrNoRows) {
		return CPFDaConsulta{}, ErrNaoEncontrada
	}
	if err != nil {
		return CPFDaConsulta{}, fmt.Errorf("ler cpf da conversa: %w", err)
	}
	return CPFDaConsulta{ContatoID: c.ContatoID, TemCPF: c.TemCpf, Confirmado: c.Confirmado, Bloqueado: c.Bloqueado}, nil
}
