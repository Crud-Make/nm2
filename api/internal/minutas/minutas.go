// Package minutas é o MinutoNM: gera a minuta da peça a partir do caso do cliente, edita e exporta (spec 019).
package minutas

import (
	"encoding/json"
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Estados da minuta.
const (
	EstadoGerando    = "gerando"
	EstadoPronta     = "pronta"
	EstadoFalhou     = "falhou"
	EstadoDescartada = "descartada"
)

var (
	// ErrNaoEncontrada é a minuta, o contato, o modelo ou o documento que não existe no tenant: vira 404.
	ErrNaoEncontrada = errors.New("minutas: não encontrada")
	// ErrVersaoVelha é a versaoBase que não é a atual, ou a minuta fora de pronta: vira 409.
	ErrVersaoVelha = errors.New("minutas: versão base velha")
	// ErrEstado é a ação que o estado atual não permite: vira 409.
	ErrEstado = errors.New("minutas: estado não permite")
)

// Modulo é a porta pública da geração, edição e exportação de minutas.
type Modulo struct {
	pool     *pgxpool.Pool
	modelo   ia.Modelo
	arquivos *Arquivos
	fila     *river.Client[pgx.Tx]
	// lerArtigos lê o acervo de legislação do producao (LigarLegislacao).
	lerArtigos LeitorArtigos
	// buscas da pesquisa profunda (LigarPesquisaProfunda, spec 066-E).
	buscas BuscasPesquisa
	// pdfEmCurso guarda o tenant com conversão para PDF em andamento: uma por vez por escritório (decisão 023).
	pdfEmCurso sync.Map
	// teto é o gasto da IA do escritório (LigarTeto); vazio não barra nem soma.
	teto Teto
}

// New recebe o pool de fora porque o main é o dono do ciclo de vida dele; arquivos lê o timbrado do disco.
func New(pool *pgxpool.Pool, modelo ia.Modelo, arquivos *Arquivos) *Modulo {
	m := &Modulo{pool: pool, modelo: modelo, arquivos: arquivos}
	if arquivos != nil {
		arquivos.modulo = m
	}
	return m
}

// LigarFila entrega a fila depois de criada: o worker da geração nasce antes do cliente do River.
func (m *Modulo) LigarFila(fila *river.Client[pgx.Tx]) { m.fila = fila }

// Minuta é a minuta como sai na API.
type Minuta struct {
	ID                      string            `json:"id"`
	ContatoID               string            `json:"contatoId"`
	ContatoNome             string            `json:"contatoNome,omitempty"`
	ModeloID                string            `json:"modeloId,omitempty"`
	Titulo                  string            `json:"titulo"`
	Instrucao               string            `json:"instrucao"`
	DocumentoIDs            []string          `json:"documentoIds"`
	Estado                  string            `json:"estado"`
	MotivoFalha             string            `json:"motivoFalha,omitempty"`
	VersaoAtual             int32             `json:"versaoAtual"`
	Conteudo                json.RawMessage   `json:"conteudo,omitempty"`
	TokensEntrada           int32             `json:"tokensEntrada"`
	TokensSaida             int32             `json:"tokensSaida"`
	CustoCentavos           float64           `json:"custoCentavos"`
	CriadaPorAgente         bool              `json:"criadaPorAgente"`
	Etapa                   string            `json:"etapa,omitempty"`
	Estilo                  string            `json:"estilo,omitempty"`
	PerfilID                string            `json:"perfilId,omitempty"`
	PerfilNome              string            `json:"perfilNome,omitempty"`
	Habilidades             []HabilidadeUsada `json:"habilidades,omitempty"`
	LoteID                  string            `json:"loteId,omitempty"`
	Sigilosa                bool              `json:"sigilosa"`
	Esforco                 string            `json:"esforco,omitempty"`
	Tamanho                 string            `json:"tamanho,omitempty"`
	Planejamento            string            `json:"planejamento,omitempty"`
	Modo                    string            `json:"modo"`
	Aderencia               string            `json:"aderencia,omitempty"`
	AlteracoesMolde         []AlteracaoMolde  `json:"alteracoesMolde,omitempty"`
	OrigemID                string            `json:"origemId,omitempty"`
	RoteiroAprovado         *time.Time        `json:"roteiroAprovadoEm,omitempty"`
	Artigos                 []ArtigoEscolhido `json:"artigos,omitempty"`
	PesquisaWeb             bool              `json:"pesquisaWeb"`
	PesquisaWebIndisponivel bool              `json:"pesquisaWebIndisponivel"`
	Fontes                  []FonteWeb        `json:"fontes,omitempty"`
	Julgados                []Julgado         `json:"julgados,omitempty"`
	CriadaEm                time.Time         `json:"criadaEm"`
	AtualizadaEm            time.Time         `json:"atualizadaEm"`
}

// HabilidadeUsada é a orientação que entrou na geração: do escritório (com id) ou a do modelo.
type HabilidadeUsada struct {
	ID     string `json:"id,omitempty"`
	Nome   string `json:"nome"`
	Origem string `json:"origem"`
}

func deDB(r db.Minuta) Minuta {
	m := Minuta{
		ID: r.ID.String(), ContatoID: r.ContatoID.String(), Titulo: r.Titulo, Instrucao: r.Instrucao,
		DocumentoIDs: make([]string, 0, len(r.DocumentoIds)), Estado: r.Estado, MotivoFalha: r.MotivoFalha,
		VersaoAtual: r.VersaoAtual, TokensEntrada: r.TokensEntrada, TokensSaida: r.TokensSaida,
		CriadaPorAgente: !r.CriadaPor.Valid, Sigilosa: r.Sigilosa, CriadaEm: r.CriadaEm.Time, AtualizadaEm: r.AtualizadaEm.Time,
	}
	if r.ModeloID.Valid {
		m.ModeloID = r.ModeloID.String()
	}
	if r.LoteID.Valid {
		m.LoteID = r.LoteID.String()
	}
	m.Etapa, m.Estilo = r.Etapa.String, r.Estilo.String
	m.Esforco, m.Tamanho, m.Planejamento, m.Modo, m.Aderencia = r.Esforco, r.Tamanho, r.Planejamento, r.Modo, r.Aderencia
	if r.OrigemID.Valid {
		m.OrigemID = r.OrigemID.String()
	}
	if r.PerfilID.Valid {
		m.PerfilID = r.PerfilID.String()
	}
	if r.RoteiroAprovadoEm.Valid {
		m.RoteiroAprovado = &r.RoteiroAprovadoEm.Time
	}
	for _, id := range r.DocumentoIds {
		m.DocumentoIDs = append(m.DocumentoIDs, id.String())
	}
	if f, err := r.CustoCentavos.Float64Value(); err == nil && f.Valid {
		m.CustoCentavos = f.Float64
	}
	legislacaoDe(&m, r)
	return m
}

// numerico grava o custo em numeric(12,4).
func numerico(v float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.ScanScientific(strconv.FormatFloat(v, 'f', 4, 64)) // FormatFloat sempre produz um decimal válido
	return n
}
