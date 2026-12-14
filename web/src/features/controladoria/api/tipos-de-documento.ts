import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type TipoDeDocumento = components["schemas"]["OpcaoDeLista"];

// nomes prontos dos anexos, da lista da plataforma que o admin ajusta (spec 070, cenário 5)
export function useTiposDeDocumento() {
  return useQuery({
    queryKey: ["controladoria", "tipos-de-documento"],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/listas/{tipo}", {
          params: { path: { tipo: "tipo_documento" } },
        }),
        "listar tipos de documento",
      ).filter((o) => o.ativa),
    staleTime: 5 * 60_000,
  });
}

// o tipo vem do começo do nome: "Documento médico — laudo" ainda é documento médico; o rótulo mais
// longo ganha ("Comprovante de endereço" antes de um "Comprovante" que exista)
export function tipoDoNome(
  nome: string,
  tipos: TipoDeDocumento[],
): string | undefined {
  const limpo = nome.trim().toLocaleLowerCase("pt-BR");
  return tipos
    .filter((t) => limpo.startsWith(t.rotulo.toLocaleLowerCase("pt-BR")))
    .sort((a, b) => b.rotulo.length - a.rotulo.length)[0]?.chave;
}
