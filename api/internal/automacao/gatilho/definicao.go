package gatilho

import "slices"

// Alvo é sobre o que a regra age: a conversa ou a tarefa (spec 055-E0).
type Alvo string

// Alvos de regra e de execução; o nome é o da coluna alvo_tipo.
const (
	AlvoConversa Alvo = "conversa"
	AlvoTarefa   Alvo = "tarefa"
)

// Definicao é o que o motor sabe de um gatilho: o rótulo da tela, sobre que alvo ele age e que campos as condições
// podem olhar. O catálogo da tela (spec 055-E3) sai daqui.
type Definicao struct {
	Gatilho Gatilho
	Rotulo  string
	Alvo    Alvo
	Campos  []string
}

// camposDaConversa vêm da conversa na hora do evento; o texto, só da mensagem recebida.
var camposDaConversa = []string{"canal", "origem", "etiquetas"}

// camposDaTarefa vêm da tarefa lida na hora do disparo (spec 055-E1).
var camposDaTarefa = []string{"status", "grupo", "prioridade", "responsavel", "tag", "nome", "tipo", "criada_via", "prazo"}

// definicoes é o registro dos gatilhos com motor; a ordem é a do contrato (GatilhoAutomacao).
var definicoes = []Definicao{
	{Gatilho: LeadRecebido, Rotulo: "Lead novo", Alvo: AlvoConversa, Campos: camposDaConversa},
	{Gatilho: MensagemRecebida, Rotulo: "Mensagem recebida", Alvo: AlvoConversa, Campos: append(slices.Clip(camposDaConversa), "texto_mensagem")},
	{Gatilho: ReuniaoMarcada, Rotulo: "Reunião marcada", Alvo: AlvoConversa, Campos: camposDaConversa},
	{Gatilho: ReuniaoDesmarcada, Rotulo: "Reunião desmarcada", Alvo: AlvoConversa, Campos: camposDaConversa},
	{Gatilho: SemResposta, Rotulo: "Sem resposta", Alvo: AlvoConversa, Campos: camposDaConversa},
	{Gatilho: TarefaCriada, Rotulo: "Tarefa criada", Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaStatusMudou, Rotulo: "Status mudou", Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaAtualizada, Rotulo: "Tarefa alterada", Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaAtribuida, Rotulo: "Responsável adicionado", Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaComentada, Rotulo: "Comentário adicionado", Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaDesbloqueada, Rotulo: "Tarefa desbloqueada", Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaMovida, Rotulo: "Entrou na lista", Alvo: AlvoTarefa, Campos: camposDaTarefa},
	{Gatilho: TarefaConcluida, Rotulo: "Tarefa concluída", Alvo: AlvoTarefa, Campos: camposDaTarefa},
}

// Todos é a fonte única dos gatilhos aceitos: o contrato e o teste conferem contra ela.
var Todos = func() []Gatilho {
	todos := make([]Gatilho, len(definicoes))
	for i, d := range definicoes {
		todos[i] = d.Gatilho
	}
	return todos
}()

// Definicoes é o registro inteiro, na ordem do contrato, para o catálogo da tela.
func Definicoes() []Definicao {
	todas := slices.Clone(definicoes)
	for i := range todas {
		todas[i].Campos = slices.Clone(todas[i].Campos)
	}
	return todas
}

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
