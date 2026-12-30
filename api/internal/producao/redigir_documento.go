package producao

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/producao/internal/db"
)

// Limites do redigir (spec 090, comportamento 2 e contrato redigirDocumentoProducao).
const (
	maxPedidoRedigir  = 8000
	maxTipoDocumento  = 120
	maxAreaRedigir    = 80
	maxAnexosRedigir  = 5
	maxTextoAnexos    = 60000
	maxNomeAnexo      = 200
	maxNomeDocumento  = 160
	maxConteudo       = 200000
	prazoRedigir      = 120 * time.Second
	maxTokensRedigir  = 8192
	maxArtigosRedigir = 8
)

// paradaNoLimite é a parada da IA que bateu no MaxTokens: o texto veio pela metade.
const paradaNoLimite = "max_tokens"

// Marca do texto pela metade. Fica no próprio documento, entre colchetes como todo o que falta preencher: aparece na
// tela, no Word e no PDF até alguém completar.
const (
	marcaIncompleto = "[TEXTO INCOMPLETO"
	avisoIncompleto = "\n\n" + marcaIncompleto + ": a IA parou aqui, no limite de tamanho. Complete o documento antes de usar.]"
)

// Incompleto diz se o documento ainda traz a marca de texto que a IA não terminou.
func (d Documento) Incompleto() bool { return strings.Contains(d.Conteudo, marcaIncompleto) }

// Erros do pedido do redigir; a rota traduz cada um num status só.
var (
	ErrPedidoInvalido = errors.New("pedido de redação inválido")
	ErrAnexosGrandes  = errors.New("anexos acima de 60.000 caracteres")
	ErrTetoIA         = errors.New("teto de gasto de IA do mês")
)

// AnexoRedigir é o texto extraído no navegador de um anexo (contrato: nome e texto).
type AnexoRedigir struct {
	Nome  string `json:"nome"`
	Texto string `json:"texto"`
}

// PedidoRedigir é o corpo do redigir; AutorID é quem pede (sessão ou agente). ChaveIdempotencia vazia = sem proteção.
type PedidoRedigir struct {
	Categoria, TipoDocumento, Area, Pedido string
	ClienteID, ProcessoID, AutorID         pgtype.UUID
	Anexos                                 []AnexoRedigir
	ChaveIdempotencia                      string
}

// Redigir pede ao Caco o documento pelo pedido, anexos, cliente e processo e grava em rascunho (spec 090, item 2).
// Nada é gravado se o modelo falha ou passa de 120 s; a mesma Idempotency-Key devolve o já gravado sem chamar o modelo.
func (s *IAJuridica) Redigir(ctx context.Context, tenant pgtype.UUID, p PedidoRedigir) (Documento, error) {
	if err := conferirPedidoRedigir(p); err != nil {
		return Documento{}, err
	}
	if p.ChaveIdempotencia != "" {
		id, err := db.New(s.Banco).DocumentoDaChave(ctx, db.DocumentoDaChaveParams{TenantID: tenant, ChaveIdempotencia: textoOuNulo(p.ChaveIdempotencia)})
		if err == nil {
			return VerDocumento(ctx, s.Banco, tenant, id)
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Documento{}, fmt.Errorf("documento da chave: %w", err)
		}
	}
	// A pasta é lida antes da IA: cliente ou processo de outro escritório dá 404 sem gastar.
	valores, err := valoresDaPasta(ctx, s.Banco, s.Nomes, tenant,
		Pedido{ClienteID: p.ClienteID, ProcessoID: p.ProcessoID, AutorID: p.AutorID, PreencherQualificacao: true}, time.Now())
	if err != nil {
		return Documento{}, err
	}
	if err := s.liberar(ctx, tenant); err != nil {
		return Documento{}, err
	}
	tarja := s.Tarja()
	ped := pedidoRedigir(p, valores, s.artigosDoPedido(ctx, p), tarja)
	c, err := s.escrever(ia.ComOrigemWeb(ctx, ia.OrigemWeb{UsuarioID: p.AutorID}), tenant, "redigir", prazoRedigir, tarja, ped)
	if err != nil {
		return Documento{}, err
	}
	texto := c.Texto
	if c.Parada == paradaNoLimite {
		texto += avisoIncompleto
	}
	d, err := s.gravarRedigido(ctx, tenant, p, valores, texto)
	d.Fontes = c.Fontes // só na resposta da redação; não fica gravado (spec 093)
	return d, err
}

