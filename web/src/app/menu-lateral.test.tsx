import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  RouterProvider,
} from "@tanstack/react-router";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { MenuLateral } from "./menu-lateral";
import { CHAVE_AMBIENTE } from "./use-ambiente";
import type { Tema } from "./use-tema";

interface Opcoes {
  recolhido?: boolean;
  rota?: string;
  dono?: boolean;
  aoSair?: () => void;
  tema?: Tema;
  aoMudarTema?: (tema: Tema) => void;
  contadores?: Partial<Record<string, number>>;
}

function montar({
  recolhido = false,
  rota = "/caixa?aba=fila",
  dono = false,
  aoSair = () => {},
  tema = "claro",
  aoMudarTema = () => {},
  contadores,
}: Opcoes = {}) {
  const raiz = createRootRoute({
    component: () => (
      <>
        <MenuLateral
          recolhido={recolhido}
          gavetaAberta={false}
          aoFecharGaveta={() => {}}
          aoFecharComEsc={() => {}}
          donoPlataforma={dono}
          admin
          nome="Ana Lima"
          escritorio="Escritório Demo"
          tema={tema}
          aoMudarTema={aoMudarTema}
          aoSair={aoSair}
          saindo={false}
          contadores={contadores}
        />
        <Outlet />
      </>
    ),
  });
  const tela = (path: string) => createRoute({ getParentRoute: () => raiz, path });
  const router = createRouter({
    routeTree: raiz.addChildren([
      tela("/dashboard"),
      tela("/caixa"),
      tela("/chat"),
      tela("/processos"),
      tela("/controladoria"),
      tela("/audiencias"),
      tela("/producao-juridica"),
      tela("/minutonm"),
      tela("/calculos"),
      tela("/funil-vendas"),
      tela("/agente"),
      tela("/conhecimento"),
      tela("/conexoes"),
      tela("/templates"),
      tela("/chaves"),
      tela("/equipe"),
      tela("/financeiro"),
      tela("/marketing"),
    ]),
    history: createMemoryHistory({ initialEntries: [rota] }),
  });
  render(<RouterProvider router={router} />);
}

const escondidos = ["Business Intelligence"];

beforeEach(() => localStorage.clear());
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe("Selo de não lidas do Chat (spec 041, item 27)", () => {
  it("mostra as não lidas no Chat e esconde o selo sem nenhuma", async () => {
    localStorage.setItem(CHAVE_AMBIENTE, "empresarial");
    montar({ contadores: { chat: 3 } });
    const chat = await screen.findByRole("link", { name: "Chat, 3 mensagens novas" });
    expect(chat.textContent).toContain("3");
    cleanup();
    montar({ contadores: { chat: 120 } });
    expect(
      await screen.findByRole("link", { name: "Chat, mais de 99 mensagens novas" }),
    ).toBeTruthy();
    expect(screen.getByText("99+")).toBeTruthy();
    cleanup();
    montar({ contadores: { chat: 0 } });
    expect(await screen.findByRole("link", { name: "Chat" })).toBeTruthy();
  });
});

