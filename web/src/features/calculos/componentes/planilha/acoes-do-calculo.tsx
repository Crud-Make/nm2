import { useState } from "react";

import { Button } from "@/ui/button";

import {
  useAnexarCalculo,
  useBaixarArquivoDoCalculo,
  type FormatoDoArquivo,
} from "../../api/arquivos-do-calculo";
import type { Calculo } from "../../api/planilha";
import { BOTAO_PRIMARIO } from "./visual";

const FORMATOS: { formato: FormatoDoArquivo; rotulo: string }[] = [
  { formato: "pdf", rotulo: "PDF" },
  { formato: "docx", rotulo: "Word" },
  { formato: "xlsx", rotulo: "Excel" },
];

type Props = { calculo: Calculo; aoRefazer: () => void };

// os arquivos saem do cálculo gravado, sem recalcular (spec 094, cenário 35); ficam na faixa do topo
export function AcoesDoCalculo({ calculo, aoRefazer }: Props) {
  const baixar = useBaixarArquivoDoCalculo();
  return (
    <div className="space-y-1.5 @3xl:max-w-[26rem] @3xl:text-right">
      <div className="flex flex-wrap gap-2 @3xl:justify-end">
        {FORMATOS.map(({ formato, rotulo }) => (
          <Button
            key={formato}
            variante="contorno"
            className="h-8 px-3"
            disabled={baixar.isPending}
            onClick={() => baixar.mutate({ id: calculo.id, formato })}
          >
            {baixar.isPending && baixar.variables.formato === formato
              ? "Gerando..."
              : `Baixar ${rotulo}`}
          </Button>
        ))}
        <Button variante="fantasma" className="h-8 px-3" onClick={aoRefazer}>
          Refazer
        </Button>
      </div>
      {baixar.error !== null && (
        <p role="alert" className="text-xs text-destructive">
          {baixar.error.message}
        </p>
      )}
    </div>
  );
}

// no pé do resultado: anexar à pasta do cliente, ou por que não dá
export function AnexoDoCalculo({ calculo }: { calculo: Calculo }) {
  const ligado = calculo.processoId !== null || calculo.clienteId !== null;
  if (ligado) return <AnexarAoProcesso id={calculo.id} />;
  return (
    <p className="text-xs text-muted-foreground">
      Sem processo nem cliente: para anexar, refaça escolhendo o processo.
    </p>
  );
}

function AnexarAoProcesso({ id }: { id: string }) {
  const anexar = useAnexarCalculo();
  const [formato, setFormato] = useState<FormatoDoArquivo>("pdf");
  // a mesma chave na nova tentativa do mesmo arquivo: o servidor não duplica o anexo
  const [chaves, setChaves] = useState<Partial<Record<FormatoDoArquivo, string>>>({});

  function enviar() {
    const chave = chaves[formato] ?? crypto.randomUUID();
    setChaves((c) => ({ ...c, [formato]: chave }));
    anexar.mutate({ id, formato, chave });
  }

  return (
    <div className="space-y-1.5">
      <div className="flex flex-wrap items-center gap-2">
        <SeletorDeFormato formato={formato} aoMudar={setFormato} />
        <Button className={`h-8 ${BOTAO_PRIMARIO}`} disabled={anexar.isPending} onClick={enviar}>
          {anexar.isPending ? "Anexando..." : "Anexar ao processo"}
        </Button>
      </div>
      {anexar.data !== undefined && (
        <p role="status" className="text-xs">
          Anexado à pasta do cliente como <span className="font-medium">{anexar.data.nome}</span>
        </p>
      )}
      {anexar.error !== null && (
        <p role="alert" className="text-xs text-destructive">
          {anexar.error.message}
        </p>
      )}
    </div>
  );
}

type PropsDoFormato = {
  formato: FormatoDoArquivo;
  aoMudar: (f: FormatoDoArquivo) => void;
};

function SeletorDeFormato({ formato, aoMudar }: PropsDoFormato) {
  return (
    <select
      aria-label="Formato do anexo"
      value={formato}
      onChange={(e) =>
        aoMudar(FORMATOS.find((f) => f.formato === e.target.value)?.formato ?? "pdf")
      }
      className="h-8 rounded-lg border border-input bg-card px-2 text-sm"
    >
      {FORMATOS.map((f) => (
        <option key={f.formato} value={f.formato}>
          {f.rotulo}
        </option>
      ))}
    </select>
  );
}
