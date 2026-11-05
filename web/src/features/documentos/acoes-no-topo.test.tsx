import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { AcoesDeDocumentoNoTopo } from "./componentes/acoes-no-topo";

const abrir = (rotulo: string) => fireEvent.click(screen.getByRole("button", { name: rotulo }));

describe("ações de documento no topo", () => {
  it("o escanear abre o painel com as opções do computador e o Esc fecha", () => {
    render(<AcoesDeDocumentoNoTopo aoAbrirPasta={vi.fn()} />);
    const gatilho = screen.getByRole("button", { name: "Escanear documento" });
    expect(gatilho.getAttribute("aria-haspopup")).toBe("menu");
    abrir("Escanear documento");
    expect(gatilho.getAttribute("aria-expanded")).toBe("true");
    const itens = screen.getAllByRole("menuitem").map((i) => i.textContent);
    expect(itens).toEqual([
      expect.stringContaining("Escolher fotos do documento"),
      expect.stringContaining("Abrir o scanner"),
    ]);
    expect(document.activeElement).toBe(screen.getAllByRole("menuitem")[0]);
    fireEvent.keyDown(screen.getByRole("menu"), { key: "Escape" });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(gatilho);
  });

  it("Abrir o scanner abre a janela do scanner", () => {
    render(<AcoesDeDocumentoNoTopo aoAbrirPasta={vi.fn()} />);
    abrir("Escanear documento");
    fireEvent.click(screen.getByRole("menuitem", { name: /Abrir o scanner/ }));
    expect(screen.queryByRole("menu")).toBeNull();
    expect(screen.getByText("Use a câmera do celular para digitalizar o papel")).toBeTruthy();
  });

  it("Escolher fotos abre o seletor de arquivos", () => {
    render(<AcoesDeDocumentoNoTopo aoAbrirPasta={vi.fn()} />);
    const clique = vi.spyOn(screen.getByLabelText("Fotos do documento"), "click");
    abrir("Escanear documento");
    fireEvent.click(screen.getByRole("menuitem", { name: /Escolher fotos do documento/ }));
    expect(clique).toHaveBeenCalled();
  });

  it("o converter mostra Imagem para PDF e abre o conversor; clique fora fecha", () => {
    render(<AcoesDeDocumentoNoTopo aoAbrirPasta={vi.fn()} />);
    abrir("Converter documento");
    expect(screen.getAllByRole("menuitem")).toHaveLength(1);
    fireEvent.pointerDown(document.body);
    expect(screen.queryByRole("menu")).toBeNull();
    abrir("Converter documento");
    fireEvent.click(screen.getByRole("menuitem", { name: /Imagem para PDF/ }));
    expect(screen.getByText("Junta fotos JPG, PNG ou WEBP num PDF só")).toBeTruthy();
  });
});
