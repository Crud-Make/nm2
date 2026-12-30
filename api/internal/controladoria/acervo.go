package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrFonteNaoEncontrada é a fonte do acervo que não existe, está arquivada ou é de outro escritório.
var ErrFonteNaoEncontrada = errors.New("fonte do acervo não encontrada")

// FonteAcervo é uma fonte da base de conhecimento (Drive, ClickUp ou enviada) que a pasta pode vincular sem novo upload.
type FonteAcervo struct {
	ID         string  `json:"id"`
	Nome       string  `json:"nome"`
	Origem     string  `json:"origem"`
	Caminho    string  `json:"caminho"`
	CriadaEm   string  `json:"criadaEm"`
	ClienteID  *string `json:"clienteId"`
	ProcessoID *string `json:"processoId"`
	Trecho     string  `json:"trecho"`
}

// sqlVisivel é o filtro de conhecimento/queries.sql BuscarTrechos (spec 092, regra 1), com a direção em $3 e as áreas de
// quem pede em $4; conhecimento importa este módulo (pelo agente), então a regra não vem de lá.
const sqlVisivel = `($3::boolean OR NOT f.restrita_direcao) AND ($3::boolean OR cardinality(f.areas) = 0 OR f.areas && $4::text[])`

// sqlForaDoCanal tira da pasta do cliente a base do canal do Claude (spec 099: material interno, nunca de cliente).
const sqlForaDoCanal = `id NOT IN (SELECT bc.fonte_id FROM bases_canal_conhecimento bc WHERE bc.tenant_id = $1)`

// sqlSemTravado tira de quem não é da direção a fonte de cliente com processamento travado e o arquivo que cita tarefa dele ($5): a busca e
// o histórico importado mostram o arquivo inteiro, que na exportação do ClickUp mistura clientes (spec 116, itens 1a e 37).
const sqlSemTravado = `($3::boolean OR NOT EXISTS (SELECT 1 FROM clientes ct
  WHERE ct.tenant_id = f.tenant_id AND ct.id = f.cliente_id AND NOT ct.processamento_autorizado))
  AND NOT EXISTS (SELECT 1 FROM unnest($5::text[]) AS travada WHERE strpos(f.texto, travada) > 0)`

// TarefasTravadas dá os IDs do ClickUp das tarefas de cliente travado, vazio para a direção. Vem pronta do cmd/nm: a regra é de
// conhecimento, que importa este módulo.
type TarefasTravadas func(ctx context.Context, quem sessao.Identidade) ([]string, error)

// maxAcervo é quantas fontes a busca devolve; a consulta pede uma a mais para saber se cortou.
const maxAcervo = 50

// Busca por nome, nome do arquivo, caminho do Drive e texto; $6 são só os dígitos (CNJ, CPF) quando há 7 ou mais.
const sqlBuscarAcervo = `SELECT id, nome, criada_em, cliente_id, processo_id, left(texto, 240)
FROM fontes_conhecimento f
WHERE tenant_id = $1 AND estado <> 'arquivada' AND ` + sqlVisivel + ` AND ` + sqlForaDoCanal + ` AND ` + sqlSemTravado + `
  AND ($2 = '' OR lower(nome || ' ' || coalesce(nome_arquivo, '') || ' ' || texto) LIKE '%' || $2 || '%'
       OR ($6 <> '' AND strpos(regexp_replace(texto, '\D', '', 'g'), $6) > 0))
ORDER BY (cliente_id = $8) IS TRUE DESC, criada_em DESC LIMIT $7`

