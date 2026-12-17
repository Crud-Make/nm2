package audiencia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/api/internal/listas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// Erros que viram 422 com o campo no título (cenário 33).
var (
	ErrProcessoForaDoEscritorio = errors.New("processo fora do escritório")
	ErrForaDoEscritorio         = errors.New("cliente ou responsável fora do escritório")
	ErrTipoInvalido             = errors.New("tipo fora da lista tipo_audiencia ligada")
)

// Títulos da tela do NM ONE (cenário 3) e os de 422.
const (
	tituloCliente    = "Selecione o cliente"
	tituloTipo       = "Selecione o tipo de audiência"
	tituloDataHora   = "Preencha data e hora"
	tituloProcesso   = "Processo não é do escritório"
	tituloForaEquipe = "Cliente ou responsável não é do escritório"
	tituloChave      = "Idempotency-Key inválida"
	tituloTitulo     = "Título da audiência com mais de 200 caracteres"
	tituloFim        = "Término previsto deve ser depois do início e em até 12 horas"
)

// fimMax é o teto do término previsto (spec 081) e o CHECK audiencias_data_hora_fim_check da 0216.
const fimMax = 12 * time.Hour

// tituloMax é o maxLength do título (spec 080) e o CHECK da 0215.
const tituloMax = 200

// NovaAudiencia é a audiência já conferida; ChaveIdempotencia vazia = sem repetição protegida.
type NovaAudiencia struct {
	ClienteID, ProcessoID, AdvogadoID, ColaboradorID pgtype.UUID
	NumeroProcesso, Tipo, Local, Link, Titulo        string
	DataHora                                         time.Time
	DataHoraFim                                      pgtype.Timestamptz // NULL = sem previsão de término
	ChaveIdempotencia                                string
}

// Criar grava audiência e barema na mesma transação; a mesma chave devolve a já criada (cenários 3 a 6 e 32).
func Criar(ctx context.Context, pool *pgxpool.Pool, id sessao.Identidade, n NovaAudiencia) (Detalhe, error) {
	ok, err := listas.Ativa(ctx, pool, id.TenantID, "tipo_audiencia", n.Tipo)
	if err != nil {
		return Detalhe{}, fmt.Errorf("ler tipos de audiência: %w", err)
	}
	if !ok {
		return Detalhe{}, ErrTipoInvalido
	}
	var a db.CriarAudienciaRow
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		posicao, err := ligarProcesso(ctx, db.New(tx), id.TenantID, &n)
		if err != nil {
			return err
		}
		if a, err = inserir(ctx, db.New(tx), id, n); err != nil || !a.Criada {
			return err
		}
		if err := gravarBarema(ctx, db.New(tx), id.TenantID, a.ID, gerarBarema(n.Tipo, posicao)); err != nil {
			return err
		}
		return publicarCadastrada(ctx, tx, id.TenantID, a) // só a nova: repetir a chave não emite de novo
	})
	if err != nil {
		return Detalhe{}, err
	}
	return Ver(ctx, pool, id.TenantID, a.ID)
}

// ligarProcesso devolve a posição do cliente; o número digitado liga sozinho só se for CNJ exato do escritório.
func ligarProcesso(ctx context.Context, q *db.Queries, tenantID pgtype.UUID, n *NovaAudiencia) (string, error) {
	if n.ProcessoID.Valid {
		p, err := q.ProcessoParaAudiencia(ctx, db.ProcessoParaAudienciaParams{TenantID: tenantID, ID: n.ProcessoID})
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrProcessoForaDoEscritorio
		}
		if err != nil {
			return "", fmt.Errorf("processo da audiência: %w", err)
		}
		return p.PosicaoCliente.String, nil
	}
	cnj, ok := processo.NormalizarCNJ(n.NumeroProcesso)
	if !ok {
		return "", nil
	}
	p, err := q.ProcessoPorCNJ(ctx, db.ProcessoPorCNJParams{TenantID: tenantID, NumeroCnj: cnj})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("processo pelo número: %w", err)
	}
	n.ProcessoID = p.ID
	return p.PosicaoCliente.String, nil
}

func inserir(ctx context.Context, q *db.Queries, id sessao.Identidade, n NovaAudiencia) (db.CriarAudienciaRow, error) {
	a, err := q.CriarAudiencia(ctx, db.CriarAudienciaParams{
		TenantID: id.TenantID, ClienteID: n.ClienteID, ProcessoID: n.ProcessoID, NumeroProcessoManual: textoOuNulo(n.NumeroProcesso),
		Tipo: n.Tipo, DataHora: pgtype.Timestamptz{Time: n.DataHora, Valid: true}, Local: textoOuNulo(n.Local),
		Link: textoOuNulo(n.Link), AdvogadoID: n.AdvogadoID, ColaboradorID: n.ColaboradorID,
		ChaveIdempotencia: textoOuNulo(n.ChaveIdempotencia), CriadoPor: id.UsuarioID, Titulo: textoOuNulo(n.Titulo),
		DataHoraFim: n.DataHoraFim,
	})
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" {
		return a, ErrForaDoEscritorio // FK composta: cliente ou usuário de outro tenant
	}
	if err != nil {
		return a, fmt.Errorf("criar audiência: %w", err)
	}
	return a, nil
}

