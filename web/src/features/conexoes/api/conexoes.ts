import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";

export function useConexoes() {
  return useQuery({
    queryKey: chaves.lista,
    queryFn: async () => exigir(await cliente.GET("/v1/conexoes"), "listar conexões").itens,
  });
}

export type CanalDoToken = "whatsapp" | "instagram";

// o token vai só no corpo do PUT: nunca na URL, em log ou na chave de cache
export function useTrocarToken(canal: CanalDoToken) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (token: string) => {
      const opcoes = { body: { token } };
      const resultado =
        canal === "whatsapp"
          ? await cliente.PUT("/v1/conexoes/whatsapp/token", opcoes)
          : await cliente.PUT("/v1/conexoes/instagram/token", opcoes);
      return exigir(resultado, "trocar token");
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.lista }),
  });
}

export function useConectarOutlook() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () => exigir(await cliente.POST("/v1/conexoes/outlook"), "conectar Outlook"),
    onSuccess: (dados) => queryClient.setQueryData(chaves.outlook, dados),
  });
}

// pergunta a cada 3 s enquanto o login da Microsoft está aguardando
export function useSituacaoDoOutlook(ativo: boolean) {
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: chaves.outlook,
    enabled: ativo,
    refetchInterval: (consulta) => (consulta.state.data?.situacao === "aguardando" ? 3000 : false),
    queryFn: async () => {
      const dados = exigir(await cliente.GET("/v1/conexoes/outlook"), "situação do Outlook");
      if (dados.situacao === "conectado") {
        void queryClient.invalidateQueries({ queryKey: chaves.lista });
      }
      return dados;
    },
  });
}

export interface PedidoDoNumero {
  wabaId: string;
  phoneNumberId: string;
  token: string;
}

// cadastro manual do número oficial (spec 030, item 16); o token vai só no corpo e nunca volta
export function useConectarNumero() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: PedidoDoNumero) =>
      exigir(
        await cliente.POST("/v1/conexoes/whatsapp/numeros", { body }),
        "conectar número do WhatsApp",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.lista }),
  });
}
