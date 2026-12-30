package controladoria

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// Banco é o pool ou a transação em que o caso de uso roda.
type Banco = db.DBTX

// Transacional é o pool ou a transação: o caso de uso que publica no barramento abre a dele.
type Transacional interface {
	db.DBTX
	eventos.Iniciador
}

// areaFormato é a forma da chave da lista area_direito; se ela está ligada, quem diz é areaAtiva.
func areaFormato(s string) bool { return s != "" && len(s) <= 60 }

// Status da pasta (spec 031, cenários 8 e 9).
var (
	status = map[string]bool{"falta_documento": true, "em_andamento": true, "pronto_para_protocolo": true,
		"feito_protocolo": true, "concluido": true, "acompanhar": true}
)

// Responsavel é o advogado ou o estagiário da pasta.
type Responsavel struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// ClienteDaCarteira é a linha da carteira (schema ClienteDaCarteira do contrato).
type ClienteDaCarteira struct {
	ID         string       `json:"id"`
	Nome       string       `json:"nome"`
	CpfCnpj    string       `json:"cpfCnpj,omitempty"`
	Area       string       `json:"area"`
	Status     string       `json:"status"`
	Advogado   *Responsavel `json:"advogado,omitempty"`
	Estagiario *Responsavel `json:"estagiario,omitempty"`
	Processos  int64        `json:"processos"`
	Cor        string       `json:"cor,omitempty"`
	GrupoID    string       `json:"grupoId,omitempty"` // spec 092: a pasta de clientes; vazio = sem pasta
	Barema     Progresso    `json:"barema"`
	// Selos da linha e data relativa (spec 071, cenário 3).
	AudienciaMarcada bool      `json:"audienciaMarcada"`
	PrazoFatal       bool      `json:"prazoFatal"`
	AtualizadoEm     time.Time `json:"atualizadoEm"`
	// spec 094: o seletor de cliente do histórico avisa o cliente travado
	ProcessamentoAutorizado bool `json:"processamentoAutorizado"`
}

// FinalDoDocumento são os 4 últimos dígitos do CPF ou CNPJ: separam os homônimos sem levar o documento inteiro.
func (c ClienteDaCarteira) FinalDoDocumento() string {
	d := soDigitos(c.CpfCnpj)
	return d[max(0, len(d)-4):]
}

// responsavel monta o responsável só quando a pasta tem um.
func responsavel(id pgtype.UUID, nome string) *Responsavel {
	if !id.Valid {
		return nil
	}
	return &Responsavel{ID: id.String(), Nome: nome}
}

func textoOuNulo(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
