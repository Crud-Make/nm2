package gatilho

import "slices"

// Alvo é sobre o que a regra age: a conversa ou a tarefa (spec 055-E0).
type Alvo string

// Alvos de regra e de execução; o nome é o da coluna alvo_tipo.
const (
	AlvoConversa Alvo = "conversa"
	AlvoTarefa   Alvo = "tarefa"
)

// Definicao é o que o motor sabe de um gatilho: sobre que alvo ele age e que campos as condições podem olhar.
type Definicao struct {
	Gatilho Gatilho
	Alvo    Alvo
	Campos  []string
}

// camposDaConversa vêm da conversa na hora do evento; o texto, só da mensagem recebida.
var camposDaConversa = []string{"canal", "origem", "etiquetas"}

// camposDaTarefa vêm da tarefa lida na hora do disparo (spec 055-E1).
var camposDaTarefa = []string{"status", "grupo", "prioridade", "responsavel", "tag", "nome", "tipo", "criada_via", "prazo"}

// definicoes é o registro dos gatilhos com motor; a ordem é a do contrato (GatilhoAutomacao).
var definicoes = []Definicao{
	{Gatilho: LeadRecebido, Alvo: AlvoConversa, Campos: camposDaConversa},
	{Gatilho: MensagemRecebida, Alvo: AlvoConversa, Campos: append(slices.Clip(camposDaConversa), "texto_mensagem")},
	{Gatilho: ReuniaoMarcada, Alvo: AlvoConversa, Campos: camposDaConversa},
	{Gatilho: ReuniaoDesmarcada, Alvo: AlvoConversa, Campos: camposDaConversa},
	{Gatilho: SemResposta, Alvo: AlvoConversa, Campos: camposDaConversa},
	{Gatilho: TarefaCriada, Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaStatusMudou, Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaAtualizada, Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaAtribuida, Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaComentada, Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaDesbloqueada, Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaMovida, Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaConcluida, Alvo: AlvoTarefa, Campos: camposDaTarefa},
}

// Todos é a fonte única dos gatilhos aceitos: o contrato e o teste conferem contra ela.
var Todos = func() []Gatilho {
	todos := make([]Gatilho, len(definicoes))
	for i, d := range definicoes {
		todos[i] = d.Gatilho
	}
	return todos
}()

// DefinicaoDe devolve o registro do gatilho; ok false é gatilho sem motor.
func DefinicaoDe(g Gatilho) (Definicao, bool) {
	i := slices.IndexFunc(definicoes, func(d Definicao) bool { return d.Gatilho == g })
	if i < 0 {
		return Definicao{}, false
	}
	return definicoes[i], true
}

// Valido diz se o gatilho tem motor.
func Valido(g string) bool {
	_, ok := DefinicaoDe(Gatilho(g))
	return ok
}

// AlvoDe diz sobre que alvo o gatilho age; vazio é gatilho sem motor.
func AlvoDe(g Gatilho) Alvo {
	d, _ := DefinicaoDe(g)
	return d.Alvo
}
