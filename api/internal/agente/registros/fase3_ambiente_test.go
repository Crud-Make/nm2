package registros

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// f3Ambiente é o escritório próprio da validação: tenant novo, mapa da importação vazio (nenhuma permissão
// validada), chave HMAC e cifra aleatórias geradas na hora e nunca escritas, original num diretório temporário.
type f3Ambiente struct {
	pool             *pgxpool.Pool
	m                *historico.Modulo
	ag               *Agente
	admin, atendente sessao.Identidade
	outro            sessao.Identidade // admin de um segundo tenant vazio
	foto             pgtype.UUID
}

func f3NovoAmbiente(t *testing.T) *f3Ambiente {
	t.Helper()
	a := &f3Ambiente{pool: testebanco.Pool(t)}
	var visivel pgtype.UUID
	a.admin, visivel = f3Tenant(t, a.pool)
	a.atendente = sessao.Identidade{TenantID: a.admin.TenantID, Papel: sessao.Atendente}
	a.outro, _ = f3Tenant(t, a.pool)
	a.m = historico.New(a.pool, cifraDeTeste(t), t.TempDir(), f3Fontes(visivel),
		func(context.Context, pgtype.UUID) (bool, error) { return true, nil },
		func(context.Context, sessao.Identidade, historico.Auditoria) {})
	chave := make([]byte, historico.MinChaveHMAC)
	if _, err := rand.Read(chave); err != nil {
		t.Fatal(err)
	}
	if err := a.m.UsarChaveHMAC(chave); err != nil {
		t.Fatal(err)
	}
	a.ag = New(a.m, nil) // sem modelo: as ferramentas rodam direto pelo Chamar
	return a
}

