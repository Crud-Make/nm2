import { useQuery } from "@tanstack/react-query";
import { useSyncExternalStore } from "react";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

export type Novidade =
  paths["/v1/controladoria/novidades"]["get"]["responses"]["200"]["content"]["application/json"]["itens"][number];

// shortcut: "visto em" no localStorage (por usuário e navegador); vira rota se precisar sincronizar entre aparelhos
const chave = (usuarioId: string) => `nm:controladoria:visto:${usuarioId}`;
const ouvintes = new Set<() => void>();

export function marcarNovidadesVistas(usuarioId: string) {
  localStorage.setItem(chave(usuarioId), new Date().toISOString());
  ouvintes.forEach((o) => o());
}

function useVistoEm(usuarioId: string) {
  return useSyncExternalStore(
    (o) => (ouvintes.add(o), () => ouvintes.delete(o)),
    () => localStorage.getItem(chave(usuarioId)) ?? "",
  );
}

export function useNovidades() {
  return useQuery({
    queryKey: ["controladoria", "novidades"],
    queryFn: async () => {
      const r = exigir(
        await cliente.GET("/v1/controladoria/novidades"),
        "novidades da controladoria",
      );
      return r.itens;
    },
    refetchInterval: 30_000,
  });
}

export function useNovidadesNaoVistas(usuarioId: string) {
  const { data } = useNovidades();
  const visto = useVistoEm(usuarioId);
  return (data ?? []).filter((n) => n.criadaEm > visto).length;
}
