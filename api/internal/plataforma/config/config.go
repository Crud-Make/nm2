// Package config lê o ambiente na subida; faltou variável obrigatória, o processo não sobe.
package config

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// tetoIAPadrao é o teto mensal da IA por escritório quando IA_TETO_MENSAL_DOLARES não vem (spec 023, cenário 3).
const tetoIAPadrao = 50

// Config é o ambiente já validado, para nenhum pacote ler os.Getenv direto.
type Config struct {
	DatabaseURL          string
	Endereco             string   // endereço do HTTP, por exemplo ":8080"
	MetaAppSecret        string   // chave do X-Hub-Signature-256 dos webhooks da Meta
	InstagramVerifyToken string   // o Instagram tem uma URL de webhook só por app
	InstagramAppSecret   string   // no login do Instagram, a Meta assina o webhook com a chave do app do Instagram
	ChaveCifra           string   // base64 de 32 bytes; cifra os tokens da Microsoft e da Meta
	MicrosoftClientID    string   // app público registrado no Entra
	MidiaDir             string   // volume onde a mídia fica (decisão 008)
	MidiaChaveURL        string   // base64 de 32 bytes; assina a URL pública da mídia do Instagram
	APIURLPublica        string   // como a Meta alcança a API, sem barra no fim
	AnthropicAPIKey      string   // opcional: vazia, o agente de IA não liga (decisão 010); nunca no log
	MinutasAPIKey        string   // opcional: chave própria do MinutoNM (spec 019, item 19); vazia, a minuta não gera; nunca no log
	OpenAIAPIKey         string   // opcional: vazia, a base de conhecimento fica sem_credencial (decisão 012); nunca no log
	SonioxAPIKey         string   // opcional: transcrição ao vivo (decisão 030); vazia, a rota dá 503; nunca no log
	IATetoMensalDolares  float64  // teto do gasto da IA por escritório e mês; 0 = sem limite (spec 023)
	DonosPlataforma      []string // e-mails de DONOS_PLATAFORMA, separados por vírgula: veem a tela Chaves (decisão 013)
	CPFChave             string   // base64 de 32 bytes; HMAC do CPF do contato (spec 026); vazia, a consulta por CPF fica desligada
	TurnstileSecretKey   string   // opcional: captcha do formulário público (decisão 027); vazia, formulário com captcha recusa o envio; nunca no log
	EvolutionURL         string   // opcional: servidor da Evolution API (spec 068); vazio, Conexões responde 503
	EvolutionAPIKey      string   // AUTHENTICATION_API_KEY da Evolution; nunca no log
	MCPBrasilURL         string   // opcional: mcp-brasil, só a jurisprudência (decisão 033); vazio, o Caco fica sem jurisprudência
	DatajudAPIKey        string   // opcional: chave pública do DataJud (CNJ)
	LeisMCPURL           string   // opcional: leis-mcp (decisão 032), streamable HTTP; vazio, o Caco fica sem as ferramentas de lei
	LoginRapidoEmail     string   // opcional: login sem e-mail entra como este usuário (spec 058); vazio, login sem e-mail dá 401
	// LoginSoUsuario é o LOGIN_SO_USUARIO (spec 058, parte B): nome → e-mail, em minúsculas; vazio, o modo fica desligado.
	LoginSoUsuario map[string]string
	// HistoricoHMACChave é a HISTORICO_HMAC_CHAVE decodificada (spec 094): HMAC da linha original do histórico,
	// separada da CHAVE_CIFRA; vazia, a carga do histórico falha fechado; nunca no log.
	HistoricoHMACChave []byte
}

// Carregar recebe getenv injetado para o teste não depender do ambiente do processo.
func Carregar(getenv func(string) string) (Config, error) {
	c := Config{
		DatabaseURL:          getenv("DATABASE_URL"),
		Endereco:             getenv("ENDERECO"),
		MetaAppSecret:        getenv("META_APP_SECRET"),
		InstagramVerifyToken: getenv("INSTAGRAM_VERIFY_TOKEN"),
		InstagramAppSecret:   getenv("INSTAGRAM_APP_SECRET"),
		ChaveCifra:           getenv("CHAVE_CIFRA"),
		MicrosoftClientID:    getenv("MICROSOFT_CLIENT_ID"),
		MidiaDir:             getenv("MIDIA_DIR"),
		MidiaChaveURL:        getenv("MIDIA_CHAVE_URL"),
		APIURLPublica:        strings.TrimSuffix(getenv("API_URL_PUBLICA"), "/"),
		AnthropicAPIKey:      getenv("ANTHROPIC_API_KEY"),
		MinutasAPIKey:        getenv("MINUTAS_ANTHROPIC_API_KEY"),
		OpenAIAPIKey:         getenv("OPENAI_API_KEY"),
		SonioxAPIKey:         getenv("SONIOX_API_KEY"),
		DonosPlataforma:      lista(getenv("DONOS_PLATAFORMA")),
		CPFChave:             getenv("CPF_CHAVE"),
		TurnstileSecretKey:   getenv("TURNSTILE_SECRET_KEY"),
		EvolutionURL:         strings.TrimSuffix(getenv("EVOLUTION_URL"), "/"),
		EvolutionAPIKey:      getenv("EVOLUTION_API_KEY"),
		LeisMCPURL:           getenv("LEIS_MCP_URL"),
		MCPBrasilURL:         getenv("MCP_BRASIL_URL"),
		DatajudAPIKey:        getenv("DATAJUD_API_KEY"),
		LoginRapidoEmail:     strings.ToLower(strings.TrimSpace(getenv("LOGIN_RAPIDO_EMAIL"))), // igual ao e-mail do login
	}
	if c.Endereco == "" {
		c.Endereco = ":8080"
	}
	teto, err := tetoIA(getenv("IA_TETO_MENSAL_DOLARES"))
	if err != nil {
		return Config{}, err
	}
	c.IATetoMensalDolares = teto
	c.LoginSoUsuario, err = loginSoUsuario(getenv("LOGIN_SO_USUARIO"))
	if err != nil {
		return Config{}, err
	}
	c.HistoricoHMACChave, err = historicoHMAC(getenv("HISTORICO_HMAC_CHAVE"), c.ChaveCifra)
	if err != nil {
		return Config{}, err
	}
	if err := c.conferirObrigatorias(); err != nil {
		return Config{}, err
	}
	return c, nil
}

