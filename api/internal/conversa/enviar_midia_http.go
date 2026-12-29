package conversa

import (
	"errors"
	"net/http"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// memoriaDoForm: acima disso o multipart vai para arquivo temporário, apagado no fim do pedido.
const memoriaDoForm = 8 << 20

// enviarMidia é o POST /v1/conversas/{id}/mensagens/midia (multipart: arquivo, chaveIdempotencia, legenda, voz).
func (m *Modulo) enviarMidia(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	// A conversa vem antes do corpo: ninguém sobe 100 MB para uma conversa que não é do escritório.
	c, err := VerConversa(r.Context(), m.pool, quem.TenantID, id)
	if err != nil {
		m.responderConversa(w, r, c, err)
		return
	}
	p := Pedido{TenantID: quem.TenantID, ConversaID: id, UsuarioID: quem.UsuarioID}
	pronta, ok := m.lerArquivo(w, r, c.Canal, &p)
	if !ok {
		return
	}
	defer pronta.Arquivo.Fechar() // o que virou mídia já tem nome definitivo; o resto some
	p.Midia = &pronta
	m.responderEnvio(w, r, p)
}

// lerArquivo lê o form, preenche chave, legenda e voz do pedido e prepara o arquivo para o canal.
func (m *Modulo) lerArquivo(w http.ResponseWriter, r *http.Request, canal string, p *Pedido) (midia.Pronta, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, corpoMaxMidia)
	err := r.ParseMultipartForm(memoriaDoForm)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return midia.Pronta{}, false
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll() //nolint:errcheck // temporário que sobrar o sistema limpa
	}
	arquivo, cab, errArquivo := r.FormFile("arquivo")
	if err != nil || errArquivo != nil || p.Chave.Scan(r.FormValue("chaveIdempotencia")) != nil {
		sessao.Problema(w, http.StatusBadRequest, "arquivo e chaveIdempotencia obrigatorios")
		return midia.Pronta{}, false
	}
	defer arquivo.Close() //nolint:errcheck // só leitura
	p.Legenda, p.Voz = r.FormValue("legenda"), r.FormValue("voz") == "true"
	p.ConfirmarBloqueado = r.FormValue("confirmarBloqueado") == "true"
	pronta, err := m.midias.Preparar(r.Context(), p.TenantID, canal, arquivo, cab.Filename, p.Voz)
	if recusa, ok := errors.AsType[*midia.RecusadaError](err); ok {
		recusar(w, "Arquivo não aceito", recusa.Motivo)
		return midia.Pronta{}, false
	}
	if errors.Is(err, midia.ErrConversao) {
		recusar(w, "Não deu para converter o áudio", "grave de novo ou envie como arquivo")
		return midia.Pronta{}, false
	}
	if err != nil {
		falhar(w, r, "preparar mídia", err)
		return midia.Pronta{}, false
	}
	return pronta, true
}

// recusar responde 422 com o motivo que a tela mostra.
func recusar(w http.ResponseWriter, titulo, detalhe string) {
	escrever(w, http.StatusUnprocessableEntity, "application/problem+json",
		map[string]any{"status": http.StatusUnprocessableEntity, "title": titulo, "detail": detalhe})
}
