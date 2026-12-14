package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// Limites do pedido, como no contrato.
const (
	maxTitulo     = 160
	maxInstrucao  = 4000
	maxDocumentos = 20
)

// ErrDocumentoSumiu é o documento escolhido apagado enquanto o pedido chegava: vira 422.
var ErrDocumentoSumiu = errors.New("minutas: documento não existe mais")

// ErrPedidoInvalido é o título, a instrução ou a lista de documentos fora do contrato: vira 422.
var ErrPedidoInvalido = errors.New("minutas: pedido inválido")

// DocumentoNaoPronto é o documento escolhido que ainda extrai, ficou ilegível ou é grande demais: vira 409.
type DocumentoNaoPronto struct {
	ID     pgtype.UUID
	Estado string
}

func (e DocumentoNaoPronto) Error() string {
	return fmt.Sprintf("documento %s em %s", e.ID.String(), e.Estado)
}

// Pedido é o que o advogado (ou o agente, com CriadaPor inválido) pede.
type Pedido struct {
	TenantID     pgtype.UUID
	ContatoID    pgtype.UUID
	ModeloID     pgtype.UUID
	Titulo       string
	Instrucao    string
	DocumentoIDs []pgtype.UUID
	Chave        pgtype.UUID
	CriadaPor    pgtype.UUID
	Admin        bool // quem pede é admin: vê a origem sigilosa de outro advogado
	Sigilosa     bool // a query também a liga sozinha quando algum documento é sigiloso
	Esforco      string
	Tamanho      string
	Planejamento string
	Modo         string
	OrigemID     pgtype.UUID
	PerfilID     pgtype.UUID       // só minuta ou análise, do próprio advogado (spec 056, item 11)
	Aderencia    string            // flexivel, rigoroso ou molde (spec 056, item 13); vazio vira rigoroso
	Artigos      []ArtigoEscolhido // do acervo de legislação (spec 056, item 18)
	PesquisaWeb  bool              // só minuta e análise, fora do Molde (spec 056, item 19)
	Julgados     []Julgado         // jurisprudência escolhida pelo advogado (spec 066-A)
	// BibliotecaItemIDs são documentos e peças da Biblioteca que entram no contexto (spec 056, item 21).
	BibliotecaItemIDs []pgtype.UUID
	// PesquisaID é a pesquisa profunda concluída do próprio advogado que entra no caso (spec 066-E); não no chat.
	PesquisaID pgtype.UUID
}

// Pedir grava a minuta e, na mesma transação, agenda a geração (minuta, análise) ou abre a conversa (chat); a mesma
// chave devolve a minuta que já existe, antes de conferir de novo o que pode ter mudado (o perfil apagado, por exemplo).
func (m *Modulo) Pedir(ctx context.Context, p Pedido) (Minuta, error) {
	p.BibliotecaItemIDs = idsUnicos(p.BibliotecaItemIDs) // o repetido faria a geração falhar com "documento tirado"
	modo, o := modoComPadroes(p.Modo, opcoes{esforco: p.Esforco, tamanho: p.Tamanho, planejamento: p.Planejamento})
	if err := validarPedido(p); err != nil || !o.validas() || !modoValido(p, modo, o) || !aderenciaValida(p, modo, o) {
		return Minuta{}, ErrPedidoInvalido
	}
	p.Modo, p.Esforco, p.Tamanho, p.Planejamento = modo, o.esforco, o.tamanho, o.planejamento
	p.Aderencia = aderenciaComPadrao(p.Aderencia)
	if err := legislacaoValida(p, modo); err != nil {
		return Minuta{}, err
	}
	if ja, achou, err := m.jaPedida(ctx, p); achou || err != nil {
		return ja, err
	}
	nome, err := m.conferirPedido(ctx, &p)
	if err != nil {
		return Minuta{}, err
	}
	perfilNome, err := m.conferirPerfil(ctx, p)
	if err != nil {
		return Minuta{}, err
	}
	if err := m.conferirPesquisaAnexada(ctx, p, modo); err != nil {
		return Minuta{}, err
	}
	if _, err := m.conferirArtigos(ctx, p.Artigos); err != nil {
		return Minuta{}, err
	}
	criada, err := m.gravarPedido(ctx, p, artigosJSON(p.Artigos), julgadosJSON(p.Julgados))
	if err != nil {
		return Minuta{}, err
	}
	if criada.Criada {
		slog.InfoContext(ctx, "minuta.pedida", "tenant_id", p.TenantID.String(), "minuta_id", criada.ID.String(), "modo", modo,
			"documentos", len(p.DocumentoIDs), "com_modelo", p.ModeloID.Valid, "com_origem", p.OrigemID.Valid, "com_perfil", p.PerfilID.Valid, "pelo_agente", !p.CriadaPor.Valid)
	}
	saida := deDB(daCriada(criada))
	saida.ContatoNome, saida.PerfilNome = nome, perfilNome
	return saida, nil
}

