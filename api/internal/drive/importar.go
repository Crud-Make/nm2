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
	nomeMaximo     = 120
	erroReconectar = "reconectar"
	fundoDaPasta   = 8  // pastas acima disso não entram no caminho
	homonimos      = 50 // arquivos com o mesmo nome na mesma pasta que cabem na base
	// falhasSeguidas arquivos em sequência que o Google não entregou param a rodada: com menos, o problema é do arquivo e
	// os próximos seguem; em sequência é o Google fora do ar, e insistir só gasta a rodada (cada tentativa vai até 60 s).
	falhasSeguidas = 5
)

var (
	// errNaoVeio avisa que o Google não entregou o arquivo agora (5xx, rede): nada foi gravado e a rodada pode seguir.
	errNaoVeio   = errors.New("drive: o google não entregou o arquivo")
	errHomonimos = fmt.Errorf("mais de %d arquivos com este mesmo nome", homonimos)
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

// importar percorre as pastas permitidas; sem nenhuma, não importa nada: o Drive inteiro traria material restrito.
func (m *Modulo) importar(ctx context.Context, tenantID pgtype.UUID) error {
	permitidas, err := m.VerPastas(ctx, tenantID)
	if err != nil {
		return err
	}
	if len(permitidas.Pastas) == 0 {
		return nil
	}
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
	return m.importarPermitidas(ctx, quem, p, permitidas.Pastas)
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
// errNaoVeio não impede de seguir para o próximo arquivo; qualquer outro erro para a rodada.
func (m *Modulo) importarUm(ctx context.Context, quem sessao.Identidade, a gdrive.Arquivo, anterior pgtype.UUID, c *caminhos) error {
	pular := func(motivo string) error { return m.gravar(ctx, quem.TenantID, a, pgtype.UUID{}, motivo, "") }
	dados, motivo, err := c.baixar(ctx, a)
	switch {
	case errors.Is(err, gdrive.ErrNaoEncontrado):
		return nil // apagado depois da listagem
	case errors.Is(err, errNaoVeio):
		slog.WarnContext(ctx, "drive: arquivo não veio; tenta de novo na próxima rodada", "tenant_id", quem.TenantID.String(), "erro", err)
		return err
	case err != nil:
		return err
	case motivo != "":
		return pular(motivo)
	}
	pastas := c.de(ctx, a)
	f, err := m.enviar(ctx, quem, a, anterior, nomeDaFonte(pastas, a.Nome), dados)
	if errors.Is(err, errHomonimos) {
		return pular(errHomonimos.Error())
	}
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

// enviar arquiva a versão anterior e manda a nova. O nome que já é da fonte de outro arquivo do Drive não é usado (viraria
// versão dela): este entra com " (2)", " (3)"...
func (m *Modulo) enviar(ctx context.Context, quem sessao.Identidade, a gdrive.Arquivo, anterior pgtype.UUID, nome string, dados []byte) (conhecimento.Fonte, error) {
	nomes := []string{nome}
	for n := 2; n <= homonimos; n++ {
		nomes = append(nomes, conhecimento.ComSufixo(nome, n))
	}
	n, err := db.New(m.pool).NomeDaFonte(ctx, db.NomeDaFonteParams{TenantID: quem.TenantID, Nomes: nomes, Anterior: anterior, ArquivoID: a.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return conhecimento.Fonte{}, errHomonimos
	}
	if err != nil {
		return conhecimento.Fonte{}, fmt.Errorf("escolher o nome da fonte: %w", err)
	}
	if anterior.Valid && !n.Dividida {
		if err := m.base.Arquivar(ctx, quem.TenantID, anterior); err != nil {
			slog.WarnContext(ctx, "drive: versão anterior não arquivada", "tenant_id", quem.TenantID.String(), "erro", err)
		}
	}
	if !anterior.Valid {
		anterior = n.Homonima
	}
	return m.base.EnviarVersao(ctx, quem, anterior, n.Nome, a.Nome, dados)
}

// baixar traz o conteúdo; motivo preenchido = o arquivo não vem nunca (até mudar) e é pulado.
func (c *caminhos) baixar(ctx context.Context, a gdrive.Arquivo) (dados []byte, motivo string, err error) {
	if !a.Importavel() {
		return nil, a.MotivoDoPulo(), nil
	}
	dados, err = c.pasta.Baixar(ctx, a)
	recusa, recusado := errors.AsType[gdrive.Recusa](err)
	switch {
	case err == nil, errors.Is(err, gdrive.ErrNaoEncontrado):
	case recusado:
		motivo, err = string(recusa), nil
	case errors.Is(err, gdrive.ErrGrande):
		motivo, err = "acima de 25 MB", nil
	case ctx.Err() != nil, errors.Is(err, gdrive.ErrRevogado), errors.Is(err, gdrive.ErrLimite):
		return nil, "", err
	default:
		if c.falhas++; c.falhas < falhasSeguidas {
			err = fmt.Errorf("%w: %w", errNaoVeio, err)
		}
		return nil, "", err
	}
	c.falhas = 0
	return dados, motivo, err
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
	pais []string // vazio: raiz ("Meu Drive"), que não entra no caminho
}

// caminhos guarda o nome das pastas já lidas na rodada e quantos arquivos seguidos o Google não entregou.
type caminhos struct {
	pasta  *gdrive.Pasta
	nomes  map[string]pasta
	falhas int
}

// pai lê nome e pastas-mãe de uma pasta, uma vez só por rodada.
func (c *caminhos) pai(ctx context.Context, id string) (string, []string, error) {
	if pt, ok := c.nomes[id]; ok {
		return pt.nome, pt.pais, nil
	}
	nome, pais, err := c.pasta.Pai(ctx, id)
	if err != nil {
		return "", nil, fmt.Errorf("ler pasta-mãe do drive: %w", err)
	}
	c.nomes[id] = pasta{nome: nome, pais: pais}
	return nome, pais, nil
}

// de devolve as pastas do arquivo, da mais alta à mais baixa; falha ao ler uma pasta só encurta o caminho.
func (c *caminhos) de(ctx context.Context, a gdrive.Arquivo) []string {
	var out []string
	if len(a.Pais) == 0 {
		return out
	}
	id := a.Pais[0]
	for range fundoDaPasta {
		nome, pais, err := c.pai(ctx, id)
		if err != nil || len(pais) == 0 {
			break
		}
		out = append([]string{nome}, out...)
		id = pais[0]
	}
	return out
}
