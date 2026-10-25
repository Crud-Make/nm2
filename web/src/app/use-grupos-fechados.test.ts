import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { CHAVE_GRUPOS_FECHADOS, useGruposFechados } from "./use-grupos-fechados";

describe("useGruposFechados", () => {
  beforeEach(() => localStorage.clear());
  afterEach(() => vi.restoreAllMocks());

  it("começa com todos os grupos abertos", () => {
    const { result } = renderHook(useGruposFechados);
    expect(result.current.fechado("atendimento")).toBe(false);
    expect(result.current.fechado("canais")).toBe(false);
  });

  it("alterna, grava e relê o que ficou fechado", () => {
    const { result } = renderHook(useGruposFechados);
    act(() => result.current.alternar("canais"));
    expect(result.current.fechado("canais")).toBe(true);
    expect(localStorage.getItem(CHAVE_GRUPOS_FECHADOS)).toBe('["canais"]');
    expect(renderHook(useGruposFechados).result.current.fechado("canais")).toBe(true);

    act(() => result.current.alternar("canais"));
    expect(result.current.fechado("canais")).toBe(false);
    expect(localStorage.getItem(CHAVE_GRUPOS_FECHADOS)).toBe("[]");
  });

  it("ignora ids desconhecidos e JSON quebrado", () => {
    localStorage.setItem(CHAVE_GRUPOS_FECHADOS, '["canais","financeiro",3]');
    expect(renderHook(useGruposFechados).result.current.fechado("canais")).toBe(true);

    localStorage.setItem(CHAVE_GRUPOS_FECHADOS, "{quebrado");
    expect(renderHook(useGruposFechados).result.current.fechado("canais")).toBe(false);
  });

  it("sem armazenamento fica tudo aberto e alternar não quebra", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("bloqueado");
    });
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("bloqueado");
    });
    const { result } = renderHook(useGruposFechados);
    expect(result.current.fechado("atendimento")).toBe(false);
    act(() => result.current.alternar("atendimento"));
    expect(result.current.fechado("atendimento")).toBe(true);
  });
});
