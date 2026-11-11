package tarefa

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Eventos da spec 055 (item 4): só ids e o grupo; publicados na transação que muda a tarefa.
var (
	EventoStatusMudou = eventos.Declarar("tarefa.status_mudou.v1")
	EventoMovida      = eventos.Declarar("tarefa.movida.v1")
)

// padraoCor bate com o CHECK da 0125.
var padraoCor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// AvisoClickNM é o tipo do pg_notify que faz a tela invalidar ["clicknm"].
const AvisoClickNM = "clicknm.mudou.v1"

// Grupos fixos do status (spec 055, item 3); a lógica da 045 só enxerga o grupo.
const (
	GrupoNaoIniciado = "nao_iniciado"
	GrupoAtivo       = "ativo"
	GrupoFechado     = "fechado"
)

// statusDoGrupo traduz o grupo para o status da 045.
var statusDoGrupo = map[string]string{GrupoNaoIniciado: "pendente", GrupoAtivo: "em_andamento", GrupoFechado: "concluida"}

// grupoDoStatus é o inverso: a conclusão pela rota da 045 escolhe o primeiro status deste grupo na lista.
var grupoDoStatus = map[string]string{"pendente": GrupoNaoIniciado, "em_andamento": GrupoAtivo, "concluida": GrupoFechado}

// Títulos do 422 do PUT .../status.
const (
	tituloConjuntoStatus  = "Os status precisam de ao menos um não iniciado e um fechado"
	tituloNomeStatus      = "Nome de status repetido ou inválido"
	tituloMapaFaltando    = "Faltou o destino de status com tarefa"
	tituloLimiteAndamento = "Limite de andamento vai de 1 a 999"
)

// EntradaStatus é um status pedido no PUT; ID vazio = novo.
type EntradaStatus struct {
	ID    string `json:"id"`
	Nome  string `json:"nome"`
	Cor   string `json:"cor"`
	Grupo string `json:"grupo"`
	// LimiteAndamento é o limite do quadro (spec 055-D, item 23); nil = sem limite.
	LimiteAndamento *int32 `json:"limiteAndamento,omitempty"`
}

// validarConjunto confere o conjunto de status próprios; devolve o título do 422 ou vazio.
func validarConjunto(itens []EntradaStatus) string {
	nomes := map[string]bool{}
	grupos := map[string]bool{}
	for _, s := range itens {
		nome := strings.ToLower(strings.TrimSpace(s.Nome))
		if nome == "" || utf8.RuneCountInString(s.Nome) > 40 || nomes[nome] {
			return tituloNomeStatus
		}
		if l := s.LimiteAndamento; l != nil && (*l < 1 || *l > 999) {
			return tituloLimiteAndamento
		}
		if _, ok := statusDoGrupo[s.Grupo]; !ok || !padraoCor.MatchString(s.Cor) {
			return tituloConjuntoStatus
		}
		nomes[nome] = true
		grupos[s.Grupo] = true
	}
	if !grupos[GrupoNaoIniciado] || !grupos[GrupoFechado] {
		return tituloConjuntoStatus
	}
	return ""
}

// faltamNoMapa devolve, na ordem dada, os status que saem, têm tarefa e não estão no mapa (422 com os ids).
func faltamNoMapa(saem []string, comTarefa map[string]bool, mapa map[string]string) []string {
	faltam := []string{}
	for _, id := range saem {
		if comTarefa[id] && mapa[id] == "" {
			faltam = append(faltam, id)
		}
	}
	return faltam
}
