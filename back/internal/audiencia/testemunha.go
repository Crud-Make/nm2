package audiencia

import (
	"errors"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Testemunhas da audiência (spec 033-B, cenários 15 a 18).

const (
	corpoMaxTestemunha = 8192
	corpoMaxContato    = 4096

	tituloTestemunhaNaoEncontrada = "Testemunha não encontrada"
	tituloNomeTestemunha          = "Informe o nome da testemunha"
	tituloStatusTestemunha        = "Status da testemunha inválido"
	tituloFormaParticipacao       = "Forma de participação inválida"

	statusTestemunhaInicial = "nao_contatada"
)

// ErrTestemunhaNaoEncontrada vira 404: inexistente ou de outro escritório (cenário 13).
var ErrTestemunhaNaoEncontrada = errors.New("testemunha não encontrada")

// Listas do contrato; os CHECK da 0096 batem com elas (cenário 16).
var (
	statusTestemunha = map[string]bool{"nao_contatada": true, "contatada": true, "aguardando_confirmacao": true, "confirmada": true, "nao_podera_comparecer": true}
	formasParticipar = map[string]bool{"presencial": true, "videochamada": true, "outro": true}
)

// Testemunha é o schema TestemunhaAudiencia. O CPF só vai para a equipe (nunca log, evento ou agente).
type Testemunha struct {
	ID                string    `json:"id"`
	AudienciaID       string    `json:"audienciaId"`
	Nome              string    `json:"nome"`
	Cpf               string    `json:"cpf,omitempty"`
	Telefone          string    `json:"telefone,omitempty"`
	Endereco          string    `json:"endereco,omitempty"`
	Email             string    `json:"email,omitempty"`
	RelacaoComCliente string    `json:"relacaoComCliente,omitempty"`
	OQueConhece       string    `json:"oQueConhece,omitempty"`
	Disponibilidade   string    `json:"disponibilidade,omitempty"`
	FormaParticipacao string    `json:"formaParticipacao,omitempty"`
	Status            string    `json:"status"`
	Observacoes       string    `json:"observacoes,omitempty"`
	CriadoEm          time.Time `json:"criadoEm"`
}

func testemunha(t db.TestemunhasAudiencium) Testemunha {
	return Testemunha{
		ID: t.ID.String(), AudienciaID: t.AudienciaID.String(), Nome: t.Nome, Cpf: t.Cpf.String,
		Telefone: t.Telefone.String, Endereco: t.Endereco.String, Email: t.Email.String,
		RelacaoComCliente: t.RelacaoComCliente.String, OQueConhece: t.OQueConhece.String,
		Disponibilidade: t.Disponibilidade.String, FormaParticipacao: t.FormaParticipacao.String,
		Status: t.Status, Observacoes: t.Observacoes.String, CriadoEm: t.CriadoEm.Time,
	}
}

// Ficha são os campos editáveis; o mesmo formato serve para criar e para o PATCH.
type Ficha struct {
	Nome, Status                                                          string
	Cpf, Telefone, Endereco, Email, Relacao, OQueConhece, Disponibilidade pgtype.Text
	Forma, Observacoes                                                    pgtype.Text
}

// corpoTestemunha: no POST o ausente fica vazio; no PATCH o ausente fica como está e null limpa.
type corpoTestemunha struct {
	Nome              opcional `json:"nome"`
	Cpf               opcional `json:"cpf"`
	Telefone          opcional `json:"telefone"`
	Endereco          opcional `json:"endereco"`
	Email             opcional `json:"email"`
	RelacaoComCliente opcional `json:"relacaoComCliente"`
	OQueConhece       opcional `json:"oQueConhece"`
	Disponibilidade   opcional `json:"disponibilidade"`
	FormaParticipacao opcional `json:"formaParticipacao"`
	Status            opcional `json:"status"`
	Observacoes       opcional `json:"observacoes"`
}

type campoTexto struct {
	valor   opcional
	destino *pgtype.Text
	maximo  int
	campo   string
}

func (c *corpoTestemunha) textos(f *Ficha) []campoTexto {
	return []campoTexto{{c.Cpf, &f.Cpf, 20, "cpf"}, {c.Telefone, &f.Telefone, 30, "telefone"},
		{c.Endereco, &f.Endereco, 300, "endereco"}, {c.Email, &f.Email, 200, "email"},
		{c.RelacaoComCliente, &f.Relacao, 300, "relacaoComCliente"}, {c.OQueConhece, &f.OQueConhece, 2000, "oQueConhece"},
		{c.Disponibilidade, &f.Disponibilidade, 300, "disponibilidade"}, {c.FormaParticipacao, &f.Forma, 20, "formaParticipacao"},
		{c.Observacoes, &f.Observacoes, 2000, "observacoes"}}
}

// tituloAcimaDoLimite nomeia o campo que passou do limite (422, cenário 33).
func tituloAcimaDoLimite(campo string, maximo int) string {
	return "Campo " + campo + " acima de " + strconv.Itoa(maximo) + " caracteres"
}

// validar devolve o status 422 e o título do erro; o formato (400) e o corpo grande (413) ficam na leitura (cenários 15 e 33).
func (c *corpoTestemunha) validar() (int, string) {
	for _, t := range c.textos(&Ficha{}) {
		if utf8.RuneCountInString(t.valor.texto().String) > t.maximo {
			return http.StatusUnprocessableEntity, tituloAcimaDoLimite(t.campo, t.maximo)
		}
	}
	switch {
	case utf8.RuneCountInString(c.Nome.texto().String) > 200:
		return http.StatusUnprocessableEntity, tituloAcimaDoLimite("nome", 200)
	case c.Nome.presente && !c.Nome.texto().Valid:
		return http.StatusUnprocessableEntity, tituloNomeTestemunha
	case c.Status.presente && (c.Status.valor == nil || !statusTestemunha[*c.Status.valor]):
		return http.StatusUnprocessableEntity, tituloStatusTestemunha
	case c.FormaParticipacao.texto().Valid && !formasParticipar[c.FormaParticipacao.texto().String]:
		return http.StatusUnprocessableEntity, tituloFormaParticipacao
	}
	return 0, ""
}

// aplicar copia para a ficha só o que veio no corpo (já validado).
func (c *corpoTestemunha) aplicar(f *Ficha) {
	for _, t := range c.textos(f) {
		if t.valor.presente {
			*t.destino = t.valor.texto()
		}
	}
	if c.Nome.presente {
		f.Nome = c.Nome.texto().String
	}
	if c.Status.presente {
		f.Status = *c.Status.valor
	}
}

// chaveIdempotencia lê o Idempotency-Key (uuid); inválido responde 400.
func chaveIdempotencia(w http.ResponseWriter, r *http.Request) (pgtype.Text, bool) {
	chave := r.Header.Get("Idempotency-Key")
	if chave == "" {
		return pgtype.Text{}, true
	}
	var u pgtype.UUID
	if u.Scan(chave) != nil {
		sessao.Problema(w, http.StatusBadRequest, tituloChave)
		return pgtype.Text{}, false
	}
	return pgtype.Text{String: u.String(), Valid: true}, true
}
