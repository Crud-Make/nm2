package conversa

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// Banco é o que as consultas precisam: pool ou transação.
type Banco = db.DBTX

// ErrFiltroInvalido vira 400 na rota: canal, aba, número ou etiquetas fora do contrato.
var ErrFiltroInvalido = errors.New("filtro inválido")

// As quatro abas da caixa (spec 012, itens 1 a 5); "" vale AbaTodas.
const (
	AbaFila       = "fila"       // a IA passou ao humano; quem espera há mais tempo primeiro
	AbaMinhas     = "minhas"     // assumidas por quem está logado
	AbaAutomatico = "automatico" // com o agente de IA
	AbaTodas      = "todas"      // sem filtro de atendimento
)

// Filtro da lista de conversas; zero vale "todas, do topo, 30 por página".
type Filtro struct {
	Aba         string // "", AbaTodas, AbaFila, AbaMinhas ou AbaAutomatico
	Canal       string // "", "whatsapp" ou "instagram"
	SoNaoLidas  bool
	Numero      pgtype.UUID // número WhatsApp da conversa; zero não filtra
	Etiquetas   []string    // vazio não filtra
	ModoOu      bool        // true: pelo menos uma etiqueta; false: todas
	UsuarioID   pgtype.UUID // quem está logado, para a aba Minhas e a contagem
	Busca       string      // nome do contato, telefone (4 dígitos ou mais) ou prévia; vazio não busca
	Tipo        string      // "" (todos), TipoLead ou TipoCliente
	Parada      bool        // só em risco ou críticas, na ordem da spec 015, item 10
	ComConsulta bool        // só as com consulta à equipe aberta (spec 021, cenário 12)
	Agente      pgtype.UUID // agente criado da conversa (spec 029, cenário 15); zero não filtra
	SoFavoritas bool
	SoEsperando bool // última mensagem real é do cliente (NM ONE useChatResumo.ts:52)
	Arquivadas  bool // true: só as arquivadas; false: esconde as arquivadas
	Cursor      Cursor
	Limite      int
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
	ContatoCPFFinal  string // 2 últimos dígitos do CPF cadastrado; vazio = sem CPF (spec 026)
	Atendimento      string // ia, aguardando_humano ou humano
	Motivo           string
	AguardandoDesde  time.Time // zero fora de aguardando_humano
	AssumidaPor      pgtype.UUID
	JanelaAbertaAte  time.Time   // zero: nunca abriu; no passado: fechada
	ClienteBloqueado bool        // pediu para não receber mensagens (spec 008)
	Origem           string      // nome da fonte de lead, vazio fora da captação
	Etiquetas        []string    // nunca nil; vazio é []
	CanalWhatsappID  pgtype.UUID // número WhatsApp da conversa; nulo no Instagram
	TipoContato      string      // TipoLead ou TipoCliente
	Parada           *Parada     // nil: em dia
	AgenteID         pgtype.UUID // agente criado que atende; zero = Atendimento geral (spec 029)
	AgenteNome       string
	Marcas
}

// PaginaConversas traz a página e o cursor da próxima, vazio quando acabou.
type PaginaConversas struct {
	Conversas []Resumo
	Proximo   Cursor
}

