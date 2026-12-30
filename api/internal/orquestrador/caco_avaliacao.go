package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// motivoMaxAvaliacao é o teto do "o que errou?" (o CHECK do banco é o mesmo).
const motivoMaxAvaliacao = 300

// CacoAvaliacao é o schema CacoAvaliacao do contrato.
type CacoAvaliacao struct {
	MensagemID    string `json:"mensagemId"`
	Nota          int16  `json:"nota"`
	Motivo        string `json:"motivo,omitempty"`
	RespostaCerta string `json:"respostaCerta,omitempty"`
	Destino       string `json:"destino,omitempty"` // só com a resposta certa (spec 113, item 13)
}

// respostaCertaMax é o teto da resposta certa que a pessoa manda no 👎.
const respostaCertaMax = 2000

// Avaliacao guarda o 👍/👎 das respostas do Caco e o que ele aprende com cada um.
type Avaliacao struct {
	pool *pgxpool.Pool
	// leva à base a resposta certa, na transação da avaliação, ou retira a anterior (spec 112); o que ela devolve é o recado
	// a quem já tinha sugerido o mesmo ou à direção, que só sai depois do commit; foi = entrou na base ou na fila
	ensinar func(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, g conhecimento.Sugestao) (foi bool, contar func(), err error)
}

// NovaAvaliacao recebe do cmd/nm o pool e a base de conhecimento; função nil fica desligada.
func NovaAvaliacao(pool *pgxpool.Pool,
	ensinar func(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, g conhecimento.Sugestao) (foi bool, contar func(), err error)) *Avaliacao {
	return &Avaliacao{pool: pool, ensinar: ensinar}
}

// AvaliarResposta grava o 👍/👎 da pessoa numa resposta do Caco e o aprendizado que entra no prompt dele:
// 👎 com motivo ou resposta certa vira memória "correcao"; 👍 vira "acerto" só se a resposta usou ferramenta. Reavaliar troca a anterior.
// Da direção (admin) com resposta certa, a correção é do escritório: memória sem dono e par na FAQ "Correções do Caco";
// menos a que cita um caso, que fica só com quem corrigiu. A avaliação de resposta sobre um cliente é
// memória do cliente, de quem quer que seja, e não vai para a FAQ (spec 108). A de quem não é da direção vira proposta (112).
// Nota, memória e base entram na mesma transação: falhou uma, nada fica.
func (a *Avaliacao) AvaliarResposta(ctx context.Context, quem sessao.Identidade, mensagem pgtype.UUID, nota int16, motivo, certa string) (CacoAvaliacao, error) {
	var dono donoDaAvaliacao
	var foi bool
	var contar func()
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		m, err := q.MensagemDoCacoParaAvaliar(ctx, db.MensagemDoCacoParaAvaliarParams{TenantID: quem.TenantID,
			UsuarioID: quem.UsuarioID, ID: mensagem})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("resposta do Caco para avaliar: %w", err)
		}
		motivo, certa = semSenhaDita(m.Pergunta, motivo, certa)
		if dono, err = donoDaCorrecao(ctx, tx, quem, mensagem, m, motivo, certa); err != nil {
			return err
		}
		if _, err := q.GravarCacoAvaliacao(ctx, db.GravarCacoAvaliacaoParams{TenantID: quem.TenantID, MensagemID: mensagem,
			UsuarioID: quem.UsuarioID, Nota: nota, Motivo: pgtype.Text{String: motivo, Valid: motivo != ""}}); err != nil {
			return fmt.Errorf("gravar avaliação do Caco: %w", err)
		}
		if err := q.EsquecerMemoriasDaAvaliacao(ctx, db.EsquecerMemoriasDaAvaliacaoParams{TenantID: quem.TenantID,
			UsuarioID: quem.UsuarioID, MensagemID: mensagem}); err != nil {
			return fmt.Errorf("trocar aprendizado da avaliação: %w", err)
		}
		foi, contar, err = a.aprender(ctx, tx, quem, mensagem, m, dono, nota, motivo, certa)
		return err
	})
	if err != nil {
		return CacoAvaliacao{}, err
	}
	if contar != nil {
		contar()
	}
	av := CacoAvaliacao{MensagemID: mensagem.String(), Nota: nota, Motivo: motivo, RespostaCerta: certa}
	if certa != "" {
		av.Destino = dono.destino(foi)
	}
	slog.InfoContext(ctx, "caco.avaliado", "tenant_id", quem.TenantID.String(), "nota", nota, "com_motivo", motivo != "", "destino", av.Destino)
	return av, nil
}

