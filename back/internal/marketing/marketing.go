// Package marketing é dono das indicações e da origem dos contatos (spec 037-A) e dos conteúdos de marketing do
// escritório e da conferência deles (037-B).
package marketing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/marketing/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Banco é o pool ou a transação em que o caso de uso roda.
type Banco = db.DBTX

// Transacional é o pool ou a transação: o caso de uso que publica no barramento abre a dele.
type Transacional interface {
	db.DBTX
	eventos.Iniciador
}

// EventoConferido é publicado na conferência (spec 037, "Eventos"): só ids, canal e o formato em "tipo" (os enums
// que o barramento aceita), nunca título nem roteiro.
var EventoConferido = eventos.Declarar("conteudo.conferido.v1")

// Situações (cenário 12); o CHECK da 0078 bate com elas.
const (
	Ideia             = "ideia"
	EmProducao        = "em_producao"
	AguardandoRevisao = "aguardando_revisao"
	Publicado         = "publicado"
	Arquivado         = "arquivado"
)

// Listas fechadas do contrato (CanalConteudo, FormatoConteudo, SituacaoConteudo).
var (
	canais    = map[string]bool{"instagram": true, "facebook": true, "youtube": true, "tiktok": true, "site": true, "whatsapp": true, "outro": true}
	formatos  = map[string]bool{"post": true, "reels": true, "story": true, "video": true, "artigo": true, "carrossel": true, "outro": true}
	situacoes = map[string]bool{Ideia: true, EmProducao: true, AguardandoRevisao: true, Publicado: true, Arquivado: true}
)

const tituloNaoEncontrado = "Conteúdo não encontrado"

// ErrNaoEncontrado vira 404: inexistente ou de outro escritório.
var ErrNaoEncontrado = errors.New("conteúdo não encontrado")

// Conteudo é o schema ConteudoMarketing do contrato.
type Conteudo struct {
	ID                    string     `json:"id"`
	Titulo                string     `json:"titulo"`
	Tema                  string     `json:"tema,omitempty"`
	Canal                 string     `json:"canal"`
	Formato               string     `json:"formato"`
	Situacao              string     `json:"situacao"`
	PublicadoEm           string     `json:"publicadoEm,omitempty"`
	Link                  string     `json:"link,omitempty"`
	Roteiro               string     `json:"roteiro,omitempty"`
	FonteNome             string     `json:"fonteNome,omitempty"`
	ConferidoPorID        string     `json:"conferidoPorId,omitempty"`
	ConferidoEm           *time.Time `json:"conferidoEm,omitempty"`
	ObservacaoConferencia string     `json:"observacaoConferencia,omitempty"`
	CriadoPorID           string     `json:"criadoPorId,omitempty"`
	CriadoEm              time.Time  `json:"criadoEm"`
	AtualizadoEm          time.Time  `json:"atualizadoEm"`
}

func conteudoDe(l db.ConteudosMarketing) Conteudo {
	c := Conteudo{
		ID: l.ID.String(), Titulo: l.Titulo, Tema: l.Tema.String, Canal: l.Canal, Formato: l.Formato,
		Situacao: l.Situacao, Link: l.Link.String, Roteiro: l.Roteiro.String, FonteNome: l.FonteNome.String,
		ConferidoPorID: idOuVazio(l.ConferidoPor), ObservacaoConferencia: l.ObservacaoConferencia.String,
		CriadoPorID: idOuVazio(l.CriadoPor), CriadoEm: l.CriadoEm.Time, AtualizadoEm: l.AtualizadoEm.Time,
	}
	if l.PublicadoEm.Valid {
		c.PublicadoEm = l.PublicadoEm.Time.Format(time.DateOnly)
	}
	if l.ConferidoEm.Valid {
		c.ConferidoEm = &l.ConferidoEm.Time
	}
	return c
}

// Ver devolve o conteúdo do tenant; de outro escritório é ErrNaoEncontrado.
func Ver(ctx context.Context, b Banco, tenant, id pgtype.UUID) (Conteudo, error) {
	l, err := buscar(ctx, b, tenant, id)
	if err != nil {
		return Conteudo{}, err
	}
	return conteudoDe(l), nil
}

func buscar(ctx context.Context, b Banco, tenant, id pgtype.UUID) (db.ConteudosMarketing, error) {
	l, err := db.New(b).BuscarConteudo(ctx, db.BuscarConteudoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return l, ErrNaoEncontrado
	}
	if err != nil {
		return l, fmt.Errorf("buscar conteúdo: %w", err)
	}
	return l, nil
}

func idOuVazio(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return id.String()
}

func textoOuNulo(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
