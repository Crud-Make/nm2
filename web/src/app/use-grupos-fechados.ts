import { useCallback, useState } from "react";

import { GRUPOS_DO_MENU, type IdDoGrupo } from "./catalogo-do-menu";

export const CHAVE_GRUPOS_FECHADOS = "nm2:menu-grupos-fechados";

const IDS_CONHECIDOS: ReadonlySet<string> = new Set(GRUPOS_DO_MENU.map((grupo) => grupo.id));

function ehIdDoGrupo(valor: unknown): valor is IdDoGrupo {
  return typeof valor === "string" && IDS_CONHECIDOS.has(valor);
}

// sem armazenamento ou com JSON quebrado, todos os grupos ficam abertos
function lerFechados(): ReadonlySet<IdDoGrupo> {
  try {
    const salvo: unknown = JSON.parse(localStorage.getItem(CHAVE_GRUPOS_FECHADOS) ?? "[]");
    return new Set(Array.isArray(salvo) ? salvo.filter(ehIdDoGrupo) : []);
  } catch {
    return new Set();
  }
}

function gravarFechados(fechados: ReadonlySet<IdDoGrupo>) {
  try {
    localStorage.setItem(CHAVE_GRUPOS_FECHADOS, JSON.stringify([...fechados]));
  } catch {
    // sem armazenamento (aba privada): o menu só não lembra os grupos fechados
  }
}

export function useGruposFechados() {
  const [fechados, setFechados] = useState(lerFechados);

  const fechado = useCallback((id: IdDoGrupo) => fechados.has(id), [fechados]);

  const alternar = useCallback(
    (id: IdDoGrupo) => {
      const proximos = new Set(fechados);
      if (proximos.has(id)) proximos.delete(id);
      else proximos.add(id);
      gravarFechados(proximos);
      setFechados(proximos);
    },
    [fechados],
  );

  return { fechado, alternar };
}
