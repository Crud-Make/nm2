package caco

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// VozAoVivo é a conversa por voz em tempo real com o Caco (spec 081): o navegador fala direto com a OpenAI pela chave
// efêmera e chama as ferramentas por aqui. Escrita só por propor_acao e, depois do sim falado, confirmar_acao.
type VozAoVivo struct {
	Persona   string // equipe.ContextoInterno
	Nomes     func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)
	Conversa  func(ctx context.Context, quem sessao.Identidade) (string, error)
	Falas     func(ctx context.Context, quem sessao.Identidade, conversa string, desde time.Time) ([]fala.FalaDaSessao, error) // em ordem
	Memorias  func(ctx context.Context, a Alvo, assunto string) ([]string, error)
	Acervo    func(ctx context.Context, quem sessao.Identidade, pergunta string) (string, error)
	Lei       func(ctx context.Context, pergunta, norma, artigo string) (string, error)
	Chave     func(ctx context.Context, instrucoes string, fs []fala.FerramentaAoVivo) (fala.ChaveAoVivo, error)
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Leituras  []Leitura // Operação, Processos e Drive, as mesmas do Caco de texto
	Acoes     map[string]AcaoDeVoz
	Propostas *Propostas
	// Portao é o teto de autonomia e a suspensão do Caco no tenant (spec 092); nil vale teto 2, não suspenso.
	Portao func(ctx context.Context, tenant pgtype.UUID) *equipe.Portao
	// Registrar grava cada ferramenta que rodou ou foi negada (spec 092, regra 4); nil não grava.
	Registrar func(ctx context.Context, quem sessao.Identidade, r equipe.Registro)
}

// Leitura é um grupo de ferramentas de leitura de outro agente, liberado a partir de um papel.
type Leitura struct {
	Papel       sessao.Papel
	Ferramentas []ia.Ferramenta
	Executar    func(ctx context.Context, quem sessao.Identidade, nome string, entrada json.RawMessage) (ia.Resultado, bool)
}

const (
	prazoFerramenta = 8 * time.Second
	maxResultado    = 3000 // runas: a fala volta rápido
	naoConsegui     = "Não consegui consultar agora. Diga isso, sem inventar."
)

// ferramentas é o que a sessão declara para o papel de quem abre: o acervo e o Drive exigem Gestor (PR #632).
func (v VozAoVivo) ferramentas(p sessao.Papel) []fala.FerramentaAoVivo {
	fs := make([]fala.FerramentaAoVivo, 0, len(FerramentasAoVivo))
	for _, f := range FerramentasAoVivo {
		if f.Nome != "buscar_acervo" || p.Alcanca(sessao.Gestor) {
			fs = append(fs, f)
		}
	}
	for _, l := range v.Leituras {
		if !p.Alcanca(l.Papel) {
			continue
		}
		for _, f := range l.Ferramentas {
			var esq map[string]any
			_ = json.Unmarshal(f.Esquema, &esq) // esquemas fixos do código
			fs = append(fs, fala.FerramentaAoVivo{Tipo: "function", Nome: f.Nome, Descricao: f.Descricao, Parametros: esq})
		}
	}
	return append(fs, v.ferramentasDeAcao(p)...)
}

// ErrSemVozAoVivo vira 503: Caco suspenso, teto do mês, chave ausente ou OpenAI fora do ar.
var ErrSemVozAoVivo = errors.New("voz ao vivo indisponível")

// ErrFerramentaDesconhecida vira 422.
var ErrFerramentaDesconhecida = errors.New("ferramenta desconhecida")

const maxMemoriasVoz = 40

