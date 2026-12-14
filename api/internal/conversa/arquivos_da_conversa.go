package conversa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// paginasDeArquivos: 5 páginas de 100 = as 500 mensagens mais recentes.
// shortcut: conversa com mais de 500 mensagens não mostra arquivos mais antigos; passar a query própria se fizer falta.
const paginasDeArquivos = 5

// tiposDaAba diz que tipos de mensagem do contrato entram em cada aba do painel (NM ONE PainelInfoConversa).
var tiposDaAba = map[string]map[string]bool{
	"arquivo":   {"imagem": true, "video": true, "audio": true},
	"documento": {"documento": true},
}

var reURL = regexp.MustCompile(`https?://[^\s<>"]+`)

type arquivoJSON struct {
	MensagemID string     `json:"mensagemId"`
	Tipo       string     `json:"tipo"`
	Direcao    string     `json:"direcao"`
	EnviadaEm  time.Time  `json:"enviadaEm"`
	URL        string     `json:"url,omitempty"`
	Midia      *midiaJSON `json:"midia,omitempty"`
}

// linksDe tira as URLs do texto, sem a pontuação que fecha a frase.
func linksDe(texto string) []string {
	achadas := reURL.FindAllString(texto, -1)
	for i, u := range achadas {
		achadas[i] = strings.TrimRight(u, ".,;:!?)]}'")
	}
	return achadas
}

// ArquivosDaConversa lista, da mais recente para trás, o que a aba pede: mídia (arquivo), documento ou link no texto.
func (m *Modulo) ArquivosDaConversa(ctx context.Context, tenant, conversa pgtype.UUID, aba string) ([]arquivoJSON, error) {
	var msgs []Item
	var cursor Cursor
	for range paginasDeArquivos {
		p, err := ListarMensagens(ctx, m.pool, tenant, conversa, cursor, 100)
		if err != nil {
			return nil, err
		}
		msgs = append(msgs, p.Mensagens...)
		if p.Anterior == "" {
			break
		}
		cursor = p.Anterior
	}
	midias, err := m.midias.DasMensagens(ctx, tenant, idsDe(msgs))
	if err != nil {
		return nil, fmt.Errorf("mídias das mensagens: %w", err)
	}
	itens := []arquivoJSON{}
	for _, msg := range msgs {
		j := msg.paraJSON(nil, midias)
		base := arquivoJSON{MensagemID: j.ID, Tipo: j.Tipo, Direcao: j.Direcao, EnviadaEm: j.EnviadaEm}
		if aba == "link" {
			for _, u := range linksDe(j.Texto) {
				l := base
				l.Tipo, l.URL = "link", u
				itens = append(itens, l)
			}
			continue
		}
		if tiposDaAba[aba][j.Tipo] && j.Midia != nil {
			base.Midia = j.Midia
			itens = append(itens, base)
		}
	}
	return itens, nil
}

// arquivos é o GET /v1/conversas/{id}/arquivos?tipo=arquivo|link|documento.
func (m *Modulo) arquivos(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	aba := r.URL.Query().Get("tipo")
	tenant, _ := sessao.TenantID(r.Context())
	if aba != "link" && tiposDaAba[aba] == nil {
		// conversa de outro tenant é 404 antes de olhar o filtro
		if _, err := AtendimentoDe(r.Context(), m.pool, tenant, id); errors.Is(err, ErrNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
			return
		}
		sessao.Problema(w, http.StatusBadRequest, "tipo invalido")
		return
	}
	itens, err := m.ArquivosDaConversa(r.Context(), tenant, id, aba)
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
		return
	}
	if err != nil {
		falhar(w, r, "arquivos da conversa", err)
		return
	}
	responder(w, http.StatusOK, map[string][]arquivoJSON{"itens": itens})
}
