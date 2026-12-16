import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

// mesmas chaves da tela de Conexões: conectar aqui atualiza lá e vice-versa
const chaveDaLista = ["conexoes"] as const;
const chaveDoGmail = ["conexoes", "gmail"] as const;

export function useSouAdmin() {
  return useQuery({
    queryKey: ["chat", "eu"],
    staleTime: Infinity,
    queryFn: async () => exigir(await cliente.GET("/v1/eu"), "ler sessão"),
    select: (eu) => eu.papel === "admin",
  });
}

export function useConexoesDoEscritorio() {
  return useQuery({
    queryKey: chaveDaLista,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/conexoes"), "listar conexões").itens,
  });
}

export function useGmailDoEscritorio() {
  return useQuery({
    queryKey: chaveDoGmail,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/conexoes/gmail"), "ler Gmail"),
  });
}

// o Google devolve para /v1/conexoes/gmail/retorno, que cai em Conexões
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
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaveDoGmail }),
  });
}
