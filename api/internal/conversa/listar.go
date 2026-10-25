package conversa

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// Banco é o que as consultas precisam: pool ou transação.
type Banco = db.DBTX

// ErrFiltroInvalido vira 400 na rota: canal ou aba fora dos conhecidos.
var ErrFiltroInvalido = errors.New("filtro inválido")

// AbaPrecisa é a aba "Precisa de você": só o que a IA passou ao humano, quem espera há mais tempo primeiro.
const AbaPrecisa = "precisa"

// Filtro da lista de conversas; zero vale "todas, do topo, 30 por página".
type Filtro struct {
	Aba        string // "" (todas) ou AbaPrecisa
	Canal      string // "", "whatsapp" ou "instagram"
	SoNaoLidas bool
	Busca      string // nome do contato, telefone (4 dígitos ou mais) ou prévia; vazio não busca
	Tipo       string // "" (todos), TipoLead ou TipoCliente
	Parada     bool   // só em risco ou críticas, na ordem da spec 015, item 10
	Cursor     Cursor
	Limite     int
}

// Resumo é uma linha da caixa de entrada.
type Resumo struct {
	ID               pgtype.UUID
	Canal            string
	Previa           string
	NaoLidas         int32
	UltimaMensagemEm time.Time
	ContatoID        pgtype.UUID
	ContatoNome      string
	ContatoIDExterno string
	Atendimento      string // ia, aguardando_humano ou humano
	Motivo           string
	AguardandoDesde  time.Time // zero fora de aguardando_humano
	AssumidaPor      pgtype.UUID
	JanelaAbertaAte  time.Time // zero: nunca abriu; no passado: fechada
	ClienteBloqueado bool      // pediu para não receber mensagens (spec 008)
	Origem           string    // nome da fonte de lead, vazio fora da captação
	TipoContato      string    // TipoLead ou TipoCliente
	Parada           *Parada   // nil: em dia
}

// PaginaConversas traz a página e o cursor da próxima, vazio quando acabou.
type PaginaConversas struct {
	Conversas []Resumo
	Proximo   Cursor
}

// ListarConversas pagina por cursor numa query só, já com o contato; a aba escolhe a ordem.
func ListarConversas(ctx context.Context, b Banco, tenantID pgtype.UUID, f Filtro) (PaginaConversas, error) {
	if !filtroValido(f) || f.Aba != "" && f.Aba != AbaPrecisa {
		return PaginaConversas{}, ErrFiltroInvalido
	}
	texto, digitos, err := termosDaBusca(f.Busca)
	if err != nil {
		return PaginaConversas{}, err
	}
	limite := limiteValido(f.Limite, 30)
	linhas, err := buscarConversas(ctx, db.New(b), tenantID, f, termos{texto, digitos}, limite+1) // a sobra diz se há próxima
	if err != nil {
		return PaginaConversas{}, err
	}
	var p PaginaConversas
	for i, l := range linhas {
		if i == int(limite) {
			p.Proximo = cursorDaAba(f, p.Conversas[i-1])
			break
		}
		p.Conversas = append(p.Conversas, resumoDe(l))
	}
	return p, nil
}

// filtroValido confere os filtros que lista e contagem dividem: canal e tipo.
func filtroValido(f Filtro) bool {
	return (f.Canal == "" || f.Canal == "whatsapp" || f.Canal == "instagram") && tipoValido(f.Tipo)
}

// termos são os dois textos da busca já escapados.
type termos struct{ texto, digitos pgtype.Text }

func buscarConversas(ctx context.Context, q *db.Queries, tenantID pgtype.UUID, f Filtro, t termos, n int32) ([]db.ListarConversasRow, error) {
	if f.Parada {
		return buscarParadas(ctx, q, tenantID, f, t, n)
	}
	if f.Aba == AbaPrecisa {
		return buscarPrecisaDeVoce(ctx, q, tenantID, f, t, n)
	}
	em, id, err := f.Cursor.posicao()
	if err != nil {
		return nil, err
	}
	linhas, err := q.ListarConversas(ctx, db.ListarConversasParams{
		TenantID: tenantID, Canal: textoOuNulo(f.Canal), SoNaoLidas: f.SoNaoLidas, Busca: t.texto, Digitos: t.digitos,
		Tipo: textoOuNulo(f.Tipo), SoParadas: f.Parada, Janela: janelaSQL(), CursorEm: em, CursorID: id, Limite: n,
	})
	if err != nil {
		return nil, fmt.Errorf("listar conversas: %w", err)
	}
	return linhas, nil
}

func buscarPrecisaDeVoce(ctx context.Context, q *db.Queries, tenantID pgtype.UUID, f Filtro, t termos, n int32) ([]db.ListarConversasRow, error) {
	em, id, err := f.Cursor.posicaoCrescente()
	if err != nil {
		return nil, err
	}
	linhas, err := q.ListarPrecisaDeVoce(ctx, db.ListarPrecisaDeVoceParams{
		TenantID: tenantID, Canal: textoOuNulo(f.Canal), SoNaoLidas: f.SoNaoLidas, Busca: t.texto, Digitos: t.digitos,
		Tipo: textoOuNulo(f.Tipo), SoParadas: f.Parada, Janela: janelaSQL(), CursorEm: em, CursorID: id, Limite: n,
	})
	if err != nil {
		return nil, fmt.Errorf("listar precisa de você: %w", err)
	}
	convertidas := make([]db.ListarConversasRow, len(linhas))
	for i, l := range linhas {
		convertidas[i] = db.ListarConversasRow(l) // as duas queries devolvem as mesmas colunas
	}
	return convertidas, nil
}

// textoOuNulo: vazio vira NULL, que a consulta lê como "sem filtro".
func textoOuNulo(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

// cursorDaAba marca a posição pela coluna que ordena a aba.
func cursorDaAba(f Filtro, ultima Resumo) Cursor {
	if f.Parada { // a lista das paradas só traz conversas com Parada
		return novoCursorParada(ultima.Parada.Faixa == FaixaCritica, ultima.Parada.Desde, ultima.ID)
	}
	if f.Aba == AbaPrecisa {
		return novoCursor(ultima.AguardandoDesde, ultima.ID)
	}
	return novoCursor(ultima.UltimaMensagemEm, ultima.ID)
}

func resumoDe(l db.ListarConversasRow) Resumo {
	return Resumo{
		ID: l.ID, Canal: l.Canal, Previa: l.Previa, NaoLidas: l.NaoLidas,
		UltimaMensagemEm: l.UltimaMensagemEm.Time, ContatoID: l.ContatoID,
		ContatoNome: l.ContatoNome, ContatoIDExterno: l.ContatoIDExterno,
		Atendimento: l.Atendimento, Motivo: l.Motivo.String,
		AguardandoDesde: l.AguardandoDesde.Time, AssumidaPor: l.AssumidaPor, JanelaAbertaAte: l.JanelaAbertaAte.Time,
		ClienteBloqueado: l.ClienteBloqueado, Origem: l.Origem.String, TipoContato: l.TipoContato,
		Parada: paradaDe(l.ParadaFaixa, l.ParadaMotivo, l.UltimaRealDirecao, l.ParadaDesde),
	}
}
