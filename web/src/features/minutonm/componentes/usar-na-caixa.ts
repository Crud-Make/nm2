import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { useModelos } from "../api/arquivos";
import type { ItemBiblioteca } from "../api/biblioteca";
import { chaves } from "../api/chaves";
import {
  MAXIMO_DE_ARTIGOS,
  mesmoArtigo,
  type ArtigoEscolhido,
} from "../api/legislacao";
import type { Modo } from "../api/minutas";
import { listarPrompts, type PromptMinuta } from "../api/prompts";
import { comModelo, comModo, type CamposDoPedido } from "./campos-do-pedido";

export interface ContextoDaCaixa {
  // documentos e peças prontas da Biblioteca (vão em bibliotecaItemIds)
  itens: ItemBiblioteca[];
  aoMudarItens: (itens: ItemBiblioteca[]) => void;
  artigos: ArtigoEscolhido[];
  aoMudarArtigos: (artigos: ArtigoEscolhido[]) => void;
}

interface Entrada {
  campos: CamposDoPedido;
  // com origem o pedido é sempre Minuta: o prompt não troca o modo
  trocaModo: boolean;
  contexto: ContextoDaCaixa;
  aoMudar: (campos: CamposDoPedido) => void;
}

const semPalavra = (campos: CamposDoPedido, inicio: number) => ({
  ...campos,
  instrucao: campos.instrucao.slice(0, inicio),
});

// escolher um prompt põe o texto no lugar da palavra e, sem origem, o modo dele
function comPrompt(
  entrada: Entrada,
  inicio: number,
  texto: string,
  modo: Modo,
): CamposDoPedido {
  const { campos, trocaModo } = entrada;
  const base =
    trocaModo && modo !== campos.modo ? comModo(campos, modo) : campos;
  return {
    ...base,
    instrucao: (campos.instrucao.slice(0, inicio) + texto).slice(0, 4000),
  };
}

// documento e peça entram no contexto; legislação vira artigo do pedido (até 30); devolve o aviso
function porNoContexto(
  contexto: ContextoDaCaixa,
  item: ItemBiblioteca,
): string | null {
  const { artigo } = item;
  if (item.tipo !== "legislacao" || artigo === undefined) {
    if (!contexto.itens.some((i) => i.id === item.id))
      contexto.aoMudarItens([...contexto.itens, item]);
    return null;
  }
  if (contexto.artigos.some((a) => mesmoArtigo(a, artigo))) return null;
  if (contexto.artigos.length >= MAXIMO_DE_ARTIGOS) {
    return `O pedido já tem ${MAXIMO_DE_ARTIGOS} artigos de legislação.`;
  }
  contexto.aoMudarArtigos([...contexto.artigos, artigo]);
  return null;
}

// o item "prompt" da Biblioteca só tem o id: o texto vem da lista do "/"
// devolve o prompt ou o aviso de por que não deu
function usePromptDaBiblioteca() {
  const queryClient = useQueryClient();
  return async (promptId: string): Promise<PromptMinuta | string> => {
    try {
      const prompts = await queryClient.fetchQuery({
        queryKey: chaves.prompts,
        queryFn: listarPrompts,
      });
      return (
        prompts.find((p) => p.id === promptId) ??
        "Este prompt foi apagado ou não está mais compartilhado."
      );
    } catch {
      return "Não foi possível ler o prompt. Tente de novo.";
    }
  };
}

// o que escolher no "/" e no "@" faz: a palavra digitada sai e o escolhido entra no pedido
export function useUsarNaCaixa(entrada: Entrada) {
  const { campos, contexto, aoMudar } = entrada;
  const modelos = useModelos();
  const [aviso, setAviso] = useState<string | null>(null);
  const lerPrompt = usePromptDaBiblioteca();
  const prompt = (inicio: number, texto: string, modo: Modo) => {
    setAviso(null);
    aoMudar(comPrompt(entrada, inicio, texto, modo));
  };
  const item = (inicio: number, escolhido: ItemBiblioteca) => {
    setAviso(null);
    if (escolhido.tipo === "prompt" && escolhido.promptId !== undefined) {
      void lerPrompt(escolhido.promptId).then((lido) =>
        typeof lido === "string"
          ? setAviso(lido)
          : prompt(inicio, lido.texto, lido.modo),
      );
      return;
    }
    if (escolhido.tipo === "modelo") {
      const modelo = modelos.data?.find((m) => m.id === escolhido.modeloId);
      if (modelo === undefined) setAviso("Este modelo não está mais ativo.");
      else aoMudar(comModelo(semPalavra(campos, inicio), modelo, modelo.id));
      return;
    }
    setAviso(porNoContexto(contexto, escolhido));
    aoMudar(semPalavra(campos, inicio));
  };
  return { prompt, item, aviso };
}
