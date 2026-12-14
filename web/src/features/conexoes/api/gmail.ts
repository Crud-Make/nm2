import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

const chave = ["conexoes", "gmail"] as const;

export function useGmail() {
  return useQuery({
    queryKey: chave,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/conexoes/gmail"), "ler Gmail"),
  });
}

// o Google devolve para /v1/conexoes/gmail/retorno, que volta a Conexões
export function useConectarGmail() {
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.POST("/v1/conexoes/gmail/autorizar"),
        "conectar Gmail",
      ).url,
    onSuccess: (url) => window.location.assign(url),
  });
}

export function useDesconectarGmail() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      exigir(await cliente.DELETE("/v1/conexoes/gmail"), "desconectar Gmail"),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chave }),
  });
}
