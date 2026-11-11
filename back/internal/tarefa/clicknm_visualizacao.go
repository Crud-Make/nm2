package tarefa

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Visualizações do ClickNM (spec 055-D, itens 28 a 30): o tipo da resposta, o dono e quem mexe.

// Visualizacao é a visualização salva como o contrato devolve.
type Visualizacao struct {
	ID            string             `json:"id"`
	Tipo          string             `json:"tipo"`
	Nome          string             `json:"nome"`
	Dono          DonoVisualizacao   `json:"dono"`
	Config        ConfigVisualizacao `json:"config"`
	Privada       bool               `json:"privada"`
	Protegida     bool               `json:"protegida"`
	Fixada        bool               `json:"fixada"`
	Padrao        bool               `json:"padrao"`
	SalvarSozinho bool               `json:"salvarSozinho"`
	Minhas        bool               `json:"minhas"`
	PodeEditar    bool               `json:"podeEditar"`
	CriadaPor     *Responsavel       `json:"criadaPor,omitempty"`
	CriadaEm      time.Time          `json:"criadaEm"`
	AtualizadaEm  time.Time          `json:"atualizadaEm"`
}

// Títulos das recusas das visualizações.
const (
	tituloSoQuemCriou    = "Só quem criou (ou admin e gestor, na da equipe) mexe nesta visualização"
	tituloPrivadaPadrao  = "Visualização privada não pode ser padrão"
	tituloMinhasFica     = "A Minhas tarefas não se apaga"
	tituloPadraoFica     = "A visualização padrão não se apaga; marque outra como padrão antes"
	tituloPadraoSemOutra = "Marque outra visualização como padrão"
	tituloDonoSemID      = "O dono da visualização precisa do id fora do escritório"
)

var tiposVisualizacao = conjunto("lista", "quadro", tipoPainel, "calendario", "gantt", "tabela")

func proibido() error {
	return &ErrRegraClickNM{Status: http.StatusForbidden, Titulo: tituloSoQuemCriou}
}

// donoVis são as colunas de dono das queries (as três nulas = escritório) e o nó a conferir.
type donoVis struct {
	DonoVisualizacao
	espaco, pasta, lista pgtype.UUID
}

// resolverDono confere o dono do pedido e que a pessoa vê o nó (o do espaço privado sem acesso é 404).
func resolverDono(ctx context.Context, q *db.Queries, quem sessao.Identidade, d DonoVisualizacao) (donoVis, error) {
	if d.Tipo == donoEscritorio {
		if d.ID != "" {
			return donoVis{}, regra422(tituloDonoSemID)
		}
		return donoVis{DonoVisualizacao: d}, nil
	}
	var id pgtype.UUID
	if d.Tipo != noEspaco && d.Tipo != noPasta && d.Tipo != noLista {
		return donoVis{}, ErrPedidoInvalido
	}
	if id.Scan(d.ID) != nil {
		return donoVis{}, regra422(tituloDonoSemID)
	}
	if _, err := carregarNo(ctx, q, quem, d.Tipo, id); err != nil {
		return donoVis{}, err
	}
	r := donoVis{DonoVisualizacao: DonoVisualizacao{Tipo: d.Tipo, ID: id.String()}}
	switch d.Tipo {
	case noEspaco:
		r.espaco = id
	case noPasta:
		r.pasta = id
	default:
		r.lista = id
	}
	return r, nil
}

func donoDaLinha(v db.Visualizaco) DonoVisualizacao {
	d := donoDe(v.EspacoID, v.PastaID, v.ListaID)
	return DonoVisualizacao(d)
}

// buscarVisualizacao lê a visualização que a pessoa vê: inexistente, de outro tenant, privada de outra pessoa ou
// presa a nó de espaço privado sem acesso é ErrNoNaoEncontrado.
func buscarVisualizacao(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.Visualizaco, error) {
	v, err := q.BuscarVisualizacao(ctx, db.BuscarVisualizacaoParams{TenantID: quem.TenantID, ID: id, UsuarioID: quem.UsuarioID})
	if semLinha(err) {
		return v, ErrNoNaoEncontrado
	}
	if err != nil {
		return v, fmt.Errorf("buscar visualização: %w", err)
	}
	return v, donoVisivelDasColunas(ctx, q, quem, v.EspacoID, v.PastaID, v.ListaID)
}

