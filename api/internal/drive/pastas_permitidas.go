package drive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// PastasMaximo é o teto de pastas permitidas por escritório (spec 089, item 4).
const PastasMaximo = 20

// ErrPastasDemais avisa que passou de PastasMaximo.
var ErrPastasDemais = errors.New("drive: mais de 20 pastas permitidas")

// PastaPermitida é uma pasta que a sincronização periódica percorre.
type PastaPermitida struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// PastasPermitidas é o schema PastasPermitidasDrive do contrato.
type PastasPermitidas struct {
	Pastas []PastaPermitida `json:"pastas"`
}

// VerPastas lê as pastas permitidas; sem Drive conectado, a lista vem vazia.
func (m *Modulo) VerPastas(ctx context.Context, tenant pgtype.UUID) (PastasPermitidas, error) {
	out := PastasPermitidas{Pastas: []PastaPermitida{}}
	var b []byte
	err := m.pool.QueryRow(ctx, `SELECT pastas_permitidas FROM drive_contas WHERE tenant_id = $1`, tenant).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("ler pastas permitidas: %w", err)
	}
	if err := json.Unmarshal(b, &out.Pastas); err != nil {
		return out, fmt.Errorf("ler pastas permitidas: %w", err)
	}
	return out, nil
}

// DefinirPastas troca as pastas permitidas: cada link ou id é conferido no Drive (é pasta, a conta vê) e o nome vem
// de lá. Lista vazia volta a sincronizar o Drive inteiro. As chamadas ao Google saem antes da gravação.
func (m *Modulo) DefinirPastas(ctx context.Context, tenant pgtype.UUID, pastas []string) (PastasPermitidas, error) {
	out := PastasPermitidas{Pastas: []PastaPermitida{}}
	if len(pastas) > PastasMaximo {
		return out, ErrPastasDemais
	}
	ids, vistos := make([]string, 0, len(pastas)), map[string]bool{}
	for _, s := range pastas {
		id, ok := IDDaPasta(s)
		if !ok {
			return out, ErrPastaInvalida
		}
		if !vistos[id] {
			vistos[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) > 0 {
		p, err := m.sessaoGoogle(ctx, tenant)
		if err != nil {
			return out, erroDoGoogle(err)
		}
		for _, id := range ids {
			nome, err := p.NomeDaPasta(ctx, id)
			if err != nil {
				return out, erroDaPasta(err)
			}
			out.Pastas = append(out.Pastas, PastaPermitida{ID: id, Nome: nome})
		}
	}
	return out, m.gravarPastas(ctx, tenant, out.Pastas)
}

func (m *Modulo) gravarPastas(ctx context.Context, tenant pgtype.UUID, pastas []PastaPermitida) error {
	b, err := json.Marshal(pastas)
	if err != nil {
		return fmt.Errorf("gravar pastas permitidas: %w", err)
	}
	tag, err := m.pool.Exec(ctx, `UPDATE drive_contas SET pastas_permitidas = $2 WHERE tenant_id = $1`, tenant, b)
	if err != nil {
		return fmt.Errorf("gravar pastas permitidas: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrDesconectado
	}
	return nil
}

// ErrForaDasPermitidas avisa que a pasta pedida não é permitida nem fica dentro de uma permitida (spec 089, item 4).
var ErrForaDasPermitidas = errors.New("drive: pasta fora das pastas permitidas")

// fundoPermitida limita a subida pelas pastas-mãe ao conferir se a pasta está dentro de uma permitida.
const fundoPermitida = 30

// conferirPermitida deixa importar só pasta permitida ou dentro de uma; sem pastas permitidas, qualquer uma.
func (m *Modulo) conferirPermitida(ctx context.Context, tenant pgtype.UUID, pai func(context.Context, string) (string, []string, error), pastaID string) error {
	ps, err := m.VerPastas(ctx, tenant)
	if err != nil {
		return err
	}
	return dentroDasPermitidas(ctx, ps.Pastas, pai, pastaID)
}

// dentroDasPermitidas sobe da pasta até a raiz pelas pastas-mãe procurando uma permitida.
func dentroDasPermitidas(ctx context.Context, permitidas []PastaPermitida, pai func(context.Context, string) (string, []string, error), pastaID string) error {
	if len(permitidas) == 0 {
		return nil
	}
	ok := make(map[string]bool, len(permitidas))
	for _, p := range permitidas {
		ok[p.ID] = true
	}
	id := pastaID
	for range fundoPermitida {
		if ok[id] {
			return nil
		}
		_, pais, err := pai(ctx, id)
		if err != nil {
			return fmt.Errorf("conferir pasta permitida: %w", err)
		}
		if len(pais) == 0 {
			break
		}
		id = pais[0]
	}
	return ErrForaDasPermitidas
}
