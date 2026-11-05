import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { Cabecalho } from "./cabecalho";
import { ITENS_DO_MENU } from "./catalogo-do-menu";

vi.mock("@tanstack/react-router", async (original) => ({
  ...(await original<typeof import("@tanstack/react-router")>()),
  useNavigate: () => vi.fn(),
}));
vi.mock("@/features/avisos", () => ({ Sino: () => null }));

afterEach(cleanup);

const montar = () =>
  render(
    <Cabecalho refDoBotao={{ current: null }} menuExpandido aoAlternarMenu={() => undefined} />,
  );

describe("ações de documento no topo (spec 031-D, como o NM ONE AppLayout.tsx:43)", () => {
  it("mostra Escanear e Converter, nessa ordem", () => {
    montar();
    const rotulos = screen
      .getAllByRole("button")
      .map((b) => b.getAttribute("aria-label"))
      .filter((r) => r?.includes("documento"));
    expect(rotulos).toEqual(["Escanear documento", "Converter documento"]);
  });

  it("Escanear abre o scanner", () => {
    montar();
    fireEvent.click(screen.getByRole("button", { name: "Escanear documento" }));
    expect(screen.getByRole("dialog")).toBeTruthy();
    expect(screen.getByRole("dialog").textContent).toMatch(/Escanear documento/);
  });

  it("Converter abre o conversor", () => {
    montar();
    fireEvent.click(screen.getByRole("button", { name: "Converter documento" }));
    expect(screen.getByRole("dialog").textContent).toMatch(/Imagem para PDF/);
  });

  it("o menu lateral não tem Documentos", () => {
    expect(ITENS_DO_MENU.map((i) => i.rotulo)).not.toContain("Documentos");
  });
});
