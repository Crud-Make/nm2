package webhook

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// Destino é um sistema do escritório que recebe os eventos; o segredo nunca sai daqui depois de criado.
type Destino struct {
	ID              pgtype.UUID
	Nome            string
	URL             string
	Eventos         []string
	Ativo           bool
	PausadoMotivo   string
	UltimaEntregaEm time.Time
}

// Dados são os campos que o admin muda; nulo = não muda.
type Dados struct {
	Nome    *string
	URL     *string
	Eventos []string
	Ativo   *bool
}

func destinoDe(l db.ListarDestinosWebhookRow) Destino {
	return Destino{
		ID: l.ID, Nome: l.Nome, URL: l.Url, Eventos: l.Eventos, Ativo: l.Ativo,
		PausadoMotivo: l.PausadoMotivo.String, UltimaEntregaEm: l.UltimaEntregaEm.Time,
	}
}

// ListarDestinos devolve os destinos do escritório, do mais antigo ao mais novo.
func (m *Modulo) ListarDestinos(ctx context.Context, tenantID pgtype.UUID) ([]Destino, error) {
	linhas, err := db.New(m.pool).ListarDestinosWebhook(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar destinos: %w", err)
	}
	destinos := make([]Destino, len(linhas))
	for i, l := range linhas {
		destinos[i] = destinoDe(l)
	}
	return destinos, nil
}

// conferirDono dá ErrNaoEncontrado para destino de outro escritório, antes de ler corpo ou chamar fora.
func (m *Modulo) conferirDono(ctx context.Context, tenantID, id pgtype.UUID) error {
	_, err := db.New(m.pool).DestinoWebhook(ctx, db.DestinoWebhookParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrado
	}
	return wrap("ler destino", err)
}

// cifrarSegredo usa o tenant como dado associado: o segredo de um escritório não decifra no outro.
func (m *Modulo) cifrarSegredo(tenantID pgtype.UUID) (claro string, cifrado []byte, err error) {
	if claro, err = novoSegredo(); err != nil {
		return "", nil, err
	}
	if cifrado, err = m.cifra.Cifrar([]byte(claro), tenantID.Bytes[:]); err != nil {
		return "", nil, fmt.Errorf("cifrar segredo: %w", err)
	}
	return claro, cifrado, nil
}