// conferirPedidoRedigir confere o corpo pelo contrato: obrigatórios, tamanhos e a soma dos anexos (413).
func conferirPedidoRedigir(p PedidoRedigir) error {
	if !categorias[p.Categoria] || vazioOuLongo(p.TipoDocumento, maxTipoDocumento) || vazioOuLongo(p.Pedido, maxPedidoRedigir) ||
		utf8.RuneCountInString(p.Area) > maxAreaRedigir || len(p.Anexos) > maxAnexosRedigir {
		return ErrPedidoInvalido
	}
	total := 0
	for _, a := range p.Anexos {
		if vazioOuLongo(a.Nome, maxNomeAnexo) {
			return ErrPedidoInvalido
		}
		total += utf8.RuneCountInString(a.Texto)
	}
	if total > maxTextoAnexos {
		return ErrAnexosGrandes
	}
	return nil
}

func vazioOuLongo(s string, maximo int) bool {
	return strings.TrimSpace(s) == "" || utf8.RuneCountInString(s) > maximo
}

// artigosDoPedido traz do acervo de leis da plataforma os artigos ligados ao pedido; só eles podem ser citados
// literalmente. Falha na busca não impede a redação: tudo sai [CONFERIR: tema].
func (s *IAJuridica) artigosDoPedido(ctx context.Context, p PedidoRedigir) []ArtigoLegislacao {
	busca := cortar(strings.Join([]string{p.TipoDocumento, p.Area, p.Pedido}, " "), 1000)
	achados, err := BuscarArtigos(ctx, s.Banco, busca, "")
	if err != nil {
		slog.WarnContext(ctx, "redigir: legislação fora", "erro", err)
		return nil
	}
	if len(achados) > maxArtigosRedigir {
		achados = achados[:maxArtigosRedigir]
	}
	return achados
}

// eventoDocumentoGerado é publicado no barramento pelo redigir, que o x-agente declara (spec 043, cenário 7).
var eventoDocumentoGerado = eventos.Declarar(EventoDocumentoGerado)

// gravarRedigido grava o rascunho de origem caco e emite documento_producao.gerado.v1 uma vez por documento novo.
func (s *IAJuridica) gravarRedigido(ctx context.Context, tenant pgtype.UUID, p PedidoRedigir, valores map[string]string, texto string) (Documento, error) {
	tipo := "documento"
	if p.Categoria == "peticao" {
		tipo = "peticao"
	}
	nome := strings.TrimSpace(p.TipoDocumento)
	if c := valores["cliente_nome"]; c != "" {
		nome += " — " + c
	}
	params := db.RedigirDocumentoParams{
		TenantID: tenant, Tipo: tipo, Categoria: p.Categoria, TipoDocumento: textoOuNulo(strings.TrimSpace(p.TipoDocumento)),
		Area: textoOuNulo(strings.TrimSpace(p.Area)), Nome: cortar(nome, maxNomeDocumento), ClienteID: p.ClienteID,
		ProcessoID: p.ProcessoID, Conteudo: cortar(texto, maxConteudo), AutorID: p.AutorID, ChaveIdempotencia: textoOuNulo(p.ChaveIdempotencia),
	}
	var d db.RedigirDocumentoRow
	err := eventos.EmTransacao(ctx, s.Banco, func(tx pgx.Tx) error {
		var err error
		if d, err = db.New(tx).RedigirDocumento(ctx, params); err != nil || !d.Criado {
			return err // repetir a Idempotency-Key não emite de novo
		}
		// Só ids (o barramento recusa outro dado): quem redigiu, para quem e em qual processo.
		dados := eventos.Dados{}.ComID("documentoId", d.ID).ComID("autorId", d.AutorID).
			ComID("clienteId", d.ClienteID).ComID("processoId", d.ProcessoID)
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: eventoDocumentoGerado, Chave: d.ID.String(), Dados: dados})
	})
	if err != nil {
		return Documento{}, fmt.Errorf("gravar documento redigido: %w", err)
	}
	doc := Documento{
		ID: d.ID.String(), Tipo: d.Tipo, Nome: d.Nome, Conteudo: d.Conteudo, Status: d.Status, Versao: d.Versao,
		Categoria: d.Categoria, TipoDocumento: d.TipoDocumento.String, Area: d.Area.String, Origem: d.Origem,
		CriadoEm: d.CriadoEm.Time, AtualizadoEm: d.AtualizadoEm.Time,
	}
	ligacoes(&doc, d.ClienteID, textoOuNulo(valores["cliente_nome"]), d.ProcessoID, textoOuNulo(valores["processo_numero"]))
	return doc, autorDoDocumento(ctx, s.Nomes, tenant, &doc, d.AutorID)
}
