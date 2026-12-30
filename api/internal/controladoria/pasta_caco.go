package controladoria

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/nome"
)

// Autor é quem escreve na pasta: uma pessoa (UsuarioID) ou o Caco (spec 077, item 6).
type Autor struct {
	UsuarioID pgtype.UUID
	Caco      bool
}

// PastaAchada é a pasta que a busca do Caco devolve; mais de uma = homônimo, o Caco não escolhe.
type PastaAchada struct {
	ID         pgtype.UUID
	Nome       string
	CPF        string
	Advogado   string
	Estagiario string
}

// registrarHistorico grava a escrita na pasta; antes e depois podem ser nil.
func registrarHistorico(ctx context.Context, q db.DBTX, tenant, cliente pgtype.UUID, a Autor, acao string, antes, depois any) error {
	p := db.InserirHistoricoParams{TenantID: tenant, ClienteID: cliente, AutorID: a.UsuarioID, Acao: acao}
	if a.Caco {
		p.AutorID, p.AutorNome = pgtype.UUID{}, "Caco"
	}
	if antes != nil {
		p.Antes, _ = json.Marshal(antes)
	}
	if depois != nil {
		p.Depois, _ = json.Marshal(depois)
	}
	if err := db.New(q).InserirHistorico(ctx, p); err != nil {
		return fmt.Errorf("historico da pasta: %w", err)
	}
	return nil
}

// escaparLike faz %, _ e \ do termo valerem como texto no LIKE.
var escaparLike = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

// MaxPastas é quantas pastas a busca mostra; as funções de busca devolvem uma a mais quando há outras.
const MaxPastas = 20

// O CNJ leva à pasta pelo contato do cliente (o mesmo elo de ProcessoDoCliente) ou pelo anexo já ligado ao processo.
// Quem saiu do escritório vem com a marca de PastaDoDossie, para não passar por quem cuida hoje.
const sqlBuscarPasta = `SELECT id, nome, coalesce(cpf_cnpj, ''),
	       coalesce((SELECT u.nome || CASE WHEN u.ativo THEN '' ELSE ' (saiu do escritório)' END FROM usuarios u WHERE u.tenant_id = $1 AND u.id = advogado_id), ''),
	       coalesce((SELECT u.nome || CASE WHEN u.ativo THEN '' ELSE ' (saiu do escritório)' END FROM usuarios u WHERE u.tenant_id = $1 AND u.id = estagiario_id), '')
	FROM clientes
	WHERE tenant_id = $1 AND (arquivado_em IS NOT NULL) = $4
	  AND (nome_normalizado(nome) LIKE '%' || nome_normalizado($2) || '%'
	       OR ($3 <> '' AND regexp_replace(coalesce(cpf_cnpj, ''), '\D', '', 'g') = $3)
	       OR ($3 <> '' AND id IN (
	            SELECT a.cliente_id FROM anexos_cliente a JOIN processos p ON p.tenant_id = a.tenant_id AND p.id = a.processo_id
	            WHERE a.tenant_id = $1 AND p.numero_cnj = $3
	            UNION ALL
	            SELECT cc.cliente_id FROM clientes_contatos cc JOIN processos p ON p.tenant_id = cc.tenant_id AND p.contato_id = cc.contato_id
	            WHERE cc.tenant_id = $1 AND p.numero_cnj = $3)))
	ORDER BY ' ' || nome_normalizado(nome) || ' ' LIKE '% ' || nome_normalizado($2) || ' %' DESC, nome LIMIT $5`

// BuscarPasta acha as pastas ativas por nome (parte, sem acento e sem o tratamento da frente), CPF/CNPJ (só dígitos) ou CNJ de processo
// do cliente. O pedaço de um nome não vale quando a pessoa procurada está arquivada: o Ivo não vira a Ivonete.
func BuscarPasta(ctx context.Context, b Transacional, tenant pgtype.UUID, termo string) ([]PastaAchada, error) {
	ps, err := buscarPastas(ctx, b, tenant, termo, false)
	if err != nil || len(ps) == 0 || len(ComONome(ps, termo)) > 0 {
		return ps, err
	}
	arquivadas, err := BuscarPastaArquivada(ctx, b, tenant, termo)
	if err != nil || len(ComONome(arquivadas, termo)) > 0 {
		return nil, err
	}
	return ps, nil
}