// BuscarAcervo lista as fontes do acervo que quem pede vê e que casam com q; as já vinculadas à pasta vêm primeiro. true
// diz que há mais do que as devolvidas.
func BuscarAcervo(ctx context.Context, b Transacional, travadas TarefasTravadas, quem sessao.Identidade, cliente pgtype.UUID, q string) ([]FonteAcervo, bool, error) {
	fora, err := travadas(ctx, quem)
	if err != nil {
		return nil, false, fmt.Errorf("tarefas travadas do acervo: %w", err)
	}
	q = strings.ToLower(strings.TrimSpace(q))
	digitos := soDigitos(q)
	if len(digitos) < 7 {
		digitos = ""
	}
	rows, err := b.Query(ctx, sqlBuscarAcervo, quem.TenantID, escaparLike.Replace(q),
		quem.Papel == sessao.Admin, quem.Areas, fora, digitos, maxAcervo+1, cliente)
	if err != nil {
		return nil, false, fmt.Errorf("buscar acervo: %w", err)
	}
	defer rows.Close()
	itens := []FonteAcervo{}
	for rows.Next() {
		var (
			id, cli, proc pgtype.UUID
			em            pgtype.Timestamptz
			f             FonteAcervo
		)
		if err := rows.Scan(&id, &f.Nome, &em, &cli, &proc, &f.Trecho); err != nil {
			return nil, false, fmt.Errorf("ler acervo: %w", err)
		}
		f.ID, f.CriadaEm = id.String(), em.Time.Format(timeJSON)
		f.Origem, f.Caminho = origemDaFonte(f.Nome)
		if cli.Valid {
			s := cli.String()
			f.ClienteID = &s
		}
		if proc.Valid {
			s := proc.String()
			f.ProcessoID = &s
		}
		itens = append(itens, f)
	}
	return itens[:min(len(itens), maxAcervo)], len(itens) > maxAcervo, rows.Err()
}

// origemDaFonte lê o prefixo que a importação põe no nome ("Drive · pasta/arquivo", "ClickUp · tarefa").
func origemDaFonte(nome string) (string, string) {
	for _, o := range []struct{ prefixo, origem string }{{"Drive · ", "drive"}, {"ClickUp · ", "clickup"}} {
		if c, ok := strings.CutPrefix(nome, o.prefixo); ok {
			return o.origem, c
		}
	}
	return "base", nome
}

// Só vincula fonte que quem pede vê, solta ou já desta pasta; o processo tem de ser do cliente (mesma regra de DefinirProcessoAnexo).
const sqlVincularFonte = `UPDATE fontes_conhecimento f SET cliente_id = $2, processo_id = $6::uuid, atualizada_em = now()
WHERE f.tenant_id = $1 AND f.id = $5 AND ` + sqlVisivel + ` AND ` + sqlForaDoCanal + ` AND f.estado <> 'arquivada' AND (f.cliente_id IS NULL OR f.cliente_id = $2)
  AND ($6::uuid IS NULL OR EXISTS (
      SELECT 1 FROM processos p WHERE p.tenant_id = $1 AND p.id = $6::uuid
        AND EXISTS (SELECT 1 FROM clientes_contatos cc WHERE cc.tenant_id = $1 AND cc.cliente_id = $2 AND cc.contato_id = p.contato_id)))`

const sqlDesvincularFonte = `UPDATE fontes_conhecimento SET cliente_id = NULL, processo_id = NULL, atualizada_em = now()
WHERE tenant_id = $1 AND id = $3 AND cliente_id = $2`

// VincularFonte liga a fonte do acervo à pasta (e ao processo, se vier) e registra no histórico.
func VincularFonte(ctx context.Context, b Transacional, quem sessao.Identidade, cliente, fonte, processo pgtype.UUID, a Autor) error {
	tenant := quem.TenantID
	if err := pastaDoTenant(ctx, b, tenant, cliente); err != nil {
		return err
	}
	if err := exigirProcessamento(ctx, b, tenant, cliente); err != nil {
		return err
	}
	tag, err := b.Exec(ctx, sqlVincularFonte, tenant, cliente, quem.Papel == sessao.Admin, quem.Areas, fonte, processo)
	if err != nil {
		return fmt.Errorf("vincular fonte: %w", err)
	}
	if tag.RowsAffected() == 0 {
		if processo.Valid {
			return ErrProcessoDeFora
		}
		return ErrFonteNaoEncontrada
	}
	return registrarHistorico(ctx, b, tenant, cliente, a, "acervo_vinculado", nil,
		map[string]string{"fonteId": fonte.String(), "processoId": processo.String()})
}

