import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { opcoesSessao, useSair } from "../api/sessao";
import {
  credenciaisDeExemplo,
  criarHandlersDeSessao,
  usuarioDeExemplo,
  usuarioDeLoginDeExemplo,
} from "../mocks";
import { TelaDeLogin } from "./tela-de-login";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  servidor.events.removeAllListeners();
  document.getElementById("aviso-do-login")?.remove();
});
afterAll(() => servidor.close());

function clienteDeTeste() {
  return new QueryClient({ defaultOptions: { queries: { retry: false } } });
}

function montar(aoEntrar: () => void = () => {}, queryClient = clienteDeTeste()) {
  return render(
    <QueryClientProvider client={queryClient}>
      <TelaDeLogin aoEntrar={aoEntrar} />
    </QueryClientProvider>,
  );
}

function entrarComOUsuario(usuario: string) {
  fireEvent.change(screen.getByLabelText("Usuário"), { target: { value: usuario } });
  fireEvent.click(screen.getByRole("button", { name: "Entrar" }));
}

function preencher(email: string, senha: string) {
  const abrir = screen.queryByRole("button", { name: "Entrar com e-mail e senha" });
  if (abrir) fireEvent.click(abrir);
  fireEvent.change(screen.getByLabelText("Email"), { target: { value: email } });
  fireEvent.change(screen.getByLabelText("Senha"), { target: { value: senha } });
  fireEvent.click(screen.getByRole("button", { name: "Entrar" }));
}

// guarda o corpo de cada POST /v1/sessao para conferir o que a tela mandou
function gravarCorpos(handlers: ReturnType<typeof criarHandlersDeSessao>) {
  const corpos: unknown[] = [];
  servidor.events.on("request:start", async ({ request }) => {
    if (request.method === "POST" && request.url.endsWith("/v1/sessao")) {
      corpos.push(await request.clone().json());
    }
  });
  servidor.use(...handlers);
  return corpos;
}

function Saida() {
  const sair = useSair();
  return (
    <button type="button" onClick={() => sair.mutate()}>
      Sair da conta
    </button>
  );
}

describe("TelaDeLogin", () => {
  it("entra só com o usuário, sem e-mail nem senha, e abre o escritório", async () => {
    const corpos = gravarCorpos(criarHandlersDeSessao());
    const aoEntrar = vi.fn();
    montar(aoEntrar);
    expect(screen.getByRole("heading", { name: "NM ONE" })).toBeTruthy();
    expect(screen.getByText("Introduza o seu usuário para aceder")).toBeTruthy();
    expect(screen.getByLabelText("Usuário").getAttribute("autocomplete")).toBe("username");
    expect(screen.queryByLabelText("Email")).toBeNull();
    expect(screen.queryByLabelText("Senha")).toBeNull();
    expect(screen.queryByText(/Criar conta/)).toBeNull();
    expect(screen.queryByRole("button", { name: "Entrar com Google" })).toBeNull();
    entrarComOUsuario(usuarioDeLoginDeExemplo);
    expect(await screen.findByText("Bem-vindo!")).toBeTruthy();
    expect(screen.getByText("Login realizado com sucesso.")).toBeTruthy();
    expect(aoEntrar).toHaveBeenCalledOnce();
    expect(corpos).toEqual([{ usuario: "thiago" }]);
  });

  it("Entrar com e-mail e senha troca os campos e entra com e-mail e senha", async () => {
    const corpos = gravarCorpos(criarHandlersDeSessao());
    const aoEntrar = vi.fn();
    montar(aoEntrar);
    fireEvent.click(screen.getByRole("button", { name: "Entrar com e-mail e senha" }));
    expect(screen.getByPlaceholderText("seu@email.com")).toBeTruthy();
    expect(screen.getByText("Introduza o seu e-mail e senha para aceder")).toBeTruthy();
    expect(screen.queryByLabelText("Usuário")).toBeNull();
    expect(screen.queryByRole("button", { name: "Entrar com e-mail e senha" })).toBeNull();
    preencher(credenciaisDeExemplo.email, credenciaisDeExemplo.senha);
    expect(await screen.findByText("Bem-vindo!")).toBeTruthy();
    expect(aoEntrar).toHaveBeenCalledOnce();
    expect(corpos).toEqual([credenciaisDeExemplo]);
  });
});