describe("Menu lateral do NM ONE", () => {
  it("mostra a marca, o Jurídico e os blocos com tela", async () => {
    montar();
    expect(await screen.findByRole("img", { name: "NM ONE" })).toBeTruthy();
    expect(screen.getByRole("tab", { name: "Jurídico" }).getAttribute("aria-selected")).toBe(
      "true",
    );
    expect(screen.getByText("Começo do dia")).toBeTruthy();
    expect(screen.getByText("Casos")).toBeTruthy();
    expect(screen.getByText("Trabalho técnico")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Caixa de entrada" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Processos" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Controladoria" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Audiências" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Produção Jurídica" })).toBeTruthy();
    expect(screen.queryByRole("link", { name: "MinutoNM" })).toBeNull();
    expect(screen.getByRole("link", { name: "Cálculos" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Conta de Ana Lima" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Mudar para o tema escuro" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Conexões" })).toBeTruthy();
    expect(screen.queryByRole("link", { name: "Funil de Vendas" })).toBeNull();
    expect(screen.queryByRole("link", { name: "Recebimentos" })).toBeNull();
    expect(screen.queryByRole("link", { name: "Equipe" })).toBeNull();
    for (const nome of escondidos) expect(screen.queryByText(nome)).toBeNull();
  });

  it("troca para o Empresarial, esconde o jurídico e lembra na próxima visita", async () => {
    montar();
    fireEvent.click(await screen.findByRole("tab", { name: "Empresarial" }));
    expect(screen.queryByRole("link", { name: "Processos" })).toBeNull();
    expect(screen.queryByRole("link", { name: "MinutoNM" })).toBeNull();
    expect(screen.getByRole("link", { name: "Caixa de entrada" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Funil de Vendas" })).toBeTruthy();
    expect(screen.getByText("Comercial")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Financeiro" })).toBeTruthy();
    expect(screen.queryByRole("link", { name: "Recebimentos" })).toBeNull();
    expect(screen.getByRole("link", { name: "Chat" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Equipe" })).toBeTruthy();
    expect(screen.getByText("Gestão")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Marketing e Vendas" })).toBeTruthy();
    expect(screen.getByText("Comercial")).toBeTruthy();
    expect(localStorage.getItem(CHAVE_AMBIENTE)).toBe("empresarial");
    cleanup();
    montar();
    expect(
      (await screen.findByRole("tab", { name: "Empresarial" })).getAttribute("aria-selected"),
    ).toBe("true");
    expect(screen.queryByRole("link", { name: "Processos" })).toBeNull();
    expect(screen.getByRole("link", { name: "Financeiro" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Equipe" })).toBeTruthy();
  });

  it("com o armazenamento bloqueado abre no Jurídico e a troca não quebra", async () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("bloqueado");
    });
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("bloqueado");
    });
    montar();
    const empresarial = await screen.findByRole("tab", { name: "Empresarial" });
    expect(screen.getByRole("tab", { name: "Jurídico" }).getAttribute("aria-selected")).toBe(
      "true",
    );
    expect(() => fireEvent.click(empresarial)).not.toThrow();
    expect(screen.getByRole("tab", { name: "Empresarial" }).getAttribute("aria-selected")).toBe(
      "true",
    );
  });

  it("recolhido esconde os títulos no desktop e o seletor vira um botão", async () => {
    montar({ recolhido: true });
    expect((await screen.findByText("Começo do dia")).className).toContain("md:hidden");
    expect(screen.getByRole("tablist").className).toContain("md:hidden");
    const botao = screen.getByRole("button", { name: /Trocar de ambiente/, hidden: true });
    expect(botao.parentElement?.className).toContain("md:block");
  });
});

describe("endereço, configurações e conta", () => {
  it("abrir Processos pelo endereço marca o item e volta para o Jurídico", async () => {
    localStorage.setItem(CHAVE_AMBIENTE, "empresarial");
    montar({ rota: "/processos" });
    const processos = await screen.findByRole("link", { name: "Processos" });
    expect(processos.getAttribute("data-status")).toBe("active");
    expect(screen.getByRole("tab", { name: "Jurídico" }).getAttribute("aria-selected")).toBe(
      "true",
    );
  });

  it("abrir Equipe pelo endereço marca o item e vai para o Empresarial", async () => {
    montar({ rota: "/equipe" });
    const equipe = await screen.findByRole("link", { name: "Equipe" });
    expect(equipe.getAttribute("data-status")).toBe("active");
    expect(screen.getByRole("tab", { name: "Empresarial" }).getAttribute("aria-selected")).toBe(
      "true",
    );
  });

  it("a caixa continua marcada em outra aba e não troca o ambiente", async () => {
    localStorage.setItem(CHAVE_AMBIENTE, "empresarial");
    montar({ rota: "/caixa?aba=todas" });
    const caixa = await screen.findByRole("link", { name: "Caixa de entrada" });
    expect(caixa.getAttribute("data-status")).toBe("active");
    expect(screen.getByRole("tab", { name: "Empresarial" }).getAttribute("aria-selected")).toBe(
      "true",
    );
  });

  it("abrir o Funil pelo endereço marca o item e volta para o Empresarial", async () => {
    localStorage.setItem(CHAVE_AMBIENTE, "juridico");
    montar({ rota: "/funil-vendas" });
    const funil = await screen.findByRole("link", { name: "Funil de Vendas" });
    expect(funil.getAttribute("data-status")).toBe("active");
    expect(screen.getByRole("tab", { name: "Empresarial" }).getAttribute("aria-selected")).toBe(
      "true",
    );
  });

  it("Agentes de IA é bloco do menu e Chaves não fica nas configurações", async () => {
    montar({ rota: "/agente" });
    const agente = await screen.findByRole("link", { name: "Agente" });
    expect(agente.getAttribute("aria-current")).toBe("page");
    expect(screen.getByText("Agentes de IA")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Configurações" }));
    expect(screen.getByRole("menuitem", { name: "Respostas rápidas" })).toBeTruthy();
    expect(screen.queryByRole("menuitem", { name: "Chaves" })).toBeNull();
    cleanup();
    montar({ dono: true });
    fireEvent.click(await screen.findByRole("button", { name: "Configurações" }));
    expect(screen.queryByRole("menuitem", { name: "Chaves" })).toBeNull();
  });

  it("Sair da conta encerra a sessão e o tema alterna claro e escuro", async () => {
    const aoSair = vi.fn();
    const aoMudarTema = vi.fn();
    montar({ aoSair, tema: "escuro", aoMudarTema });
    fireEvent.click(await screen.findByRole("button", { name: "Conta de Ana Lima" }));
    expect(screen.getByText("Escritório Demo")).toBeTruthy();
    fireEvent.click(screen.getByRole("menuitem", { name: "Sair da conta" }));
    expect(aoSair).toHaveBeenCalledOnce();
    fireEvent.click(screen.getByRole("button", { name: "Mudar para o tema claro" }));
    expect(aoMudarTema).toHaveBeenCalledWith("claro");
  });
});
