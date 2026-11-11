package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Ver devolve a minuta com o conteúdo da versão atual; de outro tenant ou sigilosa alheia dá ErrNaoEncontrada.
func (m *Modulo) Ver(ctx context.Context, q Quem, id pgtype.UUID) (Minuta, error) {
	tenant := q.TenantID
	l, err := m.acharPara(ctx, q, id)
	if err != nil {
		return Minuta{}, err
	}
	mi := deDB(l)
	if l.MoldeAlteracoes != nil {
		if err := json.Unmarshal(l.MoldeAlteracoes, &mi.AlteracoesMolde); err != nil {
			return Minuta{}, fmt.Errorf("ler alterações do molde: %w", err)
		}
	}
	if l.VersaoAtual > 0 {
		v, err := db.New(m.pool).AcharVersao(ctx, db.AcharVersaoParams{TenantID: tenant, MinutaID: id, Numero: l.VersaoAtual})
		if err != nil {
			return Minuta{}, fmt.Errorf("achar versão atual: %w", err)
		}
		mi.Conteudo = v.Conteudo
	}
	nomes, err := contato.Nomes(ctx, m.pool, tenant, []pgtype.UUID{l.ContatoID})
	if err != nil {
		return Minuta{}, err
	}
	mi.ContatoNome = nomes[l.ContatoID]
	perfis, err := m.nomesDosPerfis(ctx, tenant, idsValidos(l.PerfilID))
	if err != nil {
		return Minuta{}, err
	}
	mi.PerfilNome = perfis[l.PerfilID]
	mi.Habilidades, err = m.habilidadesUsadas(ctx, l)
	return mi, err
}

// habilidadesUsadas lista as orientações gravadas na geração e a do modelo quando a geração a usou.
func (m *Modulo) habilidadesUsadas(ctx context.Context, l db.Minuta) ([]HabilidadeUsada, error) {
	q := db.New(m.pool)
	var usadas []HabilidadeUsada
	if len(l.HabilidadeIds) > 0 {
		hs, err := q.AcharHabilidadesPorIds(ctx, db.AcharHabilidadesPorIdsParams{TenantID: l.TenantID, Ids: l.HabilidadeIds})
		if err != nil {
			return nil, fmt.Errorf("achar habilidades: %w", err)
		}
		for _, h := range hs {
			usadas = append(usadas, HabilidadeUsada{ID: h.ID.String(), Nome: h.Nome, Origem: "escritorio"})
		}
	}
	if !l.ModeloID.Valid || !l.UsouOrientacaoModelo {
		return usadas, nil
	}
	mod, err := q.AcharModelo(ctx, db.AcharModeloParams{TenantID: l.TenantID, ID: l.ModeloID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("achar modelo: %w", err)
	}
	if err == nil {
		usadas = append(usadas, HabilidadeUsada{Nome: "Orientação do modelo " + mod.Nome, Origem: "modelo"})
	}
	return usadas, nil
}

func (m *Modulo) achar(ctx context.Context, tenant, id pgtype.UUID) (db.Minuta, error) {
	l, err := db.New(m.pool).AcharMinuta(ctx, db.AcharMinutaParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Minuta{}, ErrNaoEncontrada
	}
	if err != nil {
		return db.Minuta{}, fmt.Errorf("achar minuta: %w", err)
	}
	return l, nil
}

func (m *Modulo) verHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	mi, err := m.Ver(r.Context(), quemDe(r), id)
	if err != nil {
		responderErro(w, r, "ver minuta", err)
		return
	}
	responder(w, http.StatusOK, mi)
}
