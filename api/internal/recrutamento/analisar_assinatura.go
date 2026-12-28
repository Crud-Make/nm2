package recrutamento

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/recrutamento/internal/db"
)

// Situações da análise (spec 048, tabela assinaturas_candidato).
const (
	analisePronta       = "pronta"
	analiseNaoAnalisada = "nao_analisada"
	analiseFalhou       = "falhou"
)

const (
	prazoAnalise      = 60 * time.Second
	tentativasAnalise = 3
	obsFormato        = "A IA não lê este formato de foto; confira a assinatura a olho."
	obsTeto           = "O limite do mês da IA acabou; confira a assinatura a olho."
	obsFalha          = "A IA não conseguiu analisar a foto; confira a assinatura a olho."
)

var eventoAnalisada = eventos.Declarar("candidato.assinatura_analisada.v1")

// Teto é o gasto de IA do mês do escritório (spec 023), que mora no módulo agente.
type Teto struct {
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
}

// LigarIA entrega o provedor (decisão 010) e o teto (spec 023) à análise.
func (s *Servico) LigarIA(m ia.Modelo, t Teto) { s.modelo, s.teto = m, t }

// LigarFila entrega a fila depois de criada: o worker nasce antes do cliente do River.
func (s *Servico) LigarFila(f *river.Client[pgx.Tx]) { s.fila = f }

