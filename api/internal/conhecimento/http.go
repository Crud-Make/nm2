package conhecimento

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Erros que viram status na rota; o resto é 500 sem detalhe.
var (
	ErrNaoEncontrada = errors.New("conhecimento: fonte não encontrada")
	errNomeRepetido  = errors.New("conhecimento: já existe fonte ativa com esse nome")
	errFAQVazio      = errors.New("conhecimento: FAQ sem nenhum par pergunta e resposta")
	errArquivada     = errors.New("conhecimento: fonte arquivada")
	errTextoArquivo  = errors.New("conhecimento: documento enviado como arquivo não troca texto")
	errImportada     = errors.New("conhecimento: fonte importada é só leitura")
	errFonteInterna  = errors.New("conhecimento: material interno não vai para agente de atendimento")
	errFonteInvalida = errors.New("conhecimento: fonte de outro escritório, arquivada ou inexistente")
	errPapel         = errors.New("conhecimento: papel inválido")
)

// Fonte é o schema FonteConhecimento do contrato; texto e trechos não saem na API.
type Fonte struct {
	ID              string     `json:"id"`
	Nome            string     `json:"nome"`
	Tipo            string     `json:"tipo"`
	Estado          string     `json:"estado"`
	Motivo          string     `json:"motivo,omitempty"`
	Trechos         int32      `json:"trechos"`
	NomeArquivo     string     `json:"nomeArquivo,omitempty"`
	IndexadaEm      *time.Time `json:"indexadaEm,omitempty"`
	CriadaEm        time.Time  `json:"criadaEm"`
	AtualizadaEm    time.Time  `json:"atualizadaEm"`
	RestritaDirecao bool       `json:"restritaDirecao"`
	Areas           []string   `json:"areas"`
	Situacao        string     `json:"situacao"`                  // a que vale hoje
	SituacaoMarcada string     `json:"situacaoMarcada,omitempty"` // a marca da direção; vazia, a automática
	ValeAte         string     `json:"valeAte,omitempty"`
}

// comMarca põe a situação de hoje, a marca da direção e a data dela.
func (f Fonte) comMarca(atual string, marca pgtype.Text, valeAte pgtype.Date) Fonte {
	f.Situacao, f.SituacaoMarcada = atual, marca.String
	if valeAte.Valid {
		f.ValeAte = valeAte.Time.Format(formatoData)
	}
	return f
}

// lerJSON decodifica sem campo desconhecido; corpo grande dá 413, inválido 400.
func lerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return false
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return false
	}
	return true
}

// idDoCaminho: id que não é uuid não existe, então 404 como o de outro tenant.
func idDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return id, false
	}
	return id, true
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo) // cliente que caiu não tem a quem avisar
}

// recusar responde 422 com a frase que a tela mostra.
func recusar(w http.ResponseWriter, detalhe string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusUnprocessableEntity)
	_ = json.NewEncoder(w).Encode(map[string]any{"status": http.StatusUnprocessableEntity, "title": "Não deu para salvar", "detail": detalhe})
}

// falhar traduz o erro do caso de uso no status do contrato.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if rec, ok := errors.AsType[*recusaArquivo](err); ok {
		recusar(w, rec.detalhe)
		return
	}
	switch {
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
	case errors.Is(err, errNomeRepetido):
		sessao.Problema(w, http.StatusConflict, "Ja existe um material com esse nome")
	case errors.Is(err, errJaDecidida):
		sessao.Problema(w, http.StatusConflict, "Esta proposta já foi decidida")
	case errors.Is(err, errSubstituidoFoi):
		sessao.Problema(w, http.StatusConflict, "O que seria substituído já não vale; abra a proposta de novo")
	case errors.Is(err, errCitaCaso):
		recusar(w, "O texto cita cliente, processo ou tarefa restrita. Tire isso para valer para todo o escritório.")
	case errors.Is(err, errArquivada):
		sessao.Problema(w, http.StatusConflict, "Material arquivado")
	case errors.Is(err, errImportada):
		sessao.Problema(w, http.StatusConflict, "Material importado (Drive, ClickUp ou pasta do cliente): só leitura")
	case errors.Is(err, errTextoArquivo):
		sessao.Problema(w, http.StatusConflict, "Documento enviado como arquivo: envie o arquivo novo")
	case errors.Is(err, errFAQVazio):
		recusar(w, "Nenhum par encontrado. Escreva cada item como ## Pergunta: ... e, na linha seguinte, ## Resposta: ...")
	case errors.Is(err, errFonteInterna):
		sessao.Problema(w, http.StatusConflict, "Material interno do escritório não pode ser ligado a agente de atendimento")
	case errors.Is(err, errFonteInvalida):
		recusar(w, "Algum material escolhido não existe mais ou foi arquivado.")
	case errors.Is(err, errPapel):
		sessao.Problema(w, http.StatusBadRequest, "papel invalido")
	case errors.Is(err, ErrSemChave):
		sessao.Problema(w, http.StatusServiceUnavailable, "A busca no material ainda nao foi configurada no servidor")
	case errors.Is(err, errProvedorFora):
		sessao.Problema(w, http.StatusServiceUnavailable, "Busca indisponivel agora; tente de novo em instantes")
	default:
		slog.ErrorContext(r.Context(), "conhecimento: "+onde, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

// MotivoDaRecusa é a frase para a pessoa quando o envio não entrou por culpa do arquivo
// (tipo não aceito); false nos demais erros. Nome repetido não recusa: vira nova versão (versionar.go).
func MotivoDaRecusa(err error) (string, bool) {
	if r, ok := errors.AsType[*recusaArquivo](err); ok {
		return r.detalhe, true
	}
	return "", false
}
