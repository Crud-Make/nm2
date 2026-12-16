package controladoria

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
)

// Autor é quem escreve na pasta: uma pessoa (UsuarioID) ou o Caco (spec 077, item 6).
type Autor struct {
	UsuarioID pgtype.UUID
	Caco      bool
}

// PastaAchada é a pasta que a busca do Caco devolve; mais de uma = homônimo, o Caco não escolhe.
type PastaAchada struct {
	ID   pgtype.UUID
	Nome string
	CPF  string
}

// registrarHistorico grava a escrita na pasta; antes e depois podem ser nil.
func registrarHistorico(ctx context.Context, q db.DBTX, tenant, cliente pgtype.UUID, a Autor, acao string, antes, depois any) error {
	p := db.InserirHistoricoParams{TenantID: tenant, ClienteID: cliente, AutorID: a.UsuarioID, Acao: acao}
	if a.Caco {
		p.AutorID, p.AutorNome = pgtype.UUID{}, "Caco"
	}
	if antes != nil {
		p.Antes, _ = json.Marshal(antes)
	}
	if depois != nil {
		p.Depois, _ = json.Marshal(depois)
	}
	if err := db.New(q).InserirHistorico(ctx, p); err != nil {
		return fmt.Errorf("historico da pasta: %w", err)
	}
	return nil
}

// BuscarPasta acha as pastas ativas por nome (parte), CPF/CNPJ (só dígitos) ou CNJ de processo citado no nome do anexo.
func BuscarPasta(ctx context.Context, b Transacional, tenant pgtype.UUID, termo string) ([]PastaAchada, error) {
	termo = strings.TrimSpace(termo)
	if termo == "" {
		return nil, nil
	}
	digitos := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, termo)
	rows, err := b.Query(ctx, `SELECT id, nome, coalesce(cpf_cnpj, '') FROM clientes
		WHERE tenant_id = $1 AND arquivado_em IS NULL
		  AND (nome ILIKE '%' || $2 || '%'
		       OR ($3 <> '' AND regexp_replace(coalesce(cpf_cnpj, ''), '\D', '', 'g') = $3)
		       OR ($3 <> '' AND id IN (SELECT a.cliente_id FROM anexos_cliente a JOIN processos p
		            ON p.tenant_id = a.tenant_id AND p.id = a.processo_id WHERE a.tenant_id = $1 AND p.numero_cnj = $3)))
		ORDER BY nome LIMIT 20`, tenant, termo, digitos)
	if err != nil {
		return nil, fmt.Errorf("buscar pasta: %w", err)
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (PastaAchada, error) {
		var p PastaAchada
		return p, r.Scan(&p.ID, &p.Nome, &p.CPF)
	})
}

// CriarPasta abre a pasta pelo caminho normal (barema base, evento) e registra no histórico quem criou.
func CriarPasta(ctx context.Context, b Transacional, tenant pgtype.UUID, a Autor, nome, cpf string) (pgtype.UUID, error) {
	c, err := Criar(ctx, b, func(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) { return nil, nil },
		tenant, NovoCliente{Nome: strings.TrimSpace(nome), CpfCnpj: strings.TrimSpace(cpf)})
	if err != nil {
		return pgtype.UUID{}, err
	}
	var id pgtype.UUID
	if err := id.Scan(c.ID); err != nil {
		return id, fmt.Errorf("id da pasta: %w", err)
	}
	return id, registrarHistorico(ctx, b, tenant, id, a, "pasta_criada", nil, map[string]string{"nome": nome})
}

// GuardarDocumento guarda o arquivo na pasta (e no processo, se veio) e registra no histórico.
func GuardarDocumento(ctx context.Context, b Transacional, arq Arquivos, tenant, cliente, processo pgtype.UUID, a Autor, nome string, dados []byte, origem string) (pgtype.UUID, error) {
	id, err := EnviarAnexo(ctx, b, arq, tenant, a.UsuarioID, cliente, NovoAnexo{Nome: nome, Origem: origem, Dados: dados})
	if err != nil {
		return pgtype.UUID{}, err
	}
	if processo.Valid {
		if err := MoverAnexo(ctx, b, tenant, cliente, id, processo, a); err != nil {
			return id, err
		}
	}
	return id, registrarHistorico(ctx, b, tenant, cliente, a, "documento_guardado", nil, map[string]string{"nome": nome, "origem": origem})
}