// conferirObrigatorias lista de uma vez todas as variáveis sem as quais o servidor não sobe.
func (c Config) conferirObrigatorias() error {
	var faltando []string
	if c.DatabaseURL == "" {
		faltando = append(faltando, "DATABASE_URL")
	}
	if c.MetaAppSecret == "" {
		faltando = append(faltando, "META_APP_SECRET")
	}
	if c.InstagramVerifyToken == "" {
		faltando = append(faltando, "INSTAGRAM_VERIFY_TOKEN")
	}
	if c.InstagramAppSecret == "" {
		faltando = append(faltando, "INSTAGRAM_APP_SECRET")
	}
	if len(faltando) > 0 {
		return fmt.Errorf("variáveis de ambiente faltando: %s", strings.Join(faltando, ", "))
	}
	return nil
}

// ExigirOutlook só é chamado por quem conecta ou lê o e-mail: o resto do sistema sobe sem essas variáveis.
func (c Config) ExigirOutlook() error {
	var faltando []string
	if c.ChaveCifra == "" {
		faltando = append(faltando, "CHAVE_CIFRA")
	}
	if c.MicrosoftClientID == "" {
		faltando = append(faltando, "MICROSOFT_CLIENT_ID")
	}
	if len(faltando) > 0 {
		return fmt.Errorf("variáveis de ambiente do Outlook faltando: %s", strings.Join(faltando, ", "))
	}
	return nil
}

// ExigirCPF só importa a quem grava ou confere CPF (spec 026): sem ela, o resto do sistema sobe e o CPF fica desligado.
func (c Config) ExigirCPF() error {
	if c.CPFChave == "" {
		return errors.New("variável de ambiente do CPF faltando: CPF_CHAVE")
	}
	return nil
}

// ExigirServidor cobre o que só o servidor usa: o envio pela Meta e a mídia (spec 005, decisão 008).
func (c Config) ExigirServidor() error {
	var faltando []string
	for nome, valor := range map[string]string{
		"CHAVE_CIFRA": c.ChaveCifra, "MIDIA_DIR": c.MidiaDir, "MIDIA_CHAVE_URL": c.MidiaChaveURL, "API_URL_PUBLICA": c.APIURLPublica,
	} {
		if valor == "" {
			faltando = append(faltando, nome)
		}
	}
	if len(faltando) > 0 {
		slices.Sort(faltando)
		return fmt.Errorf("variáveis de ambiente do servidor faltando: %s", strings.Join(faltando, ", "))
	}
	return nil
}

// lista separa por vírgula, tira os espaços e descarta os itens vazios.
func lista(valor string) []string {
	var itens []string
	for _, item := range strings.Split(valor, ",") {
		if item = strings.TrimSpace(item); item != "" {
			itens = append(itens, item)
		}
	}
	return itens
}

// loginSoUsuario lê a lista nome:email separada por vírgula; item malformado ou nome repetido não sobe.
func loginSoUsuario(valor string) (map[string]string, error) {
	itens := lista(valor)
	if len(itens) == 0 {
		return nil, nil
	}
	nomes := make(map[string]string, len(itens))
	for _, item := range itens {
		nome, email, ok := strings.Cut(item, ":")
		nome = strings.ToLower(strings.TrimSpace(nome))
		email = strings.ToLower(strings.TrimSpace(email))
		if !ok || nome == "" || email == "" || !strings.Contains(email, "@") {
			return nil, fmt.Errorf("LOGIN_SO_USUARIO inválido: %q (use nome:email separados por vírgula)", item)
		}
		if _, repetido := nomes[nome]; repetido {
			return nil, fmt.Errorf("LOGIN_SO_USUARIO inválido: nome %q repetido", nome)
		}
		nomes[nome] = email
	}
	return nomes, nil
}

// tetoIA lê o teto em dólares; valor inválido não sobe, para nenhum escritório ficar sem limite por engano.
func tetoIA(valor string) (float64, error) {
	if valor == "" {
		return tetoIAPadrao, nil
	}
	teto, err := strconv.ParseFloat(valor, 64)
	if err != nil || !TetoIAValido(teto) {
		return 0, fmt.Errorf("IA_TETO_MENSAL_DOLARES inválido: %q (dólares, 0 = sem limite)", valor)
	}
	return teto, nil
}

// TetoIAValido é a regra do teto da IA em dólares, do env e do comando nm teto-ia: de 0 em diante, número finito.
func TetoIAValido(dolares float64) bool {
	return dolares >= 0 && !math.IsInf(dolares, 0) && !math.IsNaN(dolares)
}