// FerramentasAoVivo são as leituras que a sessão declara; os nomes batem com Executar.
var FerramentasAoVivo = []fala.FerramentaAoVivo{
	{Tipo: "function", Nome: "buscar_acervo", Descricao: "Busca no acervo e na base de conhecimento do escritório (e na legislação, se ligada). Use para pergunta jurídica ou sobre documento.",
		Parametros: map[string]any{"type": "object", "properties": map[string]any{"pergunta": map[string]any{"type": "string"}}, "required": []string{"pergunta"}}},
	{Tipo: "function", Nome: "buscar_lei", Descricao: "Busca artigos de lei na base de legislação do escritório (CF, CC, CPC, CLT etc.). Chame antes de afirmar qualquer coisa de lei. Em pergunta, passe só as palavras-chave do assunto, como a lei as escreve, nunca a frase inteira da pessoa. Passe norma (ex.: CLT, Lei 8.245/91) e artigo (ex.: 477) sempre que souber.",
		Parametros: map[string]any{"type": "object", "properties": map[string]any{"pergunta": map[string]any{"type": "string"}, "norma": map[string]any{"type": "string"}, "artigo": map[string]any{"type": "string"}}, "required": []string{"pergunta"}}},
	{Tipo: "function", Nome: "memorias", Descricao: "O que você lembra desta pessoa, do escritório e de um cliente (pendências, combinados, preferências, decisões), com a data. Use para 'o que decidimos sobre...'. Passe em assunto o que procura e, se for sobre um cliente, o nome completo dele.",
		Parametros: map[string]any{"type": "object", "properties": map[string]any{"assunto": map[string]any{"type": "string"}}}},
}

// Sessao é o que a tela recebe para abrir a conversa ao vivo.
type Sessao struct {
	ClientSecret string    `json:"clientSecret"`
	ExpiraEm     time.Time `json:"expiraEm"`
	Modelo       string    `json:"modelo"`
	ConversaID   string    `json:"conversaId"`
}

// AbrirSessao monta a persona com o nome da pessoa e as memórias e pede a chave efêmera (fora de transação).
func (v VozAoVivo) AbrirSessao(ctx context.Context, quem sessao.Identidade) (Sessao, error) {
	if v.Estourado(ctx, quem.TenantID) {
		return Sessao{}, fmt.Errorf("%w: teto de IA do mês", ErrSemVozAoVivo)
	}
	if v.Portao != nil && v.Portao(ctx, quem.TenantID).Suspenso {
		return Sessao{}, fmt.Errorf("%w: Caco suspenso", ErrSemVozAoVivo)
	}
	conversa, err := v.Conversa(ctx, quem)
	if err != nil {
		return Sessao{}, fmt.Errorf("conversa do agente para a voz: %w", err)
	}
	var b strings.Builder
	b.WriteString(v.Persona)
	b.WriteString("## Conversa por voz\nVocê está conversando por voz, ao vivo, com alguém do escritório (não chame pelo nome da conta). Fale curto e natural, " +
		"como numa conversa; sem listas nem markdown. Pode ser interrompido: pare e escute. Para dado do escritório, use as " +
		"ferramentas; nunca invente prazo, número ou lei. Antes de afirmar qualquer coisa de lei, chame buscar_lei e responda só com o que ela trouxer, citando a norma e o artigo; se ela não achar, diga que não achou na base e não chute artigo, número nem prazo. " + regraDaOperacao + regraSoNoChat + v.regraDeEscrita() +
		"Antes de chamar qualquer ferramenta, diga uma frase curta como \"deixa eu ver aqui…\" e só então chame. Se a ferramenta não achar, diga que não achou.\n\n" + equipe.RegraSituacao + "\n\n" + equipe.RegraDoParcial + "\n\n" + ia.InstrucaoConteudo + "\n" + v.agoraEQuem(ctx, quem))
	ms, err := v.Memorias(ctx, Alvo{Tenant: quem.TenantID, Responsavel: quem.UsuarioID, Papel: quem.Papel}, "")
	if err != nil {
		slog.WarnContext(ctx, "caco.voz_ao_vivo.memorias", "tenant_id", quem.TenantID.String(), "erro", err)
	}
	if len(ms) > 0 {
		b.WriteString("\n## O que você lembra (documento oficial vale mais que a memória: na contradição, use o documento e avise)\n- " + strings.Join(ms, "\n- ") + "\n")
	}
	k, err := v.Chave(ctx, b.String(), v.ferramentas(quem.Papel))
	if err != nil {
		return Sessao{}, fmt.Errorf("%w: %w", ErrSemVozAoVivo, err)
	}
	return Sessao{ClientSecret: k.Valor, ExpiraEm: k.Expira, Modelo: fala.ModeloAoVivo, ConversaID: conversa}, nil
}

