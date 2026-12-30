package clickupteste

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
)

// acesso é a resposta forçada de /acls de um item: o corpo ou, com status, a recusa. efetivo é o corpo de
// /acls/effective.
type acesso struct {
	corpo, efetivo string
	status         int
}

const corpoAberto = `{"data":{"private":false}}`

func (s *Servidor) responderAcesso(tipo, id string, a acesso) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.acessos == nil {
		s.acessos = map[string]acesso{}
	}
	s.acessos[tipo+"/"+id] = a
}

// Privar marca o item (clickup.TipoPasta, TipoLista ou TipoTarefa) como privado daqui para a frente.
func (s *Servidor) Privar(tipo, id string) {
	s.responderAcesso(tipo, id, acesso{corpo: `{"data":{"private":true}}`})
}

// Abrir volta o item ao padrão, que é não ser privado.
func (s *Servidor) Abrir(tipo, id string) { s.responderAcesso(tipo, id, acesso{corpo: corpoAberto}) }

// SoODeCimaPrivado responde como o item aberto dentro de um privado.
func (s *Servidor) SoODeCimaPrivado(tipo, id string) {
	s.responderAcesso(tipo, id, acesso{corpo: `{"data":{"private":false,"parent_private":true}}`})
}

// SemCampoPrivado responde sem o private, que é opcional na API, e sem o effective_private.
func (s *Servidor) SemCampoPrivado(tipo, id string) {
	s.responderAcesso(tipo, id, acesso{corpo: `{"data":{"parent_private":false}}`, efetivo: `{"data":{}}`})
}

// SoEfetivo responde sem o private e com o effective_private dado em /acls/effective.
func (s *Servidor) SoEfetivo(tipo, id string, privado bool) {
	s.responderAcesso(tipo, id, acesso{corpo: `{"data":{}}`, efetivo: fmt.Sprintf(`{"data":{"effective_private":%t}}`, privado)})
}

// RecusarAcesso responde com o status (403, 404, 503...) à pergunta de privacidade do item.
func (s *Servidor) RecusarAcesso(tipo, id string, status int) {
	s.responderAcesso(tipo, id, acesso{status: status})
}

// acls responde GET /api/v3/workspaces/{ws}/{tipo}/{id}/acls e /acls/effective; a segunda só tem resposta quando a
// primeira não diz o private.
func (s *Servidor) acls(w http.ResponseWriter, r *http.Request) {
	if s.recusou(w, r) {
		return
	}
	s.mu.Lock()
	a, ok := s.acessos[r.PathValue("tipo")+"/"+r.PathValue("id")]
	s.mu.Unlock()
	if !ok {
		a.corpo = corpoAberto
	}
	if a.status != 0 {
		escreverFalha(w, falha{status: a.status})
		return
	}
	corpo := a.corpo
	if strings.HasSuffix(r.URL.Path, "/effective") {
		if corpo = a.efetivo; corpo == "" {
			panic("clickupteste: /acls/effective pedido sem precisar: " + r.URL.Path)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(corpo))
}

// lugarDasListas é a pasta e o espaço das listas das fixtures, para a tarefa que não os traz; a 9103 só tem o que o teste
// põe com Trocar.
var lugarDasListas = map[string][2]string{ListaID: {PastaID, EspacoID}, ListaSemPasta: {"", EspacoID},
	ListaDoEspacoDois: {"", EspacoDois}, "9103": {"", EspacoID}}

// MudarDeEspaco troca o espaço da pasta ou lista nos GET de um item só; nas listagens, quem muda é Trocar.
func (s *Servidor) MudarDeEspaco(id, espaco string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.espacos == nil {
		s.espacos = map[string]string{}
	}
	s.espacos[id] = espaco
}

// tarefa responde GET /api/v2/task/{id}, com o lugar.
func (s *Servidor) tarefa(w http.ResponseWriter, r *http.Request) {
	if s.recusou(w, r) {
		return
	}
	t, lista := acharTarefa(s, r.PathValue("id"))
	if t == nil {
		escreverFalha(w, falha{status: http.StatusNotFound})
		return
	}
	t["list"] = map[string]any{"id": lista}
	s.responderNoLugar(w, t, lista, lugarDasListas[lista])
}

// acharTarefa procura nas páginas de tarefas, com as mudanças de Trocar; nil = não existe.
func acharTarefa(s *Servidor, id string) (tarefa map[string]any, lista string) {
	for lista := range lugarDasListas {
		for _, pagina := range []string{"0", "1"} {
			nome, vazio := fixture("/list/"+lista+"/task", pagina)
			corpo, err := fs.ReadFile(fixtures, "fixtures/"+nome)
			if err != nil {
				corpo = []byte(vazio)
			}
			var p struct {
				Tasks []map[string]any `json:"tasks"`
			}
			if err := json.Unmarshal(s.trocar(nome, corpo), &p); err != nil {
				panic(err)
			}
			for _, t := range p.Tasks {
				if t["id"] == id && deOrigem(t, lista) {
					return t, lista
				}
			}
		}
	}
	return nil, ""
}

// lugar responde GET /api/v2/list/{id} e /api/v2/folder/{id}; só a pasta PastaID existe.
func (s *Servidor) lugar(w http.ResponseWriter, r *http.Request) {
	if s.recusou(w, r) {
		return
	}
	id := r.PathValue("id")
	onde, ok := lugarDasListas[id]
	if id == PastaID {
		onde, ok = [2]string{"", EspacoID}, true
	}
	if !ok {
		escreverFalha(w, falha{status: http.StatusNotFound})
		return
	}
	s.responderNoLugar(w, map[string]any{"id": id}, id, onde)
}

// responderNoLugar escreve o item com a pasta (oculta, se está direto no espaço) e o espaço.
func (s *Servidor) responderNoLugar(w http.ResponseWriter, item map[string]any, id string, onde [2]string) {
	s.mu.Lock()
	onde[1] = cmp.Or(s.espacos[id], onde[1])
	s.mu.Unlock()
	item["space"], item["folder"] = map[string]any{"id": onde[1]}, map[string]any{"id": "hidden-" + id, "hidden": true}
	if onde[0] != "" {
		item["folder"] = map[string]any{"id": onde[0], "hidden": false}
	}
	w.Header().Set("Content-Type", "application/json")
	saida, _ := json.Marshal(item)
	_, _ = w.Write([]byte(strings.ReplaceAll(string(saida), "{{BASE}}", s.URL)))
}

// recusou devolve a falha enfileirada ou a do token errado.
func (s *Servidor) recusou(w http.ResponseWriter, r *http.Request) bool {
	if s.proximaFalha(w) {
		return true
	}
	if r.Header.Get("Authorization") != Token {
		escreverFalha(w, falha{status: http.StatusUnauthorized})
		return true
	}
	return false
}