// donoVisivelDasColunas confere o nó das colunas de dono (no máximo uma preenchida; nenhuma = escritório).
func donoVisivelDasColunas(ctx context.Context, q *db.Queries, quem sessao.Identidade, espaco, pasta, lista pgtype.UUID) error {
	tipo, id := noEspaco, espaco
	switch {
	case pasta.Valid:
		tipo, id = noPasta, pasta
	case lista.Valid:
		tipo, id = noLista, lista
	case !espaco.Valid:
		return nil
	}
	_, err := carregarNo(ctx, q, quem, tipo, id)
	return err
}

func criador(v db.Visualizaco, quem sessao.Identidade) bool {
	return v.CriadaPor.Valid && v.CriadaPor == quem.UsuarioID
}

// podeEditar: quem criou sempre; a privada e a Minhas tarefas só ele; a protegida da equipe também admin e gestor.
func podeEditar(v db.Visualizaco, quem sessao.Identidade) bool {
	if criador(v, quem) {
		return true
	}
	if v.Privada || v.Minhas {
		return false
	}
	return !v.Protegida || podeVerPrivado(quem.Papel)
}

func visualizacaoDe(v db.Visualizaco, quem sessao.Identidade) (Visualizacao, error) {
	var cfg ConfigVisualizacao
	if err := json.Unmarshal(v.Config, &cfg); err != nil {
		return Visualizacao{}, fmt.Errorf("ler config da visualização: %w", err)
	}
	return Visualizacao{
		ID: v.ID.String(), Tipo: v.Tipo, Nome: v.Nome, Dono: donoDaLinha(v), Config: cfg, Privada: v.Privada,
		Protegida: v.Protegida, Fixada: v.Fixada, Padrao: v.Padrao, SalvarSozinho: v.SalvarSozinho, Minhas: v.Minhas,
		PodeEditar: podeEditar(v, quem), CriadaEm: v.CriadoEm.Time, AtualizadaEm: v.AtualizadoEm.Time,
	}, nil
}

// configGravavel confere a config e a devolve em JSON para o banco.
func configGravavel(ctx context.Context, q *db.Queries, quem sessao.Identidade, d DonoVisualizacao, cfg ConfigVisualizacao) ([]byte, error) {
	cfg, err := validarConfig(ctx, q, quem, d, cfg)
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("gravar config da visualização: %w", err)
	}
	return b, nil
}

// trocarPadrao marca (ou tira) a padrão do nó; quem chama trava a árvore no começo da transação, para duas trocas
// ao mesmo tempo no mesmo nó não baterem no índice único.
func trocarPadrao(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID, padrao bool) (db.Visualizaco, error) {
	v, err := q.TrocarPadraoVisualizacao(ctx, db.TrocarPadraoVisualizacaoParams{Padrao: padrao, TenantID: quem.TenantID,
		ID: id, UsuarioID: quem.UsuarioID, VeTodos: podeVerPrivado(quem.Papel)})
	if semLinha(err) {
		return v, proibido() // a linha foi lida e conferida antes, na mesma transação
	}
	if err != nil {
		return v, fmt.Errorf("trocar padrão: %w", err)
	}
	return v, nil
}

// visualizacoesDe monta a resposta com o nome de quem criou, numa chamada só ao módulo usuario para a página toda;
// a de fábrica (sem criador) e a de usuário apagado vêm sem criadaPor.
func visualizacoesDe(ctx context.Context, d Donos, quem sessao.Identidade, rows []db.Visualizaco) ([]Visualizacao, error) {
	ids := make([]pgtype.UUID, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.CriadaPor)
	}
	nomes := map[pgtype.UUID]string{}
	if d.Nomes != nil {
		var err error
		if nomes, err = d.Nomes(ctx, quem.TenantID, validos(ids)); err != nil {
			return nil, fmt.Errorf("nomes de quem criou as visualizações: %w", err)
		}
	}
	saida := make([]Visualizacao, 0, len(rows))
	for _, r := range rows {
		v, err := visualizacaoDe(r, quem)
		if err != nil {
			return nil, err
		}
		if nome, ok := nomes[r.CriadaPor]; ok {
			v.CriadaPor = &Responsavel{ID: r.CriadaPor.String(), Nome: nome}
		}
		saida = append(saida, v)
	}
	return saida, nil
}

// umaVisualizacao é a resposta do POST e do PATCH.
func umaVisualizacao(ctx context.Context, d Donos, quem sessao.Identidade, r db.Visualizaco) (Visualizacao, error) {
	vs, err := visualizacoesDe(ctx, d, quem, []db.Visualizaco{r})
	if err != nil {
		return Visualizacao{}, err
	}
	return vs[0], nil
}