const regraDaOperacao = "Para saber como está o escritório (quem espera atendimento, tarefas atrasadas, processos que pedem atenção, quem responde por algo, o que é para hoje, riscos, pendências das pastas da Controladoria, documentos que faltam, próximas audiências, quantos e quais clientes, processos e tarefas e com quem estão), " +
	"chame ver_operacao: diga o total de cada parte como veio, sem contar a lista, e de quem é a visão; não leia link em voz alta; o que vier em naoResponderam você diz que não conseguiu ler, nunca que é zero. "

func (v VozAoVivo) regraDeEscrita() string {
	if len(v.Acoes) == 0 {
		return "Você só consulta: não cria, altera nem envia nada nesta conversa. "
	}
	return "Para criar prazo, tarefa, pendência ou pedir minuta, chame propor_acao; ela não grava nada. Leia sempre de volta, em voz alta, " +
		"o que vai fazer (o resumo que ela devolver) e pergunte se confirma. Só chame confirmar_acao com o id depois que a pessoa disser sim; " +
		"se disser não ou mudar algo, não confirme e proponha de novo. Nunca diga que fez antes de confirmar_acao responder. Fora disso, não altera nem envia nada. "
}

// Executar roda uma ferramenta de leitura no tenant de quem pediu, com prazo, e devolve o texto cortado para o modelo.
func (v VozAoVivo) Executar(ctx context.Context, quem sessao.Identidade, nome string, args map[string]any) (string, error) {
	ctx, cancelar := context.WithTimeout(ctx, prazoFerramenta)
	defer cancelar()
	r, err := v.executar(ctx, quem, nome, args)
	if err == nil && ctx.Err() != nil {
		return naoConsegui, nil
	}
	return Cortar(r, maxResultado), err
}

func (v VozAoVivo) executar(ctx context.Context, quem sessao.Identidade, nome string, args map[string]any) (string, error) {
	if v.Registrar != nil {
		ctx = equipe.ComRegistro(ctx, func(ctx context.Context, r equipe.Registro) { v.Registrar(ctx, quem, r) })
	}
	for _, f := range v.ferramentas(quem.Papel) {
		if f.Nome != nome {
			continue
		}
		if v.Portao != nil {
			pt := v.Portao(ctx, quem.TenantID)
			if pt.Suspenso {
				equipe.Negar(ctx, nome, equipe.MotivoSuspenso, nil)
				return "O Caco está suspenso pela administração; diga isso e não faça nada.", nil
			}
			ctx = equipe.ComPortao(ctx, pt)
		}
		// confirmar_acao é o aceite humano dito em voz depois de ouvir o resumo: o mesmo papel do clique no cartão.
		if nome != "confirmar_acao" && !equipe.Permite(ctx, nome, v.nivel(nome)) {
			equipe.Negar(ctx, nome, equipe.MotivoNivelBloqueado, nil)
			return "Isso eu não posso fazer: está acima do que o escritório liberou para o Caco. Ofereça uma proposta.", nil
		}
		return v.executarPermitida(ctx, quem, nome, args)
	}
	return "", ErrFerramentaDesconhecida
}

// nivel é o nível da ferramenta da voz: as leituras fixas 1, propor_acao 2 e as leituras de outro agente o da definição.
func (v VozAoVivo) nivel(nome string) int {
	if nome == "propor_acao" {
		return equipe.NivelAssistente
	}
	for _, f := range FerramentasAoVivo {
		if f.Nome == nome {
			return equipe.NivelConsultivo
		}
	}
	for _, l := range v.Leituras {
		for _, f := range l.Ferramentas {
			if f.Nome == nome {
				return f.Nivel
			}
		}
	}
	return 0
}

