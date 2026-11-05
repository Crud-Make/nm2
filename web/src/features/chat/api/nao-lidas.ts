import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chat";

// soma das não lidas; o aviso chat.* do SSE invalida o prefixo "chat" e o número se relê (spec 041, item 27)
export function useNaoLidas() {
  return useQuery({
    queryKey: chaves.naoLidas,
    queryFn: async () => exigir(await cliente.GET("/v1/chat/nao-lidas"), "contar não lidas").total,
  });
}