describe("TelaDeLogin, erros e sessão", () => {
  it("usuário desconhecido (401) mostra Usuário não encontrado", async () => {
    servidor.use(...criarHandlersDeSessao());
    const aoEntrar = vi.fn();
    montar(aoEntrar);
    entrarComOUsuario("ninguem");
    const alerta = await screen.findByRole("alert");
    expect(alerta.textContent).toContain("Usuário não encontrado.");
    expect(aoEntrar).not.toHaveBeenCalled();
  });

  it("muitas tentativas (429) mostra o aviso de tentar de novo", async () => {
    servidor.use(
      http.post("*/v1/sessao", () =>
        HttpResponse.json({ status: 429, title: "muitas tentativas" }, { status: 429 }),
      ),
    );
    montar();
    entrarComOUsuario("thiago");
    const alerta = await screen.findByRole("alert");
    expect(alerta.textContent).toContain(
      "Não foi possível entrar agora. Tente de novo em instantes.",
    );
  });

  it("senha errada e conta inexistente mostram a mesma mensagem", async () => {
    servidor.use(...criarHandlersDeSessao());
    const aoEntrar = vi.fn();
    montar(aoEntrar);
    const senhaErrada = await mensagemDe(credenciaisDeExemplo.email, "errada-123");
    const inexistente = await mensagemDe("ninguem@escritorio.adv.br", "errada-123");
    expect(senhaErrada).toBe(inexistente);
    expect(senhaErrada).toContain("Erro ao fazer login");
    expect(senhaErrada).toContain("E-mail ou senha incorretos.");
    expect(aoEntrar).not.toHaveBeenCalled();
  });

  it("sessão expirada vira ninguém logado, sem erro de tela", async () => {
    servidor.use(...criarHandlersDeSessao(false));
    await expect(clienteDeTeste().fetchQuery(opcoesSessao)).resolves.toBeNull();
  });

  it("quem entra depois da sessão expirada não vê o que a outra pessoa tinha aberto", async () => {
    servidor.use(...criarHandlersDeSessao());
    const queryClient = clienteDeTeste();
    queryClient.setQueryData(["conversas"], ["de quem saiu"]);
    queryClient.getMutationCache().build(queryClient, { mutationKey: ["envio"], gcTime: Infinity });
    montar(undefined, queryClient);
    preencher(credenciaisDeExemplo.email, credenciaisDeExemplo.senha);
    await waitFor(() =>
      expect(queryClient.getQueryData(opcoesSessao.queryKey)).toEqual(usuarioDeExemplo),
    );
    expect(queryClient.getQueryData(["conversas"])).toBeUndefined();
    expect(queryClient.getMutationCache().findAll({ mutationKey: ["envio"] })).toHaveLength(0);
  });

  it("sair revoga a sessão e avisa", async () => {
    servidor.use(...criarHandlersDeSessao(true));
    const queryClient = clienteDeTeste();
    render(
      <QueryClientProvider client={queryClient}>
        <Saida />
      </QueryClientProvider>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Sair da conta" }));
    expect(await screen.findByText("Até logo!")).toBeTruthy();
    expect(screen.getByText("Você saiu do sistema.")).toBeTruthy();
    await expect(queryClient.fetchQuery(opcoesSessao)).resolves.toBeNull();
  });

  it("enquanto entra, o botão mostra o giro e continua dizendo Entrar", async () => {
    servidor.use(
      http.post("*/v1/sessao", async () => {
        await delay(300);
        return HttpResponse.json(usuarioDeExemplo);
      }),
    );
    montar();
    preencher(credenciaisDeExemplo.email, credenciaisDeExemplo.senha);
    await waitFor(() => {
      const botao = screen.getByRole("button", { name: "Entrar" });
      expect(botao.hasAttribute("disabled")).toBe(true);
      expect(botao.querySelector("svg")).toBeTruthy();
    });
    expect(await screen.findByText("Bem-vindo!")).toBeTruthy();
  });
});

describe("salvar a senha", () => {
  it("depois de entrar, pede ao navegador para salvar a senha", async () => {
    servidor.use(...criarHandlersDeSessao());
    const guardar = vi.fn().mockResolvedValue(undefined);
    const Credencial = vi.fn(function (
      this: { formulario: HTMLFormElement },
      formulario: HTMLFormElement,
    ) {
      this.formulario = formulario;
    });
    vi.stubGlobal("PasswordCredential", Credencial);
    Object.defineProperty(navigator, "credentials", {
      value: { store: guardar },
      configurable: true,
    });
    montar();
    preencher(credenciaisDeExemplo.email, credenciaisDeExemplo.senha);
    await waitFor(() => expect(guardar).toHaveBeenCalledOnce());
    const formulario = Credencial.mock.calls[0]?.[0];
    expect(formulario?.querySelector('input[name="email"]')).toBeTruthy();
    expect(formulario?.querySelector('input[name="password"]')).toBeTruthy();
    vi.unstubAllGlobals();
  });
});

async function mensagemDe(email: string, senha: string) {
  preencher(email, senha);
  const alerta = await screen.findByRole("alert");
  const texto = alerta.textContent ?? "";
  document.getElementById("aviso-do-login")?.remove();
  return texto;
}
