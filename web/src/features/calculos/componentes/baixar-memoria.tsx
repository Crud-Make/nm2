import { useState } from "react";

import { Button } from "@/ui/button";

import { useEscritorio, type EntradaDeAtrasados, type ResultadoDeAtrasados } from "../api/calculos";
import type { Formato } from "../memoria/dados";
import { baixarMemoria } from "../memoria/gerar";

const FORMATOS: { f: Formato; rotulo: string }[] = [
  { f: "pdf", rotulo: "PDF" },
  { f: "xlsx", rotulo: "Excel" },
  { f: "docx", rotulo: "Word" },
];

type Props = { entrada: EntradaDeAtrasados; resultado: ResultadoDeAtrasados };

// a memória que vai anexada à inicial; o arquivo é montado aqui, a conta já veio do servidor
export function BaixarMemoria({ entrada, resultado }: Props) {
  const escritorio = useEscritorio();
  const [gerando, setGerando] = useState<Formato | null>(null);
  const [erro, setErro] = useState<string | null>(null);

  async function gerar(formato: Formato) {
    if (escritorio.data === undefined) return;
    setGerando(formato);
    setErro(null);
    try {
      await baixarMemoria({ escritorio: escritorio.data, entrada, resultado }, formato);
    } catch {
      setErro("Não deu para gerar o arquivo. Tente de novo.");
    } finally {
      setGerando(null);
    }
  }

  return (
    <div className="space-y-2">
      <p className="text-xs font-medium">Memória de cálculo</p>
      <div className="flex flex-wrap gap-2">
        {FORMATOS.map(({ f, rotulo }) => (
          <Button
            key={f}
            variante="contorno"
            className="h-8"
            disabled={gerando !== null || escritorio.data === undefined}
            onClick={() => void gerar(f)}
          >
            {gerando === f ? "Gerando..." : `Baixar ${rotulo}`}
          </Button>
        ))}
      </div>
      <Situacao carregando={escritorio.isPending} semEscritorio={escritorio.isError} erro={erro} />
    </div>
  );
}

function Situacao(props: { carregando: boolean; semEscritorio: boolean; erro: string | null }) {
  if (props.carregando) {
    return <p className="text-[11px] text-muted-foreground">Carregando o nome do escritório...</p>;
  }
  const texto = props.semEscritorio
    ? "Não deu para ler o nome do escritório; a memória precisa dele no cabeçalho."
    : props.erro;
  if (texto === null) return null;
  return (
    <p role="alert" className="text-[11px] text-destructive">
      {texto}
    </p>
  );
}
