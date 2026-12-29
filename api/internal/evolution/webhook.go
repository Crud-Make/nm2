package evolution

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/evolution/internal/db"
	"github.com/Crud-Make/nm2/api/internal/midia"
)

// corpoMax: o webhook vai sem base64 da mídia, então 1 MB sobra.
const corpoMax = 1 << 20

// receber recusa o corpo acima do x-limites (413), valida o segredo do caminho (401 sem gravar) e aplica o evento na hora: nada aqui chama fora.
func (m *Modulo) receber(fila *river.Client[pgx.Tx]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		corpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, corpoMax))
		if err != nil {
			http.Error(w, "corpo grande demais", http.StatusRequestEntityTooLarge)
			return
		}
		inst, err := db.New(m.pool).InstanciaDoSegredo(r.Context(), r.PathValue("segredo"))
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "segredo inválido", http.StatusUnauthorized)
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "webhook evolution: instância", "erro", err)
			http.Error(w, "erro interno", http.StatusInternalServerError)
			return
		}
		if err := m.aplicar(r.Context(), fila, inst.TenantID, corpo); err != nil {
			slog.ErrorContext(r.Context(), "webhook evolution", "erro", err)
			http.Error(w, "erro interno", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func (m *Modulo) aplicar(ctx context.Context, fila *river.Client[pgx.Tx], tenantID pgtype.UUID, corpo []byte) error {
	var n notificacao
	if json.Unmarshal(corpo, &n) != nil {
		slog.WarnContext(ctx, "webhook evolution ignorado: corpo ilegível")
		return nil
	}
	switch n.Event {
	case "connection.update":
		var e estadoConexao
		if json.Unmarshal(n.Data, &e) != nil {
			return nil
		}
		if novo, ok := estados[e.State]; ok {
			if err := db.New(m.pool).GravarEstado(ctx, db.GravarEstadoParams{Estado: novo, TenantID: tenantID}); err != nil {
				return fmt.Errorf("gravar estado: %w", err)
			}
		}
	case "messages.upsert":
		var msg mensagemEvo
		if json.Unmarshal(n.Data, &msg) != nil || !msg.individual() {
			return nil
		}
		if msg.Key.FromMe {
			return m.usoDoCelular(ctx, tenantID, msg)
		}
		return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error { return registrar(ctx, tx, fila, tenantID, msg) })
	}
	return nil
}

// registrar usa o contato do WhatsApp pelo telefone: o mesmo cliente da Meta é o mesmo contato.
func registrar(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], tenantID pgtype.UUID, msg mensagemEvo) error {
	fone := telefone(msg.Key.RemoteJid)
	contatoID, err := contato.Garantir(ctx, tx, contato.Dados{TenantID: tenantID, Canal: "whatsapp", IDExterno: fone, Nome: msg.PushName})
	if err != nil {
		return err
	}
	tipo, md := msg.Message.tipo()
	texto := msg.Message.texto()
	if md != nil {
		texto = md.Caption
	}
	conteudo, _ := json.Marshal(map[string]string{"text": texto}) // mapa de string sempre codifica
	dados := conversa.Mensagem{
		TenantID: tenantID, ContatoID: contatoID, Canal: canal, IDExterno: msg.Key.ID,
		Tipo: tipo, Previa: conversa.Previa(tipo, texto), Conteudo: conteudo, EnviadaEm: time.Unix(msg.MessageTimestamp, 0).UTC(),
	}
	rec, err := conversa.RegistrarRecebida(ctx, tx, dados)
	if err != nil || !rec.Nova {
		return err
	}
	bloqueou, err := conversa.TratarOptOut(ctx, tx, dados, rec.MensagemID, texto)
	if err != nil {
		return err
	}
	if bloqueou {
		if err := agente.CancelarPorOptOut(ctx, tx, tenantID, rec.ConversaID); err != nil {
			return err
		}
	}
	if err := agente.PedirTurno(ctx, tx, fila, tenantID, rec.ConversaID); err != nil {
		return err
	}
	if md == nil {
		return nil
	}
	origem, _ := json.Marshal(msg.Key) // a chave é o que o getBase64FromMediaMessage pede
	return midia.Receber(ctx, tx, fila, midia.Recebida{
		TenantID: tenantID, MensagemID: rec.MensagemID, Canal: canal, Origem: string(origem),
		Mime: md.Mimetype, NomeArquivo: md.FileName, Legenda: md.Caption, Voz: md.PTT,
	})
}
