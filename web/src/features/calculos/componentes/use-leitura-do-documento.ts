import { useState } from "react";

import { LIMITE_DO_ARQUIVO, useLerDocumentoInss, type PropostaDoDocumento } from "../api/leitura";
import { dataBr } from "../formatacao";

// o que a leitura pode preencher na planilha; o resto aparece só para conferência
export interface CamposLidos {
  dib?: string;
  rmiCentavos?: string;
}
export type CampoLido = keyof CamposLidos;

export interface ItemDaProposta {
  campo: CampoLido;
  rotulo: string;
  valor: string;
  trecho: string | null;
}

const TIPOS = ["application/pdf", "image/jpeg", "image/png", "image/webp", "image/gif"];

function emReais(centavos: number): string {
  return (centavos / 100).toLocaleString("pt-BR", { minimumFractionDigits: 2 });
}

// C8: sem DIB no documento, a DER vira a DIB da planilha
export function itensDaProposta(p: PropostaDoDocumento): ItemDaProposta[] {
  const itens: ItemDaProposta[] = [];
  if (!p.reconhecido) return itens;
  const data = p.dib ?? p.der;
  if (data !== null) {
    const rotulo = p.dib !== null ? "Início do benefício (DIB)" : "DIB (a DER do documento)";
    itens.push({ campo: "dib", rotulo, valor: dataBr(data), trecho: p.trechos.der });
  }
  if (p.rmiCentavos !== null) {
    itens.push({
      campo: "rmiCentavos",
      rotulo: "Renda mensal inicial (RMI)",
      valor: emReais(p.rmiCentavos),
      trecho: p.trechos.rmi,
    });
  }
  return itens;
}

export function problemaDoArquivo(arquivo: File): string | null {
  if (arquivo.size === 0) return "O arquivo está vazio.";
  if (arquivo.size > LIMITE_DO_ARQUIVO) return "O arquivo passa de 10 MB. Envie um menor.";
  if (!TIPOS.includes(arquivo.type)) return "Envie um PDF ou uma foto (JPEG, PNG, WebP ou GIF).";
  return null;
}

// C7: a pessoa desmarca o que não quer; só entra o que ficou marcado
function useAceite(itens: ItemDaProposta[]) {
  const [recusados, setRecusados] = useState<CampoLido[]>([]);
  const alternar = (campo: CampoLido) =>
    setRecusados((r) => (r.includes(campo) ? r.filter((c) => c !== campo) : [...r, campo]));
  const aceitos = itens.filter((i) => !recusados.includes(i.campo));
  return {
    alternar,
    aceitos,
    aceito: (campo: CampoLido) => !recusados.includes(campo),
    limpar: () => setRecusados([]),
  };
}

export function useLeituraDoDocumento(aoConfirmar: (campos: CamposLidos) => void) {
  const leitura = useLerDocumentoInss();
  const [nomeDoArquivo, setNomeDoArquivo] = useState("");
  const [erroLocal, setErroLocal] = useState<string | null>(null);
  const [preenchidos, setPreenchidos] = useState<number | null>(null);
  const itens = leitura.data !== undefined ? itensDaProposta(leitura.data) : [];
  const aceite = useAceite(itens);

  const enviar = (arquivo: File) => {
    setNomeDoArquivo(arquivo.name);
    setPreenchidos(null);
    aceite.limpar();
    const problema = problemaDoArquivo(arquivo);
    setErroLocal(problema);
    if (problema === null) leitura.mutate(arquivo);
    else leitura.reset();
  };
  const confirmar = () => {
    if (aceite.aceitos.length === 0) return;
    aoConfirmar(Object.fromEntries(aceite.aceitos.map((i) => [i.campo, i.valor])));
    setPreenchidos(aceite.aceitos.length);
    leitura.reset();
  };

  return {
    enviar,
    lendo: leitura.isPending,
    proposta: leitura.data,
    erro: erroLocal ?? leitura.error?.message ?? null,
    nomeDoArquivo,
    itens,
    aceito: aceite.aceito,
    alternar: aceite.alternar,
    quantosAceitos: aceite.aceitos.length,
    confirmar,
    descartar: () => leitura.reset(),
    preenchidos,
  };
}

export type LeituraDoDocumento = ReturnType<typeof useLeituraDoDocumento>;
