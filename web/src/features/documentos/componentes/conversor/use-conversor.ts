import { useEffect, useRef, useState } from "react";

import { nomeComData, trocarDeLugar } from "../../lib/conversores/arquivo";
import { imagensDeArquivosParaPdf } from "../../lib/conversores/imagens-para-pdf";

export interface Imagem {
  arquivo: File;
  url: string;
}

export interface Resultado {
  blob: Blob;
  nome: string;
}

// Estado do conversor "Imagem para PDF" (NM ONE ConversorDocumentos.tsx:42-190).
export function useConversor() {
  const [imagens, setImagens] = useState<Imagem[]>([]);
  const [convertendo, setConvertendo] = useState(false);
  const [progresso, setProgresso] = useState(0);
  const [erro, setErro] = useState<string>();
  const [resultado, setResultado] = useState<Resultado | null>(null);
  useLiberarAoFechar(imagens);

  const limpar = () => {
    imagens.forEach((i) => URL.revokeObjectURL(i.url));
    setImagens([]);
    setResultado(null);
    setErro(undefined);
    setProgresso(0);
  };

  const converter = async () => {
    setConvertendo(true);
    setErro(undefined);
    try {
      const arquivos = imagens.map((i) => i.arquivo);
      const blob = await imagensDeArquivosParaPdf(arquivos, setProgresso);
      setResultado({ blob, nome: `${nomeComData("Imagens")}.pdf` });
    } catch (e) {
      setErro(e instanceof Error ? e.message : "Não foi possível converter. Tente de novo.");
    } finally {
      setConvertendo(false);
      setProgresso(0);
    }
  };

  return {
    imagens,
    convertendo,
    progresso,
    erro,
    resultado,
    limpar,
    converter,
    ...acoesDaLista(setImagens, setErro, setResultado),
  };
}

const ACEITOS = ["image/jpeg", "image/png", "image/webp"];

type Lista = (f: (a: Imagem[]) => Imagem[]) => void;

function acoesDaLista(
  setImagens: Lista,
  setErro: (e?: string) => void,
  setResultado: (r: null) => void,
) {
  const receber = (lista: File[]) => {
    if (!lista.length) return;
    const validas = lista.filter((a) => ACEITOS.includes(a.type));
    if (!validas.length) {
      setErro(
        'Esse arquivo não é imagem JPG, PNG ou WEBP. Para "Imagem para PDF", escolha uma imagem nesses formatos.',
      );
      return;
    }
    setErro(undefined);
    setResultado(null);
    setImagens((a) => [
      ...a,
      ...validas.map((arquivo) => ({ arquivo, url: URL.createObjectURL(arquivo) })),
    ]);
  };

  const mover = (i: number, passo: number) => setImagens((a) => trocarDeLugar(a, i, i + passo));
  const tirar = (i: number) =>
    setImagens((a) => {
      const saindo = a[i];
      if (saindo) URL.revokeObjectURL(saindo.url);
      return a.filter((_, k) => k !== i);
    });
  return { receber, mover, tirar };
}

// Fechar a janela com imagens escolhidas libera as miniaturas.
function useLiberarAoFechar(imagens: Imagem[]) {
  const vivas = useRef<Imagem[]>([]);
  useEffect(() => {
    vivas.current = imagens;
  }, [imagens]);
  useEffect(() => () => vivas.current.forEach((i) => URL.revokeObjectURL(i.url)), []);
}

export type Conversor = ReturnType<typeof useConversor>;
