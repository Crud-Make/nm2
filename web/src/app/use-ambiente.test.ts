import { act, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { CHAVE_AMBIENTE, lerAmbiente, useAmbiente } from "./use-ambiente";

describe("useAmbiente", () => {
  afterEach(() => {
    localStorage.clear();
    vi.restoreAllMocks();
  });

  it("abre no Jurídico e grava a troca", () => {
    const { result } = renderHook(useAmbiente);
    expect(result.current.ambiente).toBe("juridico");
    result.current.trocar("empresarial");
    expect(localStorage.getItem(CHAVE_AMBIENTE)).toBe("empresarial");
    expect(lerAmbiente()).toBe("empresarial");
  });

  it("com o armazenamento bloqueado abre no Jurídico e a troca não quebra", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("bloqueado");
    });
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("bloqueado");
    });
    const { result } = renderHook(useAmbiente);
    expect(result.current.ambiente).toBe("juridico");
    expect(() => result.current.trocar("empresarial")).not.toThrow();
  });

  it("a troca chega no painel que já está aberto", () => {
    const menu = renderHook(useAmbiente);
    const painel = renderHook(useAmbiente);
    act(() => menu.result.current.trocar("empresarial"));
    expect(painel.result.current.ambiente).toBe("empresarial");
  });
});
