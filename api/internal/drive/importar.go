package drive

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/drive/internal/db"
	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	porRodada      = 200 // arquivos por escritório a cada 5 min; o cursor segue na próxima rodada
	nomeMaximo     = 120
	erroReconectar = "reconectar"
	fundoDaPasta   = 8 // pastas acima disso não entram no caminho
)

// rodando é do pacote porque as rotas e o job montam módulos separados.
var rodando sync.Mutex

// Importar roda cada Drive conectado; a falha de um não para os outros.
func (m *Modulo) Importar(ctx context.Context) error {
	if m.google == nil {
		return nil
	}
	// A rodada do conectar e a periódica não correm juntas: as duas enviariam o mesmo arquivo para a base.
	if !rodando.TryLock() {
		return nil
	}
	defer rodando.Unlock()
	tenants, err := db.New(m.pool).ListarContas(ctx)
	if err != nil {
		return fmt.Errorf("listar contas do drive: %w", err)
	}
	for _, t := range tenants {
		err := m.importar(ctx, t)
		if errors.Is(err, gdrive.ErrRevogado) {
			err = db.New(m.pool).MarcarErro(ctx, db.MarcarErroParams{TenantID: t, Erro: pgtype.Text{String: erroReconectar, Valid: true}})
			slog.WarnContext(ctx, "drive revogado; a importação para até reconectar", "tenant_id", t.String())
		}
		if err != nil {
			slog.ErrorContext(ctx, "importação do drive falhou; tenta de novo na próxima rodada", "tenant_id", t.String(), "erro", err)
		}
	}
	return nil
}

// importar trata os arquivos em ordem de modificação e avança o cursor a cada um; erro de rede para a rodada no
// arquivo que falhou, para a próxima recomeçar dele.
func (m *Modulo) importar(ctx context.Context, tenantID pgtype.UUID) error {
	q := db.New(m.pool)
	conta, err := q.LerConta(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("ler conta do drive: %w", err)
	}
	admin, err := q.AdminMaisAntigo(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("drive: sem admin para assinar a fonte: %w", err)
	}
	token, err := m.cifra.Decifrar(conta.TokenCifrado, tenantID.Bytes[:])
	if err != nil {
		return fmt.Errorf("decifrar token do drive: %w", err)
	}
	p, err := m.google.Pasta(ctx, token)
	if err != nil {
		return err
	}
	quem := sessao.Identidade{TenantID: tenantID, UsuarioID: admin}
	permitidas, err := m.VerPastas(ctx, tenantID)
	if err != nil {
		return err
	}
	if len(permitidas.Pastas) > 0 {
		return m.importarPermitidas(ctx, quem, p, permitidas.Pastas)
	}
	arquivos, err := p.Alterados(ctx, conta.Cursor.Time, porRodada)
	if err != nil {
		return err
	}
	caminhos := caminhos{pasta: p, nomes: map[string]pasta{}}
	for _, a := range arquivos {
		if err := m.tratar(ctx, quem, a, &caminhos); err != nil {
			return err
		}
		if err := q.AvancarCursor(ctx, db.AvancarCursorParams{TenantID: tenantID, Cursor: pgtype.Timestamptz{Time: a.ModificadoEm, Valid: true}}); err != nil {
			return fmt.Errorf("avançar cursor do drive: %w", err)
		}
	}
	return nil
}

// tratar importa um arquivo: a mesma versão já tratada é pulada; a nova arquiva a fonte anterior e envia de novo.
// motivo vazio = importado; preenchido = pulado, e o slog diz por quê (sem o nome, que pode ser dado pessoal).
func (m *Modulo) gravar(ctx context.Context, tenant pgtype.UUID, a gdrive.Arquivo, fonte pgtype.UUID, motivo, caminho string) error {
	if motivo != "" {
		slog.InfoContext(ctx, "drive: arquivo pulado", "tenant_id", tenant.String(), "mime", a.Mime, "motivo", motivo)
	}
	err := db.New(m.pool).GravarArquivo(ctx, db.GravarArquivoParams{TenantID: tenant, ArquivoID: a.ID,
		ModificadoEm: pgtype.Timestamptz{Time: a.ModificadoEm, Valid: true}, FonteID: fonte, Nome: pgtype.Text{String: a.Nome, Valid: true},
		Motivo: pgtype.Text{String: motivo, Valid: motivo != ""}, Mime: pgtype.Text{String: a.Mime, Valid: true},
		Caminho: pgtype.Text{String: caminho, Valid: caminho != ""}})
	if err != nil {
		return fmt.Errorf("gravar arquivo do drive: %w", err)
	}
	return nil
}

