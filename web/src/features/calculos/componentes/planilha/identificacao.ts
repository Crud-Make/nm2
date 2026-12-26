import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { useTiposDeCalculo, type Calculo, type CampoDoCalculo } from "../../api/planilha";
import { dataBr, numeroCnj } from "../../formatacao";

export type ItemDaIdentificacao = { rotulo: string; valor: string };

/*
 * A identificação do cálculo, na ordem do Word e do PDF (design.md §4): Processo, Vara, autor, réu,
 * Cliente, Data base, Calculado em, Versão das regras; só o que está preenchido. As chaves do formulário
 * são as mesmas em todos os tipos; o rótulo de autor e réu é o do catálogo (Reclamante, Segurado...).
 */
const CHAVES = [
  { chave: "numeroProcesso", rotulo: "Processo" },
  { chave: "vara", rotulo: "Vara" },
  { chave: "autor", rotulo: "Autor" },
  { chave: "reu", rotulo: "Réu" },
] as const;

function texto(v: unknown): string {
  return typeof v === "string" ? v.trim() : "";
}

function processoBr(n: string): string {
  const digitos = n.replace(/\D/g, "");
  return /^\d{20}$/.test(digitos) ? numeroCnj(digitos) : n;
}

function calculadoEm(iso: string): string {
  return new Date(iso).toLocaleDateString("pt-BR", {
    timeZone: "America/Sao_Paulo",
  });
}

type Vinculo = { processo: string | null; cliente: string | null };

// número e cliente do processo escolhido na planilha, quando o formulário não traz o número
function useVinculo(c: Calculo, temNumero: boolean) {
  const processoId = temNumero ? null : c.processoId;
  const clienteId = c.processoId === null ? c.clienteId : null;
  return useQuery({
    queryKey: ["calculos", "planilha", "vinculo", processoId, clienteId],
    enabled: processoId !== null || clienteId !== null,
    staleTime: 5 * 60_000,
    queryFn: async (): Promise<Vinculo> => {
      if (processoId !== null) {
        const p = exigir(
          await cliente.GET("/v1/processos/{id}", {
            params: { path: { id: processoId } },
          }),
          "ver processo",
        );
        return {
          processo: numeroCnj(p.numeroCnj),
          cliente: p.cliente?.nome ?? null,
        };
      }
      const pasta = exigir(
        await cliente.GET("/v1/clientes/{id}", {
          params: { path: { id: clienteId ?? "" } },
        }),
        "ver cliente",
      );
      return { processo: null, cliente: pasta.nome };
    },
  });
}

// Processo, Vara, autor e réu do formulário; sem o catálogo, os rótulos genéricos
function partes(form: Calculo["formulario"], campos: CampoDoCalculo[]): ItemDaIdentificacao[] {
  const itens: ItemDaIdentificacao[] = [];
  for (const { chave, rotulo } of CHAVES) {
    const valor = texto(form[chave]);
    if (valor === "") continue;
    if (chave === "numeroProcesso") {
      itens.push({ rotulo, valor: processoBr(valor) });
      continue;
    }
    const doCatalogo = campos.find((x) => x.chave === chave)?.rotulo;
    itens.push({ rotulo: doCatalogo ?? rotulo, valor });
  }
  return itens;
}

export function useIdentificacao(c: Calculo): ItemDaIdentificacao[] {
  const catalogo = useTiposDeCalculo();
  const tipo = catalogo.data?.itens.find((t) => t.tipo === c.tipo);
  const form = c.formulario;
  const vinculo = useVinculo(c, texto(form.numeroProcesso) !== "").data;
  const itens = partes(form, tipo?.grupos.flatMap((g) => g.campos) ?? []);
  if (vinculo?.processo != null) itens.unshift({ rotulo: "Processo", valor: vinculo.processo });
  const nomeDoCliente = texto(form.cliente) || (vinculo?.cliente ?? "");
  if (nomeDoCliente !== "") itens.push({ rotulo: "Cliente", valor: nomeDoCliente });
  itens.push(
    { rotulo: "Data base", valor: dataBr(c.resultado.dataBase) },
    { rotulo: "Calculado em", valor: calculadoEm(c.criadoEm) },
    { rotulo: "Versão das regras", valor: dataBr(c.resultado.versaoRegras) },
  );
  return itens;
}