// aprender grava a memória da avaliação para o dono dela e leva a resposta certa à base; foi diz se entrou.
func (a *Avaliacao) aprender(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, mensagem pgtype.UUID, m db.MensagemDoCacoParaAvaliarRow, dono donoDaAvaliacao, nota int16, motivo, certa string) (foi bool, contar func(), err error) {
	sugestao, err := sugestaoDe(ctx, tx, quem, mensagem, m, dono, motivo, certa)
	if err != nil {
		return false, nil, err
	}
	sugestao.Disse = m.Texto
	disse := m.Texto
	if dono == (donoDaAvaliacao{}) { // a do escritório todos leem
		disse = sugestao.RespostaDada
	} else if dono.cliente.Valid && quem.Papel.Alcanca(sessao.Admin) { // a do cliente, o atendente dele também (spec 115, item 17)
		if leu, err := leuSoDaDirecao(ctx, tx, quem, m.ConversaID, mensagem, soltas(ctx, tx, quem), comAResposta); err != nil {
			return false, nil, err
		} else if leu {
			disse = ""
		}
	}
	tipo, texto := aprendizado(nota, motivo, certa, m.Pergunta, disse, m.UsouFerramenta)
	var antiga pgtype.UUID
	if nota < 0 && certa != "" && dono.cliente.Valid {
		if antiga, err = antigaDoCliente(ctx, tx, quem, dono.cliente, m.Texto, certa); err != nil {
			return false, nil, err
		}
	}
	if err := lembrarAvaliacao(ctx, db.New(tx), quem, mensagem, dono, antiga, tipo, texto); err != nil || a.ensinar == nil {
		return false, nil, err
	}
	if foi, contar, err = a.ensinar(ctx, tx, quem, sugestao); err != nil {
		return false, nil, fmt.Errorf("levar a avaliação à base: %w", err)
	}
	return foi, contar, nil
}

// donoDaAvaliacao é de quem é a memória da avaliação; nenhum dos dois = do escritório.
type donoDaAvaliacao struct{ usuario, cliente pgtype.UUID }

// destino é para onde foi a resposta certa, como o contrato diz; foi = a base a recebeu.
func (d donoDaAvaliacao) destino(foi bool) string {
	switch {
	case d.cliente.Valid:
		return "cliente"
	case !d.usuario.Valid:
		return "escritorio"
	case foi:
		return "proposta"
	}
	return "pessoa"
}

// donoDaCorrecao diz de quem é o que se aprende: do cliente de que a pergunta ou a correção fala, menos o que pode ter vindo
// de tarefa privada ou, na equipe, de fonte restrita; sem cliente, do escritório quando é resposta certa da direção que não cita um caso; no resto, da pessoa.
func donoDaCorrecao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, mensagem pgtype.UUID, m db.MensagemDoCacoParaAvaliarRow, motivo, certa string) (donoDaAvaliacao, error) {
	pessoa := donoDaAvaliacao{usuario: quem.UsuarioID}
	cliente, citou, err := clienteDe(ctx, tx, quem.TenantID, m.ClienteID, m.Pergunta+"\n"+motivo+"\n"+certa, nil) // o nome curto o chat já anotou
	if err != nil {
		return pessoa, err
	}
	if cliente.Valid {
		privada, err := origemPrivada(ctx, tx, quem.TenantID, m.ConversaID, mensagem, soltas(ctx, tx, quem), comAResposta, m.Pergunta, m.Texto, motivo, certa)
		if !privada && err == nil && !quem.Papel.Alcanca(sessao.Admin) { // a da direção é dele, sem o que o Caco respondeu (aprender)
			privada, err = leuFonteRestrita(ctx, tx, quem, m.ConversaID, mensagem, comAResposta)
		}
		if privada || err != nil {
			return pessoa, err
		}
		return donoDaAvaliacao{cliente: cliente}, nil
	}
	if citou || certa == "" || !quem.Papel.Alcanca(sessao.Admin) {
		return pessoa, nil
	}
	if cita, err := conhecimento.CitaCaso(ctx, tx, quem.TenantID, m.Pergunta, motivo, certa); cita || err != nil {
		return pessoa, err
	}
	return donoDaAvaliacao{}, nil
}

