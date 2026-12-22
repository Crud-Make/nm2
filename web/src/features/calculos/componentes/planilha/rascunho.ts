import { useEffect, useMemo, useRef, useState } from "react";
import { z } from "zod";

import type { Valores } from "./valores";

/*
 * Rascunho do formulário guardado no navegador (design.md §6), um por tipo de cálculo: o "Salvar
 * rascunho" grava o que está na tela e, ao voltar para o tipo, os valores voltam. Fica só neste
 * navegador; nada vai ao servidor. O que vem do localStorage passa pelo zod antes de entrar.
 */
const PREFIXO = "nm2.calculos.rascunho.";

const simples = z.union([z.string(), z.boolean()]);
const esquema = z.object({
  salvoEm: z.iso.datetime(),
  valores: z.record(z.string(), z.union([simples, z.array(z.record(z.string(), simples))])),
});

export type RascunhoSalvo = { salvoEm: string; valores: Valores };

export function lerRascunho(tipo: string): RascunhoSalvo | null {
  try {
    const bruto = localStorage.getItem(PREFIXO + tipo);
    if (bruto === null) return null;
    const lido = esquema.safeParse(JSON.parse(bruto));
    return lido.success ? lido.data : null;
  } catch {
    // sem localStorage (navegador bloqueado) ou texto quebrado: segue sem rascunho
    return null;
  }
}

export function salvarRascunho(tipo: string, valores: Valores, agora = new Date()) {
  const salvo: RascunhoSalvo = { salvoEm: agora.toISOString(), valores };
  try {
    localStorage.setItem(PREFIXO + tipo, JSON.stringify(salvo));
    return salvo;
  } catch {
    return null;
  }
}

// "14:05", no fuso do escritório
export function horaDoRascunho(salvoEm: string): string {
  return new Intl.DateTimeFormat("pt-BR", {
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
    timeZone: "America/Sao_Paulo",
  }).format(new Date(salvoEm));
}

type Salvo = { tipo: string; hora: string };

/*
 * Ao abrir o tipo (ou voltar a ele), o rascunho guardado volta para a tela; ao refazer um cálculo
 * gravado, não: o formulário é o do cálculo. "Salvar rascunho" grava e mostra a hora.
 */
export function useRascunhoDoNavegador(
  tipo: string,
  valores: Valores,
  aoRestaurar: (v: Valores) => void,
  refazendo: boolean,
) {
  const [salvo, setSalvo] = useState<Salvo | null>(null);
  const [falhou, setFalhou] = useState(false);
  // o rascunho guardado do tipo, lido uma vez a cada troca de tipo
  const guardado = useMemo(() => (refazendo ? null : lerRascunho(tipo)), [tipo, refazendo]);
  const restaurar = useRef(aoRestaurar);
  useEffect(() => {
    restaurar.current = aoRestaurar;
  });
  useEffect(() => {
    if (guardado !== null) restaurar.current(guardado.valores);
  }, [guardado]);
  const hora = salvo?.tipo === tipo ? salvo.hora : null;
  return {
    salvoEm: hora ?? (guardado === null ? null : horaDoRascunho(guardado.salvoEm)),
    falhou,
    salvar: () => {
      const gravado = salvarRascunho(tipo, valores);
      setFalhou(gravado === null);
      if (gravado !== null) setSalvo({ tipo, hora: horaDoRascunho(gravado.salvoEm) });
    },
  };
}
