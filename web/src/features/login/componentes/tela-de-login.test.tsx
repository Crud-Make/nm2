import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { opcoesSessao, useSair } from "../api/sessao";
import { credenciaisDeExemplo, criarHandlersDeSessao, usuarioDeExemplo } from "../mocks";
import { TelaDeLogin } from "./tela-de-login";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  document.getElementById("aviso-do-login")?.remove();
});
afterAll(() => servidor.close());

function clienteDeTeste() {
  return new QueryClient({ defaultOptions: { queries: { retry: false } } });
}

function montar(aoEntrar: () => void = () => {}) {
  return render(
    <QueryClientProvider client={clienteDeTeste()}>
      <TelaDeLogin aoEntrar={aoEntrar} />
    </QueryClientProvider>,
  );
}

function preencher(email: string, senha: string) {
  fireEvent.change(screen.getByLabelText("Email"), { target: { value: email } });
  fireEvent.change(screen.getByLabelText("Senha"), { target: { value: senha } });
  fireEvent.click(screen.getByRole("button", { name: "Entrar" }));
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
  it("entra com e-mail e senha e abre o escritório", async () => {
    servidor.use(...criarHandlersDeSessao());
    const aoEntrar = vi.fn();
    montar(aoEntrar);
    expect(screen.getByRole("heading", { name: "NM ONE" })).toBeTruthy();
    expect(screen.getByText("Introduza o seu email e senha para aceder")).toBeTruthy();
    expect(screen.getByPlaceholderText("seu@email.com")).toBeTruthy();
    expect(screen.queryByText(/Criar conta/)).toBeNull();
    expect(screen.queryByRole("button", { name: "Entrar com Google" })).toBeNull();
    preencher(credenciaisDeExemplo.email, credenciaisDeExemplo.senha);
    expect(await screen.findByText("Bem-vindo!")).toBeTruthy();
    expect(screen.getByText("Login realizado com sucesso.")).toBeTruthy();
    expect(aoEntrar).toHaveBeenCalledOnce();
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
