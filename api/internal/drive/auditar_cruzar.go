package drive

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

const (
	indexado     = "indexado"
	pendente     = "pendente"
	falha        = "falha"
	naoImportado = "nao_importado"
	versaoNova   = "versão nova ainda não importada"
)

// registro é o que a base sabe de um arquivo do Drive: a versão tratada, o motivo do pulo e o estado da fonte.
type registro struct {
	modificado time.Time
	temFonte   bool
	motivo     string
	estado     string
}

// classificar diz a situação de um arquivo do Drive pela base (spec 089, item 1). A versão se compara como em precisa: o que
// sai aqui como versão nova é o que a importação traz.
func classificar(r *registro, noDrive time.Time) (situacao, motivo string) {
	switch {
	case r == nil:
		return naoImportado, ""
	case !r.temFonte && r.motivo != "":
		return falha, r.motivo
	case !r.temFonte:
		return falha, "fonte apagada da base"
	}
	switch r.estado {
	case "pronta":
		if !r.modificado.Equal(noDrive) {
			return naoImportado, versaoNova
		}
		return indexado, ""
	case "indexando":
		return pendente, ""
	case "arquivada":
		if !r.modificado.Equal(noDrive) {
			return naoImportado, versaoNova
		}
		return falha, "fonte arquivada na base"
	}
	return falha, r.estado
}

// cruzar lê numa consulta só o registro de cada arquivo e monta a conta geral, por subpasta e os problemas.
func (m *Modulo) cruzar(ctx context.Context, tenant pgtype.UUID, achados []achado, a *Auditoria) error {
	regs, err := m.registros(ctx, tenant, achados)
	if err != nil {
		return err
	}
	subs := map[string]*ContagemSubpasta{}
	a.PorSubpasta, a.Problemas = []ContagemSubpasta{}, []Problema{}
	for _, x := range achados {
		sit, motivo := classificar(regs[x.id], x.modificado)
		nome := x.sub
		if nome == "" {
			nome = raiz
		}
		if subs[nome] == nil {
			subs[nome] = &ContagemSubpasta{Nome: nome}
		}
		somar(&a.ContagemAuditoria, sit)
		somar(&subs[nome].ContagemAuditoria, sit)
		if sit != indexado && len(a.Problemas) < problemasMaximo {
			a.Problemas = append(a.Problemas, Problema{Caminho: x.caminho, Situacao: sit, Motivo: motivo,
				Link: "https://drive.google.com/file/d/" + x.id + "/view"})
		}
	}
	for _, s := range subs {
		a.PorSubpasta = append(a.PorSubpasta, *s)
	}
	sort.Slice(a.PorSubpasta, func(i, j int) bool { return a.PorSubpasta[i].Nome < a.PorSubpasta[j].Nome })
	return nil
}

func somar(c *ContagemAuditoria, situacao string) {
	c.NoDrive++
	switch situacao {
	case indexado:
		c.Indexados++
	case pendente:
		c.Pendentes++
	case falha:
		c.Falhas++
	default:
		c.NaoImportados++
	}
}

// registros lê drive_arquivos com o estado da fonte, só do tenant, pelos ids achados no Drive.
func (m *Modulo) registros(ctx context.Context, tenant pgtype.UUID, achados []achado) (map[string]*registro, error) {
	ids := make([]string, len(achados))
	for i, x := range achados {
		ids[i] = x.id
	}
	rows, err := m.pool.Query(ctx, `SELECT a.arquivo_id, a.modificado_em, a.fonte_id IS NOT NULL, coalesce(a.motivo, ''),
		coalesce(f.estado, '')
		FROM drive_arquivos a LEFT JOIN fontes_conhecimento f ON f.tenant_id = a.tenant_id AND f.id = a.fonte_id
		WHERE a.tenant_id = $1 AND a.arquivo_id = ANY($2::text[])`, tenant, ids)
	if err != nil {
		return nil, fmt.Errorf("auditar drive: ler arquivos: %w", err)
	}
	defer rows.Close()
	out := map[string]*registro{}
	for rows.Next() {
		var id string
		var r registro
		if err := rows.Scan(&id, &r.modificado, &r.temFonte, &r.motivo, &r.estado); err != nil {
			return nil, fmt.Errorf("auditar drive: ler arquivo: %w", err)
		}
		out[id] = &r
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("auditar drive: ler arquivos: %w", err)
	}
	return out, nil
}

// foraDasPermitidas conta as fontes do Drive ainda ativas cujo caminho não passa por nenhuma pasta permitida; nil sem
// pastas permitidas. Aproximação pelo nome: o caminho gravado é de nomes (até 8 pastas), não de ids, então uma pasta
// homônima fora da permitida conta como dentro.
func (m *Modulo) foraDasPermitidas(ctx context.Context, tenant pgtype.UUID) (*int, error) {
	var n int
	var tem bool
	err := m.pool.QueryRow(ctx, `SELECT jsonb_array_length(c.pastas_permitidas) > 0, (SELECT count(*)
		FROM drive_arquivos a JOIN fontes_conhecimento f ON f.tenant_id = a.tenant_id AND f.id = a.fonte_id
		WHERE a.tenant_id = c.tenant_id AND f.estado <> 'arquivada' AND NOT EXISTS (
			SELECT 1 FROM jsonb_array_elements(c.pastas_permitidas) p
			WHERE strpos('/' || coalesce(a.caminho, ''), '/' || (p->>'nome') || '/') > 0))
		FROM drive_contas c WHERE c.tenant_id = $1`, tenant).Scan(&tem, &n)
	if err != nil {
		return nil, fmt.Errorf("auditar drive: fora das permitidas: %w", err)
	}
	if !tem {
		return nil, nil
	}
	return &n, nil
}
