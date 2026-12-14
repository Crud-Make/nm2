package ligacao

import (
	"encoding/json"
	"time"

	"github.com/Crud-Make/nm2/api/internal/ligacao/internal/db"
)

// Ligacao é o item do histórico (schema Ligacao do contrato).
type Ligacao struct {
	ID              string    `json:"id"`
	ContatoID       string    `json:"contatoId"`
	Estado          string    `json:"estado"`
	Motivo          string    `json:"motivo,omitempty"`
	DuracaoSegundos *int32    `json:"duracaoSegundos,omitempty"`
	EnviadoPor      string    `json:"enviadoPor,omitempty"`
	EnviadoPorID    string    `json:"enviadoPorId,omitempty"`
	Resumo          string    `json:"resumo,omitempty"`
	CriadoEm        time.Time `json:"criadoEm"`
}

// Detalhe é a ligação com a transcrição e o parecer (schema LigacaoDetalhe).
type Detalhe struct {
	Ligacao
	Transcricao string   `json:"transcricao,omitempty"`
	Parecer     *Parecer `json:"parecer,omitempty"`
	AudioURL    string   `json:"audioUrl"`
}

// Parecer é o formato do NM ONE (spec 050, item 4); a IA propõe, nada vira tarefa sozinho.
type Parecer struct {
	Resumo               string     `json:"resumo"`
	Assunto              string     `json:"assunto,omitempty"`
	OQueOClienteQueria   string     `json:"oQueOClienteQueria,omitempty"`
	OQueFoiPrometido     []Promessa `json:"oQueFoiPrometido"`
	DocumentosPendentes  []string   `json:"documentosPendentes"`
	PrazosOuDatasCitados []string   `json:"prazosOuDatasCitados"`
	ValoresCitados       []string   `json:"valoresCitados"`
	EstadoDoCliente      string     `json:"estadoDoCliente,omitempty"`
	PrecisaDeAtencao     bool       `json:"precisaDeAtencao"`
	ProximoPassoSugerido string     `json:"proximoPassoSugerido,omitempty"`
	Limitacao            string     `json:"limitacao,omitempty"`
	Qualificacao         *Bant      `json:"qualificacao,omitempty"`
}

// Bant é a qualificação do NM ONE (SalesAnalysisResult): orçamento, decisor, necessidade e prazo; vazio = não foi dito.
type Bant struct {
	Orcamento   string `json:"orcamento,omitempty"`
	Decisor     string `json:"decisor,omitempty"`
	Necessidade string `json:"necessidade,omitempty"`
	Prazo       string `json:"prazo,omitempty"`
}

// Promessa é o que o escritório prometeu na ligação, e quando, se foi dito.
type Promessa struct {
	OQue   string `json:"oQue"`
	Quando string `json:"quando,omitempty"`
}

func visao(l db.VerLigacaoRow) Detalhe {
	d := Detalhe{Ligacao: Ligacao{
		ID: l.ID.String(), ContatoID: l.ContatoID.String(), Estado: l.Estado, Motivo: l.Motivo.String,
		EnviadoPor: l.EnviadoPorNome, EnviadoPorID: l.EnviadoPor.String(), CriadoEm: l.CriadoEm.Time,
	}, Transcricao: l.Transcricao.String, AudioURL: "/v1/ligacoes/" + l.ID.String() + "/audio"}
	if l.DuracaoSegundos.Valid {
		d.DuracaoSegundos = &l.DuracaoSegundos.Int32
	}
	var p Parecer
	if l.Estado == EstadoPronto && json.Unmarshal(l.Parecer, &p) == nil {
		d.Parecer, d.Resumo = &p, p.Resumo
	}
	return d
}