// BuscarPastaArquivada é a mesma busca nas arquivadas: diz que a pasta já existe, para ninguém criar outra igual.
func BuscarPastaArquivada(ctx context.Context, b Transacional, tenant pgtype.UUID, termo string) ([]PastaAchada, error) {
	return buscarPastas(ctx, b, tenant, termo, true)
}

func buscarPastas(ctx context.Context, b Transacional, tenant pgtype.UUID, termo string, arquivadas bool) ([]PastaAchada, error) {
	if termo = nome.SemTratamento(termo); termo == "" {
		return nil, nil
	}
	rows, err := b.Query(ctx, sqlBuscarPasta, tenant, escaparLike.Replace(termo), soDigitos(termo), arquivadas, MaxPastas+1)
	if err != nil {
		return nil, fmt.Errorf("buscar pasta: %w", err)
	}
	ps, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (PastaAchada, error) {
		var p PastaAchada
		return p, r.Scan(&p.ID, &p.Nome, &p.CPF, &p.Advogado, &p.Estagiario)
	})
	if inteiras := ComONome(ps, termo); len(inteiras) > 0 {
		return inteiras, err
	}
	return ps, err
}

// ComONome são as pastas com o nome procurado em palavras inteiras; a busca olha pedaços. O número vale como veio.
func ComONome(ps []PastaAchada, termo string) []PastaAchada {
	procurado := nome.Ler(termo)
	return slices.DeleteFunc(slices.Clone(ps), func(p PastaAchada) bool {
		_, tem := procurado.Em(p.Nome)
		return !tem && !strings.ContainsAny(termo, "0123456789")
	})
}

// PastaParecida é a pasta de nome parecido com o procurado: serve para ler e para perguntar, nunca para agir sozinho.
type PastaParecida struct {
	ID        pgtype.UUID
	Nome      string
	Arquivada bool
}

// PastasParecidas acha a pasta pelo nome escrito de ouvido ou com uma letra errada, para quando a busca exata não achou nada.
// Só vêm as mais parecidas; como nas outras buscas, uma além de MaxPastas diz que há mais.
func PastasParecidas(ctx context.Context, b Banco, tenant pgtype.UUID, termo string) ([]PastaParecida, error) {
	procurado := nome.Ler(termo)
	if len(procurado) == 0 {
		return nil, nil
	}
	todas, err := db.New(b).NomesDasPastas(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("pastas parecidas: %w", err)
	}
	var ps []PastaParecida
	menos := math.MaxInt
	for _, p := range todas {
		a, ok := procurado.Em(p.Nome)
		if !ok || a.Letras > menos {
			continue
		}
		if a.Letras < menos {
			ps, menos = ps[:0], a.Letras // o que soa igual vence o que tem letra errada
		}
		ps = append(ps, PastaParecida{ID: p.ID, Nome: p.Nome, Arquivada: p.Arquivada})
	}
	return ps[:min(len(ps), MaxPastas+1)], nil
}

// ErrPastaHomonima: há mais de uma pasta com o mesmo nome e veio sem CPF; vira pendência, não pasta nova.
var ErrPastaHomonima = errors.New("pasta homônima sem CPF")

// nomeNormalizado é o nome sem acento, minúsculo e com espaços colapsados, em SQL (mesma regra dos dois lados).
const nomeNormalizado = `btrim(regexp_replace(lower(translate(%s, 'áàâãäéêèíìóôõòúüùçÁÀÂÃÄÉÊÈÍÌÓÔÕÒÚÜÙÇ',
	'aaaaaeeeiioooouuucaaaaaeeeiioooouuuc')), '\s+', ' ', 'g'))`

// pastaExistente acha a pasta ativa com o mesmo CPF/CNPJ ou o mesmo nome normalizado (CPF diferente = outra pessoa).
func pastaExistente(ctx context.Context, b Transacional, tenant pgtype.UUID, nome, cpf string) (pgtype.UUID, error) {
	digitos := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, cpf)
	rows, err := b.Query(ctx, `SELECT id FROM clientes WHERE tenant_id = $1 AND arquivado_em IS NULL AND (
		  ($3 <> '' AND regexp_replace(coalesce(cpf_cnpj, ''), '\D', '', 'g') = $3)
		  OR (`+fmt.Sprintf(nomeNormalizado, "nome")+` = `+fmt.Sprintf(nomeNormalizado, "$2::text")+`
		      AND ($3 = '' OR coalesce(cpf_cnpj, '') = '')))
		ORDER BY ($3 <> '' AND regexp_replace(coalesce(cpf_cnpj, ''), '\D', '', 'g') = $3) DESC, criado_em LIMIT 2`,
		tenant, nome, digitos)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("pasta existente: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[pgtype.UUID])
	if err != nil || len(ids) == 0 {
		return pgtype.UUID{}, err
	}
	if len(ids) > 1 && digitos == "" {
		return ids[0], ErrPastaHomonima
	}
	return ids[0], nil
}

