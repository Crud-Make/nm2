import { useEffect, useRef } from "react";

import { ehStatus } from "@/api/erro";
import { Esqueleto } from "@/ui/estado";

import { useCalculo } from "../../api/planilha";
import { FormularioDoCalculo } from "./formulario-do-calculo";
import { ResultadoDoCalculo } from "./resultado-do-calculo";
import { usePlanilha, type Planilha } from "./use-planilha";

/*
 * Planilha de cálculo da spec 094: o formulário montado pelo catálogo do servidor, o mesmo para
 * todos os tipos. O cálculo aberto (recém-feito ou dos recentes) fica em cima, na largura toda,
 * e o formulário continua embaixo para ajustar e calcular de novo.
 */
type Props = { tipoInicial?: string | null; abertoInicial?: string | null };

export function PlanilhaDeCalculo({ tipoInicial = null, abertoInicial = null }: Props) {
  const p = usePlanilha(tipoInicial, abertoInicial);
  const topo = useRef<HTMLDivElement>(null);
  // cálculo novo: a tela sobe até o resultado
  useEffect(() => {
    if (p.aberto !== null) topo.current?.scrollIntoView?.({ block: "start", behavior: "smooth" });
  }, [p.aberto]);
  return (
    // relative: o texto só para leitor de tela (sr-only) não estica a página inteira
    <div className="relative space-y-6">
      <div ref={topo} className="scroll-mt-4">
        <CalculoAberto p={p} />
      </div>
      <Catalogo p={p} />
    </div>
  );
}

function Catalogo({ p }: { p: Planilha }) {
  const { catalogo } = p;
  if (catalogo.isPending) {
    return (
      <div
        role="status"
        aria-label="Carregando os tipos de cálculo"
        className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_19rem]"
      >
        <div className="space-y-3">
          {[0, 1, 2, 3].map((i) => (
            <Esqueleto key={i} className="h-14 w-full" />
          ))}
        </div>
        <Esqueleto className="h-48 w-full" />
      </div>
    );
  }
  if (catalogo.isError) {
    return (
      <p role="alert" className="text-xs text-destructive">
        Não foi possível carregar os tipos de cálculo.{" "}
        <button type="button" className="underline" onClick={() => void catalogo.refetch()}>
          Tentar de novo
        </button>
      </p>
    );
  }
  if (p.tipo === undefined) {
    return (
      <p className="text-sm text-muted-foreground">Nenhum tipo de cálculo disponível ainda.</p>
    );
  }
  return <FormularioDoCalculo p={p} catalogo={catalogo.data} tipo={p.tipo} />;
}

function CalculoAberto({ p }: { p: Planilha }) {
  const calculo = useCalculo(p.aberto);
  if (p.aberto === null) return null;
  if (calculo.isPending) {
    return (
      <div
        role="status"
        aria-label="Abrindo o cálculo"
        className="space-y-3 rounded-lg border bg-card p-4"
      >
        <Esqueleto className="h-5 w-2/3" />
        <Esqueleto className="h-9 w-48" />
        <Esqueleto className="h-40 w-full" />
      </div>
    );
  }
  if (calculo.isError) {
    const texto = ehStatus(calculo.error, 404)
      ? "Este cálculo não foi encontrado; pode ser de outro escritório."
      : "Não foi possível abrir o cálculo. Tente de novo.";
    return (
      <p role="alert" className="text-xs text-destructive">
        {texto}
      </p>
    );
  }
  const aberto = calculo.data;
  return <ResultadoDoCalculo calculo={aberto} aoRefazer={() => p.refazer(aberto)} />;
}
