package tarefa

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// PastaDoCliente é a porta da spec 100 para a pasta do cliente: quem decide o cliente e grava na pasta é a
// controladoria, ligada em cmd/nm. O tarefa só lê as próprias tabelas e grava tarefas.cliente_id.
type PastaDoCliente interface {
	// Identificar procura o cliente pelo documento, pelo nome da tarefa e pelo nome da lista; dúvida volta sem cliente,
	// com o motivo e o número de candidatos (nunca o nome deles).
	Identificar(ctx context.Context, tenant pgtype.UUID, c CandidatoPasta) (IdentificacaoPasta, error)
	// CriarPastaImportada cria (ou devolve a única já existente) a pasta com o nome original; motivo não vazio diz por
	// que não criou (homônimo, nome curto, sem autorização).
	CriarPastaImportada(ctx context.Context, tenant pgtype.UUID, a AutorPasta, nome string) (cliente pgtype.UUID, motivo string, err error)
	// AnexarNaPasta liga as mídias à pasta sem copiar bytes; o mesmo hash não duplica. Devolve só as novas.
	AnexarNaPasta(ctx context.Context, tenant, cliente pgtype.UUID, a AutorPasta, anexos []AnexoDaPasta) (novos int, err error)
	// TrocarNaPasta põe, na transação de quem chama, a mídia nova no lugar da velha (velha → nova) no arquivo que a
	// importação já pôs na pasta do cliente. Sem cliente, não troca nada.
	TrocarNaPasta(ctx context.Context, tx pgx.Tx, tenant, cliente pgtype.UUID, a AutorPasta, novas map[pgtype.UUID]pgtype.UUID) error
	// Autorizado diz se o cliente está ativo e com processamento_autorizado.
	Autorizado(ctx context.Context, tenant, cliente pgtype.UUID) (bool, error)
	// Memorizar manda à memória do Caco: com ClienteID, na memória do cliente; sem, como material interno. Dados nil
	// com MidiaID lê a mídia guardada. Só é chamada com importacoes.indexar_no_caco.
	Memorizar(ctx context.Context, tenant pgtype.UUID, a AutorPasta, m MemoriaDaPasta) error
}

// CandidatoPasta é o que a tarefa importada diz de si: nome, lista e os textos onde pode haver CPF ou CNPJ.
type CandidatoPasta struct {
	NomeTarefa string
	NomeLista  string
	Textos     []string
}

// IdentificacaoPasta é a resposta da porta; Regra é documento, nomeTarefa ou nomeLista, vazia sem cliente. Travado diz que um
// dos candidatos está com o processamento travado: a tarefa fica sem cliente e o Doc ao lado dela, fora da memória.
type IdentificacaoPasta struct {
	ClienteID  pgtype.UUID
	Regra      string
	Motivo     string
	Candidatos int
	Travado    bool
}

// AutorPasta é quem liga: o usuário que disparou a importação, a pessoa da rota ou o Caco.
type AutorPasta struct {
	UsuarioID pgtype.UUID
	Caco      bool
}

// AnexoDaPasta é a mídia de um anexo da tarefa, com o nome original.
type AnexoDaPasta struct {
	MidiaID pgtype.UUID
	Nome    string
}

// MemoriaDaPasta é um documento para a memória do Caco.
type MemoriaDaPasta struct {
	ClienteID pgtype.UUID
	Nome      string
	Dados     []byte
	MidiaID   pgtype.UUID
}
