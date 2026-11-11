package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// motivoDocxNaoAbre é o .docx do modelo com zip ou XML corrompido (spec 056, cenário 34).
const motivoDocxNaoAbre motivoFalha = "O modelo .docx não abre (arquivo ou XML corrompido)."

// instrucoesMolde pede só as trocas, em JSON, sobre os parágrafos numerados do modelo (spec 056, item 13).
const instrucoesMolde = `Você adapta o modelo de peça do escritório (um .docx) a um caso, mudando só o necessário: partes, fatos, valores,
datas e pedidos. Os parágrafos do modelo vêm numerados; não mexa nos marcados "(não alterar)".
Responda só com JSON, sem texto em volta: {"trocas":[{"paragrafo":1,"trecho":"...","novo":"..."}]}.
- trecho: copiado exatamente do parágrafo, só o pedaço que muda.
- novo: o texto que entra no lugar, só com fatos do caso; não invente nada.
- Sem troca necessária: {"trocas":[]}.
` + regraMarcadores

// ErrModeloSumiu é o modelo do Molde (ou o arquivo dele) que não existe mais: a geração falha e o export dá 409.
var ErrModeloSumiu = errors.New("minutas: o modelo .docx do Molde não existe mais")

// moldagem é o resultado das trocas: as alterações e, por parágrafo, as edições da versão.
type moldagem struct {
	alts   []AlteracaoMolde
	versao map[int][]edicao
}

// gerarMolde é a geração do Molde: fatos, depois as trocas sobre o .docx do modelo; a versão 1 é o texto do documento
// novo e a lista das alterações (o .docx sai do modelo, no export).
func (m *Modulo) gerarMolde(ctx context.Context, mi db.Minuta, c contextoGeracao, pl plano) error {
	arquivo, err := m.docxDoModelo(ctx, mi.TenantID, mi.ModeloID)
	if errors.Is(err, ErrModeloSumiu) {
		err = motivoFalha("O modelo de peça escolhido não existe mais.")
	}
	if err != nil {
		return m.terminar(ctx, mi, ia.Uso{}, err, nil)
	}
	_, _, ps, err := abrirMolde(arquivo)
	if errors.Is(err, errDocxNaoAbre) {
		return m.falhar(ctx, mi.TenantID, mi.ID, motivoDocxNaoAbre, ia.Uso{})
	}
	if err != nil {
		return err
	}
	r, uso, err := m.trocasMolde(ctx, mi, c, pl, ps)
	return m.terminar(ctx, mi, uso, err, func() (versaoNova, error) {
		conteudo, err := json.Marshal(documentoMolde(ps, r.versao))
		if err != nil {
			return versaoNova{}, fmt.Errorf("codificar documento do molde: %w", err)
		}
		lista, err := json.Marshal(r.alts)
		if err != nil {
			return versaoNova{}, fmt.Errorf("codificar alterações do molde: %w", err)
		}
		return versaoNova{conteudo: conteudo, alteracoes: lista}, nil
	})
}

// trocasMolde extrai os fatos e pede as trocas com os parágrafos tarjados; a tarja sai do trecho e do novo antes de
// aplicar.
func (m *Modulo) trocasMolde(ctx context.Context, mi db.Minuta, c contextoGeracao, pl plano, ps []*paragrafoMolde) (moldagem, ia.Uso, error) {
	var uso ia.Uso
	fatos, err := m.etapa(ctx, mi.TenantID, mi.ID, EtapaFatos, &uso, pl.pedido(instrucoesFatos, "", maxTokensRoteiro, c.caso))
	if err != nil {
		return moldagem{}, uso, err
	}
	lista, err := listarParagrafos(ps, func(s string) (string, error) {
		t, err := c.anon.tarjarGuardado(s, "o modelo .docx")
		if err != nil {
			return "", motivoFalha(err.Error())
		}
		return t, nil
	})
	if err != nil {
		return moldagem{}, uso, err
	}
	var r strings.Builder
	secao(&r, "Pedido e caso", c.caso)
	secao(&r, "Fatos extraídos", fatos)
	secao(&r, "Parágrafos do modelo", lista)
	resposta, err := m.etapa(ctx, mi.TenantID, mi.ID, EtapaRedacao, &uso, pl.pedido(instrucoesMolde, "", pl.perfil.maxRedacao, r.String()))
	if err != nil {
		return moldagem{}, uso, err
	}
	trocas, err := lerTrocas(resposta)
	if err != nil {
		return moldagem{}, uso, err
	}
	alts, versao := aplicarTrocas(ps, trocas, c.anon.devolver)
	return moldagem{alts: alts, versao: versao}, uso, nil
}

// docxDoModelo lê o arquivo do modelo, mesmo desativado (o arquivo continua guardado).
func (m *Modulo) docxDoModelo(ctx context.Context, tenant, modeloID pgtype.UUID) ([]byte, error) {
	mod, err := db.New(m.pool).AcharModelo(ctx, db.AcharModeloParams{TenantID: tenant, ID: modeloID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrModeloSumiu
	}
	if err != nil {
		return nil, fmt.Errorf("achar modelo: %w", err)
	}
	f, err := m.arquivos.AbrirArquivo(tenant.String(), mod.ArquivoID.String())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrModeloSumiu
	}
	if err != nil {
		return nil, fmt.Errorf("abrir modelo: %w", err)
	}
	defer f.Close() //nolint:errcheck // só leitura
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("ler modelo: %w", err)
	}
	return b, nil
}

// docxDoMolde reabre o .docx do modelo e reaplica as alterações guardadas, com a mesma conta da geração; o resto do
// arquivo sai como está.
func (m *Modulo) docxDoMolde(ctx context.Context, tenant, modeloID pgtype.UUID, alts []AlteracaoMolde) ([]byte, error) {
	arquivo, err := m.docxDoModelo(ctx, tenant, modeloID)
	if err != nil {
		return nil, err
	}
	z, doc, ps, err := abrirMolde(arquivo)
	if err != nil {
		return nil, err
	}
	aplicarAlteracoes(ps, alts)
	return regravarDocx(z, escreverMolde(doc, ps))
}
