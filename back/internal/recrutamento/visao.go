package recrutamento

import (
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

// Candidato é o schema Candidato do contrato.
type Candidato struct {
	ID          string    `json:"id"`
	Nome        string    `json:"nome"`
	Email       string    `json:"email,omitempty"`
	Whatsapp    string    `json:"whatsapp"`
	Vaga        string    `json:"vaga"`
	Notas       string    `json:"notas,omitempty"`
	Status      string    `json:"status"`
	Assinatura  string    `json:"assinatura"`
	FotoEnviada bool      `json:"fotoEnviada"`
	NotaGeral   *float64  `json:"notaGeral,omitempty"`
	CriadoEm    time.Time `json:"criadoEm"`
}

// Detalhe é o CandidatoDetalhe do contrato.
type Detalhe struct {
	Candidato
	Analise    *Analise   `json:"analise,omitempty"`
	FotoURL    string     `json:"fotoUrl,omitempty"`
	DecididoEm *time.Time `json:"decididoEm,omitempty"`
	// Entrevistas vem mais recente primeiro, com o convite de cada uma (partes b e c).
	Entrevistas []Entrevista `json:"entrevistas"`
}

// Analise é a sugestão da IA (regra 4); só leitura para a pessoa decidir.
type Analise struct {
	Situacao            string `json:"situacao"`
	NomeLegivel         *bool  `json:"nomeLegivel,omitempty"`
	NomeExtraido        string `json:"nomeExtraido,omitempty"`
	AssinaturaPresente  *bool  `json:"assinaturaPresente,omitempty"`
	AssinaturaAutentica *bool  `json:"assinaturaAutentica,omitempty"`
	QualidadeImagem     string `json:"qualidadeImagem,omitempty"`
	Confianca           *int   `json:"confianca,omitempty"`
	Observacoes         string `json:"observacoes,omitempty"`
}

func paraCandidato(c db.Candidato) Candidato {
	return Candidato{
		ID: uuidTexto(c.ID), Nome: c.Nome, Email: c.Email.String, Whatsapp: c.WhatsappE164,
		Vaga: c.Vaga, Notas: c.Notas, Status: c.Status, Assinatura: "pendente", CriadoEm: c.CriadoEm.Time,
	}
}

func paraDetalhe(c db.Candidato, a *db.AssinaturasCandidato) Detalhe {
	d := Detalhe{Candidato: paraCandidato(c)}
	if c.DecididoEm.Valid {
		t := c.DecididoEm.Time
		d.DecididoEm = &t
	}
	if a == nil {
		return d
	}
	d.Assinatura, d.FotoEnviada = a.Decisao, true
	d.FotoURL = "/v1/candidatos/" + d.ID + "/foto"
	an := Analise{}
	if len(a.Analise) > 0 {
		_ = json.Unmarshal(a.Analise, &an) // jsonb gravado pelo próprio módulo
	}
	an.Situacao = a.SituacaoAnalise
	d.Analise = &an
	return d
}

func uuidTexto(u pgtype.UUID) string { return u.String() }
