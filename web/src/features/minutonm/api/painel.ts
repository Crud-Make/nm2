import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { exigirComDetalhe } from "./problema";

export type PainelMinutas = components["schemas"]["PainelMinutas"];
export type PainelUso = components["schemas"]["PainelUso"];
export type UsoDoAdvogado = PainelMinutas["advogados"][number];

// uso do mês (spec 056-G, item 28); sem `mes`, o servidor usa o corrente e devolve qual foi.
// O atendente recebe só a própria linha; o gestor, todos ou o `advogadoId` escolhido.
export function usePainel(mes: string | undefined, advogadoId?: string) {
  return useQuery({
    queryKey: chaves.painel(mes, advogadoId),
    queryFn: async () => {
      const query = { mes, advogadoId };
      return exigirComDetalhe(
        await cliente.GET("/v1/minutas/painel", { params: { query } }),
        "ler o painel",
      );
    },
  });
}
