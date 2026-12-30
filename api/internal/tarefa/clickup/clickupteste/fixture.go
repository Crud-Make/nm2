package clickupteste

import (
	"net/http"
	"strings"
)

// fixtureOuMeta acrescenta ao fixture as rotas de goals (/team/{id}/goal e /goal/{id}) e a das equipes (/group?team_id=).
func fixtureOuMeta(caminho, pagina string) (nome, vazio string) {
	partes := strings.Split(strings.Trim(caminho, "/"), "/")
	switch {
	case len(partes) == 1 && partes[0] == "group":
		return "groups.json", `{"groups":[]}`
	case len(partes) == 2 && partes[0] == "goal":
		return "goal_" + partes[1] + ".json", ""
	case len(partes) == 3 && partes[0] == "team" && partes[2] == "goal":
		return "goals_" + partes[1] + ".json", `{"goals":[],"folders":[]}`
	}
	return fixture(caminho, pagina)
}

// fixture traduz o caminho da API no arquivo de fixture e no corpo vazio usado quando ele não existe.
func fixture(caminho, pagina string) (nome, vazio string) {
	partes := strings.Split(strings.Trim(caminho, "/"), "/")
	if len(partes) == 1 && partes[0] == "team" {
		return "team.json", ""
	}
	if len(partes) != 3 {
		return "", ""
	}
	id := partes[1]
	switch partes[0] + "/" + partes[2] {
	case "team/space":
		return "spaces_" + id + ".json", ""
	case "team/custom_item":
		return "custom_items_" + id + ".json", `{"custom_items":[]}`
	case "space/folder":
		return "folders_" + id + ".json", `{"folders":[]}`
	case "folder/list":
		return "lists_folder_" + id + ".json", `{"lists":[]}`
	case "space/list":
		return "lists_space_" + id + ".json", `{"lists":[]}`
	case "space/tag":
		return "tags_" + id + ".json", `{"tags":[]}`
	case "list/field":
		return "fields_" + id + ".json", `{"fields":[]}`
	case "list/task":
		if pagina == "" {
			pagina = "0"
		}
		return "tasks_" + id + "_" + pagina + ".json", `{"tasks":[],"last_page":true}`
	case "task/comment":
		return "comments_" + id + ".json", `{"comments":[]}`
	case "comment/reply":
		return "replies_" + id + ".json", `{"comments":[]}`
	}
	return "", ""
}

// anexoGrande manda 101 MB sem Content-Length, para o cliente cortar pela leitura.
func anexoGrande(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "video/mp4")
	bloco := make([]byte, 1<<20)
	for range 101 {
		if _, err := w.Write(bloco); err != nil {
			return
		}
	}
}