// f3Tenant cria um escritório com um admin e um espaço; o nome leva um sufixo aleatório.
func f3Tenant(t *testing.T, pool *pgxpool.Pool) (sessao.Identidade, pgtype.UUID) {
	t.Helper()
	suf := make([]byte, 4)
	_, _ = rand.Read(suf)
	id := sessao.Identidade{Papel: sessao.Admin}
	var esp pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ($1) RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@fase3.local', 'Admin', 'admin', 'h' FROM tn RETURNING tenant_id, id),
		e AS (INSERT INTO espacos (tenant_id, nome, ordem) SELECT tenant_id, 'Espaço', 'a' FROM u RETURNING id)
		SELECT u.tenant_id, u.id, e.id FROM u, e`, "fase3-"+hex.EncodeToString(suf)).Scan(&id.TenantID, &id.UsuarioID, &esp)
	if err != nil {
		t.Fatal(err)
	}
	return id, esp
}

// f3Fontes: nenhum ID tem par no mapa da importação, nada no acervo, nenhuma tarefa atual; o atendente vê um
// espaço que não tem registro nenhum.
func f3Fontes(visivel pgtype.UUID) historico.Fontes {
	return historico.Fontes{
		TarefasDoMapa: func(context.Context, pgtype.UUID, []string) (map[string]historico.TarefaDoMapa, error) {
			return map[string]historico.TarefaDoMapa{}, nil
		},
		TarefasAtuais:    func(context.Context, sessao.Identidade) ([]historico.RegistroAtual, error) { return nil, nil },
		EspacosVisiveis:  func(context.Context, sessao.Identidade) ([]pgtype.UUID, error) { return []pgtype.UUID{visivel}, nil },
		ClientesTravados: func(context.Context, pgtype.UUID) ([]pgtype.UUID, error) { return nil, nil },
		ClientesValidos:  func(context.Context, pgtype.UUID) ([]pgtype.UUID, error) { return []pgtype.UUID{}, nil },
		FontesDasTarefas: func(context.Context, sessao.Identidade, []string) (map[string][]historico.FonteAcervo, error) {
			return nil, nil
		},
		TarefasNoAcervo: func(context.Context, pgtype.UUID) (map[string]historico.SituacaoAcervo, error) {
			return map[string]historico.SituacaoAcervo{}, nil
		},
		SituacaoNaImportacao: func(context.Context, pgtype.UUID, []string) (map[string]historico.SituacaoImportacao, error) {
			return map[string]historico.SituacaoImportacao{}, nil
		},
	}
}

// f3Esperado são as referências (variáveis NM_FASE3_* ou os valores do Thiago).
type f3Esperado struct {
	sha256, md5      string
	bytes, registros int
}

// f3Carregar é o bloco 2: a carga da produção, como admin, com a conferência das referências; depois validar e
// tornar referência, como na tela.
func (a *f3Ambiente) f3Carregar(t *testing.T, dados []byte, esp f3Esperado, br f3Bruto) *f3Bloco {
	b := &f3Bloco{n: 2, nome: "Carga pelo caminho da produção"}
	ctx := t.Context()
	r, _, err := a.m.Carregar(ctx, a.admin, historico.Envio{Arquivo: dados, NomeArquivo: "fase3.jsonl",
		Esperado: historico.Esperado{Tamanho: int64(esp.bytes), MD5: esp.md5, SHA256: esp.sha256}})
	var rej *historico.ErrCargaRejeitada
	if errors.As(err, &rej) {
		b.conta("problemas", len(rej.Relatorio.Problemas))
		b.falha("a carga recusou o arquivo com %d problemas (nada gravado)", len(rej.Relatorio.Problemas))
		return b
	}
	if err != nil {
		b.falha("a carga falhou: %s", f3Erro(err))
		return b
	}
	f := r.Fotografia
	b.conta("linhas", f.Linhas)
	b.conta("ids", f.IDsDistintos)
	b.conta("bytes", int(f.TamanhoBytes))
	b.conta("campos", len(r.Chaves))
	b.conta("sanitizados", len(r.Sanitizados))
	b.conta("repetidos_identicos", r.RepetidosIdenticos)
	b.igual("linhas da carga x arquivo", f.Linhas, br.linhas)
	b.igual("IDs da carga x arquivo", f.IDsDistintos, len(br.ids))
	b.igual("bytes da carga x arquivo", int(f.TamanhoBytes), br.bytes)
	b.igual("campos do inventário", len(r.Chaves), f3Campos)
	for _, c := range r.Chaves {
		if c.Presentes != len(br.ids) { // o inventário conta por registro distinto (repetido idêntico conta uma vez)
			b.falha("campo %q presente em %d de %d registros", c.Nome, c.Presentes, len(br.ids))
		}
	}
	if f.SHA256 != br.sha256 {
		b.falha("sha256 da carga diferente do arquivo")
	}
	if err := a.foto.Scan(f.ID); err != nil {
		b.falha("id da fotografia ilegível")
		return b
	}
	for _, d := range []string{"validar", "tornar_referencia"} {
		if _, err := a.m.DecidirFotografia(ctx, a.admin, a.foto, d, ""); err != nil {
			b.falha("%s: %s", d, f3Erro(err))
		}
	}
	return b
}

// f3Saida lê o JSON que a ferramenta devolve ao modelo, pelas chaves do contrato.
type f3Saida struct {
	Total  *int `json:"total"`
	Grupos []struct {
		Chave  *string `json:"chave"`
		Rotulo string  `json:"rotulo"`
		Total  int     `json:"total"`
	} `json:"grupos"`
	Assinatura string `json:"assinatura"`
	Fotografia *struct {
		ID     string `json:"id"`
		Sha256 string `json:"sha256"`
	} `json:"fotografia"`
	Itens []struct {
		IDExterno string `json:"idExterno"`
	} `json:"itens"`
	ProximoCursor string                       `json:"proximoCursor"`
	Dimensoes     map[string][]json.RawMessage `json:"dimensoes"`
	FotografiaID  string                       `json:"fotografiaId"`
	Sha256        string                       `json:"sha256"`
	erro          bool
	conteudo      string
}

// chamar roda a ferramenta do CACO pelo Agente.Chamar, sem modelo, e lê o resultado.
func (a *f3Ambiente) chamar(ctx context.Context, quem sessao.Identidade, nome string, entrada any) f3Saida {
	e, err := json.Marshal(entrada)
	if err != nil {
		return f3Saida{erro: true, conteudo: fmt.Sprint(err)}
	}
	r, _ := a.ag.Chamar(ctx, quem, ia.Chamada{ID: nome, Nome: nome, Entrada: e})
	s := f3Saida{erro: r.Erro, conteudo: r.Conteudo}
	if !r.Erro && json.Unmarshal([]byte(r.Conteudo), &s) != nil {
		s.erro = true
	}
	return s
}
