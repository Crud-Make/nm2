import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Resposta = paths["/v1/parcelas"]["get"]["responses"]["200"]["content"]["application/json"];
export type Recebivel = Resposta["itens"][number];

// parcelas em aberto que vencem no dia escolhido na agenda (spec 038, critério 14)
export function useAbertasDoDia(dia: string | null) {
  return useQuery({
    queryKey: ["financeiro", "abertas-do-dia", dia] as const,
    enabled: dia !== null,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/parcelas", {
          params: {
            query: {
              venceDe: dia ?? "",
              venceAte: dia ?? "",
              situacao: "aberta",
            },
          },
        }),
        "listar os clientes do dia",
      ),
  });
}

// abertas e pagas que vencem de segunda a domingo (spec 038, critério 15);
// sem `situacao` o servidor já deixa a cancelada fora (back/internal/financeiro/queries.sql)
export function useRecebiveisDaSemana(segunda: string, domingo: string) {
  return useQuery({
    queryKey: ["financeiro", "recebiveis-da-semana", segunda] as const,
    // o contrato pagina de 50 em 50; os totais da semana precisam de todas as páginas
    queryFn: async () => {
      const itens: Recebivel[] = [];
      for (let pagina = 1; ; pagina++) {
        const r = exigir(
          await cliente.GET("/v1/parcelas", {
            params: { query: { venceDe: segunda, venceAte: domingo, pagina } },
          }),
          "listar os recebíveis da semana",
        );
        itens.push(...r.itens);
        if (r.itens.length === 0 || itens.length >= r.total) return { itens, total: r.total };
      }
    },
  });
}

// o PDF é gerado no servidor (back/internal/financeiro/recebiveis_pdf.go)
export function useBaixarRecebiveisPdf() {
  return useMutation({
    mutationFn: async ({ segunda, domingo }: { segunda: string; domingo: string }) =>
      exigir(
        await cliente.GET("/v1/parcelas/pdf", {
          params: { query: { venceDe: segunda, venceAte: domingo } },
          parseAs: "blob",
        }),
        "baixar o PDF dos recebíveis",
      ),
  });
}