// gravarPedido cria a minuta e começa o modo dela na mesma transação: ou os dois, ou nenhum.
func (m *Modulo) gravarPedido(ctx context.Context, p Pedido, artigos, julgados []byte) (db.CriarMinutaRow, error) {
	var criada db.CriarMinutaRow
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		var err error
		criada, err = db.New(tx).CriarMinuta(ctx, db.CriarMinutaParams{
			TenantID: p.TenantID, ContatoID: p.ContatoID, ModeloID: p.ModeloID, Titulo: p.Titulo, Instrucao: p.Instrucao,
			DocumentoIds: p.DocumentoIDs, ChaveIdempotencia: p.Chave, CriadaPor: p.CriadaPor, Sigilosa: p.Sigilosa,
			Esforco: p.Esforco, Tamanho: p.Tamanho, Planejamento: p.Planejamento, Modo: p.Modo, OrigemID: p.OrigemID, PerfilID: p.PerfilID, Aderencia: p.Aderencia,
			Artigos: artigos, PesquisaWeb: p.PesquisaWeb, BibliotecaItemIds: p.BibliotecaItemIDs, Julgados: julgados,
			PesquisaProfundaID: p.PesquisaID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrDocumentoSumiu
		}
		if err != nil {
			return erroDaMinuta(err)
		}
		if !criada.Criada {
			return nil
		}
		return m.comecar(ctx, tx, p, criada.ID)
	})
	return criada, err
}

// comecar abre a conversa do chat ou agenda a geração; minuta.pedida.v1 é só do modo minuta.
func (m *Modulo) comecar(ctx context.Context, tx pgx.Tx, p Pedido, id pgtype.UUID) error {
	if p.Modo == ModoChat {
		return m.abrirConversa(ctx, tx, p, id)
	}
	if err := m.agendar(ctx, tx, p.TenantID, id); err != nil {
		return err
	}
	if p.Modo != ModoMinuta {
		return nil
	}
	return publicar(ctx, tx, p.TenantID, EventoPedida, id.String(), daMinuta(id, p.ContatoID))
}

// daCriada tira o campo Criada da linha do INSERT, que fora isso é a minuta inteira.
func daCriada(r db.CriarMinutaRow) db.Minuta {
	return db.Minuta{
		ID: r.ID, TenantID: r.TenantID, ContatoID: r.ContatoID, ModeloID: r.ModeloID, Titulo: r.Titulo,
		Instrucao: r.Instrucao, DocumentoIds: r.DocumentoIds, Estado: r.Estado, MotivoFalha: r.MotivoFalha,
		ChaveIdempotencia: r.ChaveIdempotencia, VersaoAtual: r.VersaoAtual, TokensEntrada: r.TokensEntrada,
		TokensSaida: r.TokensSaida, CustoCentavos: r.CustoCentavos, CriadaPor: r.CriadaPor, CriadaEm: r.CriadaEm,
		AtualizadaEm: r.AtualizadaEm, Sigilosa: r.Sigilosa, Esforco: r.Esforco, Tamanho: r.Tamanho, Planejamento: r.Planejamento,
		Modo: r.Modo, OrigemID: r.OrigemID, PerfilID: r.PerfilID, Aderencia: r.Aderencia, MoldeAlteracoes: r.MoldeAlteracoes,
		Roteiro: r.Roteiro, RoteiroVersao: r.RoteiroVersao, RoteiroAprovadoEm: r.RoteiroAprovadoEm,
		Artigos: r.Artigos, PesquisaWeb: r.PesquisaWeb, PesquisaWebIndisponivel: r.PesquisaWebIndisponivel, Fontes: r.Fontes,
		Julgados: r.Julgados,
	}
}

func validarPedido(p Pedido) error {
	n := utf8.RuneCountInString(p.Titulo)
	if n < 1 || n > maxTitulo || utf8.RuneCountInString(p.Instrucao) > maxInstrucao || len(p.DocumentoIDs) > maxDocumentos ||
		len(p.BibliotecaItemIDs) > maxDocumentos {
		return ErrPedidoInvalido
	}
	if !p.Chave.Valid || !p.ContatoID.Valid {
		return ErrPedidoInvalido
	}
	return nil
}

// idsUnicos tira os ids repetidos, na ordem em que vieram.
func idsUnicos(ids []pgtype.UUID) []pgtype.UUID {
	vistos := make(map[pgtype.UUID]bool, len(ids))
	saida := make([]pgtype.UUID, 0, len(ids))
	for _, id := range ids {
		if !vistos[id] {
			vistos[id] = true
			saida = append(saida, id)
		}
	}
	return saida
}
