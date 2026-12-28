package conversa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
)

// TextoLongoError vira 422: o texto passou do limite do canal (spec 005, cenário 3).
type TextoLongoError struct{ Limite string }

func (e *TextoLongoError) Error() string { return "texto acima do limite: " + e.Limite }

// validarTexto: WhatsApp conta caracteres (text-messages), Instagram conta bytes (messaging-api-enviar.md:165).
func validarTexto(canal, texto string) error {
	switch {
	case canal == "whatsapp" && utf8.RuneCountInString(texto) > 4096:
		return &TextoLongoError{Limite: "o WhatsApp aceita até 4096 caracteres"}
	case canal == "instagram" && len(texto) > 1000:
		return &TextoLongoError{Limite: "o Instagram aceita até 1000 bytes"}
	}
	return nil
}

// tiposGravados: a coluna tipo guarda o type da Meta, como a 001 grava a recebida.
var tiposGravados = map[string]string{"imagem": "image", "video": "video", "audio": "audio", "documento": "document"}

func tipoGravado(p Pedido) string {
	if p.Midia == nil { // template também: o histórico mostra o texto preenchido, como texto
		return "text"
	}
	return tiposGravados[p.Midia.Tipo]
}

// conteudoDe grava o texto no formato do canal, para o histórico ler igual à recebida (textoDe).
func conteudoDe(canal string, p Pedido) []byte {
	var corpo any = map[string]any{}
	switch {
	case p.Midia != nil:
	case p.Template != nil:
		corpo = map[string]any{"text": map[string]string{"body": p.Texto},
			"template": map[string]string{"name": p.Template.Modelo.Nome, "language": p.Template.Modelo.Idioma}}
	case canal == "whatsapp":
		corpo = map[string]any{"text": map[string]string{"body": p.Texto}}
	default:
		corpo = map[string]string{"text": p.Texto}
	}
	bruto, _ := json.Marshal(corpo) // mapa de string sempre codifica
	return bruto
}

// chamarMeta manda pelo canal e pelo número da conversa ao id externo do contato, sem reformatar (cenário 14).
func (m *Modulo) chamarMeta(ctx context.Context, c Resumo, p Pedido, mensagemID pgtype.UUID) (string, error) {
	enviador, ok := m.enviadores[c.Canal]
	if !ok {
		return "", fmt.Errorf("canal %q sem enviador", c.Canal)
	}
	envio := Envio{Para: c.ContatoIDExterno, Texto: p.Texto, CanalWhatsappID: c.CanalWhatsappID}
	if p.Midia != nil {
		envio.Arquivo = &Arquivo{
			Mime: p.Midia.Mime, Tipo: p.Midia.Tipo, NomeArquivo: p.Midia.NomeArquivo,
			Legenda: p.Legenda, Voz: p.Voz,
		}
		if c.Canal == "instagram" { // Login do Instagram só aceita payload.url (messaging-api-enviar.md:290)
			envio.Arquivo.URL = m.midias.URLPublica(p.TenantID, mensagemID)
		} else {
			dados, err := p.Midia.Arquivo.Ler(midia.MaximoUpload) // o tamanho já passou pelo limite do canal
			if err != nil {
				return "", fmt.Errorf("ler mídia do envio: %w", err)
			}
			envio.Arquivo.Dados = dados
		}
	}
	if p.Template != nil {
		envio.Template = p.Template.paraEnvio()
	}
	inicio := time.Now()
	id, err := enviador.Enviar(ctx, p.TenantID, envio)
	codigo, _ := falha(err)
	logEnvio(ctx, c, p, inicio, codigo, err)
	return id, err
}

