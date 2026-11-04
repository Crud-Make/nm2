import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

// fora do prefixo "chat": o aviso do SSE relê o chat, e o acha-ou-cria não precisa repetir
const chavePasta = (clienteId: string) => ["chat-da-pasta", clienteId] as const;

// acha a conversa da pasta ou cria o grupo com a equipe toda; quem abre entra (spec 041, item 26)
export function useConversaDaPasta(clienteId: string) {
  return useQuery({
    queryKey: chavePasta(clienteId),
    staleTime: Infinity,
    queryFn: async () =>
      exigir(
        await cliente.POST("/v1/clientes/{id}/chat", { params: { path: { id: clienteId } } }),
        "abrir a conversa da pasta",
      ),
  });
}
