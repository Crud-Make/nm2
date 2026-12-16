package controladoria

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Campos que o Caco pode corrigir (spec 085): nome no JSON -> coluna. Fora da lista, recusa.
var (
	camposCliente = map[string]string{"telefone": "telefone", "email": "email", "endereco": "endereco", "cep": "cep",
		"cpfCnpj": "cpf_cnpj", "rg": "rg", "profissao": "profissao", "estadoCivil": "estado_civil"}
	camposProcesso = map[string]string{"vara": "vara", "tribunal": "tribunal", "parteContraria": "parte_contraria",
		"area": "area", "situacao": "situacao", "sistema": "sistema", "posicaoCliente": "posicao_cliente", "numeroCnj": "numero_cnj"}
)

// ErrCampoInvalido é campo fora da lista ou processo que não é da pasta.
var ErrCampoInvalido = errors.New("campo ou processo invalido")

// Edicao diz o que o Caco fez: Historico (a mudança, desfazível) ou Pendencia (divergência para a equipe). Ambos vazios: já estava igual.
type Edicao struct {
	Historico, Pendencia pgtype.UUID
}

// edicaoAntes é o antes/depois gravado no histórico; o Desfazer lê daqui o valor antigo.
type edicaoAntes struct {
	Alvo       string `json:"alvo"`
	ProcessoID string `json:"processoId,omitempty"`
	Campo      string `json:"campo"`
	Valor      string `json:"valor"`
}

// CacoEditarCampo corrige um campo da pasta (cnj vazio) ou de um processo dela (cnj preenchido), com autor Caco.
// Valor já preenchido e fonte incerta não é sobrescrito: vira pendência "divergencia". Rode dentro de uma transação.
func CacoEditarCampo(ctx context.Context, tx pgx.Tx, tenant, cliente pgtype.UUID, cnj, campo, novo string, fonteCerta bool) (Edicao, error) {
	novo = strings.TrimSpace(novo)
	alvo, col, sel, args := "cliente", camposCliente[campo], "", []any{tenant, cliente}
	if cnj != "" {
		alvo, col = "processo", camposProcesso[campo]
		args = append(args, soDigitos(cnj))
	}
	if col == "" || novo == "" {
		return Edicao{}, ErrCampoInvalido
	}
	if campo == "numeroCnj" {
		novo = soDigitos(novo)
	}
	// col vem da lista fixa acima, nunca da entrada: seguro no SQL.
	if alvo == "cliente" {
		sel = "SELECT ''::text, coalesce(" + col + "::text, '') FROM clientes WHERE tenant_id = $1 AND id = $2 AND arquivado_em IS NULL FOR UPDATE"
	} else {
		sel = "SELECT p.id::text, coalesce(p." + col + "::text, '') FROM processos p WHERE p.tenant_id = $1 AND p.numero_cnj = $3" +
			" AND EXISTS (SELECT 1 FROM clientes_contatos cc WHERE cc.tenant_id = p.tenant_id AND cc.cliente_id = $2 AND cc.contato_id = p.contato_id" +
			" UNION ALL SELECT 1 FROM anexos_cliente a WHERE a.tenant_id = p.tenant_id AND a.cliente_id = $2 AND a.processo_id = p.id) FOR UPDATE OF p"
	}
	var processo, antes string
	if err := tx.QueryRow(ctx, sel, args...).Scan(&processo, &antes); errors.Is(err, pgx.ErrNoRows) {
		return Edicao{}, ErrCampoInvalido
	} else if err != nil {
		return Edicao{}, fmt.Errorf("ler campo: %w", err)
	}
	if antes == novo {
		return Edicao{}, nil
	}
	if antes != "" && !fonteCerta {
		onde := "da pasta"
		if alvo == "processo" {
			onde = "do processo " + cnj
		}
		id, err := RegistrarPendencia(ctx, tx, tenant, cliente, Autor{Caco: true}, "divergencia",
			fmt.Sprintf("O campo %s %s está %q e o Caco achou %q. Confira qual vale.", campo, onde, antes, novo))
		return Edicao{Pendencia: id}, err
	}
	a := edicaoAntes{Alvo: alvo, ProcessoID: processo, Campo: campo, Valor: antes}
	if err := gravarCampo(ctx, tx, tenant, cliente, a, novo); err != nil {
		return Edicao{}, err
	}
	d := a
	d.Valor = novo
	id, err := historicoComID(ctx, tx, tenant, cliente, "campo_editado", a, d)
	return Edicao{Historico: id}, err
}

// DesfazerEdicaoDoCaco volta o valor antigo que o histórico guardou (spec 085, Desfazer real).
func DesfazerEdicaoDoCaco(ctx context.Context, tx pgx.Tx, tenant, cliente, historico pgtype.UUID) error {
	var bruto []byte
	err := tx.QueryRow(ctx, "SELECT antes FROM clientes_historico WHERE tenant_id = $1 AND cliente_id = $2 AND id = $3",
		tenant, cliente, historico).Scan(&bruto)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // pasta apagada: nada a voltar
	}
	if err != nil {
		return fmt.Errorf("ler edicao do caco: %w", err)
	}
	var a edicaoAntes
	if err := json.Unmarshal(bruto, &a); err != nil {
		return fmt.Errorf("edicao do caco: %w", err)
	}
	if err := gravarCampo(ctx, tx, tenant, cliente, a, a.Valor); err != nil {
		return err
	}
	_, err = historicoComID(ctx, tx, tenant, cliente, "edicao_desfeita", nil, a)
	return err
}

func gravarCampo(ctx context.Context, tx pgx.Tx, tenant, cliente pgtype.UUID, a edicaoAntes, valor string) error {
	var sql string
	args := []any{tenant, cliente, valor}
	if a.Alvo == "processo" {
		col := camposProcesso[a.Campo]
		if col == "" {
			return ErrCampoInvalido
		}
		if col == "numero_cnj" {
			sql = "UPDATE processos SET numero_cnj = $3 WHERE tenant_id = $1 AND id = $2"
		} else {
			sql = "UPDATE processos SET " + col + " = nullif($3, '') WHERE tenant_id = $1 AND id = $2"
		}
		args[1] = a.ProcessoID // já conferido como processo da pasta na leitura
	} else {
		col := camposCliente[a.Campo]
		if col == "" {
			return ErrCampoInvalido
		}
		sql = "UPDATE clientes SET " + col + " = nullif($3, ''), atualizado_em = now() WHERE tenant_id = $1 AND id = $2"
	}
	if _, err := tx.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("gravar campo: %w", err)
	}
	return nil
}

func historicoComID(ctx context.Context, tx pgx.Tx, tenant, cliente pgtype.UUID, acao string, antes, depois any) (pgtype.UUID, error) {
	var id pgtype.UUID
	var ja, dj []byte
	if antes != nil {
		ja, _ = json.Marshal(antes)
	}
	dj, _ = json.Marshal(depois)
	err := tx.QueryRow(ctx, `INSERT INTO clientes_historico (tenant_id, cliente_id, autor_nome, acao, antes, depois)
		VALUES ($1, $2, 'Caco', $3, $4, $5) RETURNING id`, tenant, cliente, acao, ja, dj).Scan(&id)
	if err != nil {
		return id, fmt.Errorf("historico da pasta: %w", err)
	}
	return id, nil
}

func soDigitos(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}