// concluir grava o resultado da Meta; o erro 131047 também fecha a janela no banco (cenário 15).
func (m *Modulo) concluir(ctx context.Context, c Resumo, p Pedido, id pgtype.UUID, idExterno string, errMeta error) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if errMeta == nil {
			if err := marcarEnviada(ctx, q, p.TenantID, c.ID, id, idExterno, c.Canal); err != nil {
				return err
			}
			return emitirEnviada(ctx, tx, c, p, id)
		}
		codigo, motivo := falha(errMeta)
		_, err := q.MarcarFalhou(ctx, db.MarcarFalhouParams{
			ErroCodigo: pgtype.Int4{Int32: codigo, Valid: codigo != 0}, ErroMotivo: motivo, TenantID: p.TenantID, ID: id,
		})
		if err != nil {
			return fmt.Errorf("marcar falhou: %w", err)
		}
		if codigo == meta.CodigoJanelaFechada {
			if err := q.FecharJanela(ctx, db.FecharJanelaParams{TenantID: p.TenantID, ID: c.ID}); err != nil {
				return fmt.Errorf("fechar janela: %w", err)
			}
		}
		return avisarConversa(ctx, q, p.TenantID, c.ID, AvisoMensagemAtualizada)
	})
}

// marcarEnviada apaga antes o eco do Instagram que chegou primeiro: a linha que fica é a nossa, com autor.
func marcarEnviada(ctx context.Context, q *db.Queries, tenant, conversaID, id pgtype.UUID, idExterno, canal string) error {
	if _, err := q.ApagarEco(ctx, db.ApagarEcoParams{TenantID: tenant, Canal: canal, IDExterno: idExterno}); err != nil {
		return fmt.Errorf("apagar eco: %w", err)
	}
	if _, err := q.MarcarEnviada(ctx, db.MarcarEnviadaParams{IDExterno: idExterno, TenantID: tenant, ID: id}); err != nil {
		return fmt.Errorf("marcar enviada: %w", err)
	}
	return avisarConversa(ctx, q, tenant, conversaID, AvisoMensagemEnviada)
}

// MotivoCanalSemAcesso é o motivo gravado quando o número perdeu a credencial: não adianta tentar de novo.
const MotivoCanalSemAcesso = "Canal sem credencial da Meta; avise o administrador"

// MotivoSemConfirmacao é o motivo gravado quando o pedido pode ter chegado à Meta: mandar de novo pode duplicar.
const MotivoSemConfirmacao = "A Meta não confirmou o envio e a mensagem pode ter saído; confira a conversa antes de mandar de novo"

// ErrSemConfirmacao é o envio que a Meta recebeu sem dizer se aceitou (resposta sem id ou ilegível).
var ErrSemConfirmacao = errors.New("a Meta não confirmou o envio")

// ErrNaoSaiu é a falha de antes do envio (subir o arquivo): repetir não duplica.
var ErrNaoSaiu = errors.New("a mensagem não chegou a ser enviada")

// falha traduz o erro do envio no código da Meta (0 sem código) e no motivo em português da tela.
func falha(err error) (int32, string) {
	if semConfirmacao(err) {
		return 0, MotivoSemConfirmacao
	}
	if recusa, ok := errors.AsType[*meta.ErroEnvio](err); ok {
		return recusa.Codigo, meta.Motivo(recusa.Codigo)
	}
	switch {
	case err == nil:
		return 0, ""
	case errors.Is(err, meta.ErrSemCredencial):
		return 0, MotivoCanalSemAcesso
	default:
		return 0, "Não deu para falar com a Meta; tente de novo"
	}
}

// semConfirmacao diz se a mensagem pode ter saído sem a Meta confirmar; é certo que não saiu quando a conexão nem abriu.
// shortcut: conexão que não abre dentro do prazo também cai aqui; separar com net/http/httptrace se isso incomodar.
func semConfirmacao(err error) bool {
	if conexao, ok := errors.AsType[*net.OpError](err); ok && conexao.Op == "dial" || errors.Is(err, ErrNaoSaiu) {
		return false
	}
	if recusa, ok := errors.AsType[*meta.ErroEnvio](err); ok {
		return recusa.Codigo == 0 && recusa.Status >= http.StatusInternalServerError
	}
	_, chamada := errors.AsType[*url.Error](err)
	return chamada || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrSemConfirmacao)
}