// DesvincularFonte solta a fonte da pasta; a fonte continua na base de conhecimento.
func DesvincularFonte(ctx context.Context, b Transacional, tenant, cliente, fonte pgtype.UUID, a Autor) error {
	tag, err := b.Exec(ctx, sqlDesvincularFonte, tenant, cliente, fonte)
	if err != nil {
		return fmt.Errorf("desvincular fonte: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrFonteNaoEncontrada
	}
	return registrarHistorico(ctx, b, tenant, cliente, a, "acervo_desvinculado", map[string]string{"fonteId": fonte.String()}, nil)
}

// RotasAcervo entrega busca, vínculo e desvínculo de fontes do acervo na pasta do cliente, e o histórico importado, que é o que está vinculado.
func RotasAcervo(v sessao.Validador, b Transacional, travadas TarefasTravadas) []rota.Rota {
	at := func(n int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(n, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/clientes/{id}/acervo", Handler: at(120, buscarAcervoHTTP(b, travadas))},
		{Metodo: http.MethodGet, Caminho: "/v1/clientes/{id}/historico-importado", Handler: at(120, historicoImportadoHTTP(b, travadas))},
		{Metodo: http.MethodPut, Caminho: "/v1/clientes/{id}/acervo/{fid}", Handler: limitarCorpo(1024, at(60, vincularFonteHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clientes/{id}/acervo/{fid}", Handler: at(60, desvincularFonteHTTP(b))},
	}
}

func buscarAcervoHTTP(b Transacional, travadas TarefasTravadas) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, ok := idDoCaminho(w, r, tituloNaoEncontrado)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := pastaDoTenant(r.Context(), b, quem.TenantID, cliente); err != nil {
			falharAnexo(w, r, err)
			return
		}
		q := r.URL.Query().Get("q")
		if len([]rune(q)) > 200 {
			sessao.Problema(w, http.StatusBadRequest, "busca longa demais")
			return
		}
		itens, _, err := BuscarAcervo(r.Context(), b, travadas, quem, cliente, q)
		if err != nil {
			falhar(w, r, "buscar acervo", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": itens})
	}
}

func fonteDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, pgtype.UUID, bool) {
	var fonte pgtype.UUID
	cliente, ok := idDoCaminho(w, r, tituloNaoEncontrado)
	if ok && fonte.Scan(r.PathValue("fid")) != nil {
		sessao.Problema(w, http.StatusNotFound, "Arquivo do acervo não encontrado")
		ok = false
	}
	return cliente, fonte, ok
}

func falharFonte(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErrProcessoDeFora):
		sessao.Problema(w, http.StatusUnprocessableEntity, "O processo não é deste cliente")
	case errors.Is(err, ErrClienteNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
	case errors.Is(err, ErrProcessamentoTravado):
		sessao.Problema(w, http.StatusConflict, "O processamento deste cliente aguarda autorização")
	case errors.Is(err, ErrFonteNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "Arquivo do acervo não encontrado ou já vinculado a outra pasta")
	default:
		falhar(w, r, onde, err)
	}
}

func vincularFonteHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, fonte, ok := fonteDoCaminho(w, r)
		if !ok {
			return
		}
		var corpo struct {
			ProcessoID *string `json:"processoId"`
		}
		if err := lerCorpo(r, &corpo); err != nil {
			recusarCorpo(w, err, "corpo invalido")
			return
		}
		var processo pgtype.UUID
		if corpo.ProcessoID != nil && processo.Scan(*corpo.ProcessoID) != nil {
			sessao.Problema(w, http.StatusBadRequest, "processoId invalido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := VincularFonte(r.Context(), b, quem, cliente, fonte, processo, Autor{UsuarioID: quem.UsuarioID}); err != nil {
			falharFonte(w, r, "vincular fonte", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func desvincularFonteHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, fonte, ok := fonteDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := DesvincularFonte(r.Context(), b, quem.TenantID, cliente, fonte, Autor{UsuarioID: quem.UsuarioID}); err != nil {
			falharFonte(w, r, "desvincular fonte", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
