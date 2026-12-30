package importada

import (
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// checklistNoNM é um checklist da tarefa, com os itens na ordem da tela.
type checklistNoNM struct {
	Nome  string     `json:"nome"`
	Itens []itemNoNM `json:"itens"`
}

// itemNoNM é um item de checklist; Itens são os de dentro dele. A data em que foi feito não sai: na importada é a da importação.
type itemNoNM struct {
	Texto       string     `json:"texto"`
	Feito       bool       `json:"feito"`
	Responsavel string     `json:"responsavel,omitempty"`
	Itens       []itemNoNM `json:"itens,omitempty"`
}

// checklists lê os itens que cabem na cota, na ordem, e diz quantos ficaram de fora. Na máscara vão na frente do texto o nome
// do checklist e o item de cima ("Acessos", "Meu INSS"), que podem ser o que diz que ele é credencial.
func (l *leitor) checklists(cs []tarefa.Checklist) ([]checklistNoNM, int) {
	out, lidos, fora := []checklistNoNM{}, 0, 0
	for _, c := range cs {
		ck, cima := checklistNoNM{Nome: conhecimento.MascararCredenciais(c.Nome), Itens: []itemNoNM{}}, ""
		for _, i := range c.Itens {
			rotulo := c.Nome
			if i.PaiID != "" {
				rotulo += ": " + cima
			} else {
				cima = i.Texto
			}
			item := itemNoNM{Texto: mascararCom(rotulo, i.Texto), Feito: i.Feito}
			if i.Responsavel != nil {
				item.Responsavel = i.Responsavel.Nome
			}
			if fora > 0 || lidos == maxItensDaTarefa || !l.cota.cabe(item.Texto) {
				fora++
				continue
			}
			lidos++
			if i.PaiID != "" { // vem logo abaixo do de cima, que coube
				pai := &ck.Itens[len(ck.Itens)-1]
				pai.Itens = append(pai.Itens, item)
				continue
			}
			ck.Itens = append(ck.Itens, item)
		}
		if len(ck.Itens) > 0 || fora == 0 {
			out = append(out, ck)
		}
	}
	return out, fora
}
