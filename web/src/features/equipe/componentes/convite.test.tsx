import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import { AceitarConvite } from "./aceitar-convite";
import { TelaDaEquipe } from "./tela-da-equipe";

const servidor = setupServer(
  http.get("*/v1/usuarios", () => HttpResponse.json({ itens: [] })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(no: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(<QueryClientProvider client={queryClient}>{no}</QueryClientProvider>);
}

const CONVITE = {
  id: "00000000-0000-7000-8000-000000000009",
  email: "bia@exemplo.invalid",
  papel: "atendente",
  expiraEm: "2026-11-05T15:00:00Z",
};

function abrirModal() {
  montar(<TelaDaEquipe admin />);
  fireEvent.click(
    screen.getByRole("button", { name: "Adicionar colaborador" }),
  );
}

function preencher(nome: string, email: string) {
  fireEvent.change(screen.getByLabelText("Nome"), { target: { value: nome } });
  fireEvent.change(screen.getByLabelText("Email"), {
    target: { value: email },
  });
  fireEvent.click(screen.getByRole("button", { name: "Convidar colaborador" }));
}

describe("adicionar colaborador", () => {
  it("só admin vê o botão", () => {
    montar(<TelaDaEquipe admin={false} />);
    expect(
      screen.queryByRole("button", { name: "Adicionar colaborador" }),
    ).toBeNull();
  });

  it("abre com foco no nome e Esc fecha", () => {
    abrirModal();
    const nome = screen.getByLabelText("Nome");
    expect(document.activeElement).toBe(nome);
    fireEvent.keyDown(nome, { key: "Escape" });
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("valida nome e email antes de chamar a API", () => {
    abrirModal();
    preencher("", "x@y");
    expect(screen.getByText("Informe o nome")).toBeTruthy();
    preencher("Bia", "sem-arroba");
    expect(screen.getByText("Informe um email válido")).toBeTruthy();
  });

  it("mostra o link uma vez, com copiar", async () => {
    let corpo: unknown;
    servidor.use(
      http.post("*/v1/convites", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(
          { ...CONVITE, link: "/convite#abc" },
          { status: 201 },
        );
      }),
    );
    const escrever = vi.fn().mockResolvedValue(undefined);
    Object.assign(navigator, { clipboard: { writeText: escrever } });
    abrirModal();
    preencher("Bia", "bia@exemplo.invalid");
    const link = await screen.findByLabelText("Link do convite");
    expect(corpo).toEqual({
      nome: "Bia",
      email: "bia@exemplo.invalid",
      papel: "atendente",
    });
    expect((link as HTMLInputElement).value).toBe(
      `${window.location.origin}/convite#abc`,
    );
    fireEvent.click(screen.getByRole("button", { name: "Copiar link" }));
    expect(
      await screen.findByRole("button", { name: "Link copiado" }),
    ).toBeTruthy();
    expect(escrever).toHaveBeenCalledWith(
      `${window.location.origin}/convite#abc`,
    );
  });

  it("repetição sem link avisa que o convite já existe", async () => {
    servidor.use(http.post("*/v1/convites", () => HttpResponse.json(CONVITE)));
    abrirModal();
    preencher("Bia", "bia@exemplo.invalid");
    expect(await screen.findByText("Convite já enviado")).toBeTruthy();
    expect(screen.queryByLabelText("Link do convite")).toBeNull();
  });

  it("409 mostra a frase do servidor no email", async () => {
    servidor.use(
      http.post("*/v1/convites", () =>
        HttpResponse.json(
          { title: "Já existe uma conta com esse email" },
          { status: 409 },
        ),
      ),
    );
    abrirModal();
    preencher("Bia", "bia@exemplo.invalid");
    expect(
      await screen.findByText("Já existe uma conta com esse email"),
    ).toBeTruthy();
  });
});

describe("aceitar convite", () => {
  function criar(senha: string, repetida = senha) {
    fireEvent.change(screen.getByLabelText(/^Senha/), {
      target: { value: senha },
    });
    fireEvent.change(screen.getByLabelText("Repita a senha"), {
      target: { value: repetida },
    });
    fireEvent.click(
      screen.getByRole("button", { name: "Criar senha e entrar" }),
    );
  }

  it("cria a conta e entra", async () => {
    let corpo: unknown;
    servidor.use(
      http.post("*/v1/convites/aceitar", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({
          id: CONVITE.id,
          nome: "Bia",
          email: CONVITE.email,
          papel: "atendente",
        });
      }),
    );
    const aoEntrar = vi.fn();
    montar(<AceitarConvite token="abc" aoEntrar={aoEntrar} />);
    criar("senha-boa-123");
    await vi.waitFor(() => expect(aoEntrar).toHaveBeenCalled());
    expect(corpo).toEqual({ token: "abc", senha: "senha-boa-123" });
  });

  it("senhas diferentes não chamam a API", () => {
    montar(<AceitarConvite token="abc" aoEntrar={vi.fn()} />);
    criar("senha-boa-123", "outra-senha-1");
    expect(screen.getByText("As senhas não conferem")).toBeTruthy();
  });

  it("410 mostra que o convite não vale mais", async () => {
    const frase = "Este convite não vale mais. Peça outro ao administrador.";
    servidor.use(
      http.post("*/v1/convites/aceitar", () =>
        HttpResponse.json({ title: frase }, { status: 410 }),
      ),
    );
    montar(<AceitarConvite token="velho" aoEntrar={vi.fn()} />);
    criar("senha-boa-123");
    expect(await screen.findByText(frase)).toBeTruthy();
  });
});
