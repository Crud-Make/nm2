import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import { chaves } from "./chat";

export type Marcacao =
  paths["/v1/chat/mencoes"]["get"]["responses"]["200"]["content"]["application/json"]["itens"][number];

// mesma cadência do useNaoLidas: o aviso chat.* do SSE invalida o prefixo "chat" e a lista se relê
export function useMarcacoes() {
  return useQuery({
    queryKey: chaves.mencoes,
    queryFn: async () => exigir(await cliente.GET("/v1/chat/mencoes"), "ler marcações"),
  });
}