// lembrarAvaliacao grava a memória da avaliação para o dono dela, no lugar da antiga do cliente quando há uma, como o "atualizar" do chat.
func lembrarAvaliacao(ctx context.Context, q *db.Queries, quem sessao.Identidade, mensagem pgtype.UUID, dono donoDaAvaliacao, antiga pgtype.UUID, tipo, texto string) error {
	if tipo == "" {
		return nil
	}
	if antiga.Valid {
		trocou, err := q.SubstituirCacoMemoria(ctx, db.SubstituirCacoMemoriaParams{TenantID: quem.TenantID, ID: antiga, UsuarioID: quem.UsuarioID,
			ClienteID: dono.cliente, Tipo: tipo, Texto: texto, OrigemMensagemID: mensagem})
		if err != nil {
			return fmt.Errorf("trocar a memória do cliente: %w", err)
		}
		if trocou > 0 { // apagada nesse meio-tempo, a correção entra como nova
			return nil
		}
	}
	if _, err := q.InserirCacoMemoria(ctx, db.InserirCacoMemoriaParams{TenantID: quem.TenantID, UsuarioID: dono.usuario, ClienteID: dono.cliente,
		Tipo: tipo, Texto: texto, OrigemMensagemID: mensagem}); err != nil {
		return fmt.Errorf("gravar aprendizado da avaliação: %w", err)
	}
	return nil
}

// EsquecerCorrecoes tira da memória do Caco a resposta certa das avaliações destas mensagens, que já não vale na base (spec 116, item 28).
func EsquecerCorrecoes(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, mensagens []pgtype.UUID) error {
	if err := db.New(tx).EsquecerCorrecoes(ctx, db.EsquecerCorrecoesParams{TenantID: tenant, Mensagens: mensagens}); err != nil {
		return fmt.Errorf("esquecer correções: %w", err)
	}
	return nil
}

// semSenhaDita tira a senha do que a pessoa escreveu no 👎, para tudo o que segue: a nota, a memória e a base (spec 116, item 18).
func semSenhaDita(pergunta, motivo, certa string) (semMotivo, semCerta string) {
	motivo = segredo.TrocarResposta(pergunta, motivo)
	if utf8.RuneCountInString(motivo) > motivoMaxAvaliacao { // a marca pode ser maior que a senha
		motivo = cortar(motivo, motivoMaxAvaliacao-1)
	}
	return motivo, segredo.TrocarResposta(pergunta, certa)
}

// aprendizado monta a memória da avaliação, sem senha (spec 116, item 18); tipo vazio = nada a lembrar. Cabe nos 500 caracteres da
// memória. A senha sai antes dos cortes, que a deixariam pela metade.
func aprendizado(nota int16, motivo, certa, pergunta, resposta string, usouFerramenta bool) (tipo, texto string) {
	resposta, pergunta = segredo.TrocarResposta(pergunta, resposta), segredo.Trocar(pergunta)
	switch {
	case nota < 0 && certa != "":
		return "correcao", cortar(fmt.Sprintf("Errei ao responder %q%s. %sResposta certa: %s",
			cortar(pergunta, 80), euDisse(resposta, 60), motivoDito(motivo), certa), textoMaxMemoria-1)
	case nota < 0 && motivo != "":
		return "correcao", cortar(fmt.Sprintf("Errei ao responder %q%s. O que errou: %s. Não repetir.",
			cortar(pergunta, 80), euDisse(resposta, 80), motivo), textoMaxMemoria-1)
	case nota > 0 && usouFerramenta:
		return "acerto", fmt.Sprintf("Acertei ao responder %q consultando o sistema; repetir o caminho.", cortar(pergunta, 300))
	}
	return "", ""
}

func euDisse(resposta string, n int) string {
	if resposta == "" {
		return ""
	}
	return fmt.Sprintf(" (eu disse: %q)", cortar(resposta, n))
}

func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func motivoDito(motivo string) string {
	if motivo == "" {
		return ""
	}
	return "O que errou: " + cortar(motivo, 100) + ". "
}
