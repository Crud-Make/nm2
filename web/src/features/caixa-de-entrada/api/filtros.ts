import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";

async function listarNumeros() {
  const resultado = await cliente.GET("/v1/whatsapp/numeros");
  return exigir(resultado, "listar números de WhatsApp").itens;
}

export function useNumerosWhatsapp() {
  return useQuery({ queryKey: chaves.numeros, queryFn: listarNumeros });
}

async function listarEtiquetasEmUso() {
  const resultado = await cliente.GET("/v1/etiquetas");
  return exigir(resultado, "listar etiquetas em uso").itens;
}

export function useEtiquetasEmUso() {
  return useQuery({
    queryKey: chaves.etiquetasEmUso,
    queryFn: listarEtiquetasEmUso,
  });
}

// só os agentes criados e não arquivados entram no filtro; os papéis do sistema ficam de fora (spec 029, cenário 15)
async function listarAgentesCriados() {
  const { itens } = exigir(await cliente.GET("/v1/agentes"), "listar agentes");
  return itens.flatMap(({ papel, id, nome, arquivadoEm }) =>
    papel === "criado" &&
    arquivadoEm === undefined &&
    id !== undefined &&
    nome !== undefined
      ? [{ id, nome }]
      : [],
  );
}

export function useAgentesCriados() {
  return useQuery({
    queryKey: chaves.agentesCriados,
    queryFn: listarAgentesCriados,
  });
}
