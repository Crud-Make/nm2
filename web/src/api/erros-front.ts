import { cliente } from "./cliente";

type Origem = "tela" | "janela" | "promessa" | "voz";

const ultimoEnvio = new Map<string, number>();

// versão do build: o hash no nome do script principal que o Vite gera
const versao =
  document.querySelector<HTMLScriptElement>("script[type=module][src]")?.src.split("/").pop() ??
  "dev";

/** Manda o erro do navegador para o log do servidor; o mesmo erro no máximo 1x por minuto. Nunca lança. */
export function reportarErro(origem: Origem, erro: unknown) {
  const mensagem =
    (erro instanceof Error ? erro.message : String(erro)).slice(0, 1000) || "erro sem mensagem";
  const chave = `${origem}:${mensagem}`;
  const agora = Date.now();
  if (agora - (ultimoEnvio.get(chave) ?? 0) < 60_000) return;
  ultimoEnvio.set(chave, agora);
  const pilha = erro instanceof Error ? erro.stack?.slice(0, 4096) : undefined;
  // só o caminho: query string e âncora podem ter dado pessoal
  const rota = window.location.pathname.slice(0, 300);
  cliente
    .POST("/v1/erros-front", {
      body: { mensagem, pilha, rota, origem, versao: versao.slice(0, 100) },
      keepalive: true,
    })
    .catch(() => undefined);
}

/** Escuta erros soltos da janela e promessas rejeitadas sem catch. */
export function escutarErrosDaJanela() {
  window.addEventListener("error", (e) => reportarErro("janela", e.error ?? e.message));
  window.addEventListener("unhandledrejection", (e) => reportarErro("promessa", e.reason));
}