func (m *Modulo) tratar(ctx context.Context, quem sessao.Identidade, a gdrive.Arquivo, c *caminhos) error {
	q := db.New(m.pool)
	reg, err := q.LerArquivo(ctx, db.LerArquivoParams{TenantID: quem.TenantID, ArquivoID: a.ID})
	achou := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("ler arquivo do drive: %w", err)
	}
	if !precisa(achou, reg.ModificadoEm.Time, a) {
		return nil
	}
	return m.importarUm(ctx, quem, a, reg.FonteID, c)
}

// importarUm baixa e envia o arquivo sem olhar a versão já tratada; anterior é a fonte a arquivar (pode ser nula).
func (m *Modulo) importarUm(ctx context.Context, quem sessao.Identidade, a gdrive.Arquivo, anterior pgtype.UUID, c *caminhos) error {
	pular := func(motivo string) error { return m.gravar(ctx, quem.TenantID, a, pgtype.UUID{}, motivo, "") }
	if !a.Importavel() {
		return pular(a.MotivoDoPulo())
	}
	dados, err := c.pasta.Baixar(ctx, a)
	switch {
	case errors.Is(err, gdrive.ErrNaoEncontrado):
		return nil // apagado depois da listagem
	case errors.Is(err, gdrive.ErrGrande):
		return pular("acima de 25 MB")
	case err != nil:
		return err
	}
	if anterior.Valid {
		if err := m.base.Arquivar(ctx, quem.TenantID, anterior); err != nil {
			slog.WarnContext(ctx, "drive: versão anterior não arquivada", "tenant_id", quem.TenantID.String(), "erro", err)
		}
	}
	pastas := c.de(ctx, a)
	f, err := m.base.Enviar(ctx, quem, nomeDaFonte(pastas, a.Nome), a.Nome, dados)
	if motivo, recusado := conhecimento.MotivoDaRecusa(err); recusado {
		return pular("recusado pela base: " + motivo)
	}
	if err != nil {
		return fmt.Errorf("enviar arquivo do drive para a base: %w", err)
	}
	var fonte pgtype.UUID
	if err := fonte.Scan(f.ID); err != nil {
		return fmt.Errorf("id da fonte: %w", err)
	}
	return m.gravar(ctx, quem.TenantID, a, fonte, "", strings.Join(append(pastas, a.Nome), "/"))
}

// precisa diz se o arquivo vai ser tratado: nunca visto ou com modifiedTime diferente do já tratado.
func precisa(achou bool, tratadoEm time.Time, a gdrive.Arquivo) bool {
	return !achou || !tratadoEm.Equal(a.ModificadoEm)
}

// nomeDaFonte monta "Drive · pasta/sub/arquivo" com até 120 caracteres; corta do começo do caminho, que o nome do
// arquivo é o que a pessoa reconhece.
func nomeDaFonte(pastas []string, arquivo string) string {
	const prefixo = "Drive · "
	caminho := []rune(strings.Join(append(pastas, arquivo), "/"))
	if cabe := nomeMaximo - len([]rune(prefixo)); len(caminho) > cabe {
		caminho = append([]rune("…"), caminho[len(caminho)-cabe+1:]...)
	}
	return prefixo + string(caminho)
}

type pasta struct {
	nome string
	pai  string // vazio: raiz ("Meu Drive"), que não entra no caminho
}

// caminhos guarda o nome das pastas já lidas na rodada.
type caminhos struct {
	pasta *gdrive.Pasta
	nomes map[string]pasta
}

// de devolve as pastas do arquivo, da mais alta à mais baixa; falha ao ler uma pasta só encurta o caminho.
func (c *caminhos) de(ctx context.Context, a gdrive.Arquivo) []string {
	var out []string
	if len(a.Pais) == 0 {
		return out
	}
	id := a.Pais[0]
	for range fundoDaPasta {
		pt, ok := c.nomes[id]
		if !ok {
			nome, pais, err := c.pasta.Pai(ctx, id)
			if err != nil {
				break
			}
			pt = pasta{nome: nome}
			if len(pais) > 0 {
				pt.pai = pais[0]
			}
			c.nomes[id] = pt
		}
		if pt.pai == "" {
			break
		}
		out = append([]string{pt.nome}, out...)
		id = pt.pai
	}
	return out
}
