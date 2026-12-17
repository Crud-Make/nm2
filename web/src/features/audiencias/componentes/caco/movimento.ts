import { useSyncExternalStore } from "react";

const CONSULTA = "(prefers-reduced-motion: reduce)";

function lista() {
  return typeof window.matchMedia === "function" ? window.matchMedia(CONSULTA) : undefined;
}

function assinar(aviso: () => void) {
  const m = lista();
  m?.addEventListener("change", aviso);
  return () => m?.removeEventListener("change", aviso);
}

// true quando a pessoa pediu menos movimento no sistema: o Caco fica parado e o texto vem inteiro
export function useMenosMovimento(): boolean {
  return useSyncExternalStore(
    assinar,
    () => lista()?.matches ?? false,
    () => false,
  );
}
