import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  RouterProvider,
} from "@tanstack/react-router";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { MenuLateral } from "./menu-lateral";

function montar({ recolhido = false, rota = "/caixa?aba=fila", aoSair = () => {} } = {}) {
  const raiz = createRootRoute({
    component: () => (
      <>
        <MenuLateral
          recolhido={recolhido}
          gavetaAberta={false}
          aoFecharGaveta={() => {}}
          aoFecharComEsc={() => {}}
          aoAlternar={() => {}}
          donoPlataforma={false}
          aoSair={aoSair}
          saindo={false}
        />
        <Outlet />
      </>
    ),
  });
  const tela = (path: string) => createRoute({ getParentRoute: () => raiz, path });
  const router = createRouter({
    routeTree: raiz.addChildren([
      tela("/caixa"),
      tela("/agente"),
      tela("/conexoes"),
      tela("/templates"),
    ]),
    history: createMemoryHistory({ initialEntries: [rota] }),
  });
  render(<RouterProvider router={router} />);
}

const titulo = (nome: string) => screen.findByRole("button", { name: nome });

beforeEach(() => localStorage.clear());
afterEach(cleanup);

describe("MenuLateral", () => {
  it("mostra só os grupos com tela, na ordem da spec", async () => {
    montar();
    await titulo("Atendimento");
    const titulos = screen
      .getAllByRole("button")
      .filter((botao) => botao.getAttribute("aria-controls")?.startsWith("menu-grupo-"))
      .map((botao) => botao.textContent);
    expect(titulos).toEqual(["Atendimento", "Jurídico", "Agentes de IA", "Canais"]);
    expect(screen.queryByText("CRM")).toBeNull();
    expect(screen.queryByText("Agenda")).toBeNull();
    const nomes = screen.getAllByRole("link").map((link) => link.textContent);
    expect(nomes).toEqual([
      "Caixa de entrada",
      "Processos",
      "MinutoNM",
      "Agente",
      "Conhecimento",
      "Conexões",
      "Templates",
    ]);
  });

  it("o título de Canais fecha e abre o grupo", async () => {
    montar();
    const canais = await titulo("Canais");
    expect(canais.getAttribute("aria-expanded")).toBe("true");
    expect(canais.getAttribute("aria-controls")).toBe("menu-grupo-canais");
    fireEvent.click(canais);
    expect(canais.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByRole("link", { name: "Conexões" })).toBeNull();
    expect(screen.queryByRole("link", { name: "Templates" })).toBeNull();
    expect(screen.getByRole("link", { name: "Caixa de entrada" })).toBeTruthy();
    fireEvent.click(canais);
    expect(canais.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("link", { name: "Templates" })).toBeTruthy();
  });

  it("recolhido: sem título no desktop, tudo aberto e uma linha entre cada grupo", async () => {
    localStorage.setItem("nm2:menu-grupos-fechados", JSON.stringify(["canais"]));
    montar({ recolhido: true });
    const canais = await titulo("Canais");
    expect(canais.className).toContain("md:hidden");
    expect(screen.getByRole("button", { name: "Atendimento" }).className).toContain("md:hidden");
    const conexoes = screen.getByRole("link", { name: "Conexões" });
    expect(conexoes.getAttribute("title")).toBe("Conexões");
    expect(screen.getByRole("link", { name: "Templates" })).toBeTruthy();
    expect(screen.getAllByRole("separator")).toHaveLength(3);
  });

  it("aberto não tem linha entre os grupos", async () => {
    montar();
    await titulo("Canais");
    expect(screen.queryByRole("separator")).toBeNull();
  });

  it("marca o item da rota atual", async () => {
    montar({ rota: "/templates" });
    const menu = await screen.findByRole("navigation", { name: "Menu principal" });
    const templates = await within(menu).findByRole("link", { name: "Templates" });
    expect(templates.getAttribute("data-status")).toBe("active");
    const caixa = within(menu).getByRole("link", { name: "Caixa de entrada" });
    expect(caixa.getAttribute("data-status")).toBeNull();
  });

  it("a caixa continua marcada em outra aba", async () => {
    montar({ rota: "/caixa?aba=todas" });
    const caixa = await screen.findByRole("link", { name: "Caixa de entrada" });
    expect(caixa.getAttribute("data-status")).toBe("active");
  });

  it("Sair fica no fim do menu e encerra a sessão", async () => {
    const aoSair = vi.fn();
    montar({ aoSair });
    const menu = await screen.findByRole("navigation", { name: "Menu principal" });
    const sair = within(menu).getByRole("button", { name: "Sair" });
    const itens = within(menu).getAllByRole("button");
    expect(itens.at(-1)).toBe(sair);
    fireEvent.click(sair);
    expect(aoSair).toHaveBeenCalledOnce();
  });
});
