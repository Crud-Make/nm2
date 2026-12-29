package formulario

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Conferência da config e dos textos do formulário sem banco (spec 055-F).

const (
	tituloConfigFormulario = "Configuração do formulário inválida"
	tituloNomeFormulario   = "O nome do formulário tem de 1 a 120 caracteres"
	tituloDescFormulario   = "A descrição do formulário tem até 2000 caracteres"
)

// idsDaConfig são os ids da config já lidos, para a conferência no banco.
type idsDaConfig struct {
	responsaveis     []pgtype.UUID
	tipoID, statusID pgtype.UUID
}

// conferirConfigFormulario apara os textos e confere formato e tamanho; os ids voltam lidos.
func conferirConfigFormulario(c ConfigFormulario) (ConfigFormulario, idsDaConfig, error) {
	var ids idsDaConfig
	c.TextoBotao, c.MensagemFinal = strings.TrimSpace(c.TextoBotao), strings.TrimSpace(c.MensagemFinal)
	if err := conferirAparencia(&c); err != nil {
		return c, ids, err
	}
	switch {
	case !textoEntre(c.TextoBotao, 1, 40):
		return c, ids, tarefa.ErroConfig("config.textoBotao", tituloConfigFormulario)
	case !textoEntre(c.MensagemFinal, 1, 500):
		return c, ids, tarefa.ErroConfig("config.mensagemFinal", tituloConfigFormulario)
	case c.RedirecionarPara != "" && !httpsValido(c.RedirecionarPara):
		return c, ids, tarefa.ErroConfig("config.redirecionarPara", tituloConfigFormulario)
	case len(c.ResponsavelIDs) > 20:
		return c, ids, tarefa.ErroConfig("config.responsavelIds", tituloConfigFormulario)
	case c.TipoID != "" && ids.tipoID.Scan(c.TipoID) != nil:
		return c, ids, tarefa.ErroConfig("config.tipoId", tituloConfigFormulario)
	case c.StatusID != "" && ids.statusID.Scan(c.StatusID) != nil:
		return c, ids, tarefa.ErroConfig("config.statusId", tituloConfigFormulario)
	}
	if c.ResponsavelIDs == nil {
		c.ResponsavelIDs = []string{}
	}
	vistos := map[pgtype.UUID]bool{}
	for i, s := range c.ResponsavelIDs {
		var id pgtype.UUID
		if id.Scan(s) != nil || vistos[id] {
			return c, ids, tarefa.ErroConfig(fmt.Sprintf("config.responsavelIds[%d]", i), tituloConfigFormulario)
		}
		vistos[id], c.ResponsavelIDs[i] = true, id.String()
		ids.responsaveis = append(ids.responsaveis, id)
	}
	c.TipoID, c.StatusID = tarefa.IDOuVazio(ids.tipoID), tarefa.IDOuVazio(ids.statusID)
	return c, ids, nil
}

var corHex = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// conferirAparencia confere capa e tema (spec 055-F2); o imagemId da tela é descartado (só muda por POST/DELETE .../capa).
func conferirAparencia(c *ConfigFormulario) error {
	if c.Capa != nil {
		capa := CapaFormulario{Titulo: strings.TrimSpace(c.Capa.Titulo), Subtitulo: strings.TrimSpace(c.Capa.Subtitulo)}
		if !textoEntre(capa.Titulo, 0, 120) || !textoEntre(capa.Subtitulo, 0, 200) {
			return tarefa.ErroConfig("config.capa", tituloConfigFormulario)
		}
		c.Capa = &capa
	}
	if t := c.Tema; t != nil && ((t.CorPrimaria != "" && !corHex.MatchString(t.CorPrimaria)) || (t.CorFundo != "" && !corHex.MatchString(t.CorFundo))) {
		return tarefa.ErroConfig("config.tema", tituloConfigFormulario)
	}
	return nil
}

func httpsValido(s string) bool {
	u, err := url.Parse(s)
	return err == nil && len(s) <= 2048 && u.Scheme == "https" && u.Host != "" && !tarefa.TemNUL(s)
}

// textosDoFormulario apara e confere o nome e a descrição; nil é "não mudou" na edição.
func textosDoFormulario(nome, descricao *string) error {
	if nome != nil {
		*nome = strings.TrimSpace(*nome)
		if !textoEntre(*nome, 1, 120) {
			return tarefa.ErroConfig("nome", tituloNomeFormulario)
		}
	}
	if descricao != nil {
		*descricao = strings.TrimSpace(*descricao)
		if !textoEntre(*descricao, 0, 2000) {
			return tarefa.ErroConfig("descricao", tituloDescFormulario)
		}
	}
	return nil
}