func (v VozAoVivo) executarPermitida(ctx context.Context, quem sessao.Identidade, nome string, args map[string]any) (string, error) {
	a := Alvo{Tenant: quem.TenantID, Responsavel: quem.UsuarioID, Papel: quem.Papel}
	switch nome {
	case "buscar_acervo":
		p, _ := args["pergunta"].(string)
		if strings.TrimSpace(p) == "" {
			return "Diga o que buscar.", nil
		}
		return v.Acervo(ctx, quem, p)
	case "buscar_lei":
		p, _ := args["pergunta"].(string)
		n, _ := args["norma"].(string)
		art, _ := args["artigo"].(string)
		if strings.TrimSpace(p+n) == "" {
			return "Diga a lei ou o artigo a buscar.", nil
		}
		return v.Lei(ctx, strings.TrimSpace(p), strings.TrimSpace(n), strings.TrimSpace(art))
	case "propor_acao":
		return v.propor(ctx, quem, args)
	case "confirmar_acao":
		id, _ := args["id"].(string)
		return v.Propostas.confirmar(ctx, quem, id, time.Now(), v.ouviuOSim), nil
	case "memorias":
		assunto, _ := args["assunto"].(string)
		ms, err := v.Memorias(ctx, a, assunto)
		if len(ms) == 0 {
			return "Nada guardado.", err
		}
		return "- " + strings.Join(ms, "\n- "), err
	}
	entrada, _ := json.Marshal(args) // veio de JSON
	for _, l := range v.Leituras {
		if r, ok := l.Executar(ctx, quem, nome, entrada); ok {
			if r.Erro && ctx.Err() != nil {
				return naoConsegui, nil
			}
			return r.Conteudo, nil
		}
	}
	return "", ErrFerramentaDesconhecida
}

// Rotas entrega POST /v1/caco/voz/sessao (10/min) e POST /v1/caco/voz/ferramenta (60/min), com sessão e papel.
func (v VozAoVivo) Rotas(val sessao.Validador) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/caco/voz/sessao", Handler: sessao.Proteger(val, sessao.Atendente, limite.Novo(10, time.Minute), v.sessaoHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/caco/voz/ferramenta", Handler: sessao.LimitarCorpo(1<<16, sessao.Proteger(val, sessao.Atendente, limite.Novo(60, time.Minute), v.ferramentaHTTP))},
	}
}

func (v VozAoVivo) sessaoHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	if limiteVozAtingido(w, r, quem.TenantID) {
		return
	}
	s, err := v.AbrirSessao(r.Context(), quem)
	if errors.Is(err, ErrSemVozAoVivo) {
		slog.WarnContext(r.Context(), "caco.voz_ao_vivo.sessao", "tenant_id", quem.TenantID.String(), "erro", err)
		sessao.Problema(w, http.StatusServiceUnavailable, "Voz ao vivo indisponível agora")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "caco.voz_ao_vivo.sessao", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "Erro interno")
		return
	}
	responderJSON(w, http.StatusCreated, s)
}

func (v VozAoVivo) ferramentaHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	var corpo struct {
		Nome       string         `json:"nome"`
		Argumentos map[string]any `json:"argumentos"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&corpo) != nil {
		sessao.Problema(w, http.StatusBadRequest, "Corpo inválido")
		return
	}
	res, err := v.Executar(r.Context(), quem, corpo.Nome, corpo.Argumentos)
	if errors.Is(err, ErrFerramentaDesconhecida) {
		sessao.Problema(w, http.StatusUnprocessableEntity, "Ferramenta desconhecida")
		return
	}
	if err != nil {
		slog.WarnContext(r.Context(), "caco.voz_ao_vivo.ferramenta", "tenant_id", quem.TenantID.String(), "ferramenta", corpo.Nome, "erro", err)
		res = "Não consegui consultar agora."
	}
	responderJSON(w, http.StatusOK, map[string]string{"resultado": res})
}

func responderJSON(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo) // cliente que já foi embora
}