// CriarPasta abre a pasta pelo caminho normal (barema base, evento) e registra no histórico quem criou. Se já existe
// pasta com o mesmo CPF/CNPJ ou nome normalizado, devolve a existente; homônimo sem CPF vira pendência na mais antiga.
func CriarPasta(ctx context.Context, b Transacional, tenant pgtype.UUID, a Autor, nome, cpf string) (pgtype.UUID, error) {
	ja, err := pastaExistente(ctx, b, tenant, strings.TrimSpace(nome), cpf)
	if errors.Is(err, ErrPastaHomonima) {
		if _, errP := RegistrarPendencia(ctx, b, tenant, ja, a, "divergencia", "Homônimo sem CPF: "+strings.TrimSpace(nome)); errP != nil {
			return pgtype.UUID{}, errP
		}
		return pgtype.UUID{}, err
	}
	if err != nil || ja.Valid {
		return ja, err
	}
	c, err := Criar(ctx, b, func(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) { return nil, nil },
		tenant, NovoCliente{Nome: strings.TrimSpace(nome), CpfCnpj: strings.TrimSpace(cpf)})
	if err != nil {
		return pgtype.UUID{}, err
	}
	var id pgtype.UUID
	if err := id.Scan(c.ID); err != nil {
		return id, fmt.Errorf("id da pasta: %w", err)
	}
	if err := registrarHistorico(ctx, b, tenant, id, a, "pasta_criada", nil, map[string]string{"nome": nome}); err != nil {
		return id, err
	}
	vincularSemFalhar(ctx, b, tenant, id, a)
	return id, nil
}

// GuardarDocumento guarda o arquivo na pasta, já ligado ao processo quando ele é do cliente (senão fica sem), e registra
// no histórico. O mesmo arquivo (hash) na mesma pasta devolve o anexo que já existe (importação repetida não duplica).
func GuardarDocumento(ctx context.Context, b Transacional, arq Arquivos, tenant, cliente, processo pgtype.UUID, a Autor, nome string, dados []byte, origem string) (pgtype.UUID, error) {
	if int64(len(dados)) > AnexoMaximo {
		return pgtype.UUID{}, ErrAnexoGrande
	}
	mime := midia.MimeDe(dados, nome)
	if !mimesAnexo[mime] {
		return pgtype.UUID{}, ErrAnexoTipo
	}
	soma := sha256.Sum256(dados)
	hash := pgtype.Text{String: hex.EncodeToString(soma[:]), Valid: true}
	q := db.New(b)
	if ja, err := q.AnexoPorHash(ctx, db.AnexoPorHashParams{TenantID: tenant, ClienteID: cliente, HashArquivo: hash}); err == nil {
		return ja.ID, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, fmt.Errorf("anexo pelo hash: %w", err)
	}
	var midiaID, id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		if midiaID, err = arq.GuardarAvulsa(ctx, tx, tenant, dados, mime, nome); err != nil {
			return fmt.Errorf("guardar arquivo: %w", err)
		}
		row, err := db.New(tx).InserirAnexoDaPasta(ctx, db.InserirAnexoDaPastaParams{Nome: nome, MidiaID: midiaID, Origem: origem,
			EnviadoPor: a.UsuarioID, HashArquivo: hash, ProcessoID: processo, TenantID: tenant, ClienteID: cliente})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrClienteNaoEncontrado // pasta arquivada/alheia, ou o mesmo hash entrou agora
		}
		if err != nil {
			return fmt.Errorf("inserir anexo: %w", err)
		}
		id = row.ID
		return registrarHistorico(ctx, tx, tenant, cliente, a, "documento_guardado", nil, map[string]string{"nome": nome, "origem": origem})
	})
	if err != nil && midiaID.Valid {
		if errRm := arq.RemoverArquivo(tenant, midiaID); errRm != nil {
			slog.ErrorContext(ctx, "anexo_arquivo_orfao", "tenant_id", tenant.String(), "midia_id", midiaID.String(), "erro", errRm)
		}
	}
	return id, err
}