// ListarConversas pagina por cursor numa query só, já com o contato; a aba escolhe a ordem.
func ListarConversas(ctx context.Context, b Banco, tenantID pgtype.UUID, f Filtro) (PaginaConversas, error) {
	if err := f.validar(); err != nil {
		return PaginaConversas{}, err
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

// validar confere canal, aba, tipo e etiquetas do filtro; a busca tem a validação dela.
func (f Filtro) validar() error {
	switch {
	case !slices.Contains([]string{"", "whatsapp", "instagram", "evolution"}, f.Canal):
		return ErrFiltroInvalido
	case !slices.Contains([]string{"", AbaTodas, AbaFila, AbaMinhas, AbaAutomatico}, f.Aba):
		return ErrFiltroInvalido
	case f.Aba == AbaMinhas && !f.UsuarioID.Valid: // sem quem está logado, "minhas" viraria "todas"
		return ErrFiltroInvalido
	case !tipoValido(f.Tipo):
		return ErrFiltroInvalido
	case len(f.Etiquetas) > maxEtiquetas:
		return ErrFiltroInvalido
	}
	for _, e := range f.Etiquetas {
		if n := utf8.RuneCountInString(e); n < 1 || n > maxRunasEtiqueta {
			return ErrFiltroInvalido
		}
	}
	return nil
}

// termos são os dois textos da busca já escapados.
type termos struct{ texto, digitos pgtype.Text }

func buscarConversas(ctx context.Context, q *db.Queries, tenantID pgtype.UUID, f Filtro, t termos, n int32) ([]db.ListarConversasRow, error) {
	if f.Parada {
		return buscarParadas(ctx, q, tenantID, f, t, n)
	}
	if f.Aba == AbaFila {
		return buscarFila(ctx, q, tenantID, f, t, n)
	}
	fixada, em, id, err := f.Cursor.posicaoFixada()
	if err != nil {
		return nil, err
	}
	p := db.ListarConversasParams{SoFavoritas: f.SoFavoritas, SoEsperando: f.SoEsperando, Arquivadas: f.Arquivadas, CursorFixada: fixada,
		TenantID: tenantID, Canal: textoOuNulo(f.Canal), SoNaoLidas: f.SoNaoLidas, Busca: t.texto, Digitos: t.digitos,
		Numero: f.Numero, Etiquetas: etiquetasOuNulo(f.Etiquetas), ModoOu: f.ModoOu,
		Tipo: textoOuNulo(f.Tipo), ComConsulta: f.ComConsulta, Agente: f.Agente, Janela: janelaSQL(), CursorEm: em, CursorID: id, Limite: n,
	}
	p.Atendimento, p.AssumidaPor = corteDaAba(f)
	linhas, err := q.ListarConversas(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("listar conversas: %w", err)
	}
	return linhas, nil
}

// corteDaAba diz o atendimento ou o dono que a aba exige (spec 012); Todas não corta nada.
func corteDaAba(f Filtro) (atendimento pgtype.Text, assumidaPor pgtype.UUID) {
	switch f.Aba {
	case AbaFila:
		atendimento = pgtype.Text{String: "aguardando_humano", Valid: true}
	case AbaMinhas:
		assumidaPor = f.UsuarioID
	case AbaAutomatico:
		atendimento = pgtype.Text{String: "ia", Valid: true}
	}
	return atendimento, assumidaPor
}

func buscarFila(ctx context.Context, q *db.Queries, tenantID pgtype.UUID, f Filtro, t termos, n int32) ([]db.ListarConversasRow, error) {
	em, id, err := f.Cursor.posicaoCrescente()
	if err != nil {
		return nil, err
	}
	linhas, err := q.ListarFila(ctx, db.ListarFilaParams{SoFavoritas: f.SoFavoritas, SoEsperando: f.SoEsperando, Arquivadas: f.Arquivadas,
		TenantID: tenantID, Canal: textoOuNulo(f.Canal), SoNaoLidas: f.SoNaoLidas, Busca: t.texto, Digitos: t.digitos,
		Numero: f.Numero, Etiquetas: etiquetasOuNulo(f.Etiquetas), ModoOu: f.ModoOu,
		Tipo: textoOuNulo(f.Tipo), ComConsulta: f.ComConsulta, Agente: f.Agente, Janela: janelaSQL(), CursorEm: em, CursorID: id, Limite: n,
	})
	if err != nil {
		return nil, fmt.Errorf("listar fila: %w", err)
	}
	convertidas := make([]db.ListarConversasRow, len(linhas))
	for i, l := range linhas {
		convertidas[i] = db.ListarConversasRow(l) // as duas queries devolvem as mesmas colunas
	}
	return convertidas, nil
}

// textoOuNulo: texto vazio não filtra.
func textoOuNulo(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

// etiquetasOuNulo: sem etiqueta escolhida, o filtro vai nulo e não corta nada.
func etiquetasOuNulo(es []string) []string {
	if len(es) == 0 {
		return nil
	}
	return es
}

// cursorDaAba marca a posição pela coluna que ordena a aba.
func cursorDaAba(f Filtro, ultima Resumo) Cursor {
	if f.Parada { // a lista das paradas só traz conversas com Parada
		return novoCursorParada(ultima.Parada.Faixa == FaixaCritica, ultima.Parada.Desde, ultima.ID)
	}
	if f.Aba == AbaFila {
		return novoCursor(ultima.AguardandoDesde, ultima.ID)
	}
	return novoCursorParada(ultima.Fixada, ultima.UltimaMensagemEm, ultima.ID) // mesmo formato: (fixada, horário, id)
}

func resumoDe(l db.ListarConversasRow) Resumo {
	return Resumo{
		ID: l.ID, Canal: l.Canal, Previa: l.Previa, NaoLidas: l.NaoLidas,
		UltimaMensagemEm: l.UltimaMensagemEm.Time, ContatoID: l.ContatoID,
		ContatoNome: l.ContatoNome, ContatoIDExterno: l.ContatoIDExterno, ContatoCPFFinal: l.ContatoCpfFinal.String,
		Atendimento: l.Atendimento, Motivo: l.Motivo.String,
		AguardandoDesde: l.AguardandoDesde.Time, AssumidaPor: l.AssumidaPor, JanelaAbertaAte: l.JanelaAbertaAte.Time,
		ClienteBloqueado: l.ClienteBloqueado, Origem: l.Origem.String,
		Etiquetas: semNil(l.Etiquetas), CanalWhatsappID: l.CanalWhatsappID,
		TipoContato: l.TipoContato, Parada: paradaDe(l.ParadaFaixa, l.ParadaMotivo, l.UltimaRealDirecao, l.ParadaDesde),
		AgenteID: l.AgenteID, AgenteNome: l.AgenteNome.String,
		Marcas: Marcas{Fixada: l.Fixada, Favorita: l.Favorita, Silenciada: l.Silenciada, SilenciadaAte: horaOuNil(l.SilenciadaAte), Arquivada: l.Arquivada, NaoLida: l.MarcadaNaoLida},
	}
}
