import { useCallback, useState } from "react";

export type Ambiente = "juridico" | "empresarial";

export const CHAVE_AMBIENTE = "nm-one:area-ativa";

// sem armazenamento ou com valor desconhecido, o escritório abre no Jurídico (spec 032)
export function lerAmbiente(): Ambiente {
  try {
    return localStorage.getItem(CHAVE_AMBIENTE) === "empresarial" ? "empresarial" : "juridico";
  } catch {
    return "juridico";
  }
}

function gravarAmbiente(ambiente: Ambiente) {
  try {
    localStorage.setItem(CHAVE_AMBIENTE, ambiente);
  } catch {
    // armazenamento bloqueado: a escolha vale só até recarregar
  }
}

export function useAmbiente() {
  const [ambiente, setAmbiente] = useState(lerAmbiente);
  const trocar = useCallback((novo: Ambiente) => {
    gravarAmbiente(novo);
    setAmbiente(novo);
  }, []);
  return { ambiente, trocar };
}
