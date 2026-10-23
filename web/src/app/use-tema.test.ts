import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { iniciarTema, useTema } from "./use-tema";

function simularMidia(escuroInicial: boolean) {
  const ouvintes: Array<() => void> = [];
  const midia = {
    matches: escuroInicial,
    addEventListener: (_evento: string, ouvinte: () => void) => ouvintes.push(ouvinte),
  };
  vi.stubGlobal("matchMedia", () => midia);
  return (escuro: boolean) => {
    midia.matches = escuro;
    ouvintes.forEach((ouvinte) => ouvinte());
  };
}

const temaNoHtml = () => document.documentElement.dataset.tema;

describe("useTema", () => {
  beforeEach(() => localStorage.clear());
  afterEach(() => {
    vi.unstubAllGlobals();
    delete document.documentElement.dataset.tema;
  });

  it("começa em Sistema quando nada foi salvo", () => {
    simularMidia(false);
    expect(renderHook(useTema).result.current.tema).toBe("sistema");
  });

  it("salva a escolha e põe o escuro no html", () => {
    simularMidia(false);
    const { result } = renderHook(useTema);
    act(() => result.current.mudar("escuro"));
    expect(localStorage.getItem("nm2:tema")).toBe("escuro");
    expect(temaNoHtml()).toBe("escuro");
    expect(renderHook(useTema).result.current.tema).toBe("escuro");
  });

  it("em Sistema segue a mídia ao vivo", () => {
    const mudarMidia = simularMidia(false);
    iniciarTema();
    expect(temaNoHtml()).toBeUndefined();
    mudarMidia(true);
    expect(temaNoHtml()).toBe("escuro");
  });

  it("escolha fixa ignora a mídia", () => {
    const mudarMidia = simularMidia(true);
    localStorage.setItem("nm2:tema", "claro");
    iniciarTema();
    mudarMidia(true);
    expect(temaNoHtml()).toBeUndefined();
  });
});