// publicarCadastrada põe o audiencia.cadastrada.v1 no barramento (spec 045, item 8): ids e o tipo, nunca nome.
func publicarCadastrada(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, a db.CriarAudienciaRow) error {
	dados := eventos.Dados{"audienciaId": a.ID.String(), "clienteId": a.ClienteID.String(), "tipo": a.Tipo}.ComID("processoId", a.ProcessoID)
	if err := eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: EventoCadastrada, Chave: a.ID.String(), Dados: dados}); err != nil {
		return fmt.Errorf("publicar audiência cadastrada: %w", err)
	}
	return nil
}

func gravarBarema(ctx context.Context, q *db.Queries, tenantID, audienciaID pgtype.UUID, itens []itemGerado) error {
	p := db.CriarItensBaremaParams{TenantID: tenantID, AudienciaID: audienciaID}
	for i, it := range itens {
		p.Categorias, p.Rotulos, p.Ordens = append(p.Categorias, it.Categoria), append(p.Rotulos, it.Rotulo), append(p.Ordens, int32(i+1))
	}
	if _, err := q.CriarItensBarema(ctx, p); err != nil {
		return fmt.Errorf("criar barema: %w", err)
	}
	return nil
}

type corpoCriar struct {
	ClienteID      string `json:"clienteId"`
	ProcessoID     string `json:"processoId"`
	NumeroProcesso string `json:"numeroProcesso"`
	Tipo           string `json:"tipo"`
	DataHora       string `json:"dataHora"`
	Local          string `json:"local"`
	Link           string `json:"link"`
	AdvogadoID     string `json:"advogadoId"`
	ColaboradorID  string `json:"colaboradorId"`
	Titulo         string `json:"titulo"`
	DataHoraFim    string `json:"dataHoraFim"`
}

// formatoValido confere tamanhos e uuids opcionais do contrato (400).
func (c corpoCriar) formatoValido(n *NovaAudiencia) bool {
	tamanhos := utf8.RuneCountInString(c.NumeroProcesso) <= 40 && utf8.RuneCountInString(c.Local) <= 300 &&
		utf8.RuneCountInString(c.Link) <= 500
	return tamanhos && uuidOpcional(c.ProcessoID, &n.ProcessoID) && uuidOpcional(c.AdvogadoID, &n.AdvogadoID) &&
		uuidOpcional(c.ColaboradorID, &n.ColaboradorID)
}

// nova devolve a audiência conferida ou o título do 422; data no passado é aceita (A DEFINIR 4).
func (c corpoCriar) nova(n *NovaAudiencia) string {
	n.Tipo, n.NumeroProcesso = c.Tipo, strings.TrimSpace(c.NumeroProcesso)
	n.Local, n.Link, n.Titulo = strings.TrimSpace(c.Local), strings.TrimSpace(c.Link), strings.TrimSpace(c.Titulo)
	if n.ProcessoID.Valid {
		n.NumeroProcesso = "" // processo escolhido: o número vem dele
	}
	d, err := time.Parse(time.RFC3339, c.DataHora)
	switch {
	case n.ClienteID.Scan(c.ClienteID) != nil:
		return tituloCliente
	case n.Tipo == "" || len(n.Tipo) > 60:
		return tituloTipo
	case err != nil:
		return tituloDataHora
	case utf8.RuneCountInString(n.Titulo) > tituloMax:
		return tituloTitulo
	}
	n.DataHora = d
	if c.DataHoraFim == "" {
		return ""
	}
	fim, err := time.Parse(time.RFC3339, c.DataHoraFim)
	if err != nil || !fimValido(d, fim) {
		return tituloFim
	}
	n.DataHoraFim = pgtype.Timestamptz{Time: fim, Valid: true}
	return ""
}

// fimValido é a regra do CHECK da 0216: depois do início e em até 12 horas.
func fimValido(inicio, fim time.Time) bool {
	return fim.After(inicio) && !fim.After(inicio.Add(fimMax))
}

func uuidOpcional(s string, destino *pgtype.UUID) bool {
	return s == "" || destino.Scan(s) == nil
}

func criarHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var n NovaAudiencia
		if chave := r.Header.Get("Idempotency-Key"); chave != "" {
			var u pgtype.UUID
			if u.Scan(chave) != nil {
				sessao.Problema(w, http.StatusBadRequest, tituloChave)
				return
			}
			n.ChaveIdempotencia = u.String()
		}
		var c corpoCriar
		if err := lerCorpo(r, &c); err != nil || !c.formatoValido(&n) {
			recusarCorpo(w, err)
			return
		}
		if titulo := c.nova(&n); titulo != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, titulo)
			return
		}
		id, _ := sessao.Ler(r.Context())
		a, err := Criar(r.Context(), pool, id, n)
		switch {
		case errors.Is(err, ErrTipoInvalido):
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloTipo)
		case errors.Is(err, ErrProcessoForaDoEscritorio):
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloProcesso)
		case errors.Is(err, ErrForaDoEscritorio):
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloForaEquipe)
		case err != nil:
			falhar(w, r, "criar audiência", err)
		default:
			responder(w, http.StatusCreated, a)
		}
	}
}