// AnalisarArgs é o job que lê a foto da assinatura (regra 4); a pessoa decide depois.
type AnalisarArgs struct {
	TenantID    string `json:"tenant_id"`
	CandidatoID string `json:"candidato_id"`
	MidiaID     string `json:"midia_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (AnalisarArgs) Kind() string { return "recrutamento.analisar_assinatura" }

// InsertOpts limita as tentativas: só o provedor fora do ar tenta de novo.
func (AnalisarArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: tentativasAnalise}
}

// Analisador é o worker do job recrutamento.analisar_assinatura.
type Analisador struct {
	river.WorkerDefaults[AnalisarArgs]
	s *Servico
}

// NovoAnalisador liga o worker ao serviço.
func NovoAnalisador(s *Servico) *Analisador { return &Analisador{s: s} }

// Work analisa; na última tentativa, o erro que sobrou vira falhou para a análise não ficar pendente.
func (w *Analisador) Work(ctx context.Context, job *river.Job[AnalisarArgs]) error {
	var tenant, candidato, midia pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || candidato.Scan(job.Args.CandidatoID) != nil || midia.Scan(job.Args.MidiaID) != nil {
		return river.JobCancel(errors.New("recrutamento.analisar_assinatura: ids inválidos"))
	}
	err := w.s.Analisar(ctx, tenant, candidato, midia)
	if err != nil && job.Attempt >= job.MaxAttempts {
		slog.WarnContext(ctx, "recrutamento: análise falhou", "tenant_id", tenant.String(), "erro", err)
		return w.s.gravarAnalise(ctx, tenant, candidato, midia, analiseFalhou, Analise{Observacoes: obsFalha})
	}
	return err
}

// Analisar lê a foto, confere formato e teto, chama a IA fora de transação e grava a sugestão.
func (s *Servico) Analisar(ctx context.Context, tenant, candidato, midia pgtype.UUID) error {
	a, err := s.q.AcharAssinatura(ctx, db.AcharAssinaturaParams{TenantID: tenant, CandidatoID: candidato})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && (a.MidiaID != midia || a.SituacaoAnalise != "pendente") {
		return nil // apagado, foto trocada ou já analisada: o job repetido não chama a IA de novo
	}
	if err != nil {
		return fmt.Errorf("achar assinatura: %w", err)
	}
	dados, mime, err := s.Foto(ctx, tenant, candidato)
	if err != nil {
		return err
	}
	if !ia.ImagemAceita(mime, len(dados)) {
		return s.gravarAnalise(ctx, tenant, candidato, midia, analiseNaoAnalisada, Analise{Observacoes: obsFormato})
	}
	if s.teto.Estourado(ctx, tenant) {
		return s.gravarAnalise(ctx, tenant, candidato, midia, analiseNaoAnalisada, Analise{Observacoes: obsTeto})
	}
	ctxIA, cancelar := context.WithTimeout(ctx, prazoAnalise)
	defer cancelar()
	r, err := s.modelo.Conversar(ctxIA, pedidoAnalise(mime, dados))
	s.teto.Somar(ctx, tenant, r.Uso.CustoCentavos)
	if errors.Is(err, ia.ErrIndisponivel) || errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("analisar assinatura: %w", err) // o River tenta de novo
	}
	an, ok := lerAnalise(r.Texto)
	if err != nil || !ok {
		slog.WarnContext(ctx, "recrutamento: análise recusada", "tenant_id", tenant.String(), "erro", err, "formato_ok", ok)
		return s.gravarAnalise(ctx, tenant, candidato, midia, analiseFalhou, Analise{Observacoes: obsFalha})
	}
	return s.gravarAnalise(ctx, tenant, candidato, midia, analisePronta, an)
}

// gravarAnalise só grava se a mesma foto ainda está pendente; repetir o job não muda nada.
func (s *Servico) gravarAnalise(ctx context.Context, tenant, candidato, midia pgtype.UUID, situacao string, an Analise) error {
	bruto, err := json.Marshal(an)
	if err != nil {
		return fmt.Errorf("codificar análise: %w", err)
	}
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravarFalha)
	defer cancelar()
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		_, err := s.q.WithTx(tx).GravarAnalise(ctx, db.GravarAnaliseParams{
			Analise: bruto, Situacao: situacao, TenantID: tenant, CandidatoID: candidato, MidiaID: midia,
		})
		if err != nil {
			return err
		}
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{
			Nome: eventoAnalisada, Chave: midia.String(),
			Dados: eventos.Dados{"candidatoId": candidato.String()},
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("gravar análise: %w", err)
	}
	return nil
}

const instrucaoAnalise = `Você analisa a foto de um candidato com o nome escrito à mão e a assinatura.
Responda só com um objeto JSON, sem texto fora dele, com os campos:
nome_legivel (boolean), nome_extraido (string), assinatura_presente (boolean), assinatura_autentica (boolean,
parece feita à mão e não impressa ou desenhada por computador), qualidade_imagem ("boa", "regular" ou "ruim"),
confianca (inteiro de 0 a 100), observacoes (string curta em português).
Você só sugere: quem aceita ou recusa a assinatura é uma pessoa.`

func pedidoAnalise(mime string, dados []byte) ia.Pedido {
	return ia.Pedido{Modelo: ia.ModeloRapido, Estavel: instrucaoAnalise, MaxTokens: 512, Mensagens: []ia.Mensagem{{
		Papel: ia.PapelUsuario, Texto: "Analise esta foto.", Imagens: []ia.Imagem{{Tipo: mime, Dados: dados}},
	}}}
}

// lerAnalise aceita o JSON da regra 4, mesmo cercado por crases; confiança fora de 0–100 é formato ruim.
func lerAnalise(texto string) (Analise, bool) {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return Analise{}, false
	}
	var r struct {
		NomeLegivel         *bool  `json:"nome_legivel"`
		NomeExtraido        string `json:"nome_extraido"`
		AssinaturaPresente  *bool  `json:"assinatura_presente"`
		AssinaturaAutentica *bool  `json:"assinatura_autentica"`
		QualidadeImagem     string `json:"qualidade_imagem"`
		Confianca           *int   `json:"confianca"`
		Observacoes         string `json:"observacoes"`
	}
	if json.Unmarshal([]byte(texto[ini:fim+1]), &r) != nil || r.Confianca == nil || *r.Confianca < 0 || *r.Confianca > 100 {
		return Analise{}, false
	}
	return Analise{
		NomeLegivel: r.NomeLegivel, NomeExtraido: r.NomeExtraido, AssinaturaPresente: r.AssinaturaPresente,
		AssinaturaAutentica: r.AssinaturaAutentica, QualidadeImagem: r.QualidadeImagem, Confianca: r.Confianca,
		Observacoes: r.Observacoes,
	}, true
}
