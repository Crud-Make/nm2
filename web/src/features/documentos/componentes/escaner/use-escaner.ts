import { useState } from "react";

import { nomeComData, trocarDeLugar } from "../../lib/conversores/arquivo";
import type { Rotacao } from "../../lib/conversores/imagem";
import { paginasDoScannerParaPdf } from "../../lib/conversores/imagens-para-pdf";
import { abrirFotos, comMudanca, type Pagina } from "./paginas";
import type { Etapa } from "./passos";

export interface PdfPronto {
  blob: Blob;
  nome: string;
}

// Estado do scanner (NM ONE EscanerDocumento.tsx:87-235).
export function useEscaner() {
  const [etapa, setEtapa] = useState<Etapa>("fotografar");
  const [paginas, setPaginas] = useState<Pagina[]>([]);
  const [selecionada, setSelecionada] = useState<string | null>(null);
  const [carregando, setCarregando] = useState(false);
  const [erro, setErro] = useState<string>();
  const [pdf, setPdf] = useState<PdfPronto | null>(null);
  const atual = paginas.find((p) => p.id === selecionada) ?? paginas[0];
  const indiceAtual = atual ? paginas.indexOf(atual) : -1;
  const estado = {
    etapa,
    setEtapa,
    paginas,
    setPaginas,
    setSelecionada,
    carregando,
    setCarregando,
    erro,
    setErro,
    pdf,
    setPdf,
    atual,
    indiceAtual,
  };
  return { ...estado, ...acoesDoDocumento(estado), ...acoesDaPagina(estado) };
}

type Estado = {
  setEtapa: (e: Etapa) => void;
  paginas: Pagina[];
  setPaginas: (f: (ps: Pagina[]) => Pagina[]) => void;
  setSelecionada: (id: string | null) => void;
  setCarregando: (c: boolean) => void;
  setErro: (e?: string) => void;
  pdf: PdfPronto | null;
  setPdf: (p: PdfPronto | null) => void;
  atual?: Pagina;
  indiceAtual: number;
};

function acoesDoDocumento(s: Estado) {
  const recomecar = () => {
    s.setEtapa("fotografar");
    s.setPaginas(() => []);
    s.setSelecionada(null);
    s.setPdf(null);
    s.setErro(undefined);
  };
  const adicionar = async (lista: File[]) => {
    if (!lista.length) return;
    s.setCarregando(true);
    s.setErro(undefined);
    try {
      const { novas, recusada } = await abrirFotos(lista);
      if (recusada) s.setErro(`"${recusada}" não é uma foto.`);
      const ultima = novas[novas.length - 1];
      if (!ultima) return;
      s.setPaginas((p) => [...p, ...novas]);
      s.setSelecionada(ultima.id);
      s.setPdf(null);
      s.setEtapa("ajustar");
    } catch (e) {
      s.setErro(e instanceof Error ? e.message : "Não foi possível abrir a foto.");
    } finally {
      s.setCarregando(false);
    }
  };
  return { recomecar, adicionar, gerarPdf: () => gerarPdf(s) };
}

async function gerarPdf(s: Estado) {
  if (s.pdf) return s.setEtapa("guardar");
  s.setCarregando(true);
  s.setErro(undefined);
  // Deixa o "Gerando o PDF…" aparecer antes do trabalho pesado travar a tela.
  await new Promise((r) => setTimeout(r, 40));
  try {
    const blob = await paginasDoScannerParaPdf(s.paginas);
    s.setPdf({ blob, nome: nomeComData("Documento escaneado") });
    s.setEtapa("guardar");
  } catch (e) {
    s.setErro(`Não foi possível gerar o PDF: ${e instanceof Error ? e.message : ""}`);
  } finally {
    s.setCarregando(false);
  }
}

function acoesDaPagina(s: Estado) {
  const alterar = (mudanca: Partial<Pick<Pagina, "rotacao" | "filtro">>) => {
    const alvo = s.atual;
    if (!alvo) return;
    s.setPdf(null);
    s.setPaginas((ps) => comMudanca(ps, alvo.id, mudanca));
  };
  const girar = (sentido: 1 | -1) => {
    if (!s.atual) return;
    alterar({ rotacao: ((((s.atual.rotacao + sentido * 90) % 360) + 360) % 360) as Rotacao });
  };
  const excluir = () => {
    const alvo = s.atual;
    if (!alvo) return;
    const resto = s.paginas.filter((p) => p.id !== alvo.id);
    s.setPaginas(() => resto);
    s.setPdf(null);
    s.setSelecionada(resto[Math.max(0, s.indiceAtual - 1)]?.id ?? null);
    if (!resto.length) s.setEtapa("fotografar");
  };
  const mover = (id: string, passo: number) => {
    s.setPdf(null);
    s.setPaginas((ps) => {
      const i = ps.findIndex((p) => p.id === id);
      return trocarDeLugar(ps, i, i + passo);
    });
  };
  return { alterar, girar, excluir, mover };
}

export type Escaner = ReturnType<typeof useEscaner>;
