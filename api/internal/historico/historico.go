// Package historico guarda as fotografias históricas e responde a consulta estruturada (spec 094).
package historico

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Modulo é o dono das tabelas fotografias_historicas, registros_historicos_clickup e permissoes_registros_historicos.
type Modulo struct {
	pool     *pgxpool.Pool
	cifra    *cifra.Cifra // original cifrado e cursor (AEAD), dado associado com finalidade
	midiaDir string       // <MIDIA_DIR>/<tenant>/historico-original/<fotografia_id>
	fontes   Fontes
	ligada   func(ctx context.Context, tenant pgtype.UUID) (bool, error) // caco_config.consulta_estruturada
	auditar  Auditor
	hmac     []byte // HISTORICO_HMAC_CHAVE (UsarChaveHMAC); vazia, a carga falha fechado
}

// New monta o módulo; f traz os dados de outros módulos e ligada lê a chave do Caco.
func New(pool *pgxpool.Pool, c *cifra.Cifra, midiaDir string, f Fontes,
	ligada func(context.Context, pgtype.UUID) (bool, error), auditar Auditor) *Modulo {
	return &Modulo{pool: pool, cifra: c, midiaDir: midiaDir, fontes: f, ligada: ligada, auditar: auditar}
}

// Ligada diz se a consulta estruturada está ligada para o escritório.
func (m *Modulo) Ligada(ctx context.Context, tenant pgtype.UUID) (bool, error) {
	return m.ligada(ctx, tenant)
}

// Auditor grava em consultas_agente_interno (implementado no orquestrador, ligado no cmd/nm). Falhar só loga.
type Auditor func(ctx context.Context, quem sessao.Identidade, a Auditoria)

// Auditoria é uma linha de consultas_agente_interno.
type Auditoria struct {
	Ferramenta, Resultado, Motivo string // resultado: ok, erro, recusada, negada
	Itens                         int
	Fontes                        []string // IDs do ClickUp devolvidos
	Origem                        string   // "http" nas rotas; o Caco grava "caco" pelo equipe.Registro
	FotografiaID                  pgtype.UUID
	Parametros                    json.RawMessage // filtros normalizados, só ids e valores do arquivo, nunca nome de cliente
	Base                          string
	Total                         *int
	Assinatura                    string
}

// Fontes são os dados de outros módulos (decisão 003:19: o historico não faz SELECT em tabela alheia).
type Fontes struct {
	// TarefasDoMapa: pelo importacoes_mapa (tipo "tarefa"), cada ID do ClickUp achado -> a tarefa interna, o espaço
	// onde ela está hoje e o cliente_id dela. ID sem par no mapa ou tarefa apagada não volta.
	TarefasDoMapa func(ctx context.Context, tenant pgtype.UUID, ids []string) (map[string]TarefaDoMapa, error)
	// EspacosVisiveis: espaços que a pessoa vê agora, lidos do banco a cada chamada.
	EspacosVisiveis func(ctx context.Context, quem sessao.Identidade) ([]pgtype.UUID, error)
	// ClientesTravados: clientes com processamento_autorizado = false.
	ClientesTravados func(ctx context.Context, tenant pgtype.UUID) ([]pgtype.UUID, error)
	// ClientesValidos: clientes que existem no escritório e não foram excluídos (spec 094, Fase 2, item 1). Registro
	// com cliente fora desta lista fica só para o admin; fonte nil ou com erro fecha a consulta de quem não é admin.
	ClientesValidos func(ctx context.Context, tenant pgtype.UUID) ([]pgtype.UUID, error)
	// FontesDasTarefas: fontes ativas com trecho daquele tarefa_id que a pessoa pode ver (interno, área, direção).
	FontesDasTarefas func(ctx context.Context, quem sessao.Identidade, ids []string) (map[string][]FonteAcervo, error)
	// TarefasNoAcervo: tarefa_id -> situação no acervo, para a reconciliação.
	TarefasNoAcervo func(ctx context.Context, tenant pgtype.UUID) (map[string]SituacaoAcervo, error)
	// TarefasAtuais: as tarefas de hoje vindas do ClickUp que a pessoa vê (base atual) — uma leitura só.
	TarefasAtuais func(ctx context.Context, quem sessao.Identidade) ([]RegistroAtual, error)
	// SituacaoNaImportacao: para a reconciliação (admin): situação de cada ID na importação.
	SituacaoNaImportacao func(ctx context.Context, tenant pgtype.UUID, ids []string) (map[string]SituacaoImportacao, error)
	// NomesDeUsuarios, NomesDeEspacos e NomesDeClientes: id -> nome, só do tenant; o que não existe mais não volta.
	// Nome é só exibição: fonte nil ou com erro deixa o nome nulo e nunca muda permissão (nomes.go).
	NomesDeUsuarios func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)
	NomesDeEspacos  func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)
	NomesDeClientes func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)
}

// TarefaDoMapa é a tarefa do NM ligada a um ID do ClickUp; ClienteID inválido = sem cliente.
type TarefaDoMapa struct{ TarefaID, EspacoID, ClienteID pgtype.UUID }

// FonteAcervo é uma fonte do acervo citada por um registro.
type FonteAcervo struct{ Nome, Caminho string }

// SituacaoAcervo diz se a tarefa tem trecho ativo ou só em fonte arquivada.
type SituacaoAcervo struct {
	Ativo, SoArquivada bool
	Fontes             []string
}

// RegistroAtual é uma tarefa de hoje vinda do ClickUp (base atual).
type RegistroAtual struct {
	IDExterno, Titulo, Espaco, Pasta, Lista, Status, Prioridade string
	Responsaveis                                                []string
	Prazo                                                       *time.Time
	TarefaID                                                    pgtype.UUID
	AtualizadaEm                                                time.Time
	ClienteID                                                   pgtype.UUID // nulo: tarefa sem cliente
}

// SituacaoImportacao é a situação de um ID do ClickUp na importação, para a reconciliação.
type SituacaoImportacao struct {
	NoMapa, TarefaExiste, Arquivada bool
	FalhaRegistrada                 string // motivo do importacoes.relatorio para esse ID, vazio se não houver
	Titulo, Status, Lista           string // atuais no NM, para metadado_divergente
}

// Erros (as rotas traduzem: NaoEncontrado 404, FiltroAmbiguo 422, PermissoesMudaram 409, CursorInvalido 400,
// Desligada 404).
var (
	ErrNaoEncontrado     = errors.New("historico: não encontrado")
	ErrPermissoesMudaram = errors.New("historico: as permissões mudaram; refaça a consulta")
	ErrCursorInvalido    = errors.New("historico: cursor inválido")
	ErrDesligada         = errors.New("historico: consulta estruturada desligada")
)

// ErrFiltroAmbiguo é o nome de filtro que bate com mais de um valor; a pessoa escolhe entre os candidatos.
type ErrFiltroAmbiguo struct {
	Campo      string
	Candidatos []string
}

func (e ErrFiltroAmbiguo) Error() string {
	return "historico: filtro " + e.Campo + " ambíguo entre " + strings.Join(e.Candidatos, ", ")
}
