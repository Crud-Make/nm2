import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import type { Eu } from "@/api/tipos";

import { MenuDoPerfil } from "./menu-do-perfil";

const usuario: Eu = {
  id: "u1",
  nome: "Ana Lima",
  email: "ana@exemplo.com",
  papel: "admin",
  escritorio: { id: "e1", nome: "Escritório Demo" },
};

function montar(aoMudarTema = vi.fn()) {
  render(
    <MenuDoPerfil
      usuario={usuario}
      tema="escuro"
      aoMudarTema={aoMudarTema}
      aoSair={() => {}}
      saindo={false}
    />,
  );
  return screen.getByRole("button", { name: "Perfil de Ana Lima" });
}

describe("MenuDoPerfil", () => {
  it("abre e fecha com clique, e Esc fecha devolvendo o foco", () => {
    const gatilho = montar();
    expect(gatilho.textContent).toBe("AL");
    fireEvent.click(gatilho);
    expect(screen.getByRole("menu")).toBeTruthy();
    expect(screen.getByText("Escritório Demo")).toBeTruthy();
    fireEvent.click(gatilho);
    expect(screen.queryByRole("menu")).toBeNull();
    fireEvent.click(gatilho);
    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(gatilho);
  });

  it("marca o tema atual e avisa a troca", () => {
    const aoMudarTema = vi.fn();
    fireEvent.click(montar(aoMudarTema));
    const escuro = screen.getByRole("menuitemradio", { name: "Escuro" });
    expect(escuro.getAttribute("aria-checked")).toBe("true");
    fireEvent.click(screen.getByRole("menuitemradio", { name: "Claro" }));
    expect(aoMudarTema).toHaveBeenCalledWith("claro");
  });
});
