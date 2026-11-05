import { useQueries, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import type { Pasta } from "./pasta";

export type Processo = components["schemas"]["Processo"];
export type Mensagem = components["schemas"]["Mensagem"];
type Contato = Pasta["contatos"][number];

const juntar = <T>(
  rs: { data?: T[]; isPending: boolean; isError: boolean; refetch: () => unknown }[],
) => ({
  dados: rs.flatMap((r) => r.data ?? []),
  carregando: rs.some((r) => r.isPending),
  erro: rs.some((r) => r.isError),
  tentar: () => rs.forEach((r) => void r.refetch()),
});

// o filtro cliente= ainda não existe em /v1/processos: um contato= por contato ligado (031-E, cenário 36)
export function useProcessosDaPasta(contatoIds: string[]) {
  return useQueries({
    queries: contatoIds.map((contato) => ({
      queryKey: ["controladoria", "processos", contato],
      queryFn: async () =>
        exigir(
          await cliente.GET("/v1/processos", { params: { query: { contato } } }),
          "listar processos",
        ).itens,
    })),
    combine: (rs) => {
      const j = juntar(rs);
      const vistos = new Set<string>();
      return { ...j, dados: j.dados.filter((p) => !vistos.has(p.id) && vistos.add(p.id)) };
    },
  });
}

// /v1/conversas não filtra por contato: busca pelo nome e fica só com a do contato (cenário 37)
export function useConversasDaPasta(contatos: Contato[]) {
  return useQueries({
    queries: contatos.map((c) => ({
      queryKey: ["controladoria", "conversas", c.id],
      queryFn: async () => {
        if (c.nome.trim().length < 2) return [];
        const pagina = exigir(
          await cliente.GET("/v1/conversas", {
            params: { query: { busca: c.nome.trim().slice(0, 80), limite: 100 } },
          }),
          "listar conversas",
        );
        return pagina.itens
          .filter((v) => v.contato.id === c.id)
          .map((v) => ({ id: v.id, canal: v.canal, contato: c.nome }));
      },
    })),
    combine: juntar,
  });
}

export function useMensagensDaConversa(conversaId: string) {
  return useQuery({
    queryKey: ["controladoria", "mensagens", conversaId],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/conversas/{id}/mensagens", {
          params: { path: { id: conversaId }, query: { limite: 50 } },
        }),
        "listar mensagens",
      ).itens.sort((a, b) => a.enviadaEm.localeCompare(b.enviadaEm)),
  });
}
